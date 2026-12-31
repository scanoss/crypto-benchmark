# Where the Java scan used memory

These two probes came after the [release and early-budget failures](../README.md) and before the changes to the mining index, graph loader and stitcher. Both used the same 298 cached graphs, hybrid service, two CPUs, a 12 GiB cap and no swap. Both stopped with exit 137 and one recorded memory kill. They forced garbage collection to collect profiles. Do not compare their timings to normal scans.

| Probe | Stage | Live Go heap (MiB) |
|---|---|---:|
| [Load](load/heap.tsv) | Before loading dependency graphs | 1,428 |
| Load | Before stitching | 5,647 |
| [Stitch](stitch/heap.tsv) | Before loading dependency graphs | 1,428 |
| Stitch | Before stitching | 5,647 |
| Stitch | Before adjacency construction | 6,124 |
| Stitch | After adjacency construction, before narrowing | 8,562 |
| Stitch | Before selector processing | 8,429 |

The heap sample at `narrow` attributed about 1.75 GiB to `appendAdjacencyEdges(nameOnly, caller, nodes, e)` in `applyImmediateEdgePolicy`. The [engine change](https://github.com/scanoss/reach/pull/247) shares repeated Java candidate lists in that traversal. Heap samples are estimates and exclude the Gradle process, file cache and other non-Go allocations.

## Reproduction

Use clean sources of [crypto-finder](https://github.com/scanoss/crypto-finder/commit/4353df60e6bd3758acc7e0266a226f404ca58d4d) at `4353df60` and [reach](https://github.com/scanoss/reach/commit/b99f540ce46e922df75f97a1dd89f8862b6aea54) at `v0.88.0`. With Go 1.26.0, Git and Python 3, from this directory run the following for each probe. `WORK` is a fresh external directory. The [build script](build.sh) reconstructs the measured Go source overlays under it, leaving the checkouts untouched. The binaries have the same diagnostic version string and different checksums.

```sh
./build.sh load "$CLI_SRC" "$REACH_SRC" "$WORK/load" "$WORK/cli-load"
./build.sh stitch "$CLI_SRC" "$REACH_SRC" "$WORK/stitch" "$WORK/cli-stitch"
```

For each binary, follow the [warm preparation](../conductor/README.md#how-to-reproduce-the-attempts) in its own directory. Use the Docker commands for [load](load/commands/java-r-conductor.txt) or [stitch](stitch/commands/java-r-conductor.txt). These use `--verbose`. Keep the progress log and raw profile files outside the repository. Each `heap.tsv` records the `PROFILE` lines, in order, from that probe. The values come from the Go runtime's `HeapAlloc`, `Sys` and `HeapReleased` counters just after writing the profile. For the stitch probe, inspect the allocation sites with the command below. `RAW` is this attempt's `WORK/scan-real/<scan-set>`.

```sh
go tool pprof -list='graphfrag.applyImmediateEdgePolicy' "$RAW/java-r-conductor/out/stitch-narrow.pprof"
```

For source lines 1,354 and 1,385, read the instrumented copy of `graphfrag/stitch.go` under `WORK/stitch/engine`. A listing displayed against the original file can put the allocation on an unrelated line. The point at which a later run reaches the limit may vary.
