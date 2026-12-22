#!/usr/bin/env python3
"""Draws the undetermined sites that go to the annotators of suite E's
real-dependencies track (METHODOLOGY.md, "Suite E real dependencies").

  scripts/suite-e-real-sample.py KEY.json COMMIT OUT.json

The order is the SHA-256 of the commit and the site, so the draw can be
repeated and nobody picks a site. The first 15 are taken.
"""
import hashlib
import json
import sys

SIZE = 15


def site_id(s):
    return f"{s['module']}@{s['version']}/{s['file']}:{s['lines'][0]}:{s['callee']}"


def main():
    key, commit, out = sys.argv[1:]
    sites = [s for s in json.load(open(key)) if s["label"] == "undetermined"]
    sites.sort(key=lambda s: hashlib.sha256(f"{commit}\n{site_id(s)}".encode()).hexdigest())
    drawn = [
        {
            "site": site_id(s),
            "path": f"deps/{s['module']}@{s['version']}/{s['file']}",
            "lines": s["lines"],
            "function": s["function"],
            "callee": s["callee"],
            "possible_chain": s.get("path", []),
        }
        for s in sites[:SIZE]
    ]
    with open(out, "w") as f:
        json.dump(drawn, f, indent=1)
        f.write("\n")
    print(f"{len(drawn)} of {len(sites)}")


main()
