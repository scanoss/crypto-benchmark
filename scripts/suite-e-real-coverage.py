#!/usr/bin/env python3
"""Add scan outcomes to a copy of the archived dependency inventories.

Only the public scanner records are inputs. Preserve every finding and its
original ID, including findings from secondary ecosystems and libraries.
"""
import argparse
import csv
import hashlib
import json
from pathlib import Path
import re


def materialize(source, output):
    with (source / "scans.tsv").open() as stream:
        scans = list(csv.DictReader(stream, delimiter="\t"))
    digests = {}
    for line in (source / "inventories.sha256").read_text().splitlines():
        digest, name = line.split()
        if name in digests or not re.fullmatch(r"[a-z]+-r-[a-z0-9-]+\.json", name):
            raise ValueError(f"duplicate or invalid inventory name {name}")
        digests[name] = digest
    if not digests or sorted(digests) != sorted(r["entry"] + ".json" for r in scans):
        raise ValueError("scan outcomes and inventories differ")
    output.mkdir(parents=True, exist_ok=True)
    derived = {}
    for row in scans:
        entry = row["entry"]
        name = entry + ".json"
        data = (source / name).read_bytes()
        if hashlib.sha256(data).hexdigest() != digests[name]:
            raise ValueError(f"inventory digest changed for {entry}")
        inv = json.loads(data)
        if (inv["entry"] != entry or len(inv["findings"]) != int(row["findings"])
                or "dependency_coverage" in inv):
            raise ValueError(f"unexpected original inventory for {entry}")
        report = json.loads((source / "dependencies" / name).read_bytes())
        target = entry.split("-r-")[0]
        reported = report["ecosystems"]
        code = int(row["exit"])
        if code:
            state = "scan_failed"
        elif report["status"] != "completed":
            raise ValueError(f"missing progress for successful scan {entry}")
        elif target not in reported:
            state = "ecosystem_missing"
        else:
            state = "reported"
        inv["dependency_coverage"] = {
            "target": target,
            "state": state,
            "scan_exit": code,
            "oom_kills": None if row["oom_kills"] == "unknown" else int(row["oom_kills"]),
            "reported": reported,
            "unanswered_all_ecosystems": report.get("unanswered"),
        }
        payload = (json.dumps(inv, ensure_ascii=False, indent=2) + "\n").encode()
        write_once(output / name, payload)
        derived[name] = hashlib.sha256(payload).hexdigest()
    manifest = "".join(f"{digest}  {name}\n" for name, digest in sorted(derived.items()))
    write_once(output / "inventories.sha256", manifest.encode())


def write_once(path, data):
    if path.exists():
        if path.read_bytes() != data:
            raise ValueError(f"refusing to mix different inventories in {path.parent}")
    else:
        with path.open("xb") as stream:
            stream.write(data)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    materialize(args.source, args.output)
