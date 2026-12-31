# Why the agent missed more calls with inventory access

[First score](suite-e-real.md) · [Follow-up protocol](../../METHODOLOGY.md#real-dependency-follow-up-on-2026-12-31) · [Reproduction](suite-e-real/2026-12-31-dependency-follow-up/README.md) · [All denominators, ranges and per-application results](suite-e-real/2026-12-31-dependency-follow-up/tables.md)

**With inventory access the agent found 169 fewer exact matches in the original comparison.** Sites without an exact inventory record accounted for 146 of the missing matches. The difference persisted in a new comparison with the same resources and interleaved runs. The [revised tool](#does-a-better-tool-help-with-the-same-inventory) recovered 35 of the 80 missing matches in that comparison. Keeping an [independent source answer](#what-happens-if-the-agent-finishes-the-code-search-first) and proposing extra, source-checked calls added 12 matches over code alone, with a precision cost. That last result comes from a deterministic replay.

**Agents given inventory access made fewer calls to other tools.** In the first comparison the code-only arm (A) located 808 of 1,335 opportunities. Given access to the same code plus an inventory (C), the agent located 639. C opened the inventory first in all 45 sessions and made a median of seven other tool calls, including commands that processed inventory output. A made 16. Counting only replies without an error flag gives medians of seven in C and 15 in A. The median answer arrived 56.9 seconds sooner in C. The transcripts suggest that searching the inventory displaced part of the source search. They cannot establish why the model stopped.

All 135 original sessions and all 81 matched sessions returned a successful `end_turn`. The [command and transcript checks](suite-e-real/2026-12-31-dependency-follow-up/tables.md) found the same $10 limit in all 216 commands. The highest cost reported by the client was $1.666. A spending cutoff does not explain the earlier stops.

Line numbers alone do not explain the gap either. Under the named rule, a matching dependency, file and algorithm family suffice. A found 826 of 1,335 opportunities and C found 654. That leaves a gap of 172 even with this looser rule.

The first groups ran under different conditions. A ran on 22 December with up to four sessions at once. B and C ran on 30 December with up to two sessions, each capped at one CPU and 3 GiB. Our follow-up rotates the conditions within the same day and applies those limits to every session, one at a time.

This result was specific to the task. On the [separate v1 container experiments](suite-e-v1.md), adding the inventory improved recall on repository questions from 76.3% to 86.5% and exact recall on small dependency fixtures from 55.3% to 84.1%. Here the agent had to find uses inside real dependency trees and decide which paths run from a named entry point.

The inventory-only arm (B) found 338 sites in 1,335 opportunities (25.3%). All 338 came from the 530 opportunities with matching records. Of those 530, the agent received a matching record in a structured tool reply in 432. It found 235 of 240 when the inventory agreed with the key. It found the location in all 35 opportunities at the seven disputed sites, with zero verdicts matching the key. There was no code to consult for a second opinion.

## Where the 169 missing matches went

A site contributes five opportunities per arm, one per repetition. Exact matches require the component, file, algorithm family and overlapping lines. The last column also requires the verdict in the frozen key.

| Evidence in the archived inventory | Sites | A exact | C exact | C − A exact | C − A with verdict |
|---|---:|---:|---:|---:|---:|
| No findings assigned to the dependency | 100 | 334 | 228 | −106 | −110 |
| Dependency present, no exact match | 61 | 42 | 2 | −40 | −33 |
| Exact, verdict unknown | 51 | 178 | 139 | −39 | −33 |
| Exact, verdict disagrees with key | 7 | 28 | 35 | +7 | −16 |
| Exact, verdict agrees with key | 48 | 226 | 235 | +9 | +19 |
| **Total** | **267** | **808** | **639** | **−169** | **−173** |

**146 of the 169 net lost matches came from sites without an exact inventory record.** The 61 sites with a component but no exact record had a missing file (14), no overlapping lines (33), a different or unspecified algorithm family (13), or a record already assigned to another site (1). The [61-site list](suite-e-real/2026-12-31-dependency-follow-up/evidence/gaps.tsv) includes ten Java key factory calls that account for 20 of the 40 lost matches in this group. Among the 51 unknown verdicts, the scanner reported unresolved dispatch on 35, ambiguous dispatch on two and missing dependency graphs on 14. See the [site audit](suite-e-real/2026-12-31-dependency-follow-up/evidence/README.md).

The key itself has limits. [Reviewing the seven disagreements](suite-e-real/2026-12-31-dependency-follow-up/evidence/disagreements/README.md) identified two stored Go callbacks the key attributed to their enclosing initializers. A separate analysis put both in the undetermined group. Other cases depend on runtime configuration. All scores here keep the original labels.

C scored below A in eight of nine applications and all five repetitions pooled across applications. Weighting each application equally gave a gap of 10.6 percentage points. The two Java applications account for 125 of the same 169 lost matches. The difference across the remaining seven applications was 44 of 985 opportunities. Conductor lost 79 after a memory kill left its inventory empty. Halo lost 46 despite having thousands of records. In Halo, 20 inventory tool replies were large enough for the client to save them to disk. Four of the five C sessions used their shell only to inspect inventory output. The [late notification in one rclone session](suite-e-real.md#a-reply-followed-by-a-notification) cost 23 exact matches in the original runner. Recovering that answer alone would leave a large deficit.

### Halo's question and scoring scope differed

The [prompt](../../corpus/suite-e-real.yaml) asked for uses in all direct and transitive dependencies apart from the standard library. The [scorer](../../internal/realscore/score.go) ignores provider libraries such as Bouncy Castle when it can locate the file. Bouncy Castle supplied 3,293 of 4,345 dependency records in [Halo's inventory](suite-e-real/inventory-v1.11.1-v2.0.18-hybrid/java-r-halo.json). The scorer ignored 350 of 449 claims in C, 277 of 331 in B and five of 162 in A. The higher volume of claims in C therefore left just 99 assessed, compared with 157 in A.

Those excluded sites do not lower precision directly. They can draw the agent's attention away from the uses the benchmark measures. A future study should spell out the exclusions in all arms or provide a key for the additional libraries. We retained the original question and scope throughout this follow-up.

### What appeared in the tool replies

We matched finding IDs to the complete structured replies in each original C transcript. A matching record appeared inline in 415 of 530 opportunities with exact inventory evidence. When the inventory agreed with the key, the agent usually reported the correct site and verdict (209 of 214 inline opportunities). With an unknown verdict the agent did so in 98 of 169. With a contrary verdict it still found the site in 32 of 32 but gave the verdict in the key in only three. These are associations. The agent chose the queries and could also read results saved on disk. Two of the seven contrary sites have the callback issue described above.

## Why claim precision fell

All 210 C citations for which the scorer could not locate a file overlapped an inventory record. Of these, 141 named Go modules missing from the source trees prepared for the selected builds. The other 69 named Rust files absent from an installed Python binary wheel. A had no such citations. The [claim audit](suite-e-real/2026-12-31-dependency-follow-up/evidence/original-unlocated.tsv) checks the component, any supplied version, path and lines. Two spans also exceeded the 20-line limit.

Precision was 89.1% for A (2,539/2,850) and 81.5% for C (2,010/2,466). Restricting the denominator to citations whose file could be located gives 89.1% in both arms (C 2,010/2,256). This diagnostic changes the denominator and awards no new credit. A supported citation requires an overlapping operation in the local source index. It does not certify the algorithm or the path verdict.

A further [check of unresolved component names](suite-e-real/2026-12-31-dependency-follow-up/evidence/README.md#when-a-file-name-belongs-to-another-dependency) found that the scorer could assign a unique file path from a different dependency. Five original C citations had this problem. All five already counted as unsupported. Correcting that lookup in a separate replay left the scores unchanged. The standalone review now flags those conflicts.

## What we changed and measured separately

### Does a better tool help with the same inventory?

We collected [81 fresh sessions](suite-e-real/2026-12-31-dependency-follow-up/README.md) on all nine applications. Each condition had three repetitions and its own copy of the same question. C used the original tool with the unchanged hybrid inventory. C+ added scan status, coverage guidance, an ecosystem filter and compact pages. The [collector](../../internal/agentrun/claudecode.go) in all three conditions preserves an audit answer when a later background notification supplies no replacement claims.

| Access | Exact site | Site and verdict | Supported claims | Seconds | List USD | Tool calls |
|---|---:|---:|---:|---:|---:|---:|
| A · code | 482/801 (60.2%) | 385/801 (48.1%) | 1,558/1,740 (89.5%) | 113.5 | 0.422 | 18 |
| C · inventory and code | 402/801 (50.2%) | 303/801 (37.8%) | 1,214/1,527 (79.5%) | 88.5 | 0.371 | 13 |
| C+ · coverage guidance and code | 437/801 (54.6%) | 347/801 (43.3%) | 1,329/1,522 (87.3%) | 115.9 | 0.412 | 17 |

Time, list cost and tool calls are medians per agent session. They exclude preparing the inventory. See [the full distributions](suite-e-real/2026-12-31-dependency-follow-up/tables.md) for ranges and per-application results.

**C again found fewer sites than A**, this time by 10.0 percentage points. The difference was negative in each repetition pooled across applications. Removing the line requirement kept the 80-match gap (490 named matches for A and 410 for C). C+ recovered 35 of the 80 net missing matches and improved precision by 7.8 points over C. This came with 27.5 seconds and $0.041 more at the median. The comparisons use unrounded inputs.

The median number of non-inventory calls rose from seven in C to 13 in C+. Restricting this to replies without an error flag gives six in C and 13 in C+, compared with 18 in A. Unlocatable claims fell from 136 to 11. The client sent 19 of 152 inventory replies to disk in C and none of 105 in C+. It delivered an exact record inline on fewer opportunities in C+ (201 vs 250 of 318). A compact page avoids a large reply but cannot make the agent request every page. C+ still opened the inventory first in 21 of 27 sessions.

The change was uneven across applications.

- **Halo** rose from 3/93 to 54/93, compared with 51/93 for A. The scorer ignored 322 of 342 C claims and none of 99 C+ claims. The improvement on Halo alone was larger than the net improvement across all nine applications.
- **Conductor** fell from 60/117 to 27/117, compared with 70/117 for A. The same failed scan was in both tool conditions. In C+ the agent used the shell six to eight times per session. Its three answers found 4, 15 and 8 sites. A found 29, 10 and 31. An explicit warning about missing data did not guarantee an exhaustive search. Conductor accounted for 43 of the 45 net missing matches between A and C+. Across the other eight, A found 412/684 and C+ found 410/684.
- **Across all nine**, C+ found 265 of 318 opportunities with an exact record, compared with 264 for A. Without a matching record, C+ found 172 of 483 and A found 218. With three repetitions and a change to several tool features together, we cannot assign those differences to a single feature.

### What happens if the agent finishes the code search first?

We replayed all 27 new A answers without another model call. The [second step](suite-e-real/2026-12-31-dependency-follow-up/README.md#adding-evidence-after-independent-search) keeps each claim and proposes additional calls with an exact package version, a file in the local tree, a literal match on the cited lines and a definite inventory verdict. It skips sites overlapping an existing claim. Selection never reads the key or the exclusion list.

The replay found 494/801 sites (61.7%), up 12 from A. It matched the key's verdict at 394 sites, up nine. Seven of the 12 additional matches were in Strix. Of 971 proposals, 847 were outside the scoring scope. They remain in the audit. The frozen index supported only 50 of 124 assessed proposals. Overall precision fell from 89.5% to 86.3%.

We then checked why so many literal matches lacked support. The frozen Go index recognizes calls into `crypto/` and `golang.org/x/crypto/`. The [separate, exploratory type check](suite-e-real/2026-12-31-dependency-follow-up/evidence/third-party/README.md) verified 20 distinct calls into Cloudflare CIRCL in Gitea. Each appeared in all three repetitions. Adding those typed spans in a copy of the index raised support for the proposals from 50 to 110 out of 124. Applied symmetrically, it gave 90.9% precision for A and 90.8% after the additions. We selected this library after inspecting the misses. The check confirms the operations at those lines. It cannot confirm the verdicts or change the scored sites.

These are proposals to review. A call can be present in source and still be outside the active build. A supported call can also have the wrong verdict. Automatically appending the whole list would add many out-of-scope claims.

### Why a hybrid scan could miss an ecosystem

Two public Go module versions were enough to reproduce the loss of entire dependency lists. On release v1.12.0, an HTTP 200 response could carry `NO_INFO` and zero dependency rows. The client looked for gaps in returned rows. With no rows there was nothing to retry. Other ecosystems still contributed records and both scans exited successfully.

The [isolated requests](suite-e-real/2026-12-31-dependency-follow-up/scanner/go-probes/README.md) traced both failures to `google.golang.org/api`. The service returned [stored findings](suite-e-real/2026-12-31-dependency-follow-up/scanner/go-probes/component/README.md) for v0.293.0 and v0.304.0 but failed on the same requests with call chains enabled. In empty test programs, omitting just the affected pin allowed the service to answer 150/150 and 268/270 remaining pins. We kept both applications and all their pins unchanged in the benchmark. This isolates the trigger for the request-level error. Its cause inside storage is still open.

A [local client change](https://github.com/scanoss/crypto-finder/pull/1033) tries the requested pins once on this kind of empty response when fallback is enabled. Analysing them locally recovered [40 of 61 exact sites](suite-e-real/2026-12-31-dependency-follow-up/scanner/README.md#go-recovery-in-a-local-build), including 31 matching verdicts. All 40 were in other modules. The first Memos and rclone attempts took 1,208 and 1,021 seconds. The 37-second release scans had produced no Go matches. Hybrid operation can be expensive when a request fails, even for an already mined version. Retaining readable answers on the service side would reduce the number of missing pins. A [local planning check](suite-e-real/2026-12-31-dependency-follow-up/scanner/go-probes/local-plan/README.md) shows why a retry may also need graphs from other modules on the path. The scans here used the existing live service.

A [repeat with all 378 local graphs](suite-e-real/2026-12-31-dependency-follow-up/scanner/go-warm/README.md) took 89 and 143 seconds on the same binary. Both normalized inventory digests were identical to the first attempts. The updated CLI took 75 and 150 seconds with a separate copy of the cache. Only the tool version differed in its normalized outputs. These are individual checks. Preserving the fallback cache helps repeat scans, and a first scan can still be expensive.

### Why the Java scan failed

Conductor hit its 12 GiB cap in two stages. The released client applied the soft memory budget too late to help initial detection. Setting it from startup got through detection and filled the graph cache. The process still ran out of memory while processing dependencies. The [heap probes](suite-e-real/2026-12-31-dependency-follow-up/scanner/profiles/README.md) and [process samples](suite-e-real/2026-12-31-dependency-follow-up/scanner/conductor/README.md) identified repeated graph edges and a persistent Gradle JVM among the costs.

The CLI changes apply the budget at startup, release mining indexes, load large graphs first and shut down the JVM after dependency export. A separate [engine change](https://github.com/scanoss/reach/pull/247) shares repeated Java candidate sets. With the released engine, the patched CLI finished with a warm graph cache in 268 seconds but ran out of memory starting from an empty cache. With both patches the [cold run](suite-e-real/2026-12-31-dependency-follow-up/scanner/conductor/combined/scans.tsv) completed in 1,564 seconds and returned the same 3,539 findings. The cgroup reached its 12 GiB limit. This leaves little margin for another machine. For the agent check we pinned the first warm export made with the final CLI patch and the released engine. It found 23 of 39 sites, 12 with the verdict in the key. We inspected that result before registering the new agent sessions. This measures the value of the recovered inventory conditional on the scan succeeding.

## Do agents benefit when the missing inventories are available?

These checks use fresh controls on the affected applications. Each condition has three new sessions per application. Compare each tool with the new code-only control in its own set. Time, list cost and tool calls are medians, excluding scan preparation. They do not measure a deployed service change.

### Memos and rclone

[All 18 sessions](suite-e-real/2026-12-31-dependency-follow-up/tables.md#supplemental-go-recovery-check--three-repetitions) used the same code and source trees as before. C and C+ had access to the recovered inventories.

| Access | Exact site | Site and verdict | Supported claims | Seconds | List USD | Tool calls |
|---|---:|---:|---:|---:|---:|---:|
| A | 125/183 (68.3%) | 97/183 (53.0%) | 492/553 (89.0%) | 164.7 | 0.524 | 19 |
| C | 114/183 (62.3%) | 107/183 (58.5%) | 308/463 (66.5%) | 123.6 | 0.559 | 16.5 |
| C+ | 123/183 (67.2%) | 107/183 (58.5%) | 467/685 (68.2%) | 185.0 | 0.782 | 24 |

Both inventory conditions produced ten more matches with a correct verdict than A. The gain appeared in both applications. At the 93 opportunities where an inventory record agreed with the key, A had 75 correct verdicts, C had 93 and C+ had 89. C+ located all 120 opportunities with an exact record and three of the other 63. A located the same 120 and five of the other 63. In one [rclone session](suite-e-real/2026-12-31-dependency-follow-up/go-recovery/control/runs/real/go-r-rclone/dep-reach-real/C/3/run.json), C made nine inventory calls and never used its shell.

**Claim precision remained a problem.** The [source checks](suite-e-real/2026-12-31-dependency-follow-up/go-recovery/evidence/README.md) confirmed that 91 citations in C and 72 in C+ pointed to modules present in the manifests but missing from the prepared builds. The separate check of third-party calls supported another 27 and 56 citations respectively. Even then, 37 located citations in C and 90 in C+ remained unsupported. These include references to functions and type conversions.

The replay after A added no exact matches or correct verdicts. Of 94 proposals, 56 were outside the scoring scope. The original index supported 17 of the remaining 38, and the check with the additional typed calls supported 35. This illustrates how a proposal can be backed by source without adding a previously missed site in the key.

### Conductor

The [nine new sessions](suite-e-real/2026-12-31-dependency-follow-up/tables.md#supplemental-conductor-recovery-check--three-repetitions) used the recovered 3,539-record inventory in both tool conditions. The same 39 labelled sites contributed 117 opportunities per condition.

| Access | Exact site | Site and verdict | Supported claims | Seconds | List USD | Tool calls |
|---|---:|---:|---:|---:|---:|---:|
| A | 72/117 (61.5%) | 57/117 (48.7%) | 132/140 (94.3%) | 110.4 | 0.371 | 14 |
| C | 31/117 (26.5%) | 29/117 (24.8%) | 72/190 (37.9%) | 108.0 | 0.516 | 14 |
| C+ | 53/117 (45.3%) | 50/117 (42.7%) | 106/108 (98.1%) | 93.5 | 0.455 | 17 |

C missed all 48 opportunities without an exact inventory record and all 30 where the inventory had an unknown verdict. A found 27 and 18 respectively. C+ found 16 and nine. In the [first C answer](suite-e-real/2026-12-31-dependency-follow-up/java-recovery/control/runs/real/java-r-conductor/dep-reach-real/C/1/answer.md) the agent explicitly said it had relied on the scanner without opening the source files or tracing the paths itself. In C the client saved 15 of 27 inventory replies to disk. In C+ it saved none of 17. Median non-inventory attempts were 14 for A, five for C and 11 for C+.

C had found 60/117 sites in the matched set with the failed scan. With the recovered inventory it found 31/117. C+ moved in the opposite direction, from 27 to 53. These were different sessions. Results varied even within one condition. For example, the fresh A answers found 11, 28 and 33 sites. The short series cannot establish what the same agent session would have done with different input.

#### Why precision fell to 37.9%

All [263 C citations](suite-e-real/2026-12-31-dependency-follow-up/scanner/gradle-scope/citations.tsv) overlapped an inventory record by component, version, file and lines. The scorer excluded 73 provider citations. Of the 190 assessed, 72 had support in the frozen index. The other 118 split into three groups.

- **17** cited artifacts outside the server runtime. The prepared sources lacked those files.
- **52** named the right artifact at another version. Commons Codec alone accounted for 39. The workspace scan used 1.15 and the server used 1.21.0.
- **49** cited the server's version of Spring Security Crypto. In 45 the inventory match text did not occur literally at the cited location. The other four had matching text without an overlapping call in the reference index.

The [offline Gradle comparison](suite-e-real/2026-12-31-dependency-follow-up/scanner/gradle-scope/README.md) found a mismatch for 56 of 456 server artifacts. The workspace supplied several candidates for many modules and the reachability request took one version per package URL. Five server versions were absent from the workspace export altogether. Scoping a temporary export to the server's own runtime matched all 456. We tested the manifest only. The agent sessions used the original recovered inventory.

Version drift can also **inflate** the score. The frozen matcher can credit the same path and line at another version. In a separate [version check](suite-e-real/2026-12-31-dependency-follow-up/evidence/README.md#claims-at-another-version), treating such explicit mismatches as unsupported would take C from 72 to 48 supported claims and from 31 to 23 exact matches. C+ would lose four supported claims and two exact matches. The initial 135-session comparison had no such change.

The [independent second pass](suite-e-real/2026-12-31-dependency-follow-up/java-recovery/evidence/additions.tsv) on the three new A answers raised exact matches from 72 to 82/117 (70.1%) and correct verdicts from 57 to 66/117. It proposed 443 additions. The scorer ignored 393 and supported 29 of the remaining 50. Combined precision fell to 161/190 (84.7%). A source check still leaves the need to verify the operation and the path.

## How to use this result

1. **Check coverage before relying on the inventory.** An exit code of zero can hide a missing ecosystem. Check the dependency phase, the requested versions and any unanswered packages. When the target was skipped or the scan failed, perform the source search on its own. Record the missing coverage.
2. **Finish the source search before reconciling inventory results.** For large dependency trees, scope both sources to the same build and list the exclusions explicitly. Keep the independent answer. Inspect [additional candidates](suite-e-real/2026-12-31-dependency-follow-up/README.md#adding-evidence-after-independent-search) in a second pass and check the path from the actual entry point before accepting a verdict.
3. **Keep the cost of obtaining the inventory visible.** Reuse cached graphs where possible. Measure a first scan and a repeat separately. The agent medians in this study assume an available inventory. An agent that saves a minute can still take much longer overall when a local scan must run first.

## What remains uncertain

Nine applications, one agent configuration and repeated measurements of the same sites give limited evidence about other languages, projects or models. The additional Go and Java cases were selected because the first scans had failed to supply useful coverage. Their fresh controls can differ substantially from the earlier answers. There is no randomized comparison that isolates each scanner and tool change. The live service can change between requests.

The key covers a subset of calls and entry points. Static paths, build options and runtime configuration can disagree. The supported-claim index can miss legitimate calls, and its precision measure does not test the stated verdict. No model judge was used here. The original measurements, including incomplete inventories and unsupported claims, remain in the [first score](suite-e-real.md).
