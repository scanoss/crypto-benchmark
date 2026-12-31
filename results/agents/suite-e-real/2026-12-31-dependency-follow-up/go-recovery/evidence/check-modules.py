#!/usr/bin/env python3
"""Check the inventory pins behind unlocated Go claims against both builds."""
from collections import Counter
import csv
import json
from pathlib import Path
import sys


def check(entry, prepared):
    here = Path(__file__).resolve().parent
    inv = here.parents[1] / "scanner/patched" / (entry + ".json")
    records = json.loads(inv.read_text())["findings"]
    tree = prepared / entry
    manifest = set()
    for line in (tree / "app/go.mod").read_text().splitlines():
        words = line.removeprefix("require ").split()
        if len(words) >= 2:
            manifest.add((words[0].lower(), words[1]))
    sources = {p.relative_to(tree / "deps").as_posix().split("@")[0].lower()
               for p in (tree / "deps").rglob("*@*") if p.is_dir()}
    packages = Path("groundtruth/E/real") / (entry + ".packages.txt")
    build = {line.partition("@")[0].lower() for line in packages.read_text().splitlines()}
    if not sources or not build:
        raise ValueError(f"{entry}: missing prepared dependency sources or package list")
    counts = {"control": Counter(), "coverage": Counter()}
    for label, totals in counts.items():
        with (here / (label + "-unlocated.tsv")).open() as stream:
            for row in csv.DictReader(stream, delimiter="\t"):
                if row["entry"] != entry:
                    continue
                ids = [int(x) for x in row["inventory_ordinals"].split(",")]
                if row["arm"] != "C" or not all(0 < i <= len(records) for i in ids):
                    raise ValueError(f"{entry}: unexpected arm or ordinal")
                pin, = {records[i - 1]["component"] for i in ids}
                name, version = pin.removeprefix("pkg:golang/").rsplit("@", 1)
                name = name.lower()
                if (name, version) not in manifest or name in sources or name in build:
                    raise ValueError(f"{entry}: unexpected build membership of {pin}")
                totals[name + "@" + version] += 1
    for pin in sorted(counts["control"] | counts["coverage"]):
        yield entry, pin, counts["control"][pin], counts["coverage"][pin]


if __name__ == "__main__":
    if len(sys.argv) != 2:
        raise SystemExit("usage: check-modules.py PREPARED_DEPS")
    writer = csv.writer(sys.stdout, delimiter="\t", lineterminator="\n")
    writer.writerow(["entry", "pin", "C", "C+"])
    for program in ("go-r-memos", "go-r-rclone"):
        writer.writerows(check(program, Path(sys.argv[1])))
