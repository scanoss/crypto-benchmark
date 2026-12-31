# How to read the diagnostic rows

Each row of `original.tsv` is one labelled call site in one answer, including misses. Its number is the one-based index in the labelled key returned by `realscore.LoadEntry`, after resolving the sampled annotations and excluding undetermined sites. All three arms use the same site order. `exact` and `exact_right` come from the original one-to-one matcher.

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

## Unknown verdicts

[unknown.tsv](unknown.tsv) maps the 51 unknown sites to the 53 matching public inventory ordinals and the reason in the original callgraph. A site with multiple candidate records counts once. The candidates agree on the reason in every such case. `inventory_ordinals` lists the one-based integers from the [served inventory](../../inventory-v1.11.1-v2.0.18-hybrid/README.md), independent of the site's key number.

The normalized files retain the verdict but omit the scanner's reason. To reproduce this column locally, join the raw dependency findings to the callgraph's `finding_graphs` on the occurrence and finding identifiers. For each recorded ordinal, match the package URL, file path, start line and verdict in the served inventory to that join, and read the distinct `unresolved_reason` values. Keep raw exports private. A replay against a live service can return different records.

| Reason in the export | Sites |
|---|---:|
| `unresolved_dispatch` | 35 |
| `ambiguous_dispatch` | 2 |
| `dependency_without_graph` | 14 |

All 14 sites with a missing graph were in Halo. These codes describe the scanner's view. The experiment does not establish that the answer key is infallible.
