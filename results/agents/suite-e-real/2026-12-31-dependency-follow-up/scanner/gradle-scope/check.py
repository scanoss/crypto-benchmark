#!/usr/bin/env python3
"""Check the published Gradle and Conductor summaries without a local build."""
from collections import Counter
import csv
import json
from pathlib import Path

here = Path(__file__).resolve().parent
follow = here.parents[1]


def rows(path):
    with path.open() as stream:
        return list(csv.DictReader(stream, delimiter="\t"))


def require(got, expected):
    if got != expected:
        raise ValueError(f"{got} differs from published summary {expected}")


versions = rows(here / "versions.tsv")
require(len({v["module"] for v in versions}), 550)
require(sum("," in v["workspace_versions"] for v in versions), 99)
runtime = [v for v in versions if v["server_runtime"]]
require(len(runtime), 456)
require(sum(v["server_runtime"] != v["workspace_first"] for v in runtime), 56)
require(sum(v["server_runtime"] not in v["workspace_versions"].split(",") for v in runtime), 5)
require(sum(v["server_runtime"] != v["scoped_versions"] for v in runtime), 0)
require(sum(bool(v["scoped_versions"]) for v in versions), 463)

pins = rows(here / "inventory.tsv")
require(len(pins), 91)
totals = Counter()
for row in pins:
    totals[row["status"]] += int(row["records"])
require(totals, {"same_version_and_file": 3208, "other_version": 240,
                 "outside_runtime": 58, "no_source_archive": 4})

records = json.loads((here.parent / "conductor/final-tagged/java-r-conductor.json").read_text())
components = {r["id"]: r.get("component", "") for r in records["findings"]}
drift = {"pkg:maven/" + p["module"].replace(":", "/") + "@" + p["inventory"]
         for p in pins if p["status"] == "other_version"}
sites = [s for s in rows(follow / "java-recovery/evidence/control.tsv")
         if s["arm"] == "C" and s["repetition"] == "1" and s["matching_ids"]]
require(len(sites), 23)
require(Counter(s["inventory"] for s in sites
                if all(components[int(i)] in drift for i in s["matching_ids"].split(","))),
        {"correct": 3, "unknown": 1})

claims = rows(here / "citations.tsv")
require(len(claims), 263)
require(sum(r["inventory_ordinals"] == "-" for r in claims), 0)
require(Counter((r["status"], r["pin"] == r["prepared"]) for r in claims),
        {("supported", True): 48, ("supported", False): 24,
         ("unsupported", True): 49, ("unsupported", False): 52,
         ("unlocated", False): 17, ("ignored", True): 73})
require(sum(r["literal_match"] == "false" for r in claims if r["status"] == "unsupported"), 45)
checks = rows(follow / "evidence/components.tsv")
require(len(checks), 243)
for check in checks:
    if check["cohort"] == "java-control" and check["arm"] == "C":
        flagged = [c["claim"] for c in claims if c["repetition"] == check["repetition"]
                   and c["prepared"] and c["pin"] != c["prepared"]]
        require(check["version_claim_positions"], ",".join(flagged))
require(sum(int(c["version_conflicts"]) for c in checks), 82)
require(sum(int(c["version_delta_supported"]) for c in checks), -30)
require(sum(int(c["version_delta_exact"]) for c in checks), -12)
