# Isolating two empty Go responses

The hybrid scan of Memos returned only Node dependency findings. The scan of rclone returned only Python dependency findings. Each Go request returned `NO_INFO` with a graph read error and zero dependency rows. The client saw a skip while the overall scan exited successfully.

These probes used the [release binary](../release/version) against the same service with `--no-offline-fallback` so that a local result could not mask the response. The inputs are empty Go programs declaring public module versions. No application was built, relabelled or scored here. Counts of pins with data concern the request, independent of how many findings a pin has.

| Synthetic input | Go pins | With data | Response |
|---|---:|---:|---|
| Memos pins | 151 | 0 | Graph read error |
| Only `google.golang.org/api` v0.293.0 | 1 | 0 | Graph read error |
| Remaining Memos pins | 150 | 150 | READY |
| rclone pins | 271 | 0 | Graph read error |
| Only `google.golang.org/api` v0.304.0 | 1 | 0 | Graph read error |
| Remaining rclone pins | 270 | 268 | READY |
| Only `google.golang.org/api` v0.317.0 | 1 | 1 | READY |

Two individual versions reproduced the request failure without application call sites. Omitting that package from each synthetic manifest was sufficient for a response with data. This identifies the trigger observed on 2026-12-31. The response gives no storage-level cause. The last row uses the version in the Prometheus checkout as a control. These results do not justify substituting that version in either application.

The [paired component checks](component/README.md) found stored results for all three versions. Asking for call chains reproduced the same two failures.

The [local plan check](local-plan/README.md) shows why even a single missing answer can require more than one local graph.

## Replay

[probes.tsv](probes.tsv) includes all thirty requests, in collection order, with the SHA-256 of every manifest. The `L` and `R` letters take the left and right halves of the preceding subset, splitting before the middle element for an odd size. The Memos split `RRRRRLR` isolates the single pin. The last rclone split retained two pins. A separate single-pin test isolated the suspected version. A subset containing only indirect pins uses its first pin as direct because the service requires a direct dependency.

Run [prepare.py](prepare.py) with the prepared real-track directory and a fresh destination. The script checks the manifest digests before writing. It makes no network requests.

```sh
python3 prepare.py "$WORK/real" "$WORK/go-probes"
export CASE="$WORK/go-probes/go-r-memos/RRRRRLR"
export CF=/path/to/crypto-finder
bash command.txt >"$CASE/scan.log" 2>&1
```

[command.txt](command.txt) records the shared command with each case's directory replaced by `CASE`. Repeat it with the other `entry/subset` pairs. Exit 1 is expected for a reproduced request error. Use a configured CLI and the pinned ruleset. An updated service or data refresh can change this result.
