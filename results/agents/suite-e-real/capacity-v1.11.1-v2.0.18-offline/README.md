# Cold offline capacity trial, 2026-12-30

These four attempts predate the [hybrid run set](../2026-12-22-claude-sonnet-5-5-container/README.md). Each started with an empty dependency cache and used `--offline`. No inventory or cache from these attempts was used by an agent. The selected projects and the interrupted fourth scan make this an incomplete capacity trial. It cannot estimate a typical service latency or a speedup.

| Application | Scan time | Peak GiB | Status |
|---|---:|---:|---|
| Open Code Review | 442 s | 2.84 | Complete |
| Strix | 792 s | 5.15 | Complete |
| Halo | 600 s | 9.23 | Complete, plus 49 s of Gradle preparation |
| MoneyPrinterTurbo | 725 s elapsed | 9.89 | Interrupted when switching to the production protocol |

MoneyPrinterTurbo received an interrupt at 13:15:46 UTC. Its nonzero exit is an operator cancellation. There was no memory kill. Do not treat 725 seconds as a completed latency or `n/a` as zero findings. No fifth project started in this mode.

[Raw counters](scans.tsv) are cgroup peaks in bytes, including children and charged file cache. Each scan had at most 12 GiB of RAM, zero swap and two CPUs. [Commands](commands/) use `CF` for the published binary, `ROOT` for the benchmark checkout and `WORK` for the external working directory. The [runner at measurement time](https://github.com/scanoss/crypto-benchmark/blob/bf408ce8fd1d2648741ce18cf67a351f316372b2/scripts/scan-suite-e-real.sh) includes the build and execution details. The binary digest, release metadata and Java image ID are alongside this file.
