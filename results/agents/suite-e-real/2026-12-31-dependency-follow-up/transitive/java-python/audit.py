"""Depth audit of the real Java and Python builds. Run from the benchmark root.

audit.py EDGES OUT regenerates the tables from edges.sh and locked.py.
audit.py --replay OUT uses the committed modules.tsv.
"""
import csv
import json
import re
import sys
from collections import Counter, defaultdict
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parent))
from analyze import ARCHIVE, KEY, RUN, evidence, key, routes, verdict, write  # noqa: E402

APPS = ("java-r-conductor", "java-r-halo", "python-r-moneyprinterturbo", "python-r-strix")
CONDUCTOR = APPS[:1]
SCAN = RUN / "scanner/conductor/final-tagged"


def norm(pin):
    """The package manager's spelling: a Maven coordinate, or a PEP 503 name."""
    name, version = pin.rsplit("@", 1)
    return pin if ":" in name else re.sub(r"[-_.]+", "-", name).lower() + "@" + version


def component(purl):
    """A finding's component spelled as the Go audit's matcher reads it."""
    kind, _, rest = purl.partition("/")
    if kind == "pkg:maven":
        rest = rest.split("?")[0].replace("/", ":", 1)
    elif kind == "pkg:pypi":
        rest = norm(rest.split("?")[0])
    else:
        return purl
    return "pkg:golang/" + rest


def graph(folder):
    if folder is None:
        with (HERE / "modules.tsv").open() as stream:
            rows = [r for r in csv.DictReader(stream, delimiter="\t")]
        return {e: {r["module"]: set() if r["imports"] == "-" else set(r["imports"].split())
                    for r in rows if r["entry"] == e} for e in APPS}
    out = {}
    for entry in APPS:
        edges = out[entry] = {}
        for line in (folder / entry / "edges.tsv").read_text().splitlines():
            parent, child = line.split("\t")
            edges.setdefault(parent, set()).add(child)
            edges.setdefault(child, set())
    return out


def audit(folder, out):
    graphs = graph(folder)
    write(out / "modules.tsv", "entry module imports", (
        (e, name, " ".join(sorted(children)) or "-")
        for e in APPS for name, children in sorted(graphs[e].items())))
    sites = {}
    for entry in APPS:
        # A project of the repository that a published module depends on is
        # already "app", so every edge back to it is a cycle to the root.
        paths = routes(graphs[entry])
        for n, (pin, site, label, source) in enumerate(key(entry), 1):
            sites[entry, n] = (pin, site, label, source, paths[norm(pin)])
    trials = "first_A first_B first_C control_A control_C coverage_C"
    detail, totals = [], defaultdict(Counter)
    for cohort, entries, inv, base in (("original", APPS, ARCHIVE, RUN),
                                       ("recovered", CONDUCTOR, SCAN, RUN / "java-recovery")):
        subset = {k: v for k, v in sites.items() if k[0] in entries}
        findings = {}
        for e in entries:
            data = json.loads((inv / f"{e}.json").read_text())
            findings[e] = {f["id"]: dict(f, component=component(f.get("component") or ""))
                           for f in data["findings"] or ()}
        runs = {}
        if cohort == "original":
            runs["first"] = evidence(base / "evidence/original.tsv", subset, "ABC", 5, entries)
        for run, arms in (("control", "AC"), ("coverage", "C")):
            runs[run] = evidence(base / "evidence" / f"{run}.tsv", subset, arms, 3, entries)
        reference = runs.get("first", runs["control"])
        for (entry, n), (pin, site, label, source, path) in subset.items():
            r = reference[entry, n, "A", 1]
            ids = r["matching_ids"]
            hits = [findings[entry][int(i)] for i in ids.split(",") if i]
            status, chain = verdict(norm(pin), label, r["inventory"], hits)
            depth = "direct" if len(path) == 2 else "transitive"
            counts = Counter(sites=1, exact=int(status != "missing"), chain=int(chain))
            counts[status] += 1
            for run, rows in runs.items():
                for arm in ("ABC" if run == "first" else "AC" if run == "control" else "C"):
                    for i in range(1, 6 if run == "first" else 4):
                        row = rows[entry, n, arm, i]
                        if (row["inventory"], row["matching_ids"]) != (r["inventory"], ids):
                            raise ValueError(f"inventory changed within {cohort} {entry} {n}")
                        counts[run + "_" + arm] += int(row["exact_right"] == "true")
            detail.append((cohort, entry, n, label, source, len(path) - 1, status, int(chain), ids or "-",
                           *(counts.get(k, "-") for k in trials.split()), site, " > ".join(path)))
            totals[cohort, entry, depth, label].update(counts)
            if cohort == "original":
                totals[cohort, entry.split("-")[0], depth, label].update(counts)
    write(out / "sites.tsv", "cohort entry site label source depth verdict chain matching_ids "
          + trials + " location route", detail)
    columns = "sites exact correct wrong unknown missing chain " + trials
    write(out / "summary.tsv", "cohort scope depth label " + columns, (
        (*group, *(c.get(k, "-") if "_" in k else c[k] for k in columns.split()))
        for group, c in sorted(totals.items())))


if __name__ == "__main__":
    audit(None if sys.argv[1] == "--replay" else Path(sys.argv[1]), Path(sys.argv[2]))
