#!/usr/bin/env python3
"""Runs one annotator of suite E's real-dependencies track on one entry.

  scripts/suite-e-real-annotate.py ENTRY_DIR MAIN SAMPLE.json ANNOTATOR OUT.json [MODEL]

Each batch of eight sites is a fresh Claude Code session with read-only file
tools, started in ENTRY_DIR, which holds app/ and deps/ and no label. Two
annotators are two runs of this script: neither sees the other's answers.
OUT.json holds the labels, the model and what the sessions cost. An existing
OUT.json is kept.
"""
import json
import os
import re
import subprocess
import sys

BATCH = 8
LABELS = {"reachable", "unreachable", "cannot tell"}


def session(cwd, prompt, model):
    env = {k: v for k, v in os.environ.items() if not k.startswith("CLAUDE")}
    env["CLAUDE_CODE_DISABLE_NESTED_SESSION_ID"] = "1"
    out = subprocess.run(
        ["claude", "-p", "--safe-mode", "--strict-mcp-config", "--no-session-persistence", "--output-format", "json",
         "--model", model, "--tools", "Read,Grep,Glob", "--allowedTools", "Read Grep Glob", "--permission-mode", "dontAsk"],
        cwd=cwd, env=env, input=prompt, text=True, capture_output=True)
    reply = json.loads(out.stdout or "{}")
    if out.returncode or reply.get("is_error") or "result" not in reply:
        raise RuntimeError(f"claude: {out.stderr.strip() or reply.get('result')}")
    return reply


def labels(text, sites):
    blocks = re.findall(r"```(?:json)?\s*\n(.*?)```", text, re.S)
    got = json.loads(blocks[-1])["labels"] if blocks else []
    want = {s["site"] for s in sites}
    if {g["site"] for g in got} != want or len(got) != len(want) or any(g["label"] not in LABELS for g in got):
        raise ValueError("the answer does not label every site once")
    return got


def main():
    entry, main_, sample, annotator, out = sys.argv[1:6]
    model = sys.argv[6] if len(sys.argv) > 6 else "claude-sonnet-5-5"
    if os.path.exists(out):
        print(f"exists {out}")
        return
    here = os.path.dirname(os.path.abspath(__file__))
    template = open(os.path.join(here, "../groundtruth/E/real/annotation/instructions.md")).read()
    sites = json.load(open(sample))
    done, cost, seconds = [], 0.0, 0.0
    for i in range(0, len(sites), BATCH):
        batch = sites[i:i + BATCH]
        prompt = template.replace("{{main}}", main_).replace("{{sites}}", json.dumps(batch, indent=1))
        for attempt in range(3):
            try:
                reply = session(entry, prompt, model)
                cost, seconds = cost + reply.get("total_cost_usd", 0), seconds + reply.get("duration_ms", 0) / 1000
                done += labels(reply["result"], batch)
                break
            except (ValueError, KeyError, RuntimeError) as err:
                print(f"{out} batch {i // BATCH + 1} attempt {attempt + 1}: {err}", file=sys.stderr)
        else:
            sys.exit(1)
    with open(out, "w") as f:
        json.dump({"annotator": annotator, "model": model, "cost_usd": round(cost, 4), "seconds": round(seconds), "labels": done}, f, indent=1)
        f.write("\n")
    print(f"{out}: {len(done)} labels, USD {cost:.2f}, {seconds:.0f}s")


main()
