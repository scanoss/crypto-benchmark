#!/usr/bin/env python3
"""Audit the archived real-dependency runs and compare the matched follow-up.

Evidence TSVs come from the read-only cbench real-score audits. Count sites with
the Go matcher. This script never inspects answers or computes new matches.
"""
import argparse
from collections import Counter, defaultdict
from contextlib import redirect_stdout
import csv
import gzip
import json
from io import StringIO
from pathlib import Path
import shlex
from statistics import median


def require(ok, message):
    if not ok:
        raise ValueError(message)


def table(header, rows):
    print("| " + " | ".join(header) + " |")
    print("|---|" + "---:|" * (len(header) - 1))
    for row in rows:
        print("| " + " | ".join(map(str, row)) + " |")
    print()


def inline_ids(body):
    """IDs in a structured MCP reply only. A preview of a saved file is not a page."""
    if isinstance(body, list) and len(body) == 1 and isinstance(body[0], dict) and body[0].get("type") == "text":
        body = body[0].get("text")
    if not isinstance(body, str):
        return set()
    try:
        payload = json.loads(body)
    except ValueError:
        return set()
    if not isinstance(payload, dict):
        return set()
    findings = [payload] if "id" in payload else payload.get("findings") or []
    return {f["id"] for f in findings if isinstance(f, dict) and type(f.get("id")) is int and f["id"] > 0}


def tool_results(path):
    """Join replies by tool ID. A recorded attempt can itself be an error."""
    calls = {}
    replies = {}
    other_calls = set()
    other_replies = {}
    normal_end = False
    args = shlex.split((path / "command.txt").read_text())
    budgets = [value for flag, value in zip(args, args[1:]) if flag == "--max-budget-usd"]
    inline = set()
    first = None
    with gzip.open(path / "transcript.jsonl.gz") as stream:
        for line in stream:
            event = json.loads(line)
            if event["type"] == "result":
                normal_end = event.get("subtype") == "success" and event.get("stop_reason") == "end_turn"
            if event["type"] not in ("assistant", "user"):
                continue
            for block in event["message"]["content"]:
                if not isinstance(block, dict):
                    continue
                if block["type"] == "tool_use":
                    name = block["name"]
                    first = first or name
                    if name.startswith("mcp__inventory__"):
                        calls[block["id"]] = name
                    else:
                        other_calls.add(block["id"])
                elif block["type"] == "tool_result" and block["tool_use_id"] in other_calls:
                    failed = bool(block.get("is_error"))
                    unknown = failed and "No such tool available" in str(block.get("content", ""))
                    other_replies[block["tool_use_id"]] = (failed, unknown)
                elif block["type"] == "tool_result" and block["tool_use_id"] in calls:
                    body = str(block.get("content", ""))
                    call = block["tool_use_id"]
                    replies[call] = "<persisted-output>" in body or "exceeds maximum allowed tokens" in body
                    if not replies[call] and not block.get("is_error") and calls[call] in {
                        "mcp__inventory__inventory_get", "mcp__inventory__inventory_search"
                    }:
                        inline.update(inline_ids(block.get("content")))
    require(other_calls == other_replies.keys(), f"missing non-inventory reply in {path}")
    return Counter(queries=len(calls), replies=len(replies), saved=sum(replies.values()),
                   other=len(other_calls), errors=sum(failed for failed, _ in other_replies.values()),
                   unknown=sum(missing for _, missing in other_replies.values()),
                   normal=int(normal_end), budget=int(budgets == ["10"]),
                   first=int((first or "").startswith("mcp__inventory__"))), inline


def run_key(r):
    return r["entry"], r["arm"], int(r["repetition"])


def check_unlocated(path, runs):
    seen = set()
    for r in runs.values():
        r["unlocated"] = Counter()
    with path.open() as stream:
        for row in csv.DictReader(stream, delimiter="\t"):
            key = run_key(row)
            i = int(row["claim"])
            require(i > 0 and (key, i) not in seen, f"invalid claim at {key} {i}")
            seen.add((key, i))
            r = runs[key]
            require(i <= r["claims"] + r["claims_ignored"], f"claim index out of bounds at {key}")
            ordinals = [int(x) for x in row["inventory_ordinals"].split(",") if x]
            require(ordinals == sorted(set(ordinals)) and all(i > 0 for i in ordinals),
                    f"invalid inventory positions at {key} {i}")
            require(not ordinals or r.get("inventory"), f"unexpected inventory trace at {key} {i}")
            require({row["component_resolved"], row["valid_span"]} <= {"true", "false"},
                    f"bad claim evidence at {key} {i}")
            r["unlocated"].update(total=1, traced=int(bool(ordinals)),
                                  unknown=int(row["component_resolved"] == "false"),
                                  invalid=int(row["valid_span"] == "false"))
    for key, r in runs.items():
        require(r["unlocated"]["total"] == r["claims_unlocated"], f"unlocated count at {key}")


def load(root, evidence, arms, reps, pins, sites, recovery=""):
    site_count = {"": 267, "go": 61, "java": 39}[recovery]
    runs = {}
    for line in (root / "runs.jsonl").read_text().splitlines():
        r = json.loads(line)
        key = run_key(r)
        require(key not in runs, f"duplicate run {key}")
        require(r["track"] == "real" and r["question"] == "dep-reach-real", f"wrong track at {key}")
        for field in ("agent", "model", "agent_version", "container", "pricing_date", "effort", "shell_sandbox"):
            require(r.get(field) == pins.setdefault(field, r.get(field)), f"different {field} at {key}")
        ref = r.get("inventory")
        require(bool(ref) == (r["arm"] != "A"), f"unexpected inventory access at {key}")
        if ref:
            variant = arms[r["arm"]] == "C+"
            digest_key = (r["entry"], variant)
            require(ref["sha256"] == pins.setdefault(digest_key, ref["sha256"]), f"inventory changed at {key}")
            if variant:
                require(ref["sha256"] != pins[(r["entry"], False)], f"missing coverage data at {key}")
            for field in ("tool", "tool_version", "ruleset_version", "ruleset_checksum"):
                require(ref[field] == pins.setdefault(field, ref[field]), f"different {field} at {key}")
        require(r["claims"] == r["claims_supported"] + r["claims_unsupported"], f"claim totals at {key}")
        transcript_dir = root / "runs/real" / r["entry"] / r["question"] / r["arm"] / str(key[2])
        r["tools"], r["inline"] = tool_results(transcript_dir)
        r["shown"] = set()
        require(r["tools"]["queries"] == sum(n for k, n in r["tool_calls"].items()
                                            if k.startswith("mcp__inventory__")), f"tool count at {key}")
        r["other_tools"] = r["tool_calls_total"] - r["tools"]["queries"]
        require(r["other_tools"] == r["tools"]["other"], f"non-inventory tool count at {key}")
        r["other_without_error"] = r["other_tools"] - r["tools"]["errors"]
        r["located"] = r["claims"] - r["claims_unlocated"]
        require(0 <= r["claims_supported"] <= r["located"] <= r["claims"], f"location totals at {key}")
        r["sites"] = {}
        runs[key] = r
    entries = {k[0] for k in runs}
    expected = {(e, arm, n) for e in entries for arm in arms for n in range(1, reps + 1)}
    expected_apps = {"go": {"go-r-memos", "go-r-rclone"}, "java": {"java-r-conductor"}}
    scope = entries == expected_apps[recovery] if recovery else len(entries) == 9
    require(scope and runs.keys() == expected, f"incomplete or unexpected cohort in {root}")
    with evidence.open() as stream:
        for row in csv.DictReader(stream, delimiter="\t"):
            key = run_key(row)
            i = int(row["site"])
            rec = runs[key]["sites"]
            require(i not in rec, f"duplicate site {i} at {key}")
            reason = row["inventory"]
            require(reason in {"correct", "unknown", "wrong", "mixed", "no_component", "no_file",
                               "assigned_elsewhere", "other_family", "no_overlap"}, f"unknown evidence at {key}")
            ids = tuple(int(x) for x in row["matching_ids"].split(",") if x)
            require(ids == tuple(sorted(set(ids))) and all(x > 0 for x in ids) and
                    bool(ids) == (reason in {"correct", "unknown", "wrong", "mixed"}),
                    f"invalid matching IDs at {key} {i}")
            require((reason, ids) == sites.setdefault((key[0], i), (reason, ids)), f"different evidence at {key} {i}")
            if runs[key]["inline"].intersection(ids):
                runs[key]["shown"].add(i)
            require({row["exact"], row["exact_right"]} <= {"true", "false"}, f"bad hit at {key}")
            right = row["exact_right"] == "true"
            hit = row["exact"] == "true"
            require(hit or not right, f"right verdict without a hit at {key}")
            rec[i] = (reason, hit, right)
    check_unlocated(evidence.with_name(evidence.stem + "-unlocated.tsv"), runs)
    by_arm = defaultdict(list)
    for key, r in runs.items():
        rec = r["sites"]
        require(rec.keys() == set(range(1, r["items_expected"] + 1)), f"incomplete evidence at {key}")
        require(sum(x[1] for x in rec.values()) == r["items_exact"] and
                sum(x[2] for x in rec.values()) == r["items_exact_right_verdict"], f"score mismatch at {key}")
        require(r["items_exact"] <= r["items_named"] <= r["items_expected"] and
                r["items_exact_right_verdict"] <= r["items_named_right_verdict"] <= r["items_named"],
                f"invalid named totals at {key}")
        by_arm[arms[r["arm"]]].append(r)
    for arm, rows in by_arm.items():
        require(sum(r["items_expected"] for r in rows) == site_count * reps, f"wrong opportunities for {arm}")
    require(len(sites) == site_count, "different site sets across cohorts")
    return by_arm


def fraction(n, d):
    return f"{n}/{d} ({100 * n / d:.1f}%)" if d else "n/a"


def metric(rows, numerator, denominator):
    return sum(r[numerator] for r in rows), sum(r[denominator] for r in rows)


def delta(x, y):
    (a, b), (c, d) = x, y
    return f"{100 * (a / b - c / d):+.1f}" if b and d else "n/a"


def consistency(arms, comparisons):
    """Descriptive checks for concentration and variation across repetitions."""
    def changes(a, b, by, metric):
        grouped = defaultdict(Counter)
        for arm in (a, b):
            for r in arms[arm]:
                grouped[r[by]][arm] += r[metric]
                if arm == a:
                    grouped[r[by]]["expected"] += r["items_expected"]
        return [100 * (d[a] - d[b]) / d["expected"] for _, d in sorted(grouped.items())]

    def rows():
        for a, b in comparisons:
            for label, field in (("Exact", "items_exact"), ("Exact + verdict", "items_exact_right_verdict")):
                app = changes(a, b, "entry", field)
                rep = changes(a, b, "repetition", field)
                yield [f"{a} − {b}", label, sum(x > 0 for x in app), app.count(0), sum(x < 0 for x in app),
                       f"{sum(app) / len(app):+.1f}", ", ".join(f"{n:+.1f}" for n in rep)]

    print("Descriptive checks in percentage points. The mean gives each application equal weight. "
          "Each repetition pools its sites across applications in the same comparison. "
          "These repeated measurements share sites and are not independent samples.\n")
    table(["Arms", "Measure", "Apps higher", "Tied", "Lower", "Mean across apps", "By repetition"], rows())


def report(arms, base, comparisons):
    rates = (("items_exact", "items_expected"), ("items_exact_right_verdict", "items_expected"),
             ("claims_supported", "claims"))
    # Keep half-call medians in the six-session Go groups.
    resources = (("cost_usd", ".3f"), ("seconds", ".1f"), ("tool_calls_total", "g"))

    def spread(rows, key, fmt):
        vals = [r[key] for r in rows]
        return f"{median(vals):{fmt}} [{min(vals):{fmt}}, {max(vals):{fmt}}]"

    table(["Arm", "Runs", "Exact", "Exact + verdict", "Supported claims", "USD", "Seconds", "Calls"],
          ([a, len(rows), *(fraction(*metric(rows, *m)) for m in rates),
            *(spread(rows, *m) for m in resources)] for a, rows in arms.items()))
    print("Differences in percentage points and differences of medians.\n")
    table(["Arms", "Exact", "Exact + verdict", "Precision", "USD", "Seconds", "Calls"],
          ([f"{a} − {b}", *(delta(metric(arms[a], *m), metric(arms[b], *m)) for m in rates),
            *(f"{median(r[k] for r in arms[a]) - median(r[k] for r in arms[b]):+{fmt}}"
              for k, fmt in resources)] for a, b in comparisons))
    consistency(arms, comparisons)
    print("A named match requires the same component, file and algorithm family. "
          "The last column counts named matches whose cited lines missed the call.\n")
    table(["Arm", "Named", "Named + verdict", "Named only, lines missed"],
          ([a, fraction(*metric(rows, "items_named", "items_expected")),
            fraction(*metric(rows, "items_named_right_verdict", "items_expected")),
            sum(r["items_named"] - r["items_exact"] for r in rows)] for a, rows in arms.items()))
    print("The last result event records how each session ended. The client reports a separate cost "
          "from the estimate based on the versioned price table. The budget comes from each recorded command.\n")
    table(["Arm", "Successful end_turn", "USD 10 budget", "Highest client-reported USD"],
          ([a, f'{t["normal"]}/{len(rows)}', f'{t["budget"]}/{len(rows)}',
            f'{max(r["cost_usd_reported"] for r in rows):.3f}']
           for a, rows in arms.items() for t in [sum((r["tools"] for r in rows), Counter())]))
    table(["Arm", "No claims block", "Undefined precision", "Unlocated", "Ignored",
           "Inventory first", "Inventory replies / calls", "Replies saved to disk"],
          ([a, sum(not r["has_claims"] for r in rows), sum(not r["claims"] for r in rows),
            sum(r["claims_unlocated"] for r in rows), sum(r["claims_ignored"] for r in rows),
            t["first"], f'{t["replies"]}/{t["queries"]}', t["saved"]]
           for a, rows in arms.items() for t in [sum((r["tools"] for r in rows), Counter())]))

    print("Exploratory breakdown. Non-inventory calls include shell commands that process inventory files. "
          "The last column conditions on finding the cited file. Unlocated claims remain unsupported in the score.\n")
    table(["Arm", "Non-inventory calls", "Unlocated claims", "Located, unsupported", "Supported / located"],
          ([a, spread(rows, "other_tools", "g"), sum(r["claims_unlocated"] for r in rows),
            sum(r["located"] - r["claims_supported"] for r in rows),
            fraction(*metric(rows, "claims_supported", "located"))] for a, rows in arms.items()))
    print("Tool counts include attempts. The next table checks non-inventory replies for an error flag. "
          "Unknown tools are a subset of errors. Network and path flags are pattern matches in arguments. "
          "They do not establish that a command accessed an external resource.\n")
    table(["Arm", "Non-error / other attempts", "Errors", "Unknown tool", "Median non-error",
           "Network flags", "Path flags"],
          ([a, f'{t["other"] - t["errors"]}/{t["other"]}' if t["other"] else "—", t["errors"], t["unknown"],
            f'{median(r["other_without_error"] for r in rows):g}', sum(r["network_commands"] for r in rows),
            sum(r["outside_path_calls"] for r in rows)]
           for a, rows in arms.items() for t in [sum((r["tools"] for r in rows), Counter())]))
    print("Unlocated claim subsets overlap. An inventory overlap alone earns no credit.\n")
    table(["Arm", "Unlocated", "Unresolved component", "Invalid span", "Inventory overlap"],
          ([a, t["total"], t["unknown"], t["invalid"], t["traced"]] for a, rows in arms.items()
           for t in [sum((r["unlocated"] for r in rows), Counter())]))
    by_entry = defaultdict(Counter)
    for a, rows in arms.items():
        for r in rows:
            by_entry[r["entry"]][a, "unlocated"] += r["claims_unlocated"]
            by_entry[r["entry"]][a, "saved"] += r["tools"]["saved"]
            by_entry[r["entry"]][a, "ignored"] += r["claims_ignored"]
            by_entry[r["entry"]][a, "all"] += r["claims_ignored"] + r["claims"]
    table(["Application", *(a + " unlocated" for a in arms), *(a + " replies on disk" for a in arms)],
          ([entry, *(c[a, "unlocated"] for a in arms), *(c[a, "saved"] for a in arms)]
           for entry, c in sorted(by_entry.items()) if sum(c.values())))

    print("Out-of-scope claims remain outside the precision denominator. "
          "Each fraction counts ignored claims over every claim in the answer blocks.\n")
    table(["Application", *(a + " ignored / all" for a in arms)],
          ([entry, *(fraction(c[a, "ignored"], c[a, "all"]) for a in arms)]
           for entry, c in sorted(by_entry.items())))

    print("Matching inventory records in structured search pages or individual replies. "
          "The other column includes records saved to disk, which a later command could still read. "
          "Rows group opportunities by the inventory verdict. Query choice and answer quality can be related.\n")

    def exposure():
        for arm, runs in arms.items():
            if arm == "A":
                continue
            groups = defaultdict(Counter)
            for run in runs:
                for i, (reason, hit, right) in run["sites"].items():
                    if reason in {"correct", "unknown", "wrong", "mixed"}:
                        kind = "inline" if i in run["shown"] else "other"
                        for g in (reason, "all"):
                            groups[g][kind] += 1
                            groups[g][kind, "exact"] += hit
                            groups[g][kind, "right"] += right
            for reason, c in sorted(groups.items()):
                yield [arm, reason, fraction(c["inline"], c["inline"] + c["other"]),
                       *(fraction(c[kind, field], c[kind]) for kind in ("inline", "other")
                         for field in ("exact", "right"))]

    table(["Arm", "Inventory", "Inline / available", "Exact inline", "With verdict", "Exact other", "With verdict"],
          exposure())

    def counts(group, select):
        out = defaultdict(Counter)
        for a, rows in arms.items():
            for r in rows:
                for reason, hit, right in r["sites"].values():
                    label = select(r["entry"], reason)
                    out[label][a, "n"] += 1
                    out[label][a, "hit"] += hit
                    out[label][a, "right"] += right
        def cells(label, tally):
            n = tally[base, "n"]
            require(all(tally[a, "n"] == n for a in arms), f"unequal opportunities for {label}")
            return [label, n, *(tally[a, "hit"] for a in arms),
                    *(tally[a, "hit"] - tally[b, "hit"] for a, b in comparisons),
                    *(tally[a, "right"] for a in arms),
                    *(tally[a, "right"] - tally[b, "right"] for a, b in comparisons)]
        labels = [*arms, *(f"{a} − {b}" for a, b in comparisons)]
        table([group, "Opportunities", *labels, *(a + " (verdict)" for a in labels)],
              (cells(label, out[label]) for label in sorted(out)))

    counts("Application", lambda entry, _: entry)
    counts("Inventory evidence", lambda _, reason: reason)
    counts("Exact inventory match", lambda _, reason: "Yes" if reason in
           {"correct", "unknown", "wrong", "mixed"} else "No")


def additions(path, controls):
    """Check original A scores, ordinals and accounting before aggregation."""
    source = {(r["entry"], r["repetition"]): r for r in controls}
    rows = {}
    with path.open() as stream:
        for record in csv.DictReader(stream, delimiter="\t"):
            key = record.pop("entry"), int(record.pop("repetition"))
            require(key in source and key not in rows, f"invalid replay key {key}")
            positions = record.pop("inventory_ordinals")
            ordinals = [] if positions == "-" else [int(x) for x in positions.split(",")]
            d = {k: int(v) for k, v in record.items()}
            rows[key] = d
            require(all(v >= 0 for v in d.values()), f"negative counts at {key}")
            for name, field in (("expected", "items_expected"), ("original_exact", "items_exact"),
                                ("original_right", "items_exact_right_verdict"),
                                ("original_supported", "claims_supported"), ("original_claims", "claims")):
                require(d[name] == source[key][field], f"different A score for {field} at {key}")
            require(len(ordinals) == d["added"] and ordinals == sorted(set(ordinals))
                    and all(i > 0 for i in ordinals), f"invalid addition order at {key}")
            assessed = d["added"] - d["added_ignored"]
            require(0 <= assessed == d["merged_claims"] - d["original_claims"]
                    and 0 <= d["merged_supported"] - d["original_supported"] <= assessed
                    and d["merged_right"] <= d["merged_exact"] <= d["expected"],
                    f"invalid addition counts at {key}")
    require(rows.keys() == source.keys(), f"incomplete additions in {path}")
    values = list(rows.values())
    print("### Offline replay of additions to A\n")
    print("Every original claim stays in the answer. No extra model session. "
          "The final column measures support among the additions that count in scoring.\n")

    def cells(name, records):
        c = sum((Counter(r) for r in records), Counter())
        return [name, c["added"], c["added_ignored"],
                *(fraction(c[version + "_" + field], c["expected"])
                  for field in ("exact", "right") for version in ("original", "merged")),
                *(fraction(c[v + "_supported"], c[v + "_claims"]) for v in ("original", "merged")),
                fraction(c["merged_supported"] - c["original_supported"], c["added"] - c["added_ignored"])]

    entries = sorted({key[0] for key in rows})
    table(["Application", "Added", "Ignored additions", "A exact", "After", "A + verdict", "After",
           "A supported", "After", "Added supported"],
          [*(cells(entry, [r for (e, _), r in rows.items() if e == entry]) for entry in entries),
           cells("Total", values)])
    table(["Change from A (pp)", "Exact", "Exact + verdict", "Supported claims"],
          [["After − A", *(delta(metric(values, "merged_" + k, "expected"),
                                metric(values, "original_" + k, "expected")) for k in ("exact", "right")),
            delta(metric(values, "merged_supported", "merged_claims"),
                  metric(values, "original_supported", "original_claims"))]])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("original", type=Path)
    parser.add_argument("evidence", type=Path, help="directory with original.tsv and optional control.tsv, coverage.tsv")
    parser.add_argument("--follow-up", type=Path)
    parser.add_argument("--go-recovery", type=Path, help="separate two-project run and evidence directory")
    parser.add_argument("--java-recovery", type=Path, help="separate Conductor run and evidence directory")
    args = parser.parse_args()
    pins, sites = {}, {}
    original = load(args.original, args.evidence / "original.tsv", {"A": "A", "B": "B", "C": "C"}, 5, pins, sites)
    ordered = {a: original[a] for a in ("A", "B", "C")}
    print("# Real dependency diagnostics\n")
    print("Each opportunity is one site in one session. Exact matches include either verdict. "
          "Verdict columns require both location and verdict. Times exclude scans. "
          "Resource cells show the median [minimum, maximum].\n")
    print("## First score · five repetitions\n")
    report(ordered, "A", [("C", "A")])
    if args.follow_up:
        print("## Matched follow-up · three repetitions\n")
        matched(args.follow_up, args.evidence, pins, sites, "")
    for folder, label, name, version in (
        (args.go_recovery, "Go", "go", "1.12.0+hybrid.4353df60"),
        (args.java_recovery, "Conductor", "java", "1.12.0+local.36b6bf09.b99f540c"),
    ):
        if not folder:
            continue
        # Keep environment and ruleset fixed. The scanner version, inventory
        # digests and evidence at each site differ from the main comparison.
        recovery = {k: v for k, v in pins.items() if isinstance(k, str)}
        recovery["tool_version"] = version
        print(f"## Supplemental {label} recovery check · three repetitions\n")
        matched(folder, folder / "evidence", recovery, {}, name)


def matched(root, evidence, pins, sites, recovery):
    control = load(root / "control", evidence / "control.tsv", {"A": "A", "C": "C"}, 3, pins, sites, recovery)
    coverage = load(root / "coverage", evidence / "coverage.tsv", {"C": "C+"}, 3, pins, sites, recovery)
    report({"A": control["A"], "C": control["C"], "C+": coverage["C+"]}, "A",
           [("C", "A"), ("C+", "C"), ("C+", "A")])
    additions(evidence / "additions.tsv", control["A"])


if __name__ == "__main__":
    # Publish only after every requested cohort has passed validation.
    with redirect_stdout(StringIO()) as output:
        main()
    print(output.getvalue().rstrip())
