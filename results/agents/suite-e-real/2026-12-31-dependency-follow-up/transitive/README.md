# Can the inventory explain cryptography behind another dependency?

This page covers Go. See also [Java and Python](java-python/) and the [complete routes](../routes/).

Across the five pinned Go applications, 72 of 159 labelled sites are at least two imports away at the module level. Twenty of those 72 are labelled reachable. The original hybrid inventory located six of the twenty at the right version. It gave the correct verdict and a chain for one, a certificate thumbprint in Prometheus. In the first agent comparison, adding the inventory reduced correct matches on those sites from 36 to 23 in 100 opportunities per arm.

This is an [exploratory breakdown](../../../../../METHODOLOGY.md#transitive-reachability-in-the-real-go-builds) of existing runs, registered [before grouping by depth](https://github.com/scanoss/crypto-benchmark/commit/7961b85aaa482378bc80be9fd6383b05f6bfeb85). It leaves the [first score](../../../suite-e-real.md) intact. No other scanner was tested here.

## Inventory evidence

[Modules and edges](modules.tsv) · [Site-level results](sites.tsv) · [All counts](summary.tsv)

Each site counts once per application. The original input is the [archived hybrid scan](../../inventory-v1.11.1-v2.0.18-hybrid/) with v1.11.1. The [recovery](../scanner/patched/) used a local v1.12.0 build with fallback changes. Both used rules v2.0.18. Rows for the pair reuse just Memos and rclone from the original five as a baseline.

| Input | Depth | Reference | Sites | Located | Correct | Wrong | Unknown | Missing | Correct positive with chain |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Original five | Direct | Reachable | 25 | 6 | 3 | 1 | 2 | 19 | 3 |
| Original five | Direct | Unreachable | 62 | 29 | 23 | 1 | 5 | 33 | 0 |
| Original five | Transitive | Reachable | 20 | 6 | 1 | 2 | 3 | 14 | 1 |
| Original five | Transitive | Unreachable | 52 | 13 | 6 | 0 | 7 | 39 | 0 |
| Pair before | Transitive | Reachable | 6 | 0 | 0 | 0 | 0 | 6 | 0 |
| Pair before | Transitive | Unreachable | 21 | 0 | 0 | 0 | 0 | 21 | 0 |
| Pair recovered | Transitive | Reachable | 6 | 1 | 1 | 0 | 0 | 5 | 1 |
| Pair recovered | Transitive | Unreachable | 21 | 15 | 15 | 0 | 0 | 6 | 0 |

The pair gained 16 correct verdicts. Fifteen ruled out sites labelled unreachable. The only positive was RSA verification in rclone, where the reported path has a disabled branch. A nonempty chain alone is weak evidence.

**What dominates the misses?** In a post hoc inspection, 13 of the 14 missing positives involved curve selection or parameter access. Four are entries in a Go TPM curve map in Gitea, eight come from the same two AWS initialization calls across four builds, and one initializes a curve in Storj. These are valid sites under the frozen key. They do not establish that a signature was made. Counting them as 13 independent failures of the reachability engine would misdiagnose the problem. The other seven positives include a [disputed callback](../evidence/disagreements/). Excluding both disputed Gitea labels gives 1/19 correct reachable transitive sites and 3/24 direct, with unchanged negative counts.

## Three source checks

Paths below refer to the application commits in the [corpus](../../../../../corpus/suite-e-real.yaml) and dependency folders in [sites.tsv](sites.tsv). The checks trace static possibilities. No traffic or secrets were captured.

**Prometheus, site 4.** [Azure discovery](https://github.com/prometheus/prometheus/blob/032e10b20723050d460ef9c273c4321e5af207b5/discovery/azure/azure.go#L402-L406) can request managed identity. In azidentity v1.15.0, `managed_identity_credential.go:120` enters the client and `managed_identity_client.go:150,186` connects it to MSAL and its client configuration callback. In MSAL v1.10.1, `apps/managedidentity/managedidentity.go:357-368` selects Service Fabric when the endpoint, header and server thumbprint are present. Line 322 installs certificate verification. With valid configuration the TLS callback at `servicefabric.go:75` calls the thumbprint helper at line 120, which uses SHA-1. [Finding 168](../../inventory-v1.11.1-v2.0.18-hybrid/go-r-prometheus.json) starts at the SDK constructor. The published chain omits the application call site and the environment condition. The scanner's export has the call site, at `discovery/azure/azure.go:406`. [Our converter dropped it](../routes/), corrected on 2026-12-31. The reference label came from annotator agreement. Code alone found this site in 4/5 runs and code plus inventory in 5/5.

**rclone, site 35.** [The Storj backend](https://github.com/rclone/rclone/blob/8c7410122f23cd2f6e4681e5b5a3891a264b9b0a/backend/storj/fs.go#L281) opens a project through uplink v1.14.5, which uses storj.io/common at revision d38275a3768b. [Recovered finding 2156](../scanner/patched/go-r-rclone.json) ends at `pkcrypto/signing.go:93`, RSA-PSS verification. Its displayed route goes through `VerifyCAWhitelist`. Uplink sets `UsePeerCAWhitelist` to false at `tls.go:80`, so the guard at `peertls/tlsopts/options.go:89` skips that registration.

There is a separate conditional route. [Listing buckets](https://github.com/rclone/rclone/blob/8c7410122f23cd2f6e4681e5b5a3891a264b9b0a/backend/storj/fs.go#L364-L366) invokes the iterator's dial callback (`buckets.go:30`, `private/metaclient/metainfo.go:168`, `project.go:191` and `private/metaclient/client.go:73`). The encrypted dial in `rpc/dial.go:161` uses `ClientTLSConfig`. The callback at `peertls/tlsopts/tls.go:39,66` includes `VerifyPeerCertChains` even with the allowlist disabled. It reaches `peertls/peertls.go:68` and `peertls/utils.go:62-85`. A parent certificate with an RSA key selects the RSA branch at `pkcrypto/signing.go:68-93`. This supports the agreed label while leaving the displayed route unsupported. A and C both scored 3/3 on the recovered input.

**Memos, sites 7 to 9.** [The storage provider](https://github.com/usememos/memos/blob/e37423ccddad2b2ea4432fce65b7fa79f2b394d3/provider/storage/s3/s3.go#L15) imports S3 v1.116.1. Its `api_client.go:20` imports AWS internal/v4a v1.5.13. Package initialization calls P-256 and reads parameters at `v4a.go:60,62`. The [recovered inventory](../scanner/patched/go-r-memos.json) has four other findings in that file and correctly labels the ECDSA verification at `internal/crypto/ecc.go:70` unreachable. It misses both initialization sites. This separates package coverage, site coverage and reachability.

## Agent results on transitive sites

Each numerator counts a correct location and verdict using the archived matcher. Each denominator is sites times repetitions per arm. C+ changes the inventory interface. A dash means the arm was absent. The positive and negative strata stay separate.

| Cohort | Reference | Opportunities per arm | A code | B inventory | C both | C+ both |
|---|---|---:|---:|---:|---:|---:|
| First five, 5 repeats | Reachable | 100 | 36 | 5 | 23 | - |
| First five, 5 repeats | Unreachable | 260 | 108 | 38 | 96 | - |
| Follow-up five, 3 repeats | Reachable | 60 | 22 | - | 14 | 17 |
| Follow-up five, 3 repeats | Unreachable | 156 | 63 | - | 60 | 57 |
| Recovered pair, 3 repeats | Reachable | 18 | 4 | - | 3 | 3 |
| Recovered pair, 3 repeats | Unreachable | 63 | 42 | - | 45 | 44 |

The first positive gap of 13 splits into four fewer matches on the curve sites and nine fewer elsewhere. On the [disputed callback sensitivity](summary.tsv), A scored 33/95 and C 23/95. A different tool interface narrowed the gap in the follow-up. Neither comparison isolates the agent's reasoning. Most repetitions share source and inventory, several applications import the same libraries, and six of the twenty positive labels rely on annotator agreement. These are descriptive counts, with no inference about other languages, runtime frequency or comparative product performance.

## Replay

From the repository root with Python 3.9 or later, replay from the committed module edges, labelled keys, inventory IDs and per-run evidence. This also runs under `go test ./scripts`.

```sh
D=results/agents/suite-e-real/2026-12-31-dependency-follow-up/transitive
python3 -B "$D/test_analyze.py"
```

To regenerate the graph independently, use the working tree from [corpus preparation](../../../../../scripts/prepare-suite-e-real.sh), with Go 1.27.5 and its populated module cache. Set `WORK` to its parent directory containing `real/`. The extractor runs one program at a time with CGO disabled on Linux amd64. It rejects dirty checkouts and different commits. The analyzer checks exact equality with all five frozen third-party package lists.

```sh
out=$(mktemp -d)
GOPROXY=off "$D/imports.sh" "$WORK/real" "$out/imports"
python3 "$D/analyze.py" "$out/imports" "$out"
for file in modules.tsv sites.tsv summary.tsv; do cmp "$D/$file" "$out/$file" || exit 1; done
```

The minimum number of module edges defines depth. A direct import wins over any indirect route. A module path can join edges from different packages. It cannot certify a call chain. Site numbers index the labelled key after applying the two-annotator agreement rule. Located means the original one-to-one matcher found the family at the file and line and an associated finding matches the pinned Go module and exact version. Multiple records for one site count once. Missing includes unmatched sites and does not imply a missing package. Agent columns retain the original scoring convention. The summary includes the direct controls and the callback sensitivity for all arms.
