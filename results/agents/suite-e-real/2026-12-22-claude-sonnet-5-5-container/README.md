# Suite E, real dependencies

The [protocol](../../../../corpus/suite-e-real.yaml) fixes nine applications, one question, three arms and five repetitions. See the [pre-registration](../../../../METHODOLOGY.md#suite-e-real-dependencies) for the two matching criteria, the keys and the treatment of scan failures.

[Results and limitations](../../suite-e-real.md) · [135 scored runs](runs.jsonl) · [Detailed score](score.md) · [Nine scan outcomes](../inventory-v1.11.1-v2.0.18-hybrid/README.md)

## Run record

The run set ID uses the date A began. All 45 code-only runs completed on 2026-12-22. No inventory was available to those sessions. They use Claude Code 2.1.352 in image `sha256:0d99bc9e0471f0227c37ad4d9a48367d4e931ff6c4e863ff2cd36c328290313c` and model `claude-sonnet-5-5`. The prices come from the 2026-12-21 table. The image ID, agent version, resolved model usage, time, cost and calls are in each `run.json`. The container command is in `command.txt`. The transcript is in `transcript.jsonl.gz` and the answer in `answer.md`.

The 90 inventory sessions used this same image and protocol on 2026-12-30 UTC. A ran before the new container limits, with up to four sessions at once. B and C ran with at most two sessions at a time and one CPU and 3 GiB per container. Compare wall times with that difference in mind. The scan is a separate one-time cost per application.

Only public copies of the transcripts are checked in. The runner masks machine paths and the login. `scripts/redact-agent-transcripts.py` also replaces home paths and private-key examples in tool output. For A, this affected 17 transcripts. For B and C it affected 33 of 90. The two inventory arms contain 4,808 transcript events. All commands, answers and run records are unchanged by this pass and the number of events in each transcript is unchanged.

The published [v1.11.1 release](https://github.com/scanoss/crypto-finder/releases/tag/v1.11.1) reports commit `b786fcbb7b93a1b0bb7ec007da93e2874c9542d9`. The SHA-256 of `crypto-finder_1.11.1_linux_amd64.tar.gz` is `1d52a05635a1377e9fc6d4c168d7a05d825611633e9f6eb67933dacfe01b0752`, checked against the release checksums before collection.

The two inventory arms ran from the [frozen inventory commit](https://github.com/scanoss/crypto-benchmark/commit/24cce92). The first attempt reached the model provider’s usage limit before it saved any B or C session. Collection continued on the same account and model after the reset. The scorer checked every run key, model, scanner, ruleset and inventory digest before writing the first score. A separate replay using the integrated runner produced the same `runs.jsonl` and `score.md` byte for byte.

## Reproduction

For a clean replication, start with an empty external `WORK`. The [preparation script](../../../../scripts/prepare-suite-e-real.sh) checks out the pinned commits and lays out the source trees beside each application. It needs Git, Go 1.27.5, Python 3.12 and uv, Docker, curl and unzip. It uses the published answer key as-is. Dependency registries and build plugins can change or cease to serve an artifact. Do not mix a partial preparation with a completed one.

The [scan script](../../../../scripts/scan-suite-e-real.sh) needs Bash, jq, a Linux user systemd instance with cgroups v2, the released binary, an active ruleset lease, and a crypto-finder checkout at `CF_SOURCE` containing the release tag. The Gradle preparation resolves dependencies with no scanner credential in a resource-limited container. The timed Java container uses an internal Docker network with an HTTPS CONNECT proxy restricted to `api.scanoss.com:443`. Gradle itself runs from the prepared cache. The script checks the commits and verifies the resource limits before starting each timer. For the recorded scans the Go toolchain is pinned to 1.27.5.

The nine inventories use the default hybrid service with a shared, initially empty fallback cache in `WORK/scan-real/v1.11.1-v2.0.18-hybrid/mined`. Run only on repositories you may submit to the service. The CLI sends pinned dependencies, application call sites and rule conditions. The service snapshot is not pinned. To reproduce scoring exactly, use the archived inventories. The per-project JSON in `INV/dependencies` contains only aggregate counters from `--progress`. The two Java commands use `NETWORK_ID` and `PROXY_ID` for the identifiers returned by Docker.

To repeat the experiment, set `RUN` and `INV` to new paths. To inspect the recorded runs use the committed data and the exact per-entry commands. Never mix inventories across runs.

```sh
export GOTOOLCHAIN=go1.27.5 GOMAXPROCS=2
scripts/prepare-suite-e-real.sh "$WORK"
# Optional on shared hosts. Set to 0 or omit on smaller machines.
export CBENCH_MIN_AVAILABLE_MIB=20480
scripts/scan-suite-e-real.sh "$CF_BIN" "$WORK" "$CF_SOURCE" "$INV"
CGO_ENABLED=0 go build -o "$WORK/cbench" ./cmd/cbench
docker build -t cbench-suite-e-agent:2.1.352 docker/suite-e-agent
"$WORK/cbench" agent-run --protocol corpus/suite-e-real.yaml --container cbench-suite-e-agent:2.1.352 \
  --model claude-sonnet-5-5 --deps "$WORK/real" --inventory "$INV" --out "$RUN" \
  --stop-at-usage five_hour=0.80,seven_day=0.92 --parallel 2
"$WORK/cbench" real-score --require-complete --run "$RUN" --deps "$WORK/real" --inventory "$INV"
```

The original A sessions used `--arm A`. To finish the set after pinning the new scanner, the second invocation used `--arm B,C`. A fresh replication can run all three arms together with the same resource limits.
