"""Summarize complete, paired CLI runs without treating missing reports as zeros."""
from collections import Counter
import csv
import json
from pathlib import Path
import re
from statistics import median
import sys


def sample(directory, mode, repetition):
    elapsed, _, _, rss, status = (directory / "time").read_text().split()
    if status != "0":
        raise ValueError(f"Failed scan {directory}")
    graph = json.loads((directory / "cg.json").read_text())
    counts = Counter(f["reachability"] for f in graph["finding_graphs"] if f.get("dependency"))
    phases = (directory / "phases").read_text()
    timings = dict(re.findall(
        r"phase_total name=dependencies\.(\w+) count=\d+ wall_ms=(\d+)", phases
    ))
    if ("reachability_request" in timings) != (mode != "local"):
        raise ValueError(f"Unexpected API usage {directory}")
    if mode != "hybrid" and "offline_fallback" in timings:
        raise ValueError(f"Unexpected fallback {directory}")
    return [
        directory.name, mode, repetition, float(elapsed), int(rss),
        int(timings.get("reachability_request", 0)), int(timings.get("offline_fallback", 0)),
        sum(counts.values()), counts["reachable"], counts["unknown"], counts["unreachable"],
    ]


def main(root):
    rows = []
    for fixture in ("golang-jwt-v5", "x-crypto-bcrypt", "x-crypto-ssh", "go-ethereum-crypto"):
        for mode in ("local", "api", "hybrid"):
            group = []
            for repetition in range(1, 4):
                run = root / f"{mode}{repetition}-{fixture}"
                group.append(sample(run / "online/default" / f"go-{fixture}", mode, repetition))
            rows.extend(group)
            stable = len({tuple(row[7:]) for row in group}) == 1
            print(fixture, mode, *[median(col) for col in list(zip(*group))[3:]],
                  "stable" if stable else "VARIES")
    with (root / "bench/samples.tsv").open("w", newline="") as stream:
        writer = csv.writer(stream, delimiter="\t", lineterminator="\n")
        writer.writerow("fixture mode repetition seconds rss_kib api_ms fallback_ms "
                        "findings reachable unknown unreachable".split())
        writer.writerows(rows)


if __name__ == "__main__":
    main(Path(sys.argv[1]))
