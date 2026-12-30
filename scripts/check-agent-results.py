#!/usr/bin/env python3
"""Check that each Claude Code transcript has one result equal to answer.md.

Use this read-only audit before redacting transcripts. A background task
can emit a second result after the answer. Report the affected run keys,
without disclosing the contents or choosing a different answer to score.
"""
import argparse
import gzip
import json
from pathlib import Path
import sys
import zlib


def issue(directory):
    count = 0
    last = None
    try:
        with gzip.open(directory / "transcript.jsonl.gz", "rb") as stream:
            for line in stream:
                event = json.loads(line)
                if not isinstance(event, dict):
                    return "unreadable event"
                if event.get("type") == "result":
                    count += 1
                    last = event.get("result")
        answer = (directory / "answer.md").read_bytes()
        if count != 1:
            return f"{count} result events"
        if not isinstance(last, str) or last.encode() != answer:
            return "answer differs from result"
    except (OSError, EOFError, ValueError, zlib.error):
        return "unreadable transcript or answer"
    return None


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("run", type=Path)
    root = parser.parse_args().run / "runs"
    records = sorted(root.rglob("run.json"))
    if not records:
        parser.error("no records found in RUN/runs")
    flagged = 0
    for record in records:
        problem = issue(record.parent)
        if problem:
            flagged += 1
            print(record.parent.relative_to(root), problem, sep="\t")
    print(f"{len(records)} checked, {flagged} flagged")
    return int(flagged > 0)


if __name__ == "__main__":
    sys.exit(main())
