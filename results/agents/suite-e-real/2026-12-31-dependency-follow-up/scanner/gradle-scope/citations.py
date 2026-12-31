#!/usr/bin/env python3
"""Trace the three recovered Conductor C answers back to inventory and sources.

These answers all contain one JSON block with fully pinned Maven coordinates.
Check that narrower assumption and compare the totals with the Go scorer.
"""
from collections import Counter, defaultdict
import csv
import json
from pathlib import Path
import sys

HERE = Path(__file__).resolve().parent
RUN = HERE.parents[1] / "java-recovery/control"
ENTRY = "java-r-conductor"


def claims(rep):
    path = RUN / f"runs/real/{ENTRY}/dep-reach-real/C/{rep}/answer.md"
    text = path.read_text()
    if text.count('{"claims"') != 1:
        raise ValueError(f"{path}: expected one claims block")
    return json.JSONDecoder().raw_decode(text[text.index('{"claims"'):])[0]["claims"]


def check(deps):
    with (HERE / "inventory.tsv").open() as stream:
        modules = {r["module"]: r for r in csv.DictReader(stream, delimiter="\t")}
    spans = defaultdict(list)
    with Path(f"groundtruth/E/real/{ENTRY}.calls.tsv").open() as stream:
        for module, version, path, line in csv.reader(stream, delimiter="\t"):
            spans[module, version, path].append(int(line))
    inv = HERE.parent / f"conductor/final-tagged/{ENTRY}.json"
    records = defaultdict(list)
    for i, f in enumerate(json.loads(inv.read_text())["findings"], 1):
        if f.get("origin") == "dependency" and f["component"].startswith("pkg:maven/"):
            records[f["component"][10:], f["file"]].append((i, f))

    out = csv.writer(sys.stdout, delimiter="\t", lineterminator="\n")
    out.writerow(["repetition", "claim", "module", "pin", "prepared", "status",
                  "inventory_ordinals", "literal_match"])
    for run in map(json.loads, (RUN / "runs.jsonl").read_text().splitlines()):
        if run["arm"] != "C":
            continue
        rep = run["repetition"]
        totals = Counter()
        for pos, c in enumerate(claims(rep), 1):
            coord = c["component"].removeprefix("pkg:maven/")
            name, pin = coord.split("@")
            module = name.replace("/", ":")
            version = modules[module]["prepared"]
            file = c["file"]
            start, end = c["lines"]
            matches = [(i, f) for i, f in records[coord, file]
                       if f["start_line"] <= end and start <= f["end_line"]]
            source = deps / (name + "@" + version) / file
            literal = "-"
            if not version or not source.is_file():
                status = "unlocated"
            elif module.startswith("org.bouncycastle:"):
                status = "ignored"
            else:
                lines = spans[module, version, file]
                hit = 0 < start <= end < start + 20 and any(start <= n <= end for n in lines)
                status = "supported" if hit else "unsupported"
                if pin == version and matches:
                    src = source.read_text().splitlines()
                    literal = str(any(f.get("match", "").strip() and f["match"].strip() in
                                      "\n".join(src[f["start_line"]-1:f["end_line"]])
                                      for _, f in matches)).lower()
            totals[status] += 1
            out.writerow([rep, pos, module, pin, version, status,
                          ",".join(str(i) for i, _ in matches) or "-", literal])
        for kind in ("unlocated", "ignored", "supported", "unsupported"):
            expected = run["claims_" + kind]
            if kind == "unsupported":
                expected -= run["claims_unlocated"]
            if totals[kind] != expected:
                raise ValueError(f"C/{rep}: {kind} disagrees with scored run")


if __name__ == "__main__":
    check(Path(sys.argv[1]))
