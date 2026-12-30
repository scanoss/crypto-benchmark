# Suite E · host replication with v1.11.1

[First score](score.md) · [Per-run data](runs.jsonl) · [Per-item data](items.tsv) · [Raw session directories](runs/) · [Inventory hashes](inventories.sha256)

The [replication protocol](../../../../METHODOLOGY.md#agent-replication) assigns A (code), B (inventory) and C (both). These 540 sessions started on 2026-12-30 UTC. Each arm has 90 sessions on ten public repositories and 90 on thirty dependency fixtures. Every entry and question was repeated three times. Every session returned an `ok` status. A successful process exit does not guarantee a correct or complete answer.

## Collection

- Claude Code 2.1.352, model `claude-sonnet-5-5`. No effort override. The CLI has no temperature setting. The [questions and system prompt](../../../../corpus/suite-e.yaml) are fixed. The [price table](../../../../corpus/suite-e-pricing.yaml) estimates model use at the listed rates.
- The [same 40 inventories](../inventory-v1.11.1-v2.0.18/README.md) were frozen in [59455e7](https://github.com/scanoss/crypto-benchmark/commit/59455e7) before the new sessions. The runner verified all 40 file digests and the timing table on startup. Code-only runs have no inventory reference. The other arms store the SHA-256 of the file actually served to that agent.
- At most two sessions ran at once, with a 30-minute and USD 10 limit on each. Collection pauses at the specified usage thresholds. Claude Code applied its command permissions on the host. File tools used the project tree. The shell did not have an operating-system sandbox. The separate container run set allows a wider range of commands inside an isolated environment.
- Across the two tracks the runner recorded 190 permission denials, 0 network commands, 40 calls flagged for paths outside the working directory and 0 dirty working directories. These are command classifications, not proof of network or file access. See [run health](score.md#run-health).

Each session directory stores the command and environment variable names (`command.txt`), final answer (`answer.md`), tool events (`transcript.jsonl.gz`) and metadata (`run.json`). The [result audit](../../../../scripts/check-agent-results.py) verified one matching final result per session before secondary redaction. The runner hides machine paths and credentials. A [second pass](../../../../scripts/redact-agent-transcripts.py) redacted 16 transcript copies. The 9,051 event records were preserved in order. The second pass left all answers, commands and run records unchanged.

## Scoring and review

The [scorer](../../../../METHODOLOGY.md#suite-e-scoring) uses the frozen answer key, including the published correction to component matching. The same model adjudicates only repository claims the deterministic rules leave undecided. See [adjudication.tsv](adjudication.tsv) for decisions and [judge.json](judge.json) for model and prompt digest. Adjudication cost is outside the agent metrics.

The [agreement data](judge-agreement.tsv) contain 50 known positives and 50 claims sampled by the primary decision. A separate model reviewer, GPT-6.3 Astra, inspected the latter against the pinned source with the verdicts, reference and reasons hidden. Direct and one-hop support count together for agreement. There is no human score. A human reviewer can use the [blank sheet](manual-review.tsv) with the [independent review procedure](../../../../scripts/suite-e-review/README.md).

## Reproduce

Follow the [setup instructions](../../../../README.md#run-the-agent-suite) and use a **new** `RUN_ID`. Use the same agent executable in `PATH` for the judge. The scorer can replay the archived decisions without model access. For the latter, copy this directory under its original basename into an external directory, set `RUN` to the copy and run only the final scoring command with the pinned checkouts.

```sh
export CBENCH_MIN_AVAILABLE_MIB=20480
RUN="results/agents/suite-e/$RUN_ID"
MODEL=claude-sonnet-5-5
scripts/run-agent-suite-e.sh "$CF_BIN" "$WORK" "$RUN_ID" "$MODEL" \
  --stop-at-usage five_hour=0.80,seven_day=0.92 --parallel 2
python3 scripts/check-agent-results.py "$RUN"
python3 scripts/redact-agent-transcripts.py --write "$RUN"
"$WORK/bin/cbench" agent-judge --run "$RUN" --corpus "$WORK/corpus" --model "$MODEL" --parallel 2
go run ./scripts/suite-e-review -run "$RUN" >"$WORK/blind.tsv"
# Record the independent second review in the new run's judge-agreement.tsv.
"$WORK/bin/cbench" agent-score --require-complete --run "$RUN" --corpus "$WORK/corpus" \
  --inventory results/agents/suite-e/inventory-v1.11.1-v2.0.18
```
