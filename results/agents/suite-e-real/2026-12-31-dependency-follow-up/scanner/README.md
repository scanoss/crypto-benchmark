# Scanner diagnostics on three missing ecosystems

These checks use the same public SHAs as the [first score](../../2026-12-22-claude-sonnet-5-5-container/README.md). The release checks were [registered separately](../../../../../METHODOLOGY.md#real-dependency-follow-up-on-2026-12-31). No scan here feeds the nine-application comparison. The two recovered Go inventories and the pinned Conductor export feed their own separately registered checks.

## Released client

The [v1.12.0 binary](release/version) was verified against its [checksum](release/binary.sha256). The ruleset was `v2.0.18` with SHA-256 `5b13bae0ec8fe34641f68a0dfdfba6d7e464f2006607d21513bbbcb6003ba9e4`. The [commands](release/commands/) use `--verbose` for the diagnostic message in place of the first score's `--progress`. Each attempt used the default hybrid service, an initially empty local fallback cache, two CPUs, a 12 GiB hard memory limit, no swap, an 8 GiB soft budget and a two-hour timeout.

| Application | Scan seconds | Exit | Findings, all ecosystems | Exact inventory sites in target |
|---|---:|---:|---:|---:|
| Memos | 37 | 0 | 111 | 0/25 |
| rclone | 37 | 0 | 209 | 0/36 |
| Conductor | 57 | 137 | 0 | 0/39 |

[Scan record](release/scans.tsv) · [Normalized inventories](release/inventories.sha256) · [Fallback cache](release/cache.tsv) · [Memos sites](release/go-r-memos-release.tsv) · [rclone sites](release/go-r-rclone-release.tsv) · [Conductor sites](release/java-r-conductor-release.tsv)

Memos returned dependency records only for npm. rclone returned dependency records only for Python. The [rclone inventory](release/go-r-rclone.json) includes a 35-character private key opening marker from a public test script. It contains no key bytes. The service returned a request-level `NO_INFO` with an error reading the dependency graphs for Go. In this client, a local retry required a per-package response. The absence of all package rows left nothing to retry. The [Go probes](go-probes/README.md) isolated the trigger. The verbose release runs emitted no structured progress counters. Missing counters do not imply zero answered pins.

Conductor spent a separate 578 seconds preparing its build. A cgroup memory kill then stopped the scan before dependency processing. Retain the failed scan in the denominator.

## Early heap budget on the release

A diagnostic retry used the prepared Conductor checkout and Gradle cache, a fresh fallback cache and the same release. The [wrapper change](early-limit/prepare.sh) applied `GOMEMLIMIT=8192MiB` before starting the process and logged garbage collections. [The scan](early-limit/scans.tsv) passed project analysis, wrote [298 cache entries](early-limit/cache.tsv), then hit the 12 GiB limit in the next phase after 1,535 seconds. The 298 structural graphs occupied about 4,789 MiB of uncompressed JSON. Their compressed files, decoded graphs and temporary conversion buffers have different memory costs.

## Go recovery in a local build

The [local v1.12.0 build](patched/version) at [4353df60](https://github.com/scanoss/crypto-finder/commit/4353df60e6bd3758acc7e0266a226f404ca58d4d) retries the requested pins locally when a hybrid request returns `NO_INFO` with no dependency rows. The live service still returned that status. The same ruleset, public application SHAs, two-CPU limit, 12 GiB hard cap and disabled swap were in force. The [commands](patched/commands/) use `--progress` as in the original comparison. Memos ran first on an empty local cache. rclone reused its entries.

| Entry | Go pins answered locally | Exact / sites | Exact with right verdict | Seconds | Peak GiB |
|---|---:|---:|---:|---:|---:|
| [Memos](patched/go-r-memos.tsv) | 144/151 | 18/25 | 14/25 | 1,208 | 11.48 |
| [rclone](patched/go-r-rclone.tsv) | 262/271 | 22/36 | 17/36 | 1,021 | 12.00 |
| Both | 406/422 | 40/61 | 31/61 | 2,229 | |

The scanner supplied eight unknown verdicts and one contrary verdict at the other nine exact sites. Both scans completed. rclone pressed against the cgroup limit, so this is not evidence that a smaller machine will handle either scan. A dependency can have an answer and zero relevant findings. The [progress counters](patched/dependencies/) include other ecosystems. Their 175 and 12 online answers came from Node and Python respectively. All locally answered pins were Go.

The local path answered both problematic versions of `google.golang.org/api`. The [Memos](patched/go-r-memos.json) and [rclone](patched/go-r-rclone.json) inventories each contain 15 records for that dependency. None of the 61 labelled sites belongs to it. This can be checked against the `module` field of the [Memos](../../../../../groundtruth/E/real/go-r-memos.json) and [rclone](../../../../../groundtruth/E/real/go-r-rclone.json) keys. A path can pass through that module on the way to a different library. All 40 recovered matches are in other modules.

These results demonstrate local recovery. They do not measure a server change or guarantee a faster scan. Local analysis took much longer than the two 37-second release attempts which returned no Go findings. The [isolated probes](go-probes/README.md) suggest that preserving healthy server responses could avoid rebuilding a large part of each graph.

[Scan record](patched/scans.tsv) · [Cache record](patched/cache.tsv) · [Normalized inventories](patched/inventories.sha256) · [Binary digest](patched/binary.sha256) · [Build command](patched/build-command.txt)

Build the recorded commit in a clean source checkout with Go 1.26.0 on Linux amd64. Set `CF` to an absolute path for the output and run the build command there. Prepare `WORK/real` as below. Start with a new `WORK/fixed/mined` and create `WORK/fixed/<entry>/{tmp,out}` before each attempt. Capture the combined output from each command in its private `scan.log`. The terminal progress event's `deps_answered_offline_list` and `deps_skipped_list` have 144 and 7 Go package URLs for Memos, 262 and 9 for rclone. Project the aggregate counters with `jq -Rn -f scripts/hybrid-stats.jq <scan.log`.

The [repeat checks](go-warm/README.md) start with all 378 local graphs from these first two scans. Their outputs never enter the agent inputs.

## Conductor memory tests

The [Conductor experiments](conductor/README.md) isolate the effect of the Gradle process and graph construction at the same memory limit. They use local source builds. Only the [pinned warm export](conductor/final-tagged/) feeds the [supplemental Conductor comparison](../java-recovery/control/score.md).

## Reproduction

Use separate fresh `WORK` directories for the attempts. Follow the [build and checkout steps](../../inventory-v1.11.1-v2.0.18-hybrid/README.md) with the recorded version. `ROOT` denotes this repository, `CF` the checked binary and `WORK/real` the prepared entries. Each command record uses placeholders for local paths and generated Docker IDs. The network and proxy commands return `NETWORK_ID` and `PROXY_ID`. Remove the disposable proxy and its network after the Java scan, as in [the runner](../../../../../scripts/scan-suite-e-real.sh). The [early budget commands](early-limit/commands/) reuse a copy of the same prepared Java application and build cache. Do not copy a credentials directory to a published result.

For each successful report, normalize the report and callgraph with `cbench agent-inventory`. A failed scan contributes an empty inventory under the same entry name, following the original runner. Measure scanner coverage without reading any agent answer.

```sh
"$WORK/cbench" agent-inventory --entry "$ENTRY" --input "$RAW/out/report.json" \
  --callgraph "$RAW/out/graph.json" --out "$INV/$ENTRY.json"
"$WORK/cbench" real-score --inventory-entry "$ENTRY" --deps "$WORK/real" --inventory "$INV"
```
