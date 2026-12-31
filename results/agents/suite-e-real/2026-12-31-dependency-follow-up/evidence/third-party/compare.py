#!/usr/bin/env python3
"""Check that extra call spans only affect the support of assessed claims."""
import csv
import json
from pathlib import Path
import sys


def require(condition, context):
    if not condition:
        raise SystemExit(f"unexpected score change at {context}")


def compare(label, left, right, added):
    if added:
        allowed = {"original_supported", "merged_supported"}
        before = csv.DictReader(left, delimiter="\t")
        after = csv.DictReader(right, delimiter="\t")
    else:
        allowed = {"claims_supported", "claims_unsupported", "claims_in_crypto_file", "claim_precision"}
        before, after = map(json.loads, left), map(json.loads, right)
    for a, b in zip(before, after, strict=True):
        arm = "additions" if added else a["arm"]
        key = (label, a["entry"], arm, a["repetition"])
        require(a.keys() == b.keys() and all(a[k] == b[k] for k in a.keys() - allowed), key)
        if added:
            claims = int(a["merged_claims"]) - int(a["original_claims"])
            old, new = (int(r["merged_supported"]) - int(r["original_supported"]) for r in (a, b))
        else:
            claims, old, new = a["claims"], a["claims_supported"], b["claims_supported"]
            require(new - old == a["claims_unsupported"] - b["claims_unsupported"], key)
        require(0 <= old <= new <= claims, key)
        require(old == new or a["entry"] in ("go-r-gitea", "go-r-rclone"), key)
        print(*key, claims, old, new - old, sep="\t")


if __name__ == "__main__":
    if len(sys.argv) not in (4, 6):
        raise SystemExit("usage: compare.py COHORT BEFORE AFTER [ADDITIONS_BEFORE ADDITIONS_AFTER]")
    for pos in range(2, len(sys.argv), 2):
        with Path(sys.argv[pos]).open() as left, Path(sys.argv[pos + 1]).open() as right:
            compare(sys.argv[1], left, right, pos == 4)
