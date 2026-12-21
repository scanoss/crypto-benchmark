# Suite E, run set 2026-12-21-claude-sonnet-5-5

The first run set of [suite E](../../../../METHODOLOGY.md#suite-e): 540 runs of Claude Code with `claude-sonnet-5-5`, three arms, on the 10 repositories of the `repo` track and the 30 fixtures of the `deps` track. The report is [results/agents/suite-e.md](../../suite-e.md).

## Files

| File | What it holds |
|---|---|
| `runs/<track>/<entry>/<question>/<arm>/<repetition>/` | One run: `command.txt` (the exact command and the names of its environment variables), `transcript.jsonl.gz` (the agent's full event stream), `answer.md` (its final message) and `run.json` (time, tokens, cost, tool calls, versions) |
| `adjudication.tsv` | The adjudicator's verdict and reason for each distinct claim the ground truth does not decide |
| `judge.json` | The adjudicator's model and the SHA-256 of its prompt |
| `judge-agreement.tsv` | The two agreement samples. `reference` is the ground truth, `judge` the adjudicator, `second` the second reviewer. `human` is empty |
| `runs.jsonl` | One scored record per run |
| `items.tsv` | Each item of the answer key, whether the inventory holds it, and how many runs of each arm found it |
| `score.md` | The score, after the rule change of 2026-12-21 |
| `score-first.md` | The first score, as the frozen rules gave it |

Paths in the transcripts and commands are replaced by `<workdir>`, `<home>`, `<root>`, `<inventory>` and `<cbench>`, and the account name by `<user>`.

## Run record

- **Rules frozen** in commits `7288837` to `acdb6a8` of this repository, pushed before any agent ran on a suite E entry. Harness fix `77a3b34` came before the run set (below).
- **Agent:** Claude Code 2.1.352, headless (`claude -p`), model `claude-sonnet-5-5`, no effort flag, permission mode `dontAsk`. No user or project settings, no plugins, no slash commands, no memory, and no tool server except the inventory in arms B and C. Claude Code has no temperature setting.
- **Limits per run:** 30 minutes and USD 10. No run reached either.
- **Inventory:** crypto-finder v0.54.0 (tarball sha256 `06255e9dace89710ee81308aedecd9e8e11b9ea37199b89afe9a81962971a1d0`), remote ruleset v1.48.0, checksum `sha256:a142fbe607446599dac42ec979b92d6610f96c9880cc5ca813f22ab449d8e3e6`. The 40 inventories are in [`../inventory/`](../inventory/), with the scan time of each in `scans.tsv`. They hold the same findings as the published suite B and suite C predictions of that version: 1,884 of 1,884.
- **Prices:** `corpus/suite-e-pricing.yaml`, retrieved 2026-12-21. The cost of a run is its tokens at those prices. The run set cost USD 25.66 in total at those prices; it ran on a subscription.
- **Adjudicator:** `claude-sonnet-5-5`, prompt sha256 `fe7deb8bc3adc69ebf8aa28c97b4d16326f4e964cb1f3d6cf8d6ca4b96473e4e`. It judged 136 distinct claims.
- **Second reviewer:** `claude-sonnet-5-5` in a separate session, given the 50 claims of the second sample in a shuffled file without the adjudicator's verdicts or reasons.
- **Dates:** run, judged and scored on 2026-12-21.

Commands, with `WORK` a directory outside this repository and `CF` the crypto-finder binary:

```bash
scripts/run-agent-suite-e.sh "$CF" "$WORK" 2026-12-21-claude-sonnet-5-5 claude-sonnet-5-5 \
  --parallel 3 --stop-at-usage five_hour=0.80,seven_day=0.75
cbench agent-judge --run results/agents/suite-e/2026-12-21-claude-sonnet-5-5 --corpus "$WORK/corpus" \
  --model claude-sonnet-5-5 --parallel 4
cbench agent-score --run results/agents/suite-e/2026-12-21-claude-sonnet-5-5 --corpus "$WORK/corpus" \
  --inventory results/agents/suite-e/inventory
```

The script's own steps (checkouts, builds of the fixtures, scans with their exact commands, inventories) are described at its top. Each run's `command.txt` has the full `claude` command.

## Deviations

1. **A first start was discarded.** The first start of the run set gave the inventory tool a relative path. The tool did not start, and arms B and C ran without it. It was stopped after 14 runs. Those runs were never scored and are not published. `77a3b34` fixed the harness, and all 540 runs here were made after it.
2. **The run set paused once.** It stopped at 326 runs when the subscription's 5-hour usage window reached the 80% cap of `--stop-at-usage`, and the same command continued it 30 minutes later. The 214 runs after the pause are the rest of the `deps` track.
3. **The shell was mostly refused.** The setting that keeps `Read`, `Grep` and `Glob` inside the work directory (`blockReadsOutsideWorkingDirectories`) also refused the shell commands it could not check: 112 of 146 shell calls in arm A and 58 of 63 in arm C. The methodology says the shell is not confined on this host; in fact it was confined more than the file tools. The agent's sandbox could not start on the host, so the runs were not repeated without the setting.
4. **Transcripts were rewritten once before they were committed.** They held the account name in two forms the harness did not replace. `55e9c06` fixed the harness, and the same replacement was applied to the stored transcripts. Nothing scored reads those strings.
5. **The agreement file was rebuilt.** A script that filled the `second` column truncated `judge-agreement.tsv` to its first 18 rows. `cbench agent-judge` was run again; it kept the 18 rows and judged the other 32 claims of the ground-truth sample a second time. The first pass had called 46 of the 50 supported, the file as published has 45. `adjudication.tsv` did not change.
6. **The second reviewer saw one line outside its brief.** A search of its own matched a `command.txt` and printed the system prompt's definition of a use. It reported this. The line holds no verdict.
7. **The rule for `deps` claims changed after the first score** ([change log](../../../../METHODOLOGY.md#change-log), 2026-12-21). `score-first.md` is the first score. `score.md`, `runs.jsonl` and `items.tsv` are the run set scored again from its stored answers. Only arm A's Python entries of the `deps` track changed.
8. **No person scored a sample.** The methodology says so. Agreement is against the two-annotator ground truth and a second reviewer of the same model.
