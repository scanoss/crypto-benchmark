# Go dependency work on repeated scans

The [first Memos and rclone attempts](../README.md#go-recovery-in-a-local-build) shared a local graph cache. The Memos scan started empty. The rclone scan started with 144 entries. The CLI spent 1,192 of 1,208 seconds on dependencies for [Memos](../patched/dependencies/go-r-memos.json) and 1,000 of 1,021 seconds for [rclone](../patched/dependencies/go-r-rclone.json). This phase includes fetching data, local analysis and graph processing.

## Size of the first cache

The two versions implicated by the [service probes](../go-probes/README.md) produced the two largest [local graphs](graph-sizes.tsv). Their JSON occupied 2,745,860,871 of 6,601,255,714 bytes (41.6%). The 378 graph files together occupied 415,916,226 bytes in gzip format. These are local files in the client cache. Neither their size on the server nor the cause of the remote read failure can be inferred from these measurements.

Run `python3 graph-sizes.py "$WORK/fixed/mined" >graph-sizes.tsv` after both first scans. The [script](graph-sizes.py) counts bytes as it decompresses each file and publishes module coordinates and sizes only. It also checks for duplicate package versions. File sizes exclude findings, annotations and filesystem metadata.
