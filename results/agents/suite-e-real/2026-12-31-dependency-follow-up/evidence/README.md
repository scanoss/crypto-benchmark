# How to read the diagnostic rows

Each row of `original.tsv` is one labelled call site in one answer, including misses. Its number is the one-based index in the labelled key returned by `realscore.LoadEntry`, after resolving the sampled annotations and excluding undetermined sites. All three arms use the same site order. `exact` and `exact_right` come from the original one-to-one matcher.

The `matching_ids` column lists the one-based IDs from the normalized inventory for sites with an exact one-to-one inventory hit. Multiple records can name the same site. The list includes every overlapping record with the matching component, file and algorithm family for that site.

The [table generator](../../../../../scripts/summarize-suite-e-real.py) joins those IDs to successful `inventory_search` and `inventory_get` replies in the same transcript, using the tool call ID. The inline group requires at least one complete structured reply containing a matching ID. The other group can include hits read from a file, an answer based on source, or a record never requested. Summary totals, file previews and shell output provide no direct evidence of a complete inline reply. This exploratory grouping does not establish that the agent read or trusted a record. Different queries can also reflect task difficulty.

The `inventory` field describes the dependency records a tool could have returned for the site, even when the agent had no tool. It says nothing about whether the agent actually inspected the record.

| Value | Meaning |
|---|---|
| `no_component` | No finding in this inventory could be assigned to that dependency. A component with no reported findings may still have been scanned. |
| `no_file` | The dependency has findings but the source file has none. |
| `no_overlap` | The file has findings but none overlaps the call's lines. |
| `other_family` | An overlapping record has another family or lacks an algorithm family. |
| `assigned_elsewhere` | The one-to-one matcher consumed the matching record at another site. |
| `unknown` | An exact record has no definite verdict. |
| `wrong` | The exact record gives the opposite verdict to the key. |
| `mixed` | The exact candidates include both unknown and contrary verdicts. |
| `correct` | The matcher assigned an exact record with the right verdict. |

## Calls in a represented dependency with no exact inventory match

The [61-site list](gaps.tsv) joins the diagnostic site numbers to the frozen key. Run `go test ./internal/realscore -run TestCommittedInventoryGaps` to check every field. The list covers `no_file`, `no_overlap`, `other_family` and `assigned_elsewhere`. It excludes the 100 sites without any record assigned to the dependency. The counts below group gaps after observing the results. They do not change the key.

| Call in the key | Sites | A exact over five runs | C exact over five runs |
|---|---:|---:|---:|
| Go `crypto/elliptic` or `crypto/ecdh` curve selectors (P224, P256, P384, P521) | 19 | 4 | 0 |
| Java `KeyFactory.getInstance` | 10 | 20 | 0 |
| Go `(*crypto/rsa.PrivateKey).Public` | 6 | 6 | 0 |
| Go `crypto/rsa.EncryptOAEP` | 2 | 8 | 2 |
| Other calls | 24 | 4 | 0 |
| **Total** | **61** | **42** | **2** |

The benchmark includes calls that create a cryptographic object. A scanner can report the operation that uses that object on a different line. For example, eight of ten factory sites had no overlapping record. Two had a key-material record with no family. Both `EncryptOAEP` sites had an algorithm record with an API name but no normalized algorithm family. The remaining mismatches include a Java `SHA` label compared with `SHA-1`. The matcher cannot recover missing family names from source or resolve an underspecified key. Keep these cases separate from a failed scan.

## Unknown verdicts

[unknown.tsv](unknown.tsv) maps the 51 unknown sites to the 53 matching public inventory ordinals and the reason in the original callgraph. A site with multiple candidate records counts once. The candidates agree on the reason in every such case. `inventory_ordinals` lists the one-based integers from the [served inventory](../../inventory-v1.11.1-v2.0.18-hybrid/README.md), independent of the site's key number.

The normalized files retain the verdict but omit the scanner's reason. To reproduce this column locally, join the raw dependency findings to the callgraph's `finding_graphs` on the occurrence and finding identifiers. For each recorded ordinal, match the package URL, file path, start line and verdict in the served inventory to that join, and read the distinct `unresolved_reason` values. Keep raw exports private. A replay against a live service can return different records.

| Reason in the export | Sites |
|---|---:|
| `unresolved_dispatch` | 35 |
| `ambiguous_dispatch` | 2 |
| `dependency_without_graph` | 14 |

All 14 sites with a missing graph were in Halo. These codes describe the scanner's view. The experiment does not establish that the answer key is infallible.

## Unlocated citations

[original-unlocated.tsv](original-unlocated.tsv) has one row per assessed citation the source lookup could not locate. `claim` is the one-based index in the parsed claims array. `component_resolved` uses the same component lookup as the scorer. `valid_span` checks the original limit of 20 lines. `inventory_ordinals` lists possible sources in the inventory the run was given. A blank list means no match under the check, including when a run had no inventory.

`cbench real-score --unlocated` compares the full component name, any version and package type supplied, a full relative file path, and overlapping lines. It also recognizes a Go archive path below the module host. This check is deliberately separate from scoring. Even an overlong citation can overlap an inventory record. The presence of an overlap does not establish that the agent read or copied the record, or prove that its algorithm and verdict are right.

| Original C citations | Unlocated | Overlap in inventory | Explanation in the prepared tree |
|---|---:|---:|---|
| Gitea | 119 | 119 | Five modules absent, including 92 citations in `github.com/go-jose/go-jose/v4` |
| Prometheus | 22 | 22 | Two modules absent, `go-winio` and `libopenapi-validator` |
| Strix | 69 | 69 | The installed `cryptography` wheel has a compiled extension, with no corresponding Rust source files |

For the Go entries, check the [package lists](../../../../../groundtruth/E/real/) and the prepared `deps/<module>@<version>` trees. A pin in `go.mod` need not provide a package to the selected Linux build. The Strix wheel has `cryptography/hazmat/bindings/_rust.abi3.so`. Two citations to `rust/src/backend/ec.rs` span lines 215–243 and would exceed the 20-line limit even with the source installed.

All 210 citations count as unsupported in the frozen score. Of B's 237 unlocated citations, 236 overlap an inventory record. The remaining one supplied a malformed package URL. The inventory includes information about a wider set of components and source distributions than the code arm can read.

[Separate check on seven disagreements over reachability](disagreements/README.md)

## When a file name belongs to another dependency

The original scorer accepts a file name by itself when the path is unique among the prepared dependencies. It also tried that fallback when an answer supplied a module name it could not resolve. This could assign a claim to an unrelated module. The [separate check](../../../../../METHODOLOGY.md#review-of-unresolved-dependencies) disables this second case on a copy of the locator, keeps every claim in order and repeats the whole one-to-one assignment.

The [comparison](components.tsv) lists all 243 sessions. Its positions are one-based in the claims array of the corresponding answer. The columns beginning with `delta_` give counts under the stricter check minus counts with the original matcher. The three paths below account for 26 citations in all.

| Application | Component in the answer | Relative path | Sole owner in the prepared sources | Citations |
|---|---|---|---|---:|
| Prometheus | `github.com/stretchr/objx` | `security.go` | `github.com/digitalocean/godo` | 15 |
| Memos | `github.com/johannesboyne/gofakes3` | `hash.go` | `github.com/google/uuid` | 5 |
| rclone | `github.com/minio/minio-go/v7` | `checksum.go` | `github.com/rclone/gofakes3` | 6 |

Every affected citation was already assessed and unsupported. The stricter check changed only the count of unlocated claims. There was no change to support, exclusions, named or exact matches, or verdict matches in any session. In the first C arm, 210 citations were originally unlocated and five more had this file-name conflict. The conditional 89.1% diagnostic uses the frozen count of 210.

To repeat the check on a saved set, add `--component-check` to the matching `cbench real-score` command in the [replay script](../../../../../scripts/check-suite-e-real-follow-up.sh). The standalone [answer review](../README.md#adding-evidence-after-independent-search) also flags such conflicts without loading the key.

## Claims at another version

The `version_` columns of [components.tsv](components.tsv) compare each complete answer with a replay that rejects a citation at an explicitly conflicting version of the same module. This comparison starts from the frozen lookup independently of the name check above. It requires a full module name and an unambiguous source archive. It cannot catch drift in an unversioned claim. A citation still counts in the denominator when rejected. The [method](../../../../../METHODOLOGY.md#explicit-version-review) was specified after seeing the recovered Conductor answers.

| Set | Arm | Cited another pin | Originally supported | Fewer exact | Fewer exact with verdict |
|---|---|---:|---:|---:|---:|
| Recovered rclone | C | 2 | 2 | 2 | 2 |
| Recovered Conductor | C | 76 | 24 | 8 | 8 |
| Recovered Conductor | C+ | 4 | 4 | 2 | 2 |
| All other sessions | All | 0 | 0 | 0 | 0 |

Two claims in the [first rclone C answer](../go-recovery/control/runs/real/go-r-rclone/dep-reach-real/C/1/answer.md) named `github.com/google/uuid@v1.6.4`. The inventory and build both used `v1.6.0`. For Conductor the [workspace export](../scanner/gradle-scope/README.md) had different versions from the server. In the separate check, exact matches would fall from 31 to 23 in C and from 53 to 51 in C+ out of 117. The first comparison of 135 sessions is unaffected. No archived score uses the stricter rule.
