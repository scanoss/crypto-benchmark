"""Reproduce the registered Go import-depth audit from the benchmark root."""
import csv
import json
import sys
from collections import Counter, defaultdict, deque
from pathlib import Path

HERE = Path(__file__).resolve().parent
RUN = HERE.parent
KEY = Path("groundtruth/E/real")
ARCHIVE = RUN.parent / "inventory-v1.11.1-v2.0.18-hybrid"
PAIR = ("go-r-memos", "go-r-rclone")
APPS = sorted((*PAIR, "go-r-gitea", "go-r-open-code-review", "go-r-prometheus"))
LABELS = ("reachable", "unreachable")


def modules(rows, expected):
    owners, imports, roots, packages = {}, {}, set(), []
    for name, module, version, main, deps in rows:
        if name in owners:
            raise ValueError(f"duplicate package {name}")
        owners[name] = module if main == "true" else f"{module}@{version}"
        imports[name] = deps.split()
        if main == "true":
            roots.add(module)
        else:
            packages.append(owners[name] + name.removeprefix(module))
    if len(roots) != 1 or sorted(packages) != sorted(expected):
        raise ValueError("main module or frozen package list mismatch")
    edges = {module: set() for module in owners.values()}
    for name, deps in imports.items():
        parent = owners[name]
        edges[parent].update(owners[d] for d in deps if d in owners and owners[d] != parent)
    return edges


def routes(edges):
    roots = {m for m in edges if "@" not in m}
    root, = roots
    paths, pending = {root: [root]}, deque([root])
    while pending:
        parent = pending.popleft()
        for child in sorted(edges[parent]):
            if child not in paths:
                paths[child] = paths[parent] + [child]
                pending.append(child)
    if set(paths) != set(edges):
        raise ValueError("disconnected import graph")
    return paths


def key(entry):
    votes = []
    for i in (1, 2):
        data = json.loads((KEY / "annotation" / f"{entry}.annotator-{i}.json").read_text())
        votes.append({v["site"]: v["label"] for v in data["labels"]})
    for s in json.loads((KEY / f"{entry}.json").read_text()):
        pin = f"{s['module']}@{s['version']}"
        site = f"{pin}/{s['file']}:{s['lines'][0]}:{s['callee']}"
        label = s["label"]
        source = "static"
        if label == "undetermined":
            source = "agreement"
            label = votes[0].get(site)
            if label not in LABELS or label != votes[1].get(site):
                continue
        if label not in LABELS:
            raise ValueError(site)
        yield pin, site, label, source


def verdict(pin, label, reason, hits):
    name, version = pin.rsplit("@", 1)
    exact = [f for f in hits if f["component"].endswith("@" + version) and
             f["component"].rsplit("@", 1)[0].lower() == "pkg:golang/" + name.lower()]
    if not exact:
        return "missing", False
    # Retain the frozen one-to-one assignment, even when records overlap.
    right = [f for f in exact if f.get("reachability") == label]
    if reason == "correct" and right:
        return "correct", label == "reachable" and any(f.get("call_chain") for f in right)
    if any(f.get("reachability") in LABELS and f["reachability"] != label for f in exact):
        return "wrong", False
    return "unknown", False


def evidence(path, sites, arms, reps, programs="go-"):
    rows = {}
    with path.open() as stream:
        for r in csv.DictReader(stream, delimiter="\t"):
            if not r["entry"].startswith(programs):
                continue
            k = (r["entry"], int(r["site"]), r["arm"], int(r["repetition"]))
            if k in rows or r["exact_right"] not in ("true", "false"):
                raise ValueError((path, k))
            rows[k] = r
    if set(rows) != {(e, n, a, i) for e, n in sites for a in arms for i in range(1, reps+1)}:
        raise ValueError(f"incomplete cohort {path}")
    return rows


def write(path, header, rows):
    with path.open("w") as stream:
        w = csv.writer(stream, delimiter="\t", lineterminator="\n")
        w.writerow(header.split())
        w.writerows(rows)


def audit(inputs, out):
    graphs = defaultdict(dict)
    if inputs is None:
        with (HERE / "modules.tsv").open() as stream:
            for r in csv.DictReader(stream, delimiter="\t"):
                graph = graphs[r["entry"]]
                if r["module"] in graph:
                    raise ValueError("duplicate module")
                graph[r["module"]] = set() if r["imports"] == "-" else set(r["imports"].split())
    else:
        for entry in APPS:
            with (inputs / f"{entry}.tsv").open() as stream:
                graphs[entry] = modules((r for r in csv.reader(stream, delimiter="\t") if r),
                                        (KEY / f"{entry}.packages.txt").read_text().splitlines())
    write(out / "modules.tsv", "entry module imports", (
        (entry, name, " ".join(sorted(children)) or "-")
        for entry in APPS for name, children in sorted(graphs[entry].items())))
    sites = {}
    for entry in APPS:
        paths = routes(graphs[entry])
        for n, (pin, site, label, source) in enumerate(key(entry), 1):
            sites[entry, n] = (pin, site, label, source, paths[pin])
    trials = "first_A first_B first_C control_A control_C coverage_C"
    detail, totals = [], defaultdict(Counter)
    for cohort, entries, inv, base in (
        ("original", APPS, ARCHIVE, RUN),
        ("recovered", PAIR, RUN / "scanner/patched", RUN / "go-recovery"),
    ):
        subset = {k: v for k, v in sites.items() if k[0] in entries}
        findings = {}
        for e in entries:
            data = json.loads((inv / f"{e}.json").read_text())
            findings[e] = {f["id"]: f for f in data["findings"]}
        runs = {}
        if cohort == "original":
            runs["first"] = evidence(base / "evidence/original.tsv", subset, "ABC", 5)
        for run, arms in (("control", "AC"), ("coverage", "C")):
            runs[run] = evidence(base / "evidence" / f"{run}.tsv", subset, arms, 3)
        reference = runs.get("first", runs["control"])
        for (entry, n), (pin, site, label, source, path) in subset.items():
            r = reference[entry, n, "A", 1]
            ids = r["matching_ids"]
            hits = [findings[entry][int(i)] for i in ids.split(",") if i]
            status, chain = verdict(pin, label, r["inventory"], hits)
            depth = "direct" if len(path) == 2 else "transitive"
            counts = Counter(sites=1, exact=int(status != "missing"), chain=int(chain))
            counts[status] += 1
            if cohort == "original" and entry in PAIR:
                totals["pair", depth, label].update(counts)
            for run, rows in runs.items():
                for arm in ("ABC" if run == "first" else "AC" if run == "control" else "C"):
                    for i in range(1, 6 if run == "first" else 4):
                        row = rows[entry, n, arm, i]
                        if (row["inventory"], row["matching_ids"]) != (r["inventory"], ids):
                            raise ValueError(f"inventory changed within {cohort} {entry} {n}")
                        counts[run + "_" + arm] += int(row["exact_right"] == "true")
            detail.append((cohort, entry, n, label, source, len(path)-1, status, int(chain),
                           ids or "-", *(counts.get(k, "-") for k in trials.split()), site, " > ".join(path)))
            totals[cohort, depth, label].update(counts)
            if cohort == "original" and not (entry == "go-r-gitea" and n in (43, 44)):
                totals["sensitivity", depth, label].update(counts)
    write(out / "sites.tsv", "cohort entry site label source depth verdict chain matching_ids " + trials + " location route", detail)
    columns = "sites exact correct wrong unknown missing chain " + trials
    write(out / "summary.tsv", "cohort depth label " + columns, (
        (*group, *(c.get(k, "-") if "_" in k else c[k] for k in columns.split()))
        for group, c in sorted(totals.items())))


if __name__ == "__main__":
    audit(None if sys.argv[1] == "--replay" else Path(sys.argv[1]), Path(sys.argv[2]))
