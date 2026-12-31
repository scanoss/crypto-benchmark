#!/usr/bin/env python3
"""Measure the local graph files without publishing any graph content."""
import csv
import gzip
import json
from pathlib import Path
import sys


def main(cache):
    rows = []
    for path in cache.glob("*/graph.json.gz"):
        package = json.loads(path.with_name("meta.json").read_bytes())
        length = 0
        with gzip.open(path) as stream:
            while chunk := stream.read(1024 * 1024):
                length += len(chunk)
        rows.append((package["purl"], package["version"], path.stat().st_size, length))
    if not rows or len({row[:2] for row in rows}) != len(rows):
        raise SystemExit("expected one graph per cached module version")
    out = csv.writer(sys.stdout, delimiter="\t", lineterminator="\n")
    out.writerow(("module", "version", "gzip_bytes", "json_bytes"))
    out.writerows(sorted(rows, key=lambda row: (-row[3], row[0], row[1])))


if __name__ == "__main__":
    if len(sys.argv) != 2:
        raise SystemExit("usage: graph-sizes.py GRAPH_CACHE")
    main(Path(sys.argv[1]))
