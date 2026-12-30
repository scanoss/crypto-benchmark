#!/usr/bin/env python3
"""Split exact Suite E matches by whether the inventory had a finding at the site.

Read items.tsv from a scored repo/deps run set. The scorer records location
overlap in in_inventory, without testing the algorithm or reachability verdict.
Each item counts once per question. Each arm shows the sum of hits over the
sum of repetitions. An absent inventory or unrun arm stays separate from zero.
"""
import argparse
import csv
import sys
from collections import defaultdict
from pathlib import Path


def summarize(source, dest):
    rows = csv.DictReader(source, delimiter="\t", quoting=csv.QUOTE_NONE)
    fields = rows.fieldnames or []
    arms = [arm for arm in "ABC" if arm + "_found" in fields]
    if not arms or not {"track", "in_inventory"}.issubset(fields):
        raise ValueError("expected Suite E items.tsv with track, in_inventory and arm counts")
    items = defaultdict(int)
    totals = defaultdict(lambda: [0, 0])
    for row in rows:
        if None in row or None in row.values():
            raise ValueError(f"wrong number of fields on line {rows.line_num}")
        key = row["track"], row["in_inventory"]
        if key[0] not in ("repo", "deps") or key[1] not in ("true", "false", "n/a"):
            raise ValueError(f"invalid track or inventory status on line {rows.line_num}")
        items[key] += 1
        for arm in arms:
            cell = row[arm + "_found"]
            if cell == "n/a":
                continue
            found, runs = map(int, cell.split("/"))
            if runs <= 0 or not 0 <= found <= runs:
                raise ValueError(f"invalid {arm} count on line {rows.line_num}")
            total = totals[key, arm]
            total[0] += found
            total[1] += runs
    if not items:
        raise ValueError("no items to summarize")
    out = csv.writer(dest, delimiter="\t", lineterminator="\n")
    out.writerow(["track", "in_inventory", "items", *arms])
    for key in sorted(items):
        counts = []
        for arm in arms:
            found, runs = totals[key, arm]
            counts.append(f"{found}/{runs}" if runs else "n/a")
        out.writerow([*key, items[key], *counts])


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("run", type=Path)
    args = parser.parse_args()
    try:
        with (args.run / "items.tsv").open(encoding="utf-8", newline="") as src:
            summarize(src, sys.stdout)
    except (OSError, ValueError) as error:
        parser.error(str(error))
