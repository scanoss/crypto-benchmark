# Suite E inventories with crypto-finder v1.11.1

These 40 read-only inputs are fixed for the [host and container replications](../../../../METHODOLOGY.md#agent-replication). The [scanner run record](../../../crypto-finder/v1.11.1-v2.0.18/README.md) includes the release checksum and ruleset pin. Both agent sets use exactly the same files.

| Track | Entries | Findings | Empty inventories | Scan time |
|---|---:|---:|---:|---:|
| [Public projects including tests](../../../crypto-finder/v1.11.1-v2.0.18/suite-c-include-tests/commands/) | 10 | 1,243 | 0 | 458 s |
| [Dependency fixtures](../../../crypto-finder/v1.11.1-v2.0.18/suite-b/commands/) | 30 | 1,482 | 8 | 164 s |

The [timing table](scans.tsv) charges each scan once. The findings count is the size of the input available to the agent. It can include findings outside the question, target dependency or answer key. In particular, the two Gin applications account for 1,174 records but the scanner skipped their local libraries.

The dependency fixtures used the production API and shared local fallback cache in suite B order. They are the subset selected by the [protocol](../../../../corpus/suite-e.yaml). Four Go entries completed with no findings, and four Rust entries ended with a rejected dependency request. The [resolution table](../../../crypto-finder/v1.11.1-v2.0.18/suite-b/resolution.tsv) distinguishes them. The latter four received an empty inventory under the registered failure rule. All eight stay in the benchmark.

The runner built each file from its original interim report and call graph, or from the recorded failure status. A separate replay reproduced every file byte for byte and verified the timing and metadata. To check the saved inputs from this directory, run the following command.

```sh
sha256sum --check ../2026-12-30-v1.11.1-claude-sonnet-5-5/inventories.sha256
```

To use these inputs, follow the [agent runner instructions](../../../../README.md#run-the-agent-suite). A fresh hybrid scan may get different results. Always use another inventory and run directory for a new measurement.
