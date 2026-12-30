# Suite E, real dependencies

The [protocol](../../../../corpus/suite-e-real.yaml) fixes nine applications, one question, three arms and five repetitions. See the [pre-registration](../../../../METHODOLOGY.md#suite-e-real-dependencies) for the two matching criteria, the keys and the treatment of scan failures.

## Run record

The run set ID uses the date A began. All 45 code-only runs completed on 2026-12-22. No inventory was available to those sessions. They use Claude Code 2.1.352 in image `sha256:0d99bc9e0471f0227c37ad4d9a48367d4e931ff6c4e863ff2cd36c328290313c` and model `claude-sonnet-5-5`. The prices come from the 2026-12-21 table. The image ID, agent version, resolved model usage, time, cost and calls are in each `run.json`. The container command is in `command.txt`. The transcript is in `transcript.jsonl.gz` and the answer in `answer.md`.

The later inventory arms use this same image and protocol. A ran before the new container limits, with up to four sessions at once. B and C run with at most two sessions at a time and one CPU and 3 GiB per container. Compare wall times with that difference in mind. The scan is a separate one-time cost per application.

Only public copies of the transcripts are checked in. The runner masks machine paths and the login. `scripts/redact-agent-transcripts.py` also replaces home paths and private-key examples in tool output. For A, this affected 17 transcripts. All commands, answers and run records are unchanged by this pass and the number of events in each transcript is unchanged.

## Reproduction

Use an external `WORK`. Place the nine checkouts in `WORK/real/ID/app` at the commits in the protocol, their dependencies in `WORK/real/ID/deps` as laid out for the answer key, the Gradle caches in `WORK/cand-java/OWNER__REPO.21/home/.gradle` and the installed Python environments in `WORK/cand-python/OWNER__REPO.3.12/venv`. Use the case in the repository URLs. The Java and Python preparation scripts are in [scripts](../../../../scripts/). The scanner needs a ruleset lease, and the Gradle preparation uses the export script at the same tag in `CF_SOURCE`. The timed Java container has no network access. The scan script checks commits and verifies the cgroup limits before starting each timer.

To repeat the experiment, set `RUN` and `INV` to new paths. To inspect the recorded runs use the committed data and the exact per-entry commands. Never mix inventories across runs.

```sh
scripts/scan-suite-e-real.sh "$CF_BIN" "$WORK" "$CF_SOURCE" "$INV"
CGO_ENABLED=0 go build -o "$WORK/cbench" ./cmd/cbench
docker build -t cbench-suite-e-agent:2.1.352 docker/suite-e-agent
"$WORK/cbench" agent-run --protocol corpus/suite-e-real.yaml --container cbench-suite-e-agent:2.1.352 \
  --model claude-sonnet-5-5 --deps "$WORK/real" --inventory "$INV" --out "$RUN" \
  --stop-at-usage five_hour=0.80,seven_day=0.92 --parallel 2
"$WORK/cbench" real-score --require-complete --run "$RUN" --deps "$WORK/real" --inventory "$INV"
```

The original A sessions used `--arm A`. To finish the set after pinning the new scanner, the second invocation uses `--arm B,C`. A fresh replication can run all three arms together with the same resource limits.
