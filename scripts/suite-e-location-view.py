#!/usr/bin/env python3
"""Suite E answers scored again without their line numbers.

    scripts/suite-e-location-view.py RUN_SET_DIR...

A post-hoc view, not a score. An expected item counts as named when a claim has
its file and an algorithm of its family, whatever lines the claim gives. A
leading ../ is dropped from claimed paths, and a claimed path may leave out
leading directories. Items and labels come from the run set's items.tsv, exact
counts from its runs.jsonl.
"""
import collections
import csv
import json
import pathlib
import re
import sys

FAMILIES = [
    (r"SHA-?1(?!\d)", {"SHA-1"}), (r"MD5", {"MD5"}), (r"HMAC", {"HMAC"}), (r"RSA|RS\d{3}|PS\d{3}", {"RSA"}),
    (r"X25519|X448|CURVE25519|ED25519|ED448|EDDSA", {"25519"}), (r"ECDH", {"EC", "25519"}),
    (r"ECDSA|ECIES|\bEC\b|ES\d{3}|P-?(256|384|521)|SECP", {"EC"}), (r"\bDSA\b", {"DSA"}),
    (r"(?<!EC)DH\b|DIFFIE", {"DH"}),
]


def families(name):
    name = (name or "").upper()
    found = set().union(*(f for p, f in FAMILIES if re.search(p, name)))
    return found or {name}


def same_file(item, claimed):
    claimed = re.sub(r"^(\.\.?/)+", "", str(claimed or ""))
    return bool(claimed) and (item == claimed or item.endswith("/" + claimed) or claimed.endswith("/" + item))


def claims_of(answer):
    blocks = re.findall(r"```json\s*(.*?)```", answer, re.S)
    try:
        return [c for c in json.loads(blocks[-1])["claims"] if isinstance(c, dict)] if blocks else []
    except (ValueError, KeyError):
        return []


def agrees(item, claim):
    return same_file(item["file"], claim.get("file")) and (
        not item["algorithm"] or families(item["algorithm"]) & families(claim.get("algorithm")))


def named(items, claims):
    # Items with an algorithm choose first: one without agrees with any claim.
    used, n = set(), 0
    for item in sorted(items, key=lambda i: not i["algorithm"]):
        for k, claim in enumerate(claims):
            if k not in used and agrees(item, claim):
                used.add(k)
                n += 1
                break
    return n


def verdicts_right(items, claims, want):
    """The report's pair rule, by file and algorithm; one claim may cover two items."""
    hits = [[c.get("verdict") for c in claims if agrees(i, c)] for i in items if i["label"] == want]
    return all("reachable" in h for h in hits) if want == "reachable" else not any("reachable" in h for h in hits)


def main(run_set):
    root = pathlib.Path(run_set)
    items = collections.defaultdict(list)
    with open(root / "items.tsv", encoding="utf-8") as f:
        for row in csv.DictReader(f, delimiter="\t", quoting=csv.QUOTE_NONE):
            items[row["track"], row["entry"], row["question"]].append(row)
    total = collections.defaultdict(lambda: [0, 0, 0])
    pairs = collections.defaultdict(dict)
    with open(root / "runs.jsonl", encoding="utf-8") as f:
        for run in map(json.loads, f):
            key = run["track"], run["entry"], run["question"]
            if not items[key]:
                continue
            path = root.joinpath("runs", *key, run["arm"], str(run["repetition"]), "answer.md")
            claims = claims_of(path.read_text(encoding="utf-8"))
            t = total[run["track"], run["arm"]]
            t[0] += run["items_found"]
            t[1] += named(items[key], claims)
            t[2] += run["items_expected"]
            if run["track"] == "deps":
                pair, _, variant = run["entry"].rpartition("-")
                pairs[run["arm"], run["repetition"], pair][variant] = verdicts_right(items[key], claims, variant)
    print(f"{root.name}\ntrack\tarm\texact lines\tfile and algorithm\texpected")
    for (track, arm), (exact, loose, expected) in sorted(total.items()):
        print(f"{track}\t{arm}\t{exact} ({exact / expected:.3f})\t{loose} ({loose / expected:.3f})\t{expected}")
    for arm in sorted({a for a, _, _ in pairs}):
        mine = [v for (a, _, _), v in pairs.items() if a == arm]
        print(f"pairs right by file and algorithm\t{arm}\t{sum(all(v.values()) for v in mine)}/{len(mine)}")


if __name__ == "__main__":
    if len(sys.argv) < 2:
        sys.exit(__doc__)
    for arg in sys.argv[1:]:
        main(arg)
