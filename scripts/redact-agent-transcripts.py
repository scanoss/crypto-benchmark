#!/usr/bin/env python3
"""Check or redact *new* run sets before publishing their transcripts.

Process only transcript events. Keep run records, answers and commands intact.
Never run --write on an already published set. The host runner already masks
credentials and machine paths. This second pass also covers paths and PEM
fixtures printed by tools running inside the agent container.
"""
import argparse
import gzip
import json
from pathlib import Path
import re
import sys

HOME = re.compile(r"/(?:home|Users)/[A-Za-z0-9_.-]+/")
# Tool output can end in the middle of a file. Remove contiguous base64 lines
# even when there is no end marker, leaving unrelated lines in the event.
PEM = re.compile(
    r"-----BEGIN (?:[A-Z0-9]+ )*PRIVATE KEY-----"
    r"(?:(?:\r?\n|\\[rn])(?:[ \t]*[A-Za-z0-9+/=]{4,}[ \t]*))*"
    r"(?:(?:\r?\n|\\[rn])?-----END (?:[A-Z0-9]+ )*PRIVATE KEY-----)?"
)
END = re.compile(r"-----END (?:[A-Z0-9]+ )*PRIVATE KEY-----")
TOKEN = re.compile(r"\b(?:sk-ant-|github_pat_|gh[pousr]_)[A-Za-z0-9_\-]{20,}|\bAKIA[0-9A-Z]{16}\b")


def clean(value):
    if isinstance(value, dict):
        return {key: clean(v) for key, v in value.items()}
    if isinstance(value, list):
        return [clean(v) for v in value]
    if isinstance(value, str):
        value = HOME.sub("<home>/", value)
        value = END.sub("<private-key>", PEM.sub("<private-key>", value))
        return TOKEN.sub("<credential>", value)
    return value


def check(path, write):
    changed = False
    output = bytearray()
    with gzip.open(path, "rb") as lines:
        for line in lines:
            if b"/home/" in line or b"/Users/" in line or b"PRIVATE KEY-----" in line or TOKEN.search(line.decode()):
                original = json.loads(line)
                public = clean(original)
                if public != original:
                    changed = True
                    line = json.dumps(public, ensure_ascii=False, separators=(",", ":")).encode() + b"\n"
            output.extend(line)
    if changed and write:
        tmp = path.with_suffix(".tmp")
        with tmp.open("xb") as f:
            f.write(gzip.compress(output, mtime=0))
        tmp.replace(path)
    return changed


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("run", type=Path)
    parser.add_argument("--write", action="store_true")
    args = parser.parse_args()
    paths = sorted((args.run / "runs").rglob("transcript.jsonl.gz"))
    if not paths:
        parser.error("no transcripts found in RUN/runs")
    n = sum(check(path, args.write) for path in paths)
    print(f"{len(paths)} transcripts checked, {n} " + ("redacted" if args.write else "needing redaction"))
    return int(n > 0 and not args.write)


if __name__ == "__main__":
    sys.exit(main())
