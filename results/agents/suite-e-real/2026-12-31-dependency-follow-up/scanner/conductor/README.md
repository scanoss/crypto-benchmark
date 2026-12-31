# Conductor under a 12 GiB cap

These are follow-up engineering checks on one public application. Only the [pinned warm export](final-tagged/) supplies the separate [Conductor agent comparison](../../java-recovery/control/score.md). The first score and the nine-application follow-up keep the original empty inventory. The application SHA, ruleset v2.0.18, default hybrid mode, Gradle inputs, two-CPU allowance, 12 GiB cgroup limit, zero swap and 8 GiB soft budget are fixed. The service is live and can change. A successful export still has to be checked against the 39 labelled dependency sites.

## Attempts in time order

The cache column counts local graph entries before each run. Single-use refers to the JVM that exports the Gradle dependencies. The final column requires the site and verdict to match the key. Each scan has a separate [command and digest record](../README.md#reproduction).

| CLI | Engine | Cache | Single-use JVM | Outcome | Seconds | Exact | With verdict |
|---|---|---:|:---:|---|---:|---:|---:|
| v1.12.0 | v0.88.0 | 0 | No | [Killed](../release/scans.tsv) | 57 | [0/39](../release/java-r-conductor-release.tsv) | 0/39 |
| v1.12.0, early limit | v0.88.0 | 0 | No | [Killed](../early-limit/scans.tsv) | 1,535 | [0/39](../early-limit/java-r-conductor-release.tsv) | 0/39 |
| [5c606f57](warm/build-command.txt) | 051657ba | 298 | No | [Completed](warm/scans.tsv) | 271 | [23/39](warm/java-r-conductor.tsv) | 12/39 |
| [5c606f57](cold/build-command.txt) | 051657ba | 0 | No | [Killed](cold/scans.tsv) | 1,666 | [0/39](cold/java-r-conductor.tsv) | 0/39 |
| [5ad00db6](tagged/build-command.txt) | v0.88.0 | 298 | No | [Killed](tagged/scans.tsv) | 206 | [0/39](tagged/java-r-conductor.tsv) | 0/39 |
| [36b6bf09](single-cold/build-command.txt) | 051657ba | 0 | Yes | [Completed](single-cold/scans.tsv) | 1,572 | [23/39](single-cold/java-r-conductor.tsv) | 12/39 |
| [36b6bf09](final-tagged/build-command.txt) | v0.88.0 | 298 | Yes | [Completed](final-tagged/scans.tsv) | 268 | [23/39](final-tagged/java-r-conductor.tsv) | 12/39 |
| [36b6bf09](cli-cold/build-command.txt) | v0.88.0 | 0 | Yes | [Killed](cli-cold/scans.tsv) | 1,584 | [0/39](cli-cold/java-r-conductor.tsv) | 0/39 |
| [36b6bf09](combined/build-command.txt) | 5c886834 | 0 | Yes | [Completed](combined/scans.tsv) | 1,564 | [23/39](combined/java-r-conductor.tsv) | 12/39 |

The four successful exports each contained 3,539 findings. Removing only `tool.version` yielded identical normalized inventories. Their [site records](single-cold/java-r-conductor.tsv) matched byte for byte. Of 39 labelled sites, 12 had a matching verdict, 10 had an exact location with an unknown verdict and one had a contrary verdict. Ten sites had no overlapping record and six lacked a matching algorithm family.

Each successful run [reported](single-cold/dependencies/java-r-conductor.json) 816 online answers, 91 local answers and 99 unanswered dependencies across Java, Node and Python. These totals count response rows across ecosystems. The 298 files in the local graph cache also include graphs needed to analyse those dependencies. A count of cached files is a different measure.

The CLI at `5ad00db6` adds a test to `5c606f57` and has identical production code. With the released engine on warm input it ran out of memory. The later CLI at `36b6bf09` and that same released engine finished on warm input. The [earlier samples](tagged/memory.tsv) show a persistent Gradle JVM. In the [later samples](final-tagged/memory.tsv), the JVM exits before graph analysis. In a [cold attempt with that same binary](cli-cold/scans.tsv), the scanner filled the 298-entry cache and still ran out of memory after 1,584 seconds. Its [last observed JVM sample](cli-cold/memory.tsv) was 28 seconds after setup started. Releasing Gradle alone was insufficient for this cold run.

With that same CLI and the latest [engine patch](https://github.com/scanoss/reach/commit/5c88683492b5d056c44cbc90851e42fa30d75f3f), the [empty-cache attempt](combined/scans.tsv) finished in 1,564 seconds. The scanner populated 298 graphs, reported the same 3,539 findings and matched the other successful site tables byte for byte. The container used no swap and recorded no memory kills. Its reported cgroup peak was 12,884,975,616 bytes, 72 KiB above the nominal 12 GiB limit. It had effectively no headroom.

These are individual checks close to the limit. They cannot establish a minimum RAM requirement or guarantee that another run will succeed.

## What used the memory

The [release scan](../release/scans.tsv) died during detection after 57 seconds. Setting the Go memory budget from startup allowed the [same release](../early-limit/scans.tsv) to finish detection and populate the local cache. It still died after 1,535 seconds. The 298 graph files totalled about 4.7 GiB of JSON before decoding into Go values.

Two additional [heap probes](../profiles/README.md) reused those cached graphs with the released engine. Both used instrumented builds, and both reached the memory limit. A heap profile after adjacency construction attributed about 1.75 GiB of live allocations to edges for calls resolved only by name. That number is from a diagnostic with forced garbage collections. Its timing cannot be compared to the uninstrumented scans. The [engine change](https://github.com/scanoss/reach/pull/247) shares Java candidates for repeated method names and arities within each dependency scope.

The [CLI changes](https://github.com/scanoss/crypto-finder/pull/1033) apply the memory budget earlier, release the Java type index after mining and load the larger cached graphs first. During the first cold test with both changes a Gradle daemon was still using about 1.1 GiB of resident memory 27 minutes after launch. A further CLI change asks Gradle to finish its JVM after exporting the dependency list.

## How to reproduce the attempts

Use the [same prepared Java application](../README.md#reproduction), including the copied Gradle home from the initial release attempt. The original build preparation took 578 seconds. Reusing the prepared input is why the later rows have zero Gradle preparation seconds. The dependency list export during the scan is still timed. Cold and warm refer to the scanner's local graph cache only. Start with an empty `mined/` directory for cold scans. Give each warm attempt its own copy of the 298 entries from the early-budget run. Do not copy any results or logs into a new output directory.

Each directory contains the exact Docker commands with portable path placeholders, the binary checksum, the container image ID, counters, inventory digest and [site diagnostic](../README.md#reproduction). The memory peak includes the Gradle JVM and file cache. A cgroup can report a small overshoot. Check `oom_kills` and the exit code as well as the peak. An exit of 137 with a recorded memory kill produces an empty inventory and zero hits.

### Builds and sampling

Each `build-command.txt` records the two source commits. Use clean checkouts of [crypto-finder](https://github.com/scanoss/crypto-finder) and, for local combinations, [reach](https://github.com/scanoss/reach). Set `REACH` to the absolute path of the latter. Run the file from the former with Go 1.26.0 on Linux amd64, `WORK` an empty directory and `CF` the absolute output path. The temporary module file is only for the local builds. An installed release of crypto-finder uses the engine version in its own module. Build paths may affect the binary digest.

Build the proxy with `CGO_ENABLED=0 go build -o "$RAW/cbench" ./cmd/cbench` from the benchmark root. Here `RAW` is the directory named under `WORK/scan-real/` in the selected command. Under `RAW/java-r-conductor/` place the prepared `app/` and `build-user/.gradle/` and create empty `cache/`, `tmp/` and `out/` directories. The local graph cache goes in `RAW/mined/`. The [release commands](../release/commands/java-r-conductor.txt) include the initial preparation. Set the user and group IDs for the local container runtime. Keep API credentials in the environment. Normalize successful outputs with [the same commands](../README.md#reproduction).

The optional [sampler](sample.py) records the scanner's resident memory and the Gradle daemon's resident memory in KiB, alongside totals from the same cgroup in bytes. Use `python3 sample.py "$PID" "$CF" >memory.tsv` from this directory during a scan. `PID` must be the host PID of the scanner in the capped container. Sampling starts when attached and stops when the process exits. Each sample is about five seconds apart. A short-lived peak can fall between samples. Use the cgroup high-water mark in `scans.tsv` for the full attempt.

The times below are seconds since `started_utc` in each `scans.tsv`. This timestamp precedes container setup. The scan clock starts inside the container, so the last reading can be later than the measured scan duration. The last JVM sample is the last reading with a Gradle process present. The scanner high-water mark is the largest reported by Linux in the captured samples. The observation window varies, especially for `tagged` where sampling started late. Process maxima can occur at different times and should not be added together.

| Attempt | First sample | Last sample | Last JVM sample | Largest observed JVM RSS (GiB) | Scanner high-water mark (GiB) |
|---|---:|---:|---:|---:|---:|
| [tagged](tagged/memory.tsv) | 112 | 207 | 207 | 1.19 | 9.57 |
| [single-cold](single-cold/memory.tsv) | 9 | 1579 | 19 | 0.72 | 11.71 |
| [final-tagged](final-tagged/memory.tsv) | 8 | 273 | 18 | 0.91 | 11.78 |
| [cli-cold](cli-cold/memory.tsv) | 13 | 1593 | 28 | 0.90 | 11.89 |
| [combined](combined/memory.tsv) | 6 | 1566 | 16 | 1.02 | 11.75 |

### Verify the normalized inventory

The successful attempts share one [normalized inventory](final-tagged/java-r-conductor.json). For identical findings the only field that can differ is `tool.version`. Each attempt keeps its own digest from the original output. From this directory run `python3 ../restore.py single-cold java-r-conductor >"$WORK/java-r-conductor.json"`, substituting the desired attempt directory. The [restorer](../restore.py) checks the SHA-256 digest before emitting any bytes. Failed attempts retain their empty inventories.

The [offline Gradle check](../gradle-scope/README.md) compares the workspace dependency versions in the successful exports with the server runtime used for evaluation.
