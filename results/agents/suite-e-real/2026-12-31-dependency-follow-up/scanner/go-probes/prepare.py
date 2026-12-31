#!/usr/bin/env python3
"""Recreate the recorded synthetic Go inputs from the two pinned checkouts.

This only writes verified fixtures in a fresh directory. It sends no requests.
"""
import csv
import hashlib
from pathlib import Path
import re
import sys


def fixture(app, case):
    doc = (app / "go.mod").read_text()
    pins = re.findall(r"^\s*([^\s/][^\s]*\.[^\s]*)\s+(v[0-9][^\s]*)(.*)$", doc, re.M)
    if case == "just-api":
        pins = [pin for pin in pins if pin[0] == "google.golang.org/api"]
    elif case == "without-api":
        pins = [pin for pin in pins if pin[0] != "google.golang.org/api"]
    elif case == "new-api":
        pins = [("google.golang.org/api", "v0.317.0", "")]
    elif case != "all":
        if not re.fullmatch("[LR]+", case):
            raise ValueError(f"unknown split {case}")
        for half in case:
            mid = len(pins) // 2
            pins = pins[:mid] if half == "L" else pins[mid:]
    if all("indirect" in extra for _, _, extra in pins):
        pins[0] = (pins[0][0], pins[0][1], "")
    directive = re.search(r"^go .*$", doc, re.M)[0]
    lines = "".join(f"\t{name} {version}{extra}\n" for name, version, extra in pins)
    return f"module example.org/fixture\n\n{directive}\n\nrequire (\n{lines})\n".encode()


if __name__ == "__main__":
    projects, output = map(Path, sys.argv[1:])
    output.mkdir()
    with Path(__file__).with_name("probes.tsv").open() as stream:
        for record in csv.DictReader(stream, delimiter="\t"):
            entry, case = record["entry"], record["subset"]
            if entry not in ("go-r-memos", "go-r-rclone"):
                raise ValueError(entry)
            data = fixture(projects / entry / "app", case)
            if hashlib.sha256(data).hexdigest() != record["go_mod_sha256"]:
                raise ValueError(f"unexpected manifest for {entry}/{case}")
            folder = output / entry / case
            (folder / "app").mkdir(parents=True)
            (folder / "out").mkdir()
            (folder / "tmp").mkdir()
            (folder / "app/go.mod").write_bytes(data)
            (folder / "app/main.go").write_text("package main\nfunc main() {}\n")
