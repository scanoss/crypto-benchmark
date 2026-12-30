# Suite E dependency inventories from the production service and local fallback

On 2026-12-30 the [published release](https://github.com/scanoss/crypto-finder/releases/tag/v1.11.1) reported 10,072 findings across the nine scan attempts. **Six projects returned data for the ecosystem being evaluated.** Two other scans succeeded only for secondary ecosystems. One process was killed by its memory limit. All nine are included in [the agent experiment](../2026-12-22-claude-sonnet-5-5-container/README.md).

The [protocol change](https://github.com/scanoss/crypto-benchmark/commit/bef8d0f8881b50cfab28c4fd6ee86e27e0ac1499) preceded the hybrid scans and the first score. Each scan used the default service with local fallback, a shared initially empty cache, a two-hour timeout, a hard 12 GiB memory limit with no swap and up to two CPU cores. The 8192 MiB flag sets the fallback budget. The hard limit covers the entire scanner process tree, including Gradle where applicable. Keep this series separate from the [incomplete offline trial](../capacity-v1.11.1-v2.0.18-offline/).

## What the service answered

Counts cover **all ecosystems with completed dependency resolution** in each application. They exclude entire ecosystems the CLI skipped. An answer can have unknown reachability or no findings. The API answered 1,354 of 1,645 reported dependency instances (82.3%). Local analysis supplied 192 more (11.7%) and 99 were unanswered (6.0%). This is a share of reported instances. It cannot measure coverage of every dependency in the nine applications.

| Application | API | Local | No answer | Ecosystems omitted | New cache entries | Scan seconds | Peak GiB |
|---|---:|---:|---:|---|---:|---:|---:|
| Open Code Review | 95 | 0 | 0 | — | 0 | 25 | 0.68 |
| Strix | 242 | 2 | 5 | — | 25 | 184 | 5.12 |
| Halo | 99 | 128 | 21 | — | 158 | 300 | 9.07 |
| MoneyPrinterTurbo | 102 | 21 | 2 | Rust | 49 | 175 | 3.63 |
| Memos | 175 | 0 | 32 | **Go** | 0 | 36 | 1.05 |
| rclone | 12 | 0 | 0 | **Go** | 0 | 38 | 1.32 |
| Gitea | 181 | 40 | 18 | — | 98 | 685 | 9.94 |
| Prometheus | 448 | 1 | 21 | — | 99 | 980 | 12.00 |
| Conductor | n/a | n/a | n/a | Killed before dependency resolution | 0 | 56 elapsed | 12.00 |

- The CLI reported `dependency_resolution_failed` for Rust in MoneyPrinterTurbo, whose key covers Python, and for Go in both Memos and rclone. Memos returned only Node data and rclone only Python data. The structured events do not identify the underlying error. A successful process exit by itself was insufficient to detect those omissions.
- Conductor used 585 seconds for Gradle preparation. The timed scan was killed during detection, before a dependency event. It exited 137 and the cgroup counted one OOM kill. Its file is the [pre-registered empty inventory](../../../../METHODOLOGY.md#suite-e-real-dependencies). Halo needed 33 seconds for Gradle preparation. The nine attempts took 2,479 scan seconds in total, plus 618 seconds of Gradle preparation. Host admission waits are excluded.
- Local answer counts do not measure local work. For a missing graph the CLI can also analyze ancestors and paths blocked by that graph. Prometheus illustrates the difference between one answer attributed to fallback and 99 new cache entries. The API can change after the measurement. Cold build inputs, cache order and the shared machine also affect time.

## Evidence

[Scan counters](scans.tsv) report seconds and cgroup peak bytes, including charged file cache. The kernel can record a transient peak just above the limit. [Cache counts](cache.tsv) track the cumulative number of `findings.json.gz` records in the shared cache after each attempt. The counts were checked independently against the write times of the 429 corresponding graph files. [Per-project counters](dependencies/) are an allowlisted projection of the terminal dependency event, extracted with [hybrid-stats.jq](../../../../scripts/hybrid-stats.jq). A missing or inconsistent event has no coverage denominator.

[Commands](commands/) use `CF` for the executable, `WORK` for the external working tree and `ROOT` for the benchmark checkout. The Java commands replace Docker's generated IDs with `NETWORK_ID` and `PROXY_ID`. See the [runner](../../../../scripts/scan-suite-e-real.sh) for preparation, the proxy and cleanup. Digests for the [binary](binary.sha256) and [agent inventories](inventories.sha256), [version output](version) and [Java image ID](image) accompany the results. To check the nine public files, run `sha256sum --check inventories.sha256` in this directory.
