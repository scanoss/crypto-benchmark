# Go dependency work on repeated scans

The [first Memos and rclone attempts](../README.md#go-recovery-in-a-local-build) shared a local graph cache. The Memos scan started empty. The rclone scan started with 144 entries. The CLI spent 1,192 of 1,208 seconds on dependencies for [Memos](../patched/dependencies/go-r-memos.json) and 1,000 of 1,021 seconds for [rclone](../patched/dependencies/go-r-rclone.json). This phase includes fetching data, local analysis and graph processing.

## Size of the first cache

The two versions implicated by the [service probes](../go-probes/README.md) produced the two largest [local graphs](graph-sizes.tsv). Their JSON occupied 2,745,860,871 of 6,601,255,714 bytes (41.6%). The 378 graph files together occupied 415,916,226 bytes in gzip format. These are local files in the client cache. Neither their size on the server nor the cause of the remote read failure can be inferred from these measurements.

Run `python3 graph-sizes.py "$WORK/fixed/mined" >graph-sizes.tsv` after both first scans. The [script](graph-sizes.py) counts bytes as it decompresses each file and publishes module coordinates and sizes only. It also checks for duplicate package versions. File sizes exclude findings, annotations and filesystem metadata.

## Repeat checks

Each pass used the [same public revisions](../../../../../../corpus/suite-e-real.yaml), v2.0.18 rules and the hybrid service. The [timing protocol](../../../../../../METHODOLOGY.md#warm-go-graph-cache-check) keeps each scanner at two CPUs, 12 GiB and zero swap. The initial runs used CLI `4353df60`. The same-build pass reused that executable. The updated pass used `36b6bf09`. Both clients use reach v0.88.0.

| Project | Build | Cache entries | Exit | Total seconds | Dependency seconds | Peak GiB | Same inventory |
|---|---|---:|---|---:|---:|---:|---|
| Memos | [Initial](../patched/build-command.txt) | [0 → 144](../patched/cache.tsv) | [Completed](../patched/scans.tsv) | 1,208 | [1,192.1](../patched/dependencies/go-r-memos.json) | 11.48 | [Base](../patched/go-r-memos.tsv) |
| Memos | [Same build](repeat/build-command.txt) | [378 → 378](repeat/cache.tsv) | [Completed](repeat/scans.tsv) | 89 | [71.7](repeat/dependencies/go-r-memos.json) | 8.31 | [Yes](repeat/go-r-memos.tsv) |
| Memos | [Updated CLI](latest/build-command.txt) | [378 → 378](latest/cache.tsv) | [Completed](latest/scans.tsv) | 75 | [57.5](latest/dependencies/go-r-memos.json) | 8.31 | [Yes](latest/go-r-memos.tsv) |
| rclone | [Initial](../patched/build-command.txt) | [144 → 378](../patched/cache.tsv) | [Completed](../patched/scans.tsv) | 1,021 | [1,000.2](../patched/dependencies/go-r-rclone.json) | 12.00 | [Base](../patched/go-r-rclone.tsv) |
| rclone | [Same build](repeat/build-command.txt) | [378 → 378](repeat/cache.tsv) | [Completed](repeat/scans.tsv) | 143 | [120.9](repeat/dependencies/go-r-rclone.json) | 10.50 | [Yes](repeat/go-r-rclone.tsv) |
| rclone | [Updated CLI](latest/build-command.txt) | [378 → 378](latest/cache.tsv) | [Completed](latest/scans.tsv) | 150 | [130.2](latest/dependencies/go-r-rclone.json) | 10.37 | [Yes](latest/go-r-rclone.tsv) |

The same executable completed both repeat scans in 232 seconds, down from 2,229 seconds for the initial pair (89.6% less elapsed time). Both digests matched byte for byte. The later CLI took 225 seconds in total and reproduced every finding. The two warm passes are single observations. They do not establish which binary is faster.

A match requires the same normalized inventory after changing only `tool.version` and the same per-site results. Cache size counts entries with a stored findings file, including those with no findings. Reusing the cache still requires processing graphs. Repeats may also benefit from the OS file cache, and the live service can change between attempts.

### Reproduction

Build each recorded commit as in the [initial attempts](../README.md#go-recovery-in-a-local-build). Copy `$WORK/fixed/mined` after the first two scans into both `$WORK/warm-repeat/mined` and `$WORK/warm-latest/mined`. Keep the two copies independent. Prepare empty `tmp/` and `out/` directories for each application. Run the [commands for the same binary](repeat/commands/) and then the [commands for the updated CLI](latest/commands/), Memos before rclone in both passes. Record both cache counts outside the timed section, and project the dependency phase with `jq -Rn -f scripts/hybrid-stats.jq <scan.log`.

To restore a normalized output, run `python3 ../restore.py repeat go-r-memos >"$WORK/go-r-memos.json"` from this directory. Use `latest` for the other build or `go-r-rclone` for rclone. The [restorer](../restore.py) checks the attempt's SHA-256 before writing the result.
