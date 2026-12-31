# Which version runs on the Conductor server?

The [build for the reference labels](../../../../../../scripts/suite-e-real-java.sh) uses the runtime classpath of the Gradle project in `server/`. The [scanner export](https://github.com/scanoss/crypto-finder/blob/v1.12.0/internal/dependency/gradle_export.init.gradle#L165-L203) visits runtime and compile classpaths for every Java project in the workspace. Within each project the runtime pin takes precedence. Across projects, several versions can survive. The client [orders dependencies](https://github.com/scanoss/crypto-finder/blob/v1.12.0/internal/engine/scan_result.go#L447-L520) by module and version string and [retains the first version](https://github.com/scanoss/crypto-finder/blob/v1.12.0/internal/engine/application_reachability.go#L109-L130) per package URL when requesting reachability.

## Offline resolution

We saw the Commons Codec mismatch after inspecting agent scores. The [post-hoc check](../../../../../../METHODOLOGY.md#gradle-version-check) resolved the same commit in a container without network access. The first export used the tagged Gradle script. For the second, a temporary copy visited only the server project and only `runtimeClasspath`. An independent [Gradle task](runtime.gradle) collected the server's resolved external artifacts on both passes. The two artifact lists agreed.

| Observation | Workspace | Server runtime export |
|---|---:|---:|
| Distinct external modules in resolution graph | 550 | 463 |
| Modules with several versions | 99 | 0 |
| Server artifacts present by module | 456/456 | 456/456 |
| First version agrees with server artifact | 400/456 | 456/456 |
| Server artifact version absent from all candidates for that module | 5 | 0 |

The [module list](versions.tsv) includes graph nodes with no corresponding runtime artifact. Seven remain even in the scoped graph. Of the 56 mismatches on the server, 51 had a correct version available alongside another version. For five, including `google-http-client`, the server version was missing from the workspace export entirely. Choosing a different sort order cannot recover a missing version. A consumer targeting one executable needs its actual resolved runtime classpath. This is a manifest comparison. The probe did not change the released CLI, run detection or provide a new inventory to any agent.

## What reached the agent

The first workspace version agreed with every one of the 91 Maven coordinates in the [recovered inventory](../conductor/final-tagged/java-r-conductor.json). Of 3,539 total records, 3,510 were Maven dependency findings. The [source checks](inventory.tsv) split them as follows.

| Relation to the server build | Modules | Findings |
|---|---:|---:|
| Version agrees and the cited file exists | 62 | 3,208 |
| Another version of a server artifact | 17 | 240 |
| Artifact outside the server runtime | 8 | 58 |
| Runtime artifact without prepared source archive | 4 | 4 |

Of the 23 inventory matches under the frozen rules, four relied exclusively on records from another version. Three had the expected verdict and one had an unknown verdict. The frozen matcher uses the component name, relative path, family and line overlap. It can accept a stable line across releases.

## What the three C answers cited

[All 263 claims](citations.tsv) overlapped an inventory record at the specified version, file and lines. This checks possible provenance without requiring a matching algorithm or verdict. The positions in `claim` and `inventory_ordinals` start at one. File lookup precedes the provider exclusion in the scorer.

| Relation to the prepared sources | Supported | Located, unsupported | Unlocated | Ignored |
|---|---:|---:|---:|---:|
| Same pin | 48 | 49 | 0 | 73 |
| Different pin | 24 | 52 | 0 | 0 |
| Outside the runtime | 0 | 0 | 17 | 0 |

Of the 52 unsupported claims at different pins, 39 concerned Commons Codec 1.15 in place of 1.21.0. Six concerned the Google Auth HTTP library, five the AWS SDK core and two the SQLite driver. Changing versions does not guarantee those claims would have become supported.

The other 49 located, unsupported claims all concerned Spring Security Crypto 7.1.1. In 45, none of the overlapping records supplied a literal match string found at the record's own lines. Records can describe constructors and methods with generated names. The remaining four had matching text. A wrapper or initializer can appear in the source without overlapping a call in the reference index. `literal_match` checks nonempty, trimmed match text for same-version, assessed claims only. A dash means the check did not apply.

The [separate version audit](../../evidence/README.md#claims-at-another-version) measures what happens if the scorer refuses to confer credit across explicit version conflicts. These checks do not change any original score.

## Reproduction

Use the Gradle cache **after the scanner's dependency export preparation**. The first server build alone can leave other projects' dependencies missing. The [preparation step](../../../../../../scripts/scan-suite-e-real.sh#L123-L143) copies the public build cache and runs the first line of the [recorded release command](../release/commands/java-r-conductor.txt) with the tagged export script. That earlier setup needs registry access. The two diagnostic passes run offline.

Run the first block of [command.txt](command.txt) here. Use absolute paths. For this probe `CF` is a scanner checkout with the `v1.12.0` tag. `REAL` is the directory containing the prepared applications. `GRADLE_HOME_PREPARED` is the resulting `scan-real/v1.12.0-v2.0.18-hybrid/java-r-conductor/build-user/.gradle` directory under the scan workspace. Choose a new `OUT` directory that does not exist yet.

The [probe](probe.sh) copies only the prepared wrapper and caches, exports commit `2c1efd15087552403bc8081e5fe59b24e9cb5c87` and uses the [recorded JDK image](../conductor/final-tagged/image) already present locally. Each pass uses one CPU, at most 3 GiB and no swap. Raw build paths stay in the local output. Run the final block from the repository root.

[compare.py](compare.py) reconstructs the manifest and checks the inventory against the sources. [citations.py](citations.py) reads only the three archived C answers here, each with a single JSON block and pinned Maven claims. It verifies all four citation counts against each scored run. [check.py](check.py) checks the published summaries without the build. The [full replay](../../../../../../scripts/check-suite-e-real-follow-up.sh) verifies both inventory and citation TSVs with prepared sources, without invoking Gradle.
