#!/usr/bin/env python3
"""Emit a normalized inventory only after matching the attempt's SHA-256."""
import hashlib
import json
from pathlib import Path
import sys


def restore(attempt, entry):
    canonical = {
        "java-r-conductor": "conductor/final-tagged",
        "go-r-memos": "patched",
        "go-r-rclone": "patched",
    }
    if entry not in canonical:
        raise SystemExit(f"unknown entry {entry}")
    name = entry + ".json"
    manifest = (attempt / "inventories.sha256").read_text()
    hashes = [digest for digest, file in map(str.split, manifest.splitlines()) if file == name]
    if len(hashes) != 1:
        raise SystemExit(f"expected a single digest for {name} in {attempt}")
    if (attempt / name).is_file():
        data = (attempt / name).read_bytes()
    else:
        # Keep Go's escaping and indentation. The original checksum rejects
        # any attempt that differs by more than the scanner version.
        data = (Path(__file__).parent / canonical[entry] / name).read_bytes()
        source = json.loads(data)["tool"]["version"]
        target = (attempt / "version").read_text().splitlines()[0].split()[-1]
        data = data.replace(json.dumps(source).encode(), json.dumps(target).encode(), 1)
    if hashlib.sha256(data).hexdigest() != hashes[0]:
        raise SystemExit(f"cannot reproduce {name} for {attempt}")
    return data


if __name__ == "__main__":
    if len(sys.argv) != 3:
        raise SystemExit("usage: restore.py ATTEMPT_DIRECTORY ENTRY")
    sys.stdout.buffer.write(restore(Path(sys.argv[1]), sys.argv[2]))
