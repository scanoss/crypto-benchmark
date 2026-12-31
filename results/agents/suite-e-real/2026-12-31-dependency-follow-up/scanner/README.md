# Scanner diagnostics on three missing ecosystems

These checks use the same public SHAs as the [first score](../../2026-12-22-claude-sonnet-5-5-container/README.md). The release checks were [registered separately](../../../../../METHODOLOGY.md#real-dependency-follow-up-on-2026-12-31). None of these inventories was used in an agent session.

## Released client

The [v1.12.0 binary](release/version) was verified against its [checksum](release/binary.sha256). The ruleset was `v2.0.18` with SHA-256 `5b13bae0ec8fe34641f68a0dfdfba6d7e464f2006607d21513bbbcb6003ba9e4`. The [commands](release/commands/) use `--verbose` for the diagnostic message in place of the first score's `--progress`. Each attempt used the default hybrid service, an initially empty local fallback cache, two CPUs, a 12 GiB hard memory limit, no swap, an 8 GiB soft budget and a two-hour timeout.

| Application | Scan seconds | Exit | Findings, all ecosystems | Exact inventory sites in target |
|---|---:|---:|---:|---:|
| Memos | 37 | 0 | 111 | 0/25 |
| rclone | 37 | 0 | 209 | 0/36 |
| Conductor | 57 | 137 | 0 | 0/39 |

[Scan record](release/scans.tsv) · [Fallback cache](release/cache.tsv) · [Memos sites](release/go-r-memos-release.tsv) · [rclone sites](release/go-r-rclone-release.tsv) · [Conductor sites](release/java-r-conductor-release.tsv)

The two successful commands had results in other ecosystems. The service returned a request-level `NO_INFO` with an error reading the dependency graphs for Go. In this client, a local retry required a per-package response. The absence of all package rows left nothing to retry. The [Go probes](go-probes/README.md) isolated the trigger.

Conductor spent a separate 578 seconds preparing its build. A cgroup memory kill then stopped the scan before dependency processing. Retain the failed scan in the denominator.

## Early heap budget on the release

A diagnostic retry used the prepared Conductor checkout and Gradle cache, a fresh fallback cache and the same release. The [wrapper change](early-limit/prepare.sh) applied `GOMEMLIMIT=8192MiB` before starting the process and logged garbage collections. [The scan](early-limit/scans.tsv) passed project analysis, wrote [298 cache entries](early-limit/cache.tsv), then hit the 12 GiB limit in the next phase after 1,535 seconds. The 298 structural graphs occupied about 4,789 MiB of uncompressed JSON. Their compressed files, decoded graphs and temporary conversion buffers have different memory costs.

## Reproduction

Use separate fresh `WORK` directories for the attempts. Follow the [build and checkout steps](../../inventory-v1.11.1-v2.0.18-hybrid/README.md) with the recorded version. `ROOT` denotes this repository, `CF` the checked binary and `WORK/real` the prepared entries. Each command record uses placeholders for local paths and generated Docker IDs. The network and proxy commands return `NETWORK_ID` and `PROXY_ID`. Remove the disposable proxy and its network after the Java scan, as in [the runner](../../../../../scripts/scan-suite-e-real.sh). The [early budget commands](early-limit/commands/) reuse a copy of the same prepared Java application and build cache. Do not copy a credentials directory to a published result.

For each successful report, normalize the report and callgraph with `cbench agent-inventory`. A failed scan contributes an empty inventory under the same entry name, following the original runner. Measure scanner coverage without reading any agent answer.

```sh
"$WORK/cbench" agent-inventory --entry "$ENTRY" --input "$RAW/out/report.json" \
  --callgraph "$RAW/out/graph.json" --out "$INV/$ENTRY.json"
"$WORK/cbench" real-score --inventory-entry "$ENTRY" --deps "$WORK/real" --inventory "$INV"
```
