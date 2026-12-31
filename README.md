# crypto-benchmark

A public, reproducible accuracy benchmark for crypto inventory tools. It measures how well a tool finds the cryptographic assets in source code, and whether it can tell which of them an application actually reaches. It compares [SCANOSS crypto-finder](https://github.com/scanoss/crypto-finder), cdxgen and sonar-cryptography on Java, Python, Go, Rust and JavaScript/TypeScript, and publishes every prediction, score and miss for that baseline. See the [separate Sonatype comparison](results/sonatype-comparison/README.md) for newer releases and aggregate scores.

## Results at a glance

### Crypto Finder v1.11.1

The [replication](results/crypto-finder/v1.11.1-v2.0.18/README.md) uses ruleset `v2.0.18` and the [registered protocol](METHODOLOGY.md#crypto-finder-v1-replication). For A and C, recall comes first, then precision. Rates are pooled over operations. Suite E compares access modes for one agent.

| Measurement | Result | Scope |
|---|---:|---|
| [A · Library coverage](results/crypto-finder/v1.11.1-v2.0.18/suite-a/score.md) | 99.7% / 99.0% | 1,412 of 1,416 labelled uses in 79 entries |
| [B · Reachability](results/crypto-finder/v1.11.1-v2.0.18/suite-b/score.md) | 26 of 45 pairs | Production API with local fallback, 90 applications |
| [C · Sampled files](results/crypto-finder/v1.11.1-v2.0.18/suite-c/score.md) | 53.7% / 95.0% | Default scan, ten repositories |
| [C · Sampled files with tests](results/crypto-finder/v1.11.1-v2.0.18/suite-c-include-tests/score.md) | 98.1% / 95.5% | Same commits and key |
| [C · Pooled sites](results/crypto-finder/v1.11.1-v2.0.18/suite-c-pool/score.md) | 44.1% / 96.3% | Recall relative to known sites |
| [C · Pooled sites with tests](results/crypto-finder/v1.11.1-v2.0.18/suite-c-pool-include-tests/score.md) | 96.2% / 95.3% | Same commits and pool |
| [E · Repository recall on the host](results/agents/suite-e-v1.md) | 74.1% / 85.7% / 86.3% | Code / inventory / both, restricted shell |
| [E · Repository recall in containers](results/agents/suite-e-v1.md) | 76.3% / 86.5% | Code / both, unrestricted shell inside the container |
| [E · Dependency pairs on the host](results/agents/suite-e-v1.md#thirty-dependency-fixtures) | 37 / 27 / 40 of 45 | Code / inventory / both, 15 pairs repeated three times |
| [E · Dependency pairs in containers](results/agents/suite-e-v1.md#thirty-dependency-fixtures) | 26 / 36 of 45 | Code / both, same pairs |
| [E · Real dependencies, named recall](results/agents/suite-e-real.md) | 61.9% / 25.9% / 49.0% | Code / inventory / both, nine applications |
| [E · Real dependencies, exact recall](results/agents/suite-e-real.md) | 60.5% / 25.3% / 47.9% | Same order, overlapping lines required |

### Frozen first results

These scores retain the scanner versions and conditions used on their measurement dates.

**Found** is the share of the crypto in the code that a tool reported (recall). **Right** is the share of a tool's findings that are real crypto (precision).

| Suite | What it asks | crypto-finder | sonar-cryptography 1.7.0 | cdxgen 13.6.0 |
|---|---|---|---|---|
| **A**, library coverage | Found / right | **99.8% / 99.4%** | 18% / 78% (3 languages) | 8% / 59% |
| **B**, transitive reachability | Can it tell crypto the app uses from crypto it never calls? | **Yes, 45 of 45 pairs** | No reachability reported | No reachability reported |
| **C**, real code, sampled files (headline) | Found / right, first score | **50% / 93%**; 86% / 93% scanning test files too | 22% / 100% (3 languages) | 8% / 35% |
| **C**, real code, whole repositories | Found, of the known crypto / right, first score | **45% / 95%**; 89% / 95% scanning test files too | 29% / 98% (3 languages) | 8% / 10% |
| **E**, an agent with the inventory | Does an agent answer crypto questions better with the crypto-finder inventory than with the code alone? Found / right | Inventory and code **83% / 96%**, inventory alone 81% / 97%, code alone 77% / 95%. Dependencies: 45 of 45 pairs with the inventory, 36 without when the exact line counts, 43 when it does not | Not run | Not run |

Each results page starts with a summary like this one. The [Results](#results) section below has the exact counts.

- crypto-finder ran with remote ruleset v1.48.0: v0.54.0 for suites A and B, scored on 2026-11-17, and v0.53.1 for the suite C first score, scored on 2026-11-13. v0.54.0 changes only how the ruleset is downloaded, and gave the same predictions as v0.53.1 on every suite, C included.
- Suite C shows the **first score**, frozen before any tool ran on it. Most of crypto-finder's suite C misses are test files that its default configuration left out. A later run with `--include-tests` scores 0.929 / 0.860 on `files` and 0.951 / 0.886 on the pool. It is published [beside the first score](#suite-c-real-repositories), never in its place.
- Pool recall counts only the assets some tool or a grep found. It overstates true recall and is not comparable to suite A or `files` recall.
- The first Suite E table covers 540 runs with `claude-sonnet-5-5` on 2026-12-21. The gain in found crypto comes from one repository; over the other nine the agent with the code alone finds more (82% against 78% and 80%). Its recall is pool recall, which favours the inventory, and the judge of its claim precision agreed with a second reviewer on 56% of a sample. The dependencies figure is after a rule change that raised the score of the agent without the inventory; the first score was 28 pairs. A second run set gave the code arms a free shell: the code-only agent then found 68% and got 27 pairs, mostly because it gave wrong lines and paths. By file, algorithm and verdict it got 45 of 45 pairs.

## Where to read more

| You want | Read |
|---|---|
| Every suite A table: targets, per language, per asset type, known gaps, run history | [results/README.md](results/README.md) |
| Suite B by language and scenario, and why the other tools score none | [results/suite-b.md](results/suite-b.md) |
| Suite C, both scopes, every miss by cause, and the later run | [results/suite-c.md](results/suite-c.md) |
| Suite E, the agent with and without the inventory, including misses, costs and claim checks | [v1 results](results/agents/suite-e-v1.md) · [Real dependencies](results/agents/suite-e-real.md) · [Original experiment](results/agents/suite-e.md) |
| How ground truth is made and how a finding is matched | [METHODOLOGY.md](METHODOLOGY.md) |
| What counts as an asset | [docs/annotation-guide.md](docs/annotation-guide.md) |
| Agreement counts and resolutions per annotation round | [docs/annotation-log.md](docs/annotation-log.md) |
| How to contribute a case or a correction | [CONTRIBUTING.md](CONTRIBUTING.md) |
| One tool run: commands, predictions, `score.md`, deviations | `results/<tool>/<run>/` |

## What it measures, and why

A crypto inventory (a CBOM) is only useful if it is complete and correct. A missed algorithm hides a migration risk, and a false one costs review time. Much of an application's crypto also sits in its dependencies, so an inventory must say which of that crypto the application can reach.

The benchmark asks one question per suite:

| Suite | Question | Corpus | Scores |
|---|---|---|---|
| **A**, library coverage | Does the tool find every crypto operation and name it correctly? | 79 entries in 5 languages: the top 15 crypto packages of each ecosystem plus its standard library, one small program set each. 1,416 assets in 1,015 objects, under `fixtures/` | Detection, attribution, targets |
| **B**, transitive reachability | Can the tool tell crypto the application reaches through its dependencies from crypto it does not? | 45 pairs (90 entries, 104 assets) over the five languages: app -> lib A -> lib B -> crypto. The reachable and unreachable variant of a pair differ in one change | Reachability, depth, distance, pairs |
| **C**, real repositories | Do the scores hold on real code that no tool was tuned on? | 10 open-source applications, 2 per language, chosen by a pre-registered rule and fetched at a pinned commit, never vendored | Detection in two scopes |
| **E**, agents with an inventory | Does an AI agent answer post-quantum questions about a project better, faster and cheaper with the crypto-finder inventory than by searching the code? | The ten suite C repositories and 15 suite B pairs, four fixed questions, three arms (code only, inventory only, both), three repetitions | Recall, claim precision, cost, time, tool calls |

Suite C has two scopes:

- **`files`, the headline.** 142 files sampled from the ten repositories (15 per repository, 7 where fewer exist), every asset annotated: 214 assets. Precision and recall are both exact within the sample.
- **`pool`, whole repositories.** Every finding of every tool and every line of a grep for crypto terms, adjudicated: 10,655 items, 993 assets. Precision is exact. Recall is relative to the pool.

Suite C repositories: Go caveman and ollama, Java jadx and mall, JavaScript firecrawl and freeCodeCamp, Python graphify and yt-dlp, Rust cc-switch and clash-verge-rev. [corpus/suite-c.yaml](corpus/suite-c.yaml) records every candidate examined and why it was taken or rejected.

## Tools compared

| Tool | Version and configuration | Languages run |
|---|---|---|
| crypto-finder | v1.11.1 with ruleset v2.0.18 for the current replication. Historical runs used the v0.54.0 released binary (v0.53.1 for the frozen suite C first score), remote ruleset v1.48.0 pinned with `--ruleset-version` (checksum recorded in every `score.md`) | all five |
| sonar-cryptography | 1.7.0, headless in the pinned CBOMkit-action v2.3.0 container, no SonarQube server | Go, Java, Python. It has no JavaScript or Rust support |
| cdxgen | 13.6.0: `evinse` (golem) for Go, `evinse` (rusi) for Rust, `cbom` for the rest | all five. For Python and Java it inventories libraries, not algorithm use in source, so it scores 0 there |

Each tool is configured for its best fair run. [METHODOLOGY.md](METHODOLOGY.md#competitor-configuration) gives every command line and why it was chosen.

## Results

See [the v1 result tables](results/crypto-finder/v1.11.1-v2.0.18/README.md) for the replication. The breakdowns below describe the frozen measurements.

All counts are TP / FP / FN at operation level unless a row says otherwise. Each number comes from a committed `score.md`.

### Suite A: library coverage

| Tool | Languages | TP / FP / FN | P / R, operation | P / R, object | Target cells passed, object level |
|---|---|---|---|---|---|
| crypto-finder | 5 | 1,413 / 9 / 3 | 0.994 / 0.998 | 0.991 / 0.998 | 28 of 30 |
| sonar-cryptography | 3 | 150 / 43 / 696 | 0.777 / 0.177 | 0.728 / 0.197 | 0 of 20 |
| cdxgen | 5 | 112 / 77 / 1,304 | 0.593 / 0.079 | 0.560 / 0.097 | 0 of 30 |

- crypto-finder fails two cells, Python protocol and Rust protocol. Both fail on precision: it reports a TLS configuration setter as a protocol of its own.
- The main difference is coverage. crypto-finder finds 954 of 955 algorithm assets. sonar-cryptography finds 24% in its three languages, cdxgen 6%.

Details: [results/README.md](results/README.md), with [known gaps](results/README.md#known-gaps) and the [history of pinned runs](results/README.md#history-of-pinned-runs).

### Suite B: transitive reachability

| Tool | Pairs correct | Reachable P / R | Unreachable assets called reachable | Dependency crypto detected |
|---|---|---|---|---|
| crypto-finder | 45 of 45 | 1.000 / 1.000 | 0 of 52 | 104 / 0 / 0 |
| sonar-cryptography | no reachability reported | n/a | n/a | 0 of 52 assets (Go, Python, Java) |
| cdxgen | no reachability reported | n/a | n/a | 16 of 84 assets, JavaScript only, the same in both variants |

- crypto-finder also names the right dependency depth and distance on all 104 assets.
- sonar-cryptography and cdxgen report no reachability for crypto assets, so they are shown as having none, not as scoring zero. Both ran on the first 35 pairs, before the handler and callback scenarios were added.

Details: [results/suite-b.md](results/suite-b.md).

### Suite C: real repositories

**`files` scope (headline): 142 files, 214 assets**

| Tool | TP / FP / FN | P / R, operation | P / R, object |
|---|---|---|---|
| crypto-finder, first score | 108 / 8 / 106 | 0.931 / 0.505 | 0.924 / 0.485 |
| crypto-finder `--include-tests`, later run | 184 / 14 / 30 | 0.929 / 0.860 | 0.925 / 0.860 |
| sonar-cryptography, 3 languages (125 assets) | 28 / 0 / 97 | 1.000 / 0.224 | 1.000 / 0.228 |
| cdxgen | 18 / 33 / 196 | 0.353 / 0.084 | 0.353 / 0.090 |

**`pool` scope: whole repositories, 993 adjudicated assets, recall relative to the pool**

| Tool | TP / FP / FN | P / R, operation | P / R, object | Assets only this tool found |
|---|---|---|---|---|
| crypto-finder, first score | 444 / 24 / 549 | 0.949 / 0.447 | 0.944 / 0.435 | 284 |
| crypto-finder `--include-tests`, later run | 880 / 45 / 113 | 0.951 / 0.886 | 0.949 / 0.896 | 649, with the later run in place of the first score |
| sonar-cryptography, 3 languages (590 assets) | 169 / 3 / 421 | 0.983 / 0.286 | 0.983 / 0.300 | 71, all in Go test files; 0 against the later run |
| cdxgen | 76 / 689 / 917 | 0.099 / 0.077 | 0.098 / 0.081 | 9 |

**The first score and the later run.** The first score is the result. It used the tool versions frozen before any tool ran on suite C, and it is published as is ([first score freeze](METHODOLOGY.md#first-score-freeze)). crypto-finder's recorded configuration kept its default, which leaves test sources out, while the other tools were configured to scan tests. Test files hold 90 of its 106 `files` misses and 436 of its 549 pool misses. The `--include-tests` run changed only that flag, after the first score was seen, so it is a separate, dated run. Outside test paths its findings are identical to the first score.

Details: [results/suite-c.md](results/suite-c.md), with every miss grouped by cause and the [assets only one tool found](results/suite-c-pool-unique/README.md).

### Suite E: an agent with and without the inventory

The [v1.11.1 replication](results/agents/suite-e-v1.md) covers 900 sessions on ten public repositories and 30 dependency fixtures. On the host, adding the inventory to code raised pooled repository recall from 74.1% to 86.3%. The largest gain was on the public-key audit. On the narrower question about quantum-vulnerable public-key uses, the code-only arm found 125/141 and the combined arm found 121/141.

Median host time per repository question fell from 16.7 to 13.2 seconds with the inventory already available. The ten scans took 458 seconds in total. The [separate container results](results/agents/suite-e-v1.md#ten-public-repositories) give the agent more shell access. The pool favours the inventory, and model agreement limits what can be inferred about claim precision.

#### Cryptography in real dependencies

The [real dependency experiment](results/agents/suite-e-real.md) uses nine applications, a question about reachability and 267 labelled dependency sites. Five repetitions per application and arm give 135 sessions. With code, inventory and both, respectively, recall requiring an **exact location and correct verdict** was 49.3% / 20.9% / 36.3%. The [scan log](results/agents/suite-e-real/inventory-v1.11.1-v2.0.18-hybrid/README.md) lists two missing target ecosystems and one memory kill. These cases stay in the results.

The [follow-up investigation](results/agents/suite-e-real-diagnosis.md) traces the original 169 lost matches to individual sites. It compares two inventory tools on the same nine snapshots, then repeats the comparison on recovered inventories for Memos, rclone and Conductor. See the [replay instructions](results/agents/suite-e-real/2026-12-31-dependency-follow-up/README.md) to verify the scores without running an agent.

The [Go transitive dependency audit](results/agents/suite-e-real/2026-12-31-dependency-follow-up/transitive/) traces 72 labelled sites across five builds. It checks the source behind a reported certificate path and a disabled branch, and separates reachable uses from sites ruled out.

#### First run sets, 2026-12-21

The same agent (Claude Code 2.1.352, `claude-sonnet-5-5`) answers three post-quantum questions on the 10 suite C repositories and one reachability question on the 30 suite B fixtures, in three arms: the code alone, the crypto-finder inventory alone, and both. 540 runs, scored on 2026-12-21.

| | Code only | Inventory only | Inventory and code |
|---|---|---|---|
| Real repositories, found (pooled recall) | 0.770 | 0.808 | 0.832 |
| Real repositories, right (claim precision) | 0.949 | 0.974 | 0.955 |
| Real repositories, cost per question, median | USD 0.045 | USD 0.024 | USD 0.034 |
| Real repositories, seconds per question, median, without the scan | 15.1 | 10.5 | 12.8 |
| Dependencies, found | 0.864 | 1.000 | 0.992 |
| Dependencies, pairs right | 36 / 45 | 45 / 45 | 45 / 45 |

In this earlier experiment, the agent answered faster at a lower estimated cost with the prepared inventory, which supplied exact source lines. On the dependency fixtures the code-only agent names the same cryptography and the same reachability almost every time (43 of 45 pairs, and 45 of 45 in a second run set with a free shell), and often gives the wrong line. On real repositories the gain in found crypto is a few points and comes from one repository; over the other nine the code-only agent finds more. The page says what else limits the result: pool recall favours the inventory, the judge of claim precision is weak, most shell calls of the code arms were refused in the first run set, and the dependency fixtures are an upper bound. [results/agents/suite-e.md](results/agents/suite-e.md) has every table and the comparison of method with Snyk's Evo CBOM benchmark.

## How scoring works

| Rule | In short |
|---|---|
| Ground truth | Two annotators label each entry independently from the code and the [annotation guide](docs/annotation-guide.md). Every disagreement is resolved by reading the code against the guide, and the resolution is recorded. |
| Strict matching | A finding matches an asset with the same origin, component, file and asset type, on overlapping lines (`LINE_TOLERANCE = 0`), one to one. In suite A, an algorithm asset also matches on its anchors: the call that names its algorithm for the same object. |
| Operation and object view | The operation level counts every annotated operation and is the primary view. The object level counts each crypto object (for example, a key and everything done with it) once, so a tool that reports an object once, where it is created, is not penalized for its granularity. |
| Attribution | A match is attributed when it also names the right algorithm and parameters. |
| Targets, suite A only | Pre-registered on 2026-11-05: precision >= 0.90 and recall >= 0.85 in every language × asset type cell, per language and per asset type. Suite C has no targets. |
| Change log | Rules were fixed before results were published. Every later change is dated, applied to every tool alike, and followed by a re-score of every tool from its stored predictions ([change log](METHODOLOGY.md#change-log)). |

Full rules: [METHODOLOGY.md](METHODOLOGY.md).

## Known limitations

- **Who publishes it.** The benchmark is published by SCANOSS, the maker of crypto-finder. The pre-registered rules, independent annotation, first-score freeze and published misses exist so that a reader can check every number without trusting the publisher. Outside cases are [welcome](#contributing) and are accepted blind, before any tool runs on them.
- **Annotators are agents.** Each entry is annotated by two independent agents and adjudicated. There is no human annotator.
- **Suite A library list.** The Java candidates include the libraries crypto-finder's knowledge base names, because Maven Central search missed several. The list can favor libraries the tool already covers ([METHODOLOGY.md](METHODOLOGY.md#suite-a-library-list)).
- **Suite B fixtures are small and uniform** by intent, and the fixture author saw crypto-finder's output on early Go and Python fixtures. No fixture was changed to fit a result.
- **The suite C sample is small.** One repository can dominate a row, and the two Java repositories hold only 3 `files` assets between them.
- **Pool recall overstates true recall.** It cannot see assets no source found, and it favors the tools that built the pool. The annotators list 25 known assets that no pool item covers ([annotation log](docs/annotation-log.md#known-misses-of-the-pool)).
- **A project's own crypto code is out of crypto-finder's reach.** It detects calls into crypto libraries and standard modules, not an algorithm written in the project itself, such as yt-dlp's pure-Python AES.
- **Reachability on real repositories is not scored yet.** Suite C reachability is phase 2. Suite B scores reachability on controlled pairs.
- **Competitors ran once.** Their scores come from their stored predictions, re-scored against the current ground truth.
- **Hold-out.** This repository holds only the `dev` split. A hold-out set with the same layout lives outside it and is passed with `--overlay DIR`.

## Reproduce

Requires Go (see `go.mod`) and `git`.

### Re-score the published predictions

No tool or key is needed to check a published score.

```sh
go run ./cmd/cbench validate          # check the manifest and every ground-truth file
go run ./cmd/cbench score --tool crypto-finder \
  --predictions results/crypto-finder/v1.11.1-v2.0.18/suite-a/predictions
go run ./scripts/scoreboard               # v1 library tables
go run ./scripts/scoreboard -historical   # original language pilots
```

Every `results/<tool>/<run>/score.md` is the output of `cbench score` on the predictions committed next to it.

### Run a tool yourself

1. **Fetch** the suite C repositories at their pinned commits, if you need them: `go run ./cmd/cbench fetch` clones each into `work/corpus/<id>`.
2. **Run** the tool on an entry.
3. **Adapt** its output into a prediction file with `cbench adapt`.
4. **Score** the predictions with `cbench score`.

**crypto-finder.** New runs use the released v1.11.1 binary and ruleset v2.0.18. The runners check the version, ruleset and checksum. Use `scripts/run-crypto-finder-v1.sh CF_BIN WORK [A|B|C|all]` with an external work directory to reproduce the scanner measurements. It needs Bash, jq, Python 3 and the language toolchains. The raw scans go to `WORK/scan/` and the normalized results to `WORK/publish/`. The B fixtures use the production hybrid mode. The service receives pinned dependencies and application call sites, and the CLI uses an initially empty shared cache for local fallback. Only use this mode with inputs you may submit to the service. On shared Linux hosts, `CBENCH_MIN_AVAILABLE_MIB=20480` enables the optional admission check before each scan. The [resource limits](METHODOLOGY.md#scanner-runs) for the published runs apply to the scanner process tree. On Linux with a user systemd instance, run the script like this.

```sh
GOMAXPROCS=2 systemd-run --user --scope -p MemoryMax=12G -p MemorySwapMax=0 -p CPUQuota=200% \
  scripts/run-crypto-finder-v1.sh "$CF_BIN" "$WORK" all
```

Its detection rules are served remotely, so a scan needs a SCANOSS API key in the `SCANOSS_API_KEY` environment variable. Do not commit a key to this repository. Pin the ruleset with `--ruleset-version`. From v0.54.0, crypto-finder downloads the ruleset from `/v3/cryptography/rulesets` as a bundle with a signed lease, so the key needs access to that endpoint. The interim report still records the ruleset checksum, the same for every key, so a run can be checked against the published one.

```sh
crypto-finder scan --ruleset-version v2.0.18 --include-tests --export-callgraph-project-reachability \
  --export-callgraph work/ID.callgraph.json --output work/ID.interim.json fixtures/go/stdlib
go run ./cmd/cbench adapt crypto-finder --entry ID --input work/ID.interim.json \
  --callgraph work/ID.callgraph.json --out predictions/crypto-finder/ID.json
go run ./cmd/cbench score --tool crypto-finder --predictions predictions
```

- `--include-tests` is the current configuration. The suite C first score ran without it, and suites A and B have no test files.
- Reachability comes only from the call graph export. Leave out `--callgraph` only for a run without reachability.
- Suite B entries are real dependency graphs, built with each package manager first: `scripts/run-crypto-finder-suite-b.sh CF_BIN PREDICTIONS_DIR LANG...` builds, scans and adapts every pair. It needs the Go, Python, Node.js and Cargo toolchains, a JDK 21 with Maven, and network access for the first build ([fixtures/README-suite-b.md](fixtures/README-suite-b.md)).
- Field mappings: [internal/adapter/cryptofinder/README.md](internal/adapter/cryptofinder/README.md).

**cdxgen and sonar-cryptography.** Any CycloneDX 1.6 or 1.7 CBOM with `evidence.occurrences` goes through the generic adapter ([internal/adapter/cbom/README.md](internal/adapter/cbom/README.md)):

```sh
go run ./cmd/cbench adapt cbom --tool NAME --tool-version V --entry ID --input bom.json \
  --out predictions/NAME/ID.json [--source-root DIR] [--cdxgen]
```

| Tool | Runner | Needs |
|---|---|---|
| cdxgen 13.6.0 | `scripts/run-cdxgen.sh ENTRY_DIR OUT`, then adapt with `--cdxgen --source-root "$(realpath ENTRY_DIR)"` | Node.js (`npm exec`) or `CDXGEN_BIN` |
| sonar-cryptography 1.7.0 | `scripts/run-sonar-cryptography.sh ENTRY_DIR OUT` | Docker only. Build a Java entry first (`mvn package dependency:copy-dependencies`) |

Both scripts refuse any other tool version and write the commands they ran to `OUT.command`.

For the Sonatype Guide CBOM preview, follow the [comparison protocol](docs/sonatype.md). The runner records the executable hash. See the [December 2026 results](results/sonatype-comparison/README.md).

### Run the agent suite

Suite E compares the same agent with and without an inventory. The [replication protocol](METHODOLOGY.md#agent-replication) fixes the questions, the two run sets and how to review the claims. Use a new run ID and a work directory outside this repository so agents cannot read the answer key.

The script uses the published `results/agents/suite-e/inventory-v1.11.1-v2.0.18/` by default. To measure a fresh service response, pass `--inventory "$WORK/fresh"` to both the runner and the scorer with a fresh work directory. Only scanning needs a SCANOSS key. To reproduce the shared cache order, run the scanner suites first in the same `WORK`. See the [limits and toolchains](#run-a-tool-yourself) above. Keep the unversioned `inventory/` with the original measurements.

```sh
MODEL=claude-sonnet-5-5
RUN="results/agents/suite-e/$RUN_ID"
scripts/run-agent-suite-e.sh "$CF_BIN" "$WORK" "$RUN_ID" "$MODEL" \
  --parallel 2 --stop-at-usage five_hour=0.80,seven_day=0.92
"$WORK/bin/cbench" agent-judge --run "$RUN" --corpus "$WORK/corpus" --model "$MODEL" --parallel 2
# Record the blind agreement sample before scoring.
"$WORK/bin/cbench" agent-score --require-complete --run "$RUN" --corpus "$WORK/corpus"
```

- Run again with the same arguments to finish an interrupted collection. The runner verifies the inventory and timing digests before resuming. Each run stores its command, answer, transcript, usage and tool counts.
- Before redacting, use `python3 scripts/check-agent-results.py "$RUN"`. This [read-only audit](scripts/check-agent-results.py) flags a missing result, a second result after an answer, or a difference between the result and `answer.md`. Inspect flagged sessions and disclose any effect. The audit never selects a different answer or changes a score.
- Inspect the transcripts for paths and credentials before publication. `scripts/redact-agent-transcripts.py RUN` checks the public copies. Use `--write` on new copies only.
- The host set has 540 runs. For the 360 free-shell runs, build the image from `docker/suite-e-agent` and add `--container cbench-suite-e-agent:2.1.352 --arm A,C` to the runner with a second run ID. Judge and score that directory separately.
- After scoring, `python3 scripts/suite-e-inventory-view.py "$RUN"` splits the exact matches by site coverage. `python3 scripts/suite-e-location-view.py "$RUN"` counts matches when the line requirement is relaxed. Both read the archived files without changing them.
- For a [blind review](scripts/suite-e-review/README.md), export the balanced sample with `go run ./scripts/suite-e-review -run "$RUN"`. A separate copy can be reviewed and compared without changing the published scores.
- `--require-complete` checks that every planned session is present once with consistent versions, permissions and pricing. A timed-out answer still counts. Omit this option for a partial diagnostic.

### cbench commands

| Command | Does |
|---|---|
| `cbench validate [--overlay DIR]` | Checks the manifest and every ground-truth file. Exits non-zero on any error. |
| `cbench fetch [--only ID] [--dest DIR]` | Clones every URL entry at its pinned commit into `work/corpus/<id>`. Safe to rerun. |
| `cbench frame (--entry ID \| --dir DIR --language L --commit SHA) [--sample \| --grep]` | Prints a suite C checkout's crypto signal files, the seeded `files` sample, or the `pool` grep candidates. |
| `cbench adapt crypto-finder\|cbom ...` | Converts one tool run into a prediction file. |
| `cbench score --tool NAME [--predictions DIR] [--format json] [--out FILE]` | Validates the benchmark, then scores the predictions. |
| `cbench unique --run LABEL=DIR/TOOL --run ... [--out FILE]` | Counts, per run, the `pool` assets it matched and those no other compared run matched. |
| `cbench agent-inventory --entry ID --input INTERIM [--callgraph FILE] --out FILE` | Suite E: turns one crypto-finder scan into the inventory file an agent arm reads, without rule ids. |
| `cbench agent-additions --language L --deps DIR --inventory FILE --answer FILE` | Check an answer for missing source files, conflicting dependency names or mismatched versions. Propose additional calls with literal evidence in the versioned sources. The original answer stays intact. See the [example](results/agents/suite-e-real/2026-12-31-dependency-follow-up/README.md#adding-evidence-after-independent-search). |
| `cbench agent-mcp --inventory FILE` | Suite E: serves one inventory file, read-only, over the Model Context Protocol on standard input and output. |
| `cbench agent-run --out RUN_DIR --model MODEL --corpus DIR --deps DIR --inventory DIR [--stop-at-usage ...]` | Suite E: runs every entry, question, arm and repetition as a fresh agent session. Skips finished runs, so it is safe to rerun. |
| `cbench dep-key --dir DIR [--main PACKAGE] [--out FILE] [--calls FILE]` | Suite E: lists the crypto calls in a Go program's dependencies and whether the program reaches them, with the Go type checker and no tool under test. |
| `cbench dep-key --dir DIR --function-literals` | Audit callbacks using the innermost function. The frozen key uses the default declaration-level analysis. |
| `cbench real-score --require-complete --run DIR --deps DIR --inventory DIR` | Suite E: scores a run set of the real-dependencies track against its key and writes `runs.jsonl` and `score.md`. |
| `cbench real-score --follow-up SET --run DIR --deps DIR --inventory DIR` | Verify and score the matched control or coverage runs. Choose `control` or `coverage` and use the `go-` or `java-` prefix for the separate recovery checks. |
| `cbench real-score --inventory-entry ID --deps DIR --inventory DIR` | Measure the evidence available in one inventory without agent answers. |
| `cbench real-score` with `--diagnose`, `--unlocated`, `--component-check` or `--supplement-check` | Add one flag to a scoring command with an inventory for read-only TSV output. The component check reports file-name collisions with missing dependencies and explicit version mismatches. The addition check requires a control follow-up. |
| `cbench agent-proxy --allow HOST:PORT` | Suite E: the one way out of the network that `agent-run --container IMAGE` puts its agents in. |
| `cbench agent-judge --run RUN_DIR --corpus DIR --model MODEL` | Suite E: adjudicates the claims the ground truth cannot decide and draws the agreement samples. |
| `cbench agent-score --run RUN_DIR --corpus DIR` | Suite E: scores every run and writes `runs.jsonl`, `items.tsv` and `score.md`. |

## Repository layout

```
corpus/manifest.yaml              every corpus entry: id, language, suite, split, url+sha or path
corpus/libraries.yaml             the frozen suite A library list
corpus/suite-c.yaml               every suite C candidate examined and its outcome
corpus/suite-e.yaml               the frozen suite E protocol: system prompt, questions, arms, entries
corpus/suite-e-real.yaml          the protocol for nine applications and their dependencies
corpus/suite-e-pricing.yaml       the model price table suite E costs are computed from
groundtruth/<suite>/<entry>.yaml  annotated crypto assets for one entry
groundtruth/E/<entry>.yaml        suite E labels on suite C assets (safe or unsafe hash use, flagged or allowed key)
fixtures/<language>/...           in-repo programs for suites A and B
cmd/cbench                        the CLI
internal/score                    the matching rules and metrics
internal/adapter/<tool>           converters from each tool's output to predictions
internal/realscore                real dependency keys, source checks, matching and reporting
internal/inventory                suite E: the normalized inventory and its read-only tool
internal/agentrun, agentscore     suite E: the agent runner, the answer key, scoring and adjudication
results/<tool>/<run>/             published predictions, score reports and run records
results/agents/suite-e-real/      the real dependency scans, sessions and scores
results/agents/suite-e/           suite E: the inventories and, per run set, every transcript, answer and score
docs/                             annotation guide, annotation log, strict-matching record
METHODOLOGY.md                    how ground truth is made and how tools are scored
scripts/                          tool runners, the scoreboard and check-public.sh
```

## Contributing

Found code where a crypto inventory tool, any tool, finds too little, finds too much or names the wrong algorithm? [Propose a case](https://github.com/scanoss/crypto-benchmark/issues/new?template=propose-case.yml) with a snippet and the crypto you expect, or [report a ground-truth error](https://github.com/scanoss/crypto-benchmark/issues/new?template=ground-truth-error.yml). You need no tool and no API key. Accepted cases join the existing suites in the next version of the benchmark, and published versions never change. No case is accepted or rejected because of what a tool finds on it. [CONTRIBUTING.md](CONTRIBUTING.md) has the how-to, and [METHODOLOGY.md](METHODOLOGY.md#versions-and-contributions) the rules.

## License

- Code (`cmd/`, `internal/`, `fixtures/`, scripts and workflows): [Apache License 2.0](LICENSE).
- Data (the corpus manifest, ground truth, methodology and published results): [CC BY 4.0](LICENSE-DATA).
- Repositories fetched by `cbench fetch` keep their own licenses and are never redistributed here.
