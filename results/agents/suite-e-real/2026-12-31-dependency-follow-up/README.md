# Real dependencies · 31 December follow-up

[Findings](../../suite-e-real-diagnosis.md) · [Tables](tables.md) · [Site and claim audit](evidence/README.md) · [Scan attempts](scanner/README.md) · [First score](../../suite-e-real.md) · [Transitive Go audit](transitive/) · [Transitive Java and Python audit](transitive/java-python/) · [Routes from the application](routes/)

The inventories given to the agents here lack the application function where each call chain starts. The scanner exported it and [our converter dropped it](routes/).

The [first comparison](../2026-12-22-claude-sonnet-5-5-container/README.md) motivated these experiments. This directory keeps the new observations separate. All comparisons use the [frozen key](../../../../groundtruth/E/real/) and the same exact matching rules. The site audit also checks the [seven verdict disagreements](evidence/disagreements/README.md).

## What changed

| Set | Code only (A) and standard tool with code (C) | Coverage-aware tool with code (C+) | Inventories for both tools |
|---|---|---|---|
| Nine applications, 81 sessions | [54 runs](control/runs.jsonl) | [27 runs](coverage/runs.jsonl) | [Released v1.11.1, original nine hybrid outcomes](../inventory-v1.11.1-v2.0.18-hybrid/README.md) |
| Memos and rclone, 18 additional sessions | [12 runs](go-recovery/control/runs.jsonl) | [6 runs](go-recovery/coverage/runs.jsonl) | [Local v1.12.0 build with fallback changes](scanner/README.md#go-recovery-in-a-local-build) |
| Conductor, 9 additional sessions | [6 runs](java-recovery/control/runs.jsonl) | [3 runs](java-recovery/coverage/runs.jsonl) | [Local v1.12.0 build with the released engine and 298 warm cache entries](scanner/conductor/final-tagged/) |

The [nine-application plan](https://github.com/scanoss/crypto-benchmark/commit/5a2bb19adcee78ceb77408084f8fdbf625dcde31) predates the new agent sessions. The [Go plan](https://github.com/scanoss/crypto-benchmark/commit/409e0885d7cb213c214ced127b1677391a76c754) followed inspection of the Memos inventory and preceded all sessions on the recovered inventories. The [Conductor plan](https://github.com/scanoss/crypto-benchmark/commit/03e9b307448c7189079f6f0c054f5bb10e77278f) pins an already inspected warm export. It preceded every agent session with that input. See the [complete protocol](../../../../METHODOLOGY.md#real-dependency-follow-up-on-2026-12-31).

Each set has its own new A and C controls. The C+ runs have arm C on disk and a separate directory. The tool uses the [scan status](../../../../scripts/suite-e-real-coverage.py), an ecosystem filter, compact pages and guidance to look at source independently. Both tools have the same records, IDs, order and verdicts within a set. No ground truth enters the tool.

All new sessions used the [same runner binary](https://github.com/scanoss/crypto-benchmark/commit/8218411d8ca75746588587a22c54e7ba5a2ef882) (Linux amd64 SHA-256 `7fb6ef0ca0a425e1bc5b01667fb2e27fe974b16aac2ae56580c2b1d26e30b6e5`), Claude Code 2.1.352, `claude-sonnet-5-5` and image `sha256:0d99bc9e0471f0227c37ad4d9a48367d4e931ff6c4e863ff2cd36c328290313c`. The [runner](../../../../scripts/run-suite-e-real-follow-up.sh) executes one session at a time with one CPU, 3 GiB of RAM and no swap. It rotates the order across the three repetitions. The client can report cached input. The experiment does not control provider-side caching or model updates behind an alias.

Under each `runs/real/<entry>/dep-reach-real/<arm>/<repetition>` are the command, transcript, answer and run record. Costs use the [versioned price table](../../../../corpus/suite-e-pricing.yaml). Benchmark preparation and scanning are excluded from agent costs and times. The published copies mask machine paths, credentials and key examples. The replay compares scores from those copies with the saved outputs.

### Reading the tool counts

The runner counts attempts, even if a tool reports an error. The [tables](tables.md) also join non-inventory requests to their replies by ID. Across the 81 sessions, the client rejected seven unknown tool names. There were 15 non-inventory error replies in total. The median number of non-inventory replies without an error was 18 for A, six for C and 13 for C+. This includes shell commands that processed inventory output. A successful reply alone gives no indication of how much code an agent inspected.

The network and path counters flag command text. All ten network flags in the 81 sessions came from references to Go source directories named `ssh`. The path flags include relative paths after changing directory, search patterns and the client's files for large tool results. The container isolation and network proxy described in the [original protocol](../2026-12-22-claude-sonnet-5-5-container/README.md) remained in use. No flagged session was removed.

## Adding evidence after independent search

A [separate diagnostic](../../../../METHODOLOGY.md#offline-check-of-additions-to-a-code-only-answer) replays each saved A answer with its matching inventory. The implementation separates the source index from the answer key. It checks the package, version, path, lines and literal call text before adding a non-overlapping candidate. The original A claims take priority. The TSVs for [all nine](evidence/additions.tsv), the [Go check](go-recovery/evidence/additions.tsv) and [Conductor](java-recovery/evidence/additions.tsv) list one-based inventory positions in order. A dash means no proposals passed the filters. An ignored addition is outside the scoring scope and remains in the list. This replay never writes back to an agent answer.

To inspect the same proposals for one answer, use the command below after building `cbench` and preparing the sources. It reads only the specified files and dependency tree. An explicit `{"claims":[]}` is a valid starting answer. A missing claims block stops the command.

```sh
follow=results/agents/suite-e-real/2026-12-31-dependency-follow-up
"$WORK/cbench" agent-additions --language go \
  --deps "$WORK/real/go-r-memos/deps" \
  --inventory "$follow/scanner/patched/go-r-memos.json" \
  --answer "$follow/go-recovery/control/runs/real/go-r-memos/dep-reach-real/A/1/answer.md"
```

Review the returned `proposals` before adopting them. Each `inventory_ordinal` is a one-based position in the input file. The path is relative to that component's source directory. `inventory_verdict` comes from the scanner. Matching the text at a location establishes neither the reachability of the call nor whether it belongs in the study.

The command also checks the existing citations in the supplied answer. Three optional arrays point to one-based positions in the original claims. `unlocated_claims` lists citations without a source file in the prepared dependencies. `component_conflicts` lists those that could be placed only by borrowing a unique file name after the specified component failed to resolve. `version_conflicts` lists located citations naming a different version of the matched module from the unique prepared archive. Supply an inventory-assisted answer as `--answer` to check it too. Investigate these warnings before accepting the citations. The check never deletes a claim or changes the score. See [the file-name audit](evidence/README.md#when-a-file-name-belongs-to-another-dependency), [the Gradle version check](scanner/gradle-scope/README.md) and [the Go breakdown](go-recovery/evidence/README.md).

## Replay without an agent or scanner

Use the [original preparation instructions](../2026-12-22-claude-sonnet-5-5-container/README.md#reproduction) to create the dependency trees once, or reuse the same prepared `WORK/real`. Preparation needs registry access. From the repository root with these trees present, run the following.

```sh
CGO_ENABLED=0 go build -o "$WORK/cbench" ./cmd/cbench
scripts/check-suite-e-real-follow-up.sh "$WORK/cbench" "$WORK/real"
```

The [replay script](../../../../scripts/check-suite-e-real-follow-up.sh) works on temporary copies. It regenerates the tool inputs from the published snapshots, checks all manifests, scores all seven run directories, regenerates the site, source, version and addition TSVs, and verifies the tables byte for byte. The original scanner's unresolved reasons require the original raw exports as described in the [audit notes](evidence/README.md).

To rebuild the tables from the published scored records alone, use Python 3 and the standard library.

```sh
root=results/agents/suite-e-real
follow=$root/2026-12-31-dependency-follow-up
python3 scripts/summarize-suite-e-real.py "$root/2026-12-22-claude-sonnet-5-5-container" "$follow/evidence" \
  --follow-up "$follow" --go-recovery "$follow/go-recovery" --java-recovery "$follow/java-recovery" >"$WORK/tables.md"
cmp "$WORK/tables.md" "$follow/tables.md"
```

## Collect fresh sessions

For a fresh collection with the original authenticated agent image, build the collector at the linked runner commit with `CGO_ENABLED=0 go build -o "$WORK/cbench" ./cmd/cbench`. Keep this collector for all three commands. Run the scripts from the checkout containing the follow-up. Use the [nine-application command](command.txt), the [Go command](go-recovery/command.txt) and the [Conductor command](java-recovery/command.txt) in that order. Use a different empty external `OUT` for each. The commands reuse published inventories. A new scan against a live service can return different records. Keep all new output outside this directory. The runner checks the image ID and input hashes before resuming. Use the scorer built from the current checkout for all audits.
