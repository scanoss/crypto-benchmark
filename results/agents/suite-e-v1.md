# Suite E with crypto-finder v1.11.1

**On ten public repositories, adding an existing inventory to code raised exact recall by 12.2 percentage points on the host and 10.2 points in containers.** The biggest improvement on the host came from the key and certificate audit. On the question specifically about quantum-vulnerable public-key uses, the combined arm found four fewer items on the host and one more in containers.

The combined arm answered a repository question faster in both settings once the inventory was available. With a fresh scan charged to each question, it was slower. On the dependency fixtures, the combined arm gave better locations, but the code-only arm got more pairs right when the file and algorithm sufficed. The inventory missed the location of 16 of the 44 fixture items.

Claude Code 2.1.352 ran `claude-sonnet-5-5` in 900 sessions on 2026-12-30. These are the first scores with this scanner release. The [original scores](suite-e.md) remain available.

A uses source, B uses the inventory, and C uses both. The host gives A and C a restricted set of shell commands. The container gives them a shell inside an isolated working tree. Inventory access is through the same read-only tool. B ran only on the host. The comparison uses the A baseline from the same setting. Container time includes startup. Some host dependency caches are absent from the container.

The [pre-registered replication](../../METHODOLOGY.md#agent-replication) keeps the [questions and inputs](../../corpus/suite-e.yaml), the [key](../../METHODOLOGY.md#suite-e-answer-key) and the [scoring rules](../../METHODOLOGY.md#suite-e-scoring) of the [earlier experiment](suite-e.md). The [archived inventories](suite-e/inventory-v1.11.1-v2.0.18/) come from [these scans](../crypto-finder/v1.11.1-v2.0.18/README.md) with ruleset `v2.0.18`. Project scans include tests. The dependency fixtures use the production API and local fallback.

- **Host** · [Run record](suite-e/2026-12-30-v1.11.1-claude-sonnet-5-5/README.md) · [Full score](suite-e/2026-12-30-v1.11.1-claude-sonnet-5-5/score.md) · [All runs](suite-e/2026-12-30-v1.11.1-claude-sonnet-5-5/runs.jsonl) · [Item-level misses](suite-e/2026-12-30-v1.11.1-claude-sonnet-5-5/items.tsv) · [Judge sample](suite-e/2026-12-30-v1.11.1-claude-sonnet-5-5/judge-agreement.tsv)
- **Container** · [Run record](suite-e/2026-12-30-v1.11.1-claude-sonnet-5-5-container/README.md) · [Full score](suite-e/2026-12-30-v1.11.1-claude-sonnet-5-5-container/score.md) · [All runs](suite-e/2026-12-30-v1.11.1-claude-sonnet-5-5-container/runs.jsonl) · [Item-level misses](suite-e/2026-12-30-v1.11.1-claude-sonnet-5-5-container/items.tsv) · [Judge sample](suite-e/2026-12-30-v1.11.1-claude-sonnet-5-5-container/judge-agreement.tsv)

The scanner ran one project at a time under a 12 GiB memory cap, with swap disabled and at most two CPUs. The dependency API received the public fixture metadata and call sites. The initial local fallback cache was empty and subsequent scans reused it. Each agent container had one CPU and 3 GiB, with up to two sessions in parallel. These limits describe the test environment. We did not measure the minimum RAM needed for each project.

## Reading the numbers

Each arm in each track has 90 runs. The tables report pooled rates as percentages and per-run rates as fractions. Pooled recall divides all matched expected items by all expected items, counting each repetition. Claim precision divides supported claims by assessed claims. An unsupported claim is a false positive. Within scope, a missing file or line, an invalid location or a span wider than 20 lines is unsupported. Exact matches require the right file, overlapping lines and agreement on the algorithm under the registered rules. Near matches can support a claim without earning exact recall. Strict precision additionally rejects indirect support.

A value with brackets shows the run median followed by the minimum and maximum. Recall is undefined on a question with no expected items. Precision is undefined when the agent made no assessed claims. The full scores also give paired comparisons and median changes for each question. Ignored and duplicate claims are outside the precision denominator. All deltas use unrounded values, in percentage points for rates. Costs use [prices as of 2026-12-21](../../corpus/suite-e-pricing.yaml). These are estimates for model use. They exclude the scanner, adjudication and subscription billing.

## Ten public repositories

Three questions per repository, three repetitions per arm. The 210 expected question and asset combinations give 630 opportunities per arm. Some sites count in more than one question. Recall here is relative to the suite C pool. That pool was partly built from scanner output, which favours the inventory. The questions cover public-key exposure, MD5 and SHA-1, and an audit of key exchange, signatures and certificates. The score covers uses and labelled verdicts. It does not grade the prose of a proposed migration plan.

On the host, C added 77 exact matches relative to A. The audit added 66 and the MD5/SHA-1 question added 15. C missed four more items on public-key exposure. In containers, C added 64 matches, split across the audit (+28), hashes (+35) and public-key exposure (+1). B was fastest on the host, at a median of 10.9 seconds. It had the lowest recall on the public-key exposure question.

The ten scans took **458 seconds** in total. For one question including a fresh scan, the host C median was 36.8 seconds versus 16.7 seconds for A. Reusing the inventory brought C down to 13.2 seconds. Scan charges from a service plan are outside the model cost.

| Arm | Found / expected | Pooled recall | Recall per run | Supported / assessed | FP | Precision | Strict | Precision per run | Defined precision |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| Host A | 467/630 | 74.1% | 0.780 [0.000, 1.000] | 798/843 | 45 | 94.7% | 94.2% | 1.000 [0.333, 1.000] | 72/90 |
| Host B | 540/630 | 85.7% | 0.840 [0.000, 1.000] | 864/886 | 22 | 97.5% | 97.0% | 1.000 [0.636, 1.000] | 66/90 |
| Host C | 544/630 | 86.3% | 0.960 [0.000, 1.000] | 785/811 | 26 | 96.8% | 96.1% | 1.000 [0.500, 1.000] | 67/90 |
| Container A | 481/630 | 76.3% | 0.795 [0.000, 1.000] | 775/857 | 82 | 90.4% | 89.7% | 1.000 [0.233, 1.000] | 70/90 |
| Container C | 545/630 | 86.5% | 0.960 [0.000, 1.000] | 846/883 | 37 | 95.8% | 95.0% | 1.000 [0.500, 1.000] | 69/90 |

| Arm | USD | Seconds | Seconds with one scan¹ | Tool calls | Tokens |
|---|---:|---:|---:|---:|---:|
| Host A | 0.046 [0.007, 0.172] | 16.7 [5.4, 45.3] | n/a | 3.0 [1.0, 17.0] | 33972 [12478, 170427] |
| Host B | 0.031 [0.007, 0.179] | 10.9 [4.3, 31.9] | 35.8 [14.5, 150.1] | 3.0 [1.0, 8.0] | 14716 [5868, 81528] |
| Host C | 0.029 [0.006, 0.174] | 13.2 [4.8, 30.7] | 36.8 [15.1, 148.6] | 3.0 [2.0, 9.0] | 25355 [15464, 89472] |
| Container A | 0.043 [0.008, 0.174] | 15.7 [5.7, 34.5] | n/a | 3.0 [1.0, 9.0] | 32677 [12062, 185794] |
| Container C | 0.037 [0.009, 0.181] | 14.2 [5.8, 33.4] | 37.9 [16.3, 151.6] | 4.0 [2.0, 8.0] | 32899 [14963, 105400] |

¹ This charges a full scan to each question. The experiment reused one scan across questions, arms and repetitions. The [scan log](suite-e/inventory-v1.11.1-v2.0.18/scans.tsv) lists elapsed seconds per entry.

| Change | Pooled recall | Pooled precision | Median USD | Median seconds | Median tool calls |
|---|---:|---:|---:|---:|---:|
| Host B − A | +11.6 pp | +2.9 pp | −0.015 | −5.9 | 0.0 |
| Host C − A | +12.2 pp | +2.1 pp | −0.017 | −3.5 | 0.0 |
| Container C − A | +10.2 pp | +5.4 pp | −0.006 | −1.5 | +1.0 |

### Recall by question

| Arm | Public-key exposure | MD5 or SHA-1 | Public-key audit |
|---|---:|---:|---:|
| Host A | 88.7% (125/141) | 90.9% (199/219) | 53.0% (143/270) |
| Host B | 76.6% (108/141) | 97.3% (213/219) | 81.1% (219/270) |
| Host C | 85.8% (121/141) | 97.7% (214/219) | 77.4% (209/270) |
| Container A | 83.0% (117/141) | 82.2% (180/219) | 68.1% (184/270) |
| Container C | 83.7% (118/141) | 98.2% (215/219) | 78.5% (212/270) |

### Checks against the sampled files and the verdict labels

The [sampled files](../../groundtruth/C/) have a separate key made by reading code. The verdict columns use the pool. They cover the safe-use and public-key audit questions where the key assigns a definite label. The last column also counts missing items as wrong.

| Arm | Sampled files | Correct / matched labels | Correct / all labels |
|---|---:|---:|---:|
| Host A | 98/129 | 262/275 | 262/396 |
| Host B | 124/129 | 328/354 | 328/396 |
| Host C | 126/129 | 329/346 | 329/396 |
| Container A | 106/129 | 288/301 | 288/396 |
| Container C | 124/129 | 341/350 | 341/396 |

On the host, the share of matched items with a correct verdict was 95.3% for A and 95.1% for C. C gave 67 more correct verdicts because it matched more labelled items. In containers, C gave 53 more correct verdicts than A. The sampled-file check also favoured C, but it covers just 43 question and asset combinations repeated three times.

### Where the repository totals come from

Each cell counts exact matches over all three repetitions. A cell with no expected items contributes only to the other metrics.

| Repository | Expected | Host A | Host B | Host C | Container A | Container C |
|---|---:|---:|---:|---:|---:|---:|
| go-c-caveman | 216 | 135 | 191 | 179 | 158 | 181 |
| go-c-ollama | 48 | 37 | 36 | 40 | 37 | 42 |
| java-c-jadx | 18 | 8 | 18 | 18 | 9 | 18 |
| java-c-mall | 0 | n/a | n/a | n/a | n/a | n/a |
| javascript-c-firecrawl | 78 | 77 | 67 | 72 | 72 | 70 |
| javascript-c-freecodecamp | 6 | 3 | 3 | 3 | 3 | 3 |
| python-c-graphify | 90 | 90 | 90 | 90 | 67 | 90 |
| python-c-yt-dlp | 165 | 114 | 132 | 139 | 133 | 138 |
| rust-c-cc-switch | 3 | 3 | 3 | 3 | 2 | 3 |
| rust-c-clash-verge-rev | 6 | 0 | 0 | 0 | 0 | 0 |

Caveman and yt-dlp account for 69 of the 77 extra host matches. In containers Caveman and Graphify each contributed 23 of the 64 extra matches. Firecrawl went the other way in both settings. No arm found the two expected question and asset combinations in Clash Verge Rev in any repetition.

### Sensitivity to line numbers on repositories

The [location diagnostic](../../scripts/suite-e-location-view.py) accepts path suffixes and ignores line numbers. It can conflate distinct calls in one file. It leaves the score unchanged.

| Arm | Exact | File and algorithm |
|---|---:|---:|
| Host A | 467/630 | 499/630 |
| Host B | 540/630 | 563/630 |
| Host C | 544/630 | 560/630 |
| Container A | 481/630 | 526/630 |
| Container C | 545/630 | 565/630 |

## Thirty dependency fixtures

One question asks whether the application reaches cryptography inside a library. The fixtures form 15 pairs, each tested three times per arm. A pair counts when all reachable sites on the positive side are marked reachable and the negative side has no false reachable claim. The negative side can pass by omission. The 44 expected items give 132 opportunities per arm.

With exact locations, C got 40 of 45 pairs right against 37 for A on the host, and 36 against 26 in containers. In the [location diagnostic](#sensitivity-to-line-numbers-on-dependencies), A led by two pairs on the host and three in containers. Exact citation quality changes the result. The combined arm also took slightly longer on these fixtures in both settings.

B got 27 pairs right. All 83 of its assessed claims were supported, but 36 runs had no assessed claim. The [hybrid scan records](suite-e/inventory-v1.11.1-v2.0.18/README.md) include four Go applications with zero findings and four Rust applications with rejected requests. In the two Gin applications, many findings describe framework code outside the benchmark libraries.

| Arm | Found / expected | Pooled recall | Recall per run | Supported / assessed | FP | Precision | Strict | Precision per run | Defined precision |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| Host A | 104/132 | 78.8% | 1.000 [0.000, 1.000] | 104/120 | 16 | 86.7% | 86.7% | 1.000 [0.000, 1.000] | 90/90 |
| Host B | 83/132 | 62.9% | 1.000 [0.000, 1.000] | 83/83 | 0 | 100.0% | 100.0% | 1.000 [1.000, 1.000] | 54/90 |
| Host C | 118/132 | 89.4% | 1.000 [0.000, 1.000] | 119/124 | 5 | 96.0% | 96.0% | 1.000 [0.000, 1.000] | 81/90 |
| Container A | 73/132 | 55.3% | 1.000 [0.000, 1.000] | 84/122 | 38 | 68.9% | 68.9% | 1.000 [0.000, 1.000] | 90/90 |
| Container C | 111/132 | 84.1% | 1.000 [0.000, 1.000] | 115/124 | 9 | 92.7% | 92.7% | 1.000 [0.000, 1.000] | 81/90 |

| Arm | USD | Seconds | Seconds with one scan¹ | Tool calls | Tokens |
|---|---:|---:|---:|---:|---:|
| Host A | 0.029 [0.013, 0.172] | 11.9 [6.6, 41.4] | n/a | 7.0 [2.0, 17.0] | 31071 [21171, 196672] |
| Host B | 0.012 [0.006, 1.017] | 6.3 [2.9, 163.4] | 9.1 [4.3, 165.4] | 2.0 [1.0, 18.0] | 7262 [5840, 513682] |
| Host C | 0.025 [0.007, 0.233] | 12.2 [5.0, 50.7] | 15.7 [8.0, 67.7] | 6.0 [2.0, 15.0] | 39524 [14546, 210730] |
| Container A | 0.020 [0.009, 0.142] | 9.5 [5.6, 42.1] | n/a | 3.0 [2.0, 9.0] | 27704 [18150, 179111] |
| Container C | 0.020 [0.007, 0.710] | 10.0 [4.8, 247.9] | 13.5 [7.8, 249.9] | 4.0 [2.0, 15.0] | 32974 [14430, 442990] |

¹ This charges a full scan to each question. The experiment reused one scan across questions, arms and repetitions. The [scan log](suite-e/inventory-v1.11.1-v2.0.18/scans.tsv) lists elapsed seconds per entry.

| Change | Pooled recall | Pooled precision | Median USD | Median seconds | Median tool calls |
|---|---:|---:|---:|---:|---:|
| Host B − A | −15.9 pp | +13.3 pp | −0.018 | −5.7 | −5.0 |
| Host C − A | +10.6 pp | +9.3 pp | −0.005 | +0.2 | −1.0 |
| Container C − A | +28.8 pp | +23.9 pp | −0.001 | +0.4 | +1.0 |

### Which dependency claims enter precision?

Agents could name packages beyond the benchmark libraries. The [component rule](../../METHODOLOGY.md#suite-e-scoring) ignores out-of-scope claims. A high precision on assessed claims can coexist with many statements that the key cannot check. A missing file or line on an in-scope claim counts against the agent.

| Arm | Submitted | Out of scope | Duplicate | Assessed | Runs with no assessed claims |
|---|---:|---:|---:|---:|---:|
| Host A | 233 | 110 | 3 | 120 | 0 |
| Host B | 1,659 | 1,576 | 0 | 83 | 36 |
| Host C | 830 | 702 | 4 | 124 | 9 |
| Container A | 252 | 129 | 1 | 122 | 0 |
| Container C | 1,786 | 1,661 | 1 | 124 | 9 |

### Sensitivity to line numbers on dependencies

The [location diagnostic](../../scripts/suite-e-location-view.py) accepts path suffixes and ignores line numbers. It can conflate distinct calls in one file. It leaves the score unchanged.

| Arm | Exact | File and algorithm | Pairs right, exact | Pairs right, lines ignored | False reachable, exact |
|---|---:|---:|---:|---:|---:|
| Host A | 104/132 | 120/132 | 37/45 | 44/45 | 1/81 |
| Host B | 83/132 | 83/132 | 27/45 | 27/45 | 0/81 |
| Host C | 118/132 | 123/132 | 40/45 | 42/45 | 0/81 |
| Container A | 73/132 | 120/132 | 26/45 | 43/45 | 2/81 |
| Container C | 111/132 | 121/132 | 36/45 | 40/45 | 0/81 |

## What happens at sites absent from the inventory?

This [exploratory breakdown](../../scripts/suite-e-inventory-view.py) was added after the host score. A site is present when a finding overlaps the file and expected lines or an anchor, with the [matching component](../../internal/agentscore/inventory.go) for dependencies. The overlap alone says nothing about the algorithm or verdict. B and C used the same inventory for each entry. A never received it. The table partitions the first scores and keeps every repetition.

Run `python3 scripts/suite-e-inventory-view.py "$RUN"` against either scored directory to reproduce the counts.

| Track and location overlap | Items | Host A | Host B | Host C | Container A | Container C |
|---|---:|---:|---:|---:|---:|---:|
| Repositories, overlap | 196 | 441/588 | 540/588 | 537/588 | 456/588 | 541/588 |
| Repositories, no overlap | 14 | 26/42 | 0/42 | 7/42 | 25/42 | 4/42 |
| Dependencies, overlap | 28 | 56/84 | 83/84 | 84/84 | 47/84 | 82/84 |
| Dependencies, no overlap | 16 | 48/48 | 0/48 | 34/48 | 26/48 | 29/48 |

For repository items with a matching location, C gained 96 exact matches over A on the host and 85 in containers. Where the inventory had no location, C lost 19 matches on the host and 21 in containers. B never recovered those missing items. This pattern is consistent with the agent relying on the inventory to choose where to look. It does not show why the agent stopped searching. The fixture pattern was different. C recovered fewer absent items than A on the host and three more in containers.

## Misses and agreement

A miss here means an expected item that the arm missed in all three repetitions. The counts combine the two tracks. A claim near a missed line can be useful even when its location is too imprecise for recall.

### Host

| Arm | Cause | Items | Near |
|---|---|---|---|
| A | not claimed | 49 | 0 |
| A | all misses | 49 |  |
| B | not in the inventory | 30 | 0 |
| B | in the inventory, not claimed | 9 | 0 |
| B | inventory file missing | 0 | 0 |
| B | all misses | 39 |  |
| C | not in the inventory | 12 | 0 |
| C | in the inventory, not claimed | 10 | 1 |
| C | inventory file missing | 0 | 0 |
| C | all misses | 22 |  |

| Sample | Claims | Judge vs ground truth | Judge vs second reviewer | Judge vs human |
|---|---|---|---|---|
| ground-truth | 50 | 47/50 (0.940) | n/a | n/a |
| second | 50 | n/a | 36/50 (0.720) | n/a |

### Container

| Arm | Cause | Items | Near |
|---|---|---|---|
| A | not claimed | 38 | 0 |
| A | all misses | 38 |  |
| C | not in the inventory | 14 | 1 |
| C | in the inventory, not claimed | 10 | 0 |
| C | inventory file missing | 0 | 0 |
| C | all misses | 24 |  |

| Sample | Claims | Judge vs ground truth | Judge vs second reviewer | Judge vs human |
|---|---|---|---|---|
| ground-truth | 50 | 48/50 (0.960) | n/a | n/a |
| second | 50 | n/a | 31/50 (0.620) | n/a |

### How much the judge affects precision

The adjudicator is `claude-sonnet-5-5`. The first sample contains known positives. The second reviewer, GPT-6.3 Astra, inspected the cited source with the judge’s verdict, explanation and reference hidden. The second sample is stratified by the judge's decision. This measures consistency between models and can miss systematic errors. No human reviewer has supplied labels. The run directories include blinded sheets for an independent reviewer.

On the host, the second reviewer rejected 12 of the judge’s 25 positive decisions and accepted two of its 25 negative decisions. In containers those counts were 17 and two. The reviewers differed on scope. For instance, the judge accepted an MD5 digest on a question about public keys and certificates. They also differed on whether a caller must name the algorithm when certificate verification obtains the key type from elsewhere in the program. Both judgements remain in the [host](suite-e/2026-12-30-v1.11.1-claude-sonnet-5-5/judge-agreement.tsv#L53-L76) and [container](suite-e/2026-12-30-v1.11.1-claude-sonnet-5-5-container/judge-agreement.tsv#L53-L70) samples.

The table below gives an extreme sensitivity check on repository claim precision. Hold the deterministic results fixed and assign every model-decided claim to one outcome, then the other. The [claims counts](suite-e/2026-12-30-v1.11.1-claude-sonnet-5-5/score.md#claims) and [container counts](suite-e/2026-12-30-v1.11.1-claude-sonnet-5-5-container/score.md#claims) count repeated claims each time they occur. Only repository claims go to the judge. Subtract the two adjudicated support counts from the numerator for the low endpoint, or add adjudicated unsupported claims for the high endpoint. The intervals overlap. Their endpoints are hypothetical and carry no probability.

| Arm | Judged / assessed | Precision if all judged claims fail | Precision if all pass |
|---|---:|---:|---:|
| Host A | 154/843 | 81.6% | 99.9% |
| Host B | 84/886 | 90.5% | 100.0% |
| Host C | 86/811 | 89.4% | 100.0% |
| Container A | 152/857 | 79.5% | 97.2% |
| Container C | 114/883 | 87.1% | 100.0% |

## Comparison with Snyk

[Snyk’s Evo CBOM benchmark](https://snyk.io/blog/evo-cbom-post-quantum-benchmark/) used three access modes, three questions and 108 runs, including an estate of 887 repositories. Its judge agreed with a human on 338 of 348 checks. This replication uses a different model and a read-only tool over archived inventories. It scores structured claims against pinned files and reports the library fixtures separately. A model judges the repository claims left unresolved by the deterministic rules. The precision estimates are higher with inventory access in both repository settings, but the reviewer disagreements preclude a strong claim that access prevents false positives.

## Session checks

All 900 sessions returned a result and all 900 saved answers matched their sole result event before secondary redaction. The two sets recorded zero network commands and zero changed project directories. Those checks classify recorded commands and state. They cannot exclude every possible outside interaction.

The host recorded 190 permission denials, against zero in containers. Of 40 flagged host calls with a path outside the working directory, 37 returned a tool error. The other three referenced earlier tool outputs from their own transcripts. The container runs flagged 59 calls, including searches for unavailable package caches, reads of earlier tool output and relative paths after a directory change. All sessions remain in the score.

## What this does not prove

- The experiment compares access modes within this corpus. Its percentages cannot rank scanners or be compared directly with an estate-wide exercise on different code.
- The same ten commits can be inspected again, but the public-repository pool is incomplete and is influenced by the tools that supplied it. The [question labels](../../groundtruth/E/) cover only the fields specified by the protocol. Evidence of a cryptographic call alone does not establish the correctness of a security assessment.
- A generated library fixture has different dependency resolution and reachability properties from those of a deployed application. Hybrid answers and service availability can change. The archived inventory fixes what these sessions saw.
- Three repetitions expose some variability. They do not yield a precise estimate for an unrelated repository. The CLI provides no temperature flag and the provider may change the model behind a name. A different second reviewer assessed the older sessions.
