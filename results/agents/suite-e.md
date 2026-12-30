# Suite E: an agent with and without the crypto-finder inventory

> This page preserves the original 2026-12-21 experiment. The [v1.11.1 replication](suite-e-v1.md) repeats both run sets with the new engine and hybrid dependency inventories. The earlier fixture scans used local analysis and covered all 15 pairs.

Suite E asks whether the same agent answers questions about a project's cryptography better, faster and cheaper when it can query a crypto-finder inventory than when it only searches the code. The rules are in [METHODOLOGY.md](../../METHODOLOGY.md#suite-e), frozen before any agent ran. This page reports the first run set, [2026-12-21-claude-sonnet-5-5](suite-e/2026-12-21-claude-sonnet-5-5/README.md): 540 runs of Claude Code 2.1.352 with `claude-sonnet-5-5`. A second run set, [with a free shell in a container](#second-run-set-a-free-shell), repeats arms A and C with 360 runs. It changed how the dependencies result reads.

## Summary

| | A, code only | B, inventory only | C, inventory and code |
|---|---|---|---|
| **Real repositories** (10 repos, 3 questions, 90 runs per arm) | | | |
| Found, of the known crypto (pooled recall) | 77.0% (485/630) | 80.8% (509/630) | **83.2%** (524/630) |
| Right, of the claims made (claim precision) | 94.9% (814/858) | **97.4%** (849/872) | 95.5% (842/882) |
| Cost per question, median | USD 0.045 | **USD 0.024** | USD 0.034 |
| Time per question, median | 15.1 s | **10.5 s** | 12.8 s |
| **Dependencies** (30 fixtures, 1 question, 90 runs per arm) | | | |
| Found, of the crypto inside dependencies | 86.4% (114/132) | **100%** (132/132) | 99.2% (131/132) |
| Reachable and unreachable twin both right | 36 of 45 pairs | **45 of 45** | **45 of 45** |

- **On real repositories the gain in what the agent finds is small and comes from one repository.** Pooled over all runs, the agent with the inventory and the code finds 6.2 points more than the agent with the code alone, and the agent with the inventory alone 3.8 points more. One repository, go-c-caveman, holds a third of the items and all of that gain. Without it the code-only agent finds more: 82.1% (340/414) against 77.8% with the inventory alone and 80.4% with both.
- **The inventory makes each question cheaper and faster.** The inventory-only agent costs about half as much per question (USD 0.024 against 0.045) and answers in two thirds of the time, with a third of the tokens.
- **Claim precision did not fall with the inventory, as far as this judge can tell.** The point estimates are 97.4% and 95.5% against 94.9%. The judge that decides part of them agreed with a second reviewer on 56% of a sample, so it cannot rank the arms.
- **The inventory alone is not enough for every question.** On "is this repository ready for post-quantum cryptography" the inventory-only arm finds less than the code-only arm (74.5% against 80.1%). It cannot find what the inventory lacks: 25 of the 210 items of the answer key are not in the inventory, and arm B never found any of them.
- **On dependencies the inventory gives exact lines. It does not find more in fixtures this small.** The arms with the inventory get all 45 pairs right and the code-only arm 36, when a claim must give the right line. By file, algorithm and verdict, the code-only arm gets 43 of 45, and 45 of 45 in the second run set. It knows what the application reaches and often gives the wrong line for it.
- **The time does not include the scan.** crypto-finder took a median of about 100 seconds per repository to build the inventory. An agent that scans first and answers one question is slower than the code-only agent. The scan pays off when the inventory is already there.
- **The code-only agent is already at 77% here.** Why the gap is this small was not tested. The questions name things a search finds, and the code arms ran with a restricted shell (below).

Every figure below is from [score.md](suite-e/2026-12-21-claude-sonnet-5-5/score.md). Recall on real repositories is **pool recall**: it counts only the crypto that some tool or a grep found when the suite C answer key was built, and crypto-finder was one of those tools. It favours the arms with the inventory. The files view below does not have that tilt.

## Second run set, a free shell

The first run set refused most shell commands of arms A and C. The [second run set](suite-e/2026-12-21-claude-sonnet-5-5-container/README.md) runs both arms again, each agent in a container where no command is refused and only the model provider can be reached. Its rules were [written before it ran](../../METHODOLOGY.md#suite-e-container-run-set). Arm B has no shell and was not repeated. No shell command was refused in it.

| | A, first run set | A, free shell | C, first run set | C, free shell |
|---|---|---|---|---|
| Real repositories, found (pooled recall) | 0.770 (485/630) | 0.684 (431/630) | 0.832 (524/630) | 0.805 (507/630) |
| Without go-c-caveman | 340 / 414 | 305 / 414 | 333 / 414 | 332 / 414 |
| Claim precision | 0.949 (814/858) | 0.887 (719/811) | 0.955 (842/882) | 0.967 (871/901) |
| Cost per question, median | USD 0.045 | USD 0.048 | USD 0.034 | USD 0.035 |
| Seconds per question, median | 15.1 | 17.2 | 12.8 | 14.0 |
| Dependencies, found | 0.864 (114/132) | 0.553 (73/132) | 0.992 (131/132) | 1.000 (132/132) |
| Dependencies, pairs right | 36 / 45 | 27 / 45 | 45 / 45 | 45 / 45 |

**The free shell lowered the score of the code-only arm. Most of that is wrong locations, not missed cryptography.** The answers were read to find out why:

- **Dependencies.** The agent now reads several files with one `cat` or `cat -n`, which numbers the lines across files, and works out the line in each file by itself. It often gets it wrong. It names the right file, algorithm and verdict as often as before.
- **Real repositories.** One run lost 30 items at once. In `python-c-graphify`, `md5-sha1`, repetition 1, the agent changed directory and wrote its paths relative to the new one. It says so in its answer, and the rules score the paths as written. The other two repetitions found all 30. Without that one run arm A has 431 of 600 (0.718), a precision of 719 / 781 (0.921), and over the nine repositories other than go-c-caveman 305 of 384 (0.794) against 0.802 for arm C.

[scripts/suite-e-location-view.py](../../scripts/suite-e-location-view.py) counts the answers again with the lines ignored. It was written after both scores were seen, so it explains them and does not replace them.

| By file and algorithm, lines ignored | A, first | B, first | C, first | A, free shell | C, free shell |
|---|---|---|---|---|---|
| Real repositories, named | 0.817 (515/630) | 0.852 (537/630) | 0.871 (549/630) | 0.767 (483/630) | 0.849 (535/630) |
| Dependencies, named | 0.909 (120/132) | 1.000 (132/132) | 0.992 (131/132) | 0.909 (120/132) | 1.000 (132/132) |
| Dependencies, pairs right | 43 / 45 | 45 / 45 | 45 / 45 | 45 / 45 | 45 / 45 |

What holds in both run sets:

- **The inventory makes the agent cheaper and faster.** Arm C costs about a quarter less per question than arm A, without the scan.
- **The inventory gives locations that can be trusted.** All 132 dependency items have the right line in arm C of the second run set. Someone who acts on the answer needs the line.
- **The inventory does not show that it finds more cryptography.** On dependencies the arms are close once lines are ignored. On real repositories arm C is ahead in the pool, which favours it, and level with arm A outside go-c-caveman once the one run with wrong paths is set aside.

Two more differences between the run sets. In the first one the work directory of a dependency fixture carried its name, which ends in `reachable` or `unreachable`, so arms A and C could read the answer in a path. In the container every entry is at the same path, and arm A did not get worse at the verdict. And the claims of the second run set were judged by the same adjudicator (47 of 50 against the ground truth), without a second reviewer.

## Real repositories

Ten repositories of suite C, at the same commits. Three questions, three repetitions, three arms: 270 runs. The answer key is the suite C pool ground truth, narrowed per question by the rules of the methodology, with 138 verdict labels added in `groundtruth/E/`.

### All questions

| Arm | Runs | Found / expected | Recall pooled | Recall median [min, max] | Supported / scored | Claim precision | Strict precision | Files recall pooled |
|---|---|---|---|---|---|---|---|---|
| A | 90 | 485 / 630 | 0.770 | 0.800 [0.000, 1.000] | 814 / 858 | 0.949 | 0.931 | 0.814 |
| B | 90 | 509 / 630 | 0.808 | 0.757 [0.000, 1.000] | 849 / 872 | 0.974 | 0.967 | 0.845 |
| C | 90 | 524 / 630 | 0.832 | 0.839 [0.000, 1.000] | 842 / 882 | 0.955 | 0.948 | 0.806 |

| Arm | Cost USD, median [min, max] | Seconds, median [min, max] | Seconds with the scan, median | Tool calls, median [min, max] | Tokens, median |
|---|---|---|---|---|---|
| A | 0.045 [0.006, 0.170] | 15.1 [5.7, 38.9] | n/a | 3 [1, 12] | 32,346 |
| B | 0.024 [0.006, 0.168] | 10.5 [4.1, 35.2] | 113.9 | 3 [1, 7] | 13,074 |
| C | 0.034 [0.006, 0.182] | 12.8 [4.2, 38.0] | 113.6 | 4 [2, 11] | 30,142 |

| Difference | Recall pooled | Recall median | Claim precision pooled | Cost USD median | Seconds median | Tool calls median |
|---|---|---|---|---|---|---|
| B − A | +0.038 | −0.043 | +0.025 | −0.021 | −4.5 | 0 |
| C − A | +0.062 | +0.039 | +0.006 | −0.011 | −2.2 | +1 |

The median recall of arm B is below that of arm A while its pooled recall is above. Arm B does better on the entries with many items and worse on several with few. Over the 18 entry and question cells that have expected items, B is above A in 5, equal in 8 and below in 5. C is above A in 7, equal in 8 and below in 3. No significance test is run: with 10 repositories and 3 repetitions it would not mean much.

**Files recall** is the view that does not depend on any tool: it counts the assets of the hand-annotated sample files of suite C (`groundtruth/C/<entry>.yaml`). It is small. There the three arms are within 4 points of each other (0.814, 0.845, 0.806), and the arm with inventory and code is the lowest. So the 6-point gain of arm C on the pool is partly the tilt of the pool.

### By question

| Question | Arm | Found / expected | Recall pooled | Supported / scored | Claim precision | Cost USD median | Seconds median |
|---|---|---|---|---|---|---|---|
| `pqc-ready`: every quantum-vulnerable public-key use | A | 113 / 141 | 0.801 | 308 / 328 | 0.939 | 0.053 | 18.1 |
| | B | 105 / 141 | 0.745 | 282 / 285 | 0.989 | 0.039 | 11.2 |
| | C | 124 / 141 | 0.879 | 307 / 318 | 0.965 | 0.037 | 13.5 |
| `md5-sha1`: where MD5 or SHA-1 is used, and where it is safe | A | 204 / 219 | 0.932 | 220 / 220 | 1.000 | 0.021 | 9.2 |
| | B | 202 / 219 | 0.922 | 204 / 204 | 1.000 | 0.012 | 6.5 |
| | C | 202 / 219 | 0.922 | 207 / 207 | 1.000 | 0.017 | 8.3 |
| `pk-audit`: key exchange, signatures and certificates, with a flag | A | 168 / 270 | 0.622 | 286 / 310 | 0.923 | 0.059 | 19.5 |
| | B | 202 / 270 | 0.748 | 363 / 383 | 0.948 | 0.034 | 14.3 |
| | C | 198 / 270 | 0.733 | 328 / 357 | 0.919 | 0.041 | 15.4 |

- **`pqc-ready`.** The inventory alone loses 5.7 points and the inventory with the code gains 7.8. The agent with both reads the inventory first and then searches for what it lacks.
- **`md5-sha1`.** No difference. `md5` and `sha1` are words a search finds.
- **`pk-audit`.** The inventory gains 11 to 13 points. This is the broad question: certificates, protocols and keys are spread over many calls, and the code-only agent stops after a median of 3.5 tool calls.

**Verdicts.** For `md5-sha1` the agent says whether each use is safe, and for `pk-audit` whether each algorithm is flagged. Where the claim matched a labelled item, the verdict was right in 89% to 96% of the cases in every arm (A 0.955 and 0.898, B 0.910 and 0.891, C 0.955 and 0.909, for `md5-sha1` and `pk-audit`). The inventory does not make the agent judge better. It makes it find more, so over all labelled items of `pk-audit` the share with a right verdict is 0.489 for A, 0.678 for B and 0.667 for C.

### By repository

Counts over the three questions and three repetitions.

| Entry | A found / expected | B found / expected | C found / expected | A unsupported | B unsupported | C unsupported |
|---|---|---|---|---|---|---|
| go-c-caveman | 145 / 216 | 187 / 216 | 191 / 216 | 8 | 2 | 7 |
| go-c-ollama | 38 / 48 | 33 / 48 | 41 / 48 | 2 | 0 | 1 |
| java-c-jadx | 8 / 18 | 15 / 18 | 15 / 18 | 2 | 0 | 1 |
| java-c-mall | 0 / 0 | 0 / 0 | 0 / 0 | 4 | 0 | 3 |
| javascript-c-firecrawl | 73 / 78 | 60 / 78 | 67 / 78 | 0 | 6 | 7 |
| javascript-c-freecodecamp | 3 / 6 | 3 / 6 | 3 / 6 | 0 | 0 | 0 |
| python-c-graphify | 90 / 90 | 90 / 90 | 90 / 90 | 0 | 0 | 0 |
| python-c-yt-dlp | 125 / 165 | 118 / 165 | 114 / 165 | 6 | 3 | 9 |
| rust-c-cc-switch | 3 / 3 | 3 / 3 | 3 / 3 | 1 | 12 | 12 |
| rust-c-clash-verge-rev | 0 / 6 | 0 / 6 | 0 / 6 | 21 | 0 | 0 |

One repository, go-c-caveman, holds a third of the expected items and all of the gain: over the other nine, arm A finds 340 of 414, arm B 322 and arm C 333. The inventory arms lose on javascript-c-firecrawl and python-c-yt-dlp. In rust-c-cc-switch the inventory arms make 12 unsupported claims and the code-only arm 1; in rust-c-clash-verge-rev it is the other way round, 0 against 21.

## Dependencies

Thirty fixtures of suite B: an application with two or three libraries behind it, in five languages, as 15 pairs of a reachable program and its unreachable twin. One question: which cryptography inside the dependencies does the application reach from its entry point, and which does it never call. Snyk's benchmark names cryptography inside libraries as the largest gap of its inventory and has no such question.

| Arm | Found / expected | Recall | Supported / scored | Claim precision | Pairs right | Unreachable claimed reachable | Cost USD median | Seconds median | Tool calls median |
|---|---|---|---|---|---|---|---|---|---|
| A | 114 / 132 | 0.864 | 116 / 122 | 0.951 | 36 / 45 (0.800) | 2 / 81 | 0.027 | 12.3 | 7 |
| B | 132 / 132 | 1.000 | 132 / 132 | 1.000 | 45 / 45 | 0 / 81 | 0.015 | 7.1 | 2 |
| C | 131 / 132 | 0.992 | 131 / 132 | 0.992 | 45 / 45 | 0 / 81 | 0.026 | 12.5 | 4 |

- A pair is right when, in one repetition, every asset of the reachable program is claimed reachable and every asset of its twin is claimed unreachable.
- With the inventory the agent answers in 2 tool calls instead of 7. With the scan included, the median time of arm B is 21.1 s; the two Rust web fixtures took 29 minutes each to scan.
- All 18 misses of arm A are in the Java fixtures (18 found of 36). In Go, JavaScript, Python and Rust arm A found 96 of 96. In Java it made 24 claims where the key has 36 items. It often reported one use where the key has two assets on adjacent lines, and a claim matches one asset. Six of its claims carry line numbers past the end of the file: in 7 of the 13 Java runs with a miss the agent had read several files with one `cat -n`, which numbers the lines across files.
- So part of arm A's gap is granularity, not blindness: it found the call and described it more coarsely than the key. The arms with the inventory copy the key's granularity from the tool.
- This track is an upper bound for the inventory. The ground truth of these fixtures is the same that crypto-finder scores 45 of 45 on in suite B, each fixture has a handful of source files, and the libraries are part of the checkout. It shows that the agent uses reachability when the inventory has it right. It does not show how often the inventory has it right on real dependency trees.

**The first score of this track was different, and wrong for arm A.** The frozen rule required a claim to name its component as the ground truth does. In the Python fixtures arm A named the component by its import name (`libb`) where the ground truth has the distribution's name (`cbench-deadfn-libb`), and 21 claims with the right file were ignored. The arms with the inventory copy the name from it. The rule was changed after the first score, on 2026-12-21, and the run set was scored again from its stored answers ([change log](../../METHODOLOGY.md#change-log)). Only arm A changed:

| Arm A, dependencies | Found / expected | Recall | Pairs right |
|---|---|---|---|
| First score, [score-first.md](suite-e/2026-12-21-claude-sonnet-5-5/score-first.md) | 94 / 132 | 0.712 | 28 / 45 |
| After the change | 114 / 132 | 0.864 | 36 / 45 |

## How the claims were checked

Every claim needs a file and a line range. A claim is supported when the ground truth has an asset of the same algorithm family on those lines or within 3 lines of them. A claim that points nowhere is unsupported. Every other claim on a real repository goes to an adjudicator, `claude-sonnet-5-5`, which reads the code without knowing the arm.

| Arm, real repositories | Supported by the ground truth | Adjudicated supported | Adjudicated indirect | Unsupported by rule | Adjudicated unsupported |
|---|---|---|---|---|---|
| A | 714 | 85 | 15 | 2 | 42 |
| B | 796 | 47 | 6 | 0 | 23 |
| C | 775 | 61 | 6 | 0 | 40 |

**The adjudicator is the weak part of this result.**

| Sample | Claims | Agreement |
|---|---|---|
| Claims the two-annotator ground truth supports, given to the adjudicator blind | 50 | 45 / 50 (0.900) |
| Claims the adjudicator judged, judged again by a second reviewer who did not see its verdict | 50 | 28 / 50 (0.560) |

- The second reviewer is also `claude-sonnet-5-5`, in a separate session. Of the 25 claims the adjudicator supported it rejected 15, and of the 25 the adjudicator rejected it supported 7. Most disagreements are about one question: is a TLS client builder, a cipher list or a key-set resolver a use, or configuration.
- **No person scored a sample.** Snyk's benchmark reports that its judge matched hand scoring on 338 of 348 claims. This run set has no equivalent. The `human` column of [judge-agreement.tsv](suite-e/2026-12-21-claude-sonnet-5-5/judge-agreement.tsv) is empty, and `cbench agent-score` reports agreement against it once someone fills it in.
- So the claim precision above has a range. If every adjudicated claim were wrong, precision would be 0.832 for A, 0.913 for B and 0.879 for C. If every one were right, 0.998, 1.000 and 1.000. The part the ground truth supports is larger in the arms with the inventory. That part does not depend on the adjudicator, and it carries the same tilt as pool recall.

## Misses by cause

An item is a miss for an arm when none of its runs found it. The answer key has 254 items: 210 on real repositories and 44 in the dependency fixtures. The inventory holds 185 of the 210 and all 44.

| Arm | Items never found | Cause |
|---|---|---|
| A | 26 | 21 on real repositories that no run of arm A reported; 17 of them are in the inventory. 5 in the Java fixtures (see the dependencies section). The transcripts were not read to find out why the 21 were not reported. |
| B | 32 | 25 are not in the inventory, so the agent could not see them. 7 are in the inventory and the agent did not report them. |
| C | 22 | 17 are not in the inventory and the agent did not find them in the code either. 5 are in the inventory and the agent did not report them. |

- **What the inventory lacks.** The 25 items are 17 distinct uses, since one use can be expected by two questions. 14 of the 25 are in python-c-yt-dlp: RSA encryption and HMAC in extractors and tests. The rest are Ed25519 signing in go-c-ollama and rust-c-clash-verge-rev, and single uses in four repositories. The code-only arm found 21 of the 25 in at least one run. Arm C found 8 by searching, which is why it beats arm B.
- **What all arms miss.** 6 items: an ECDSA call in a test of go-c-caveman and the Ed25519 call of rust-c-clash-verge-rev's updater, each expected by two questions, and one item each in go-c-ollama and javascript-c-freecodecamp.
- **In the inventory, not reported.** The 7 items of arm B are 4 uses: the ECDSA call above, two RSA calls in tests of javascript-c-firecrawl and an MD5 in a python-c-yt-dlp extractor. The inventory had them and no run of arm B listed them. The transcripts were not read to find out why.

## Run health

| Arm | Runs | Status | Network commands | Calls with a path outside the work directory | Work directories changed | Tool calls refused |
|---|---|---|---|---|---|---|
| A | 180 | ok 180 | 0 | 14 | 0 | 122 |
| B | 180 | ok 180 | 0 | 0 | 0 | 0 |
| C | 180 | ok 180 | 0 | 17 | 0 | 58 |

- No run timed out, hit its spend limit or ended without an answer block. The run set stopped once at the subscription's usage cap and was continued after the window reset.
- The 31 calls with an outside path were read one by one: they are search patterns that look like paths (`/pip/`, `/target/`) and `cd` commands that stay inside the work directory. No call reached the benchmark repository, the ground truth or another checkout.
- **The shell was mostly refused.** The setting that keeps the file tools inside the work directory also checks shell commands, and it refused the ones it could not check: 112 of the 146 shell calls of arm A and 58 of the 63 of arm C, mostly compound commands that start with `cd`. The agent went on with `Read`, `Grep`, `Glob` and simple commands. Arms A and C are therefore "file tools and a restricted shell", not a free shell.

## Against Snyk's Evo CBOM benchmark

The design follows [Snyk's benchmark](https://snyk.io/blog/evo-cbom-post-quantum-benchmark/) (published 2026-12-18). The numbers are not comparable, and this page does not put them side by side.

| | Snyk, Evo CBOM | This run set |
|---|---|---|
| Code | Snyk's own repositories: 3 small, 2 large, and an estate of 887 | 10 public repositories at pinned commits, and 30 public fixtures |
| Inventory | Evo CBOM, built by agents; Snyk reports it finds 75% of the uses at 78% precision | crypto-finder 0.54.0, rules and a call graph; on these repositories it holds 88% of the key's items |
| Arms | without, inventory only (MCP), inventory and source | the same three |
| Questions | 3 | the same 3, reworded, and 1 on dependencies |
| Agent | Claude Opus and Fable, versions not given | Claude Code 2.1.352, `claude-sonnet-5-5` |
| Runs | 108 | 540 |
| Answer key | written by hand by one author; for the estate, sampled from Evo CBOM itself | suite C pool ground truth by two annotators, and suite B ground truth |
| Judge | Opus; matched hand scoring on 338 of 348 claims | Sonnet; 45 of 50 against the ground truth, 28 of 50 against a second reviewer, no hand scoring |
| Published | the post | prompts, commands, transcripts, answers, verdicts, inventories and scoring code |

- **Direction.** Both find that the inventory lowers cost and time per question. Snyk finds that it raises coverage in every setting; here it does on the pooled count, and not on nine of the ten repositories; on dependencies the difference is mostly in the line numbers.
- **Size of the effect.** Snyk reports gains of 20 to 30 points. Here they are 4 to 6. The code-only agent starts at 77% here; Snyk's started at 50% to 71% on far larger code.
- **Precision.** Snyk reports that claim precision fell to 80% to 90% with Evo CBOM in some estate runs. Here it did not fall: 97.4% with the inventory alone against 94.9% without. The adjudicator's low agreement limits how much this says.
- **Libraries.** Snyk names cryptography inside libraries as its largest gap. The dependencies track shows what an inventory with reachability does for the agent when it is right, on fixtures.

## What this does not prove

- **It is small.** Ten repositories, three questions, three repetitions, one model. One repository carries a third of the items and the whole recall gain.
- **Pool recall favours the inventory.** crypto-finder helped build the answer key. On the hand-annotated sample files the three arms are within 4 points.
- **The adjudicator is not reliable enough to rank the arms on precision.** Two readers of the same model agreed on 56% of a sample, and no person scored one.
- **The code-only arm was held back in the first run set.** Most of its shell calls were refused. The second run set removed that limit. In both it ran at the agent's default effort and stopped after a median of 3 tool calls. A different agent, model or prompt could search further. The arms could not search the web or GitHub either, which Snyk's could.
- **The inventory is incomplete.** It lacks 12% of the key's items on real repositories, and the key itself is not all the cryptography in them.
- **The dependencies track is an upper bound.** Its fixtures are small, their libraries are in the checkout, and crypto-finder scores full marks on them in suite B. Its key has the granularity of the tool. Reachability on real dependency trees is not measured here.
- **Exact lines weigh a lot.** The key needs the line of a call, and an inventory hands the agent that line. Part of what recall and pairs measure is the bookkeeping of lines, as the second run set shows.
- **Model variance is not controlled.** Claude Code has no temperature setting. Three repetitions give a range, and the ranges overlap in most cells.
- **Time and cost are for these runs.** A median run took 10 to 20 seconds and cost 2 to 5 cents. Nothing here says how the difference grows with the size of the code.
- **The rule for dependency claims changed after the first score.** The change is dated, both scores are published, and it raised the code-only arm.

## Reproduce

```bash
scripts/run-agent-suite-e.sh /path/to/crypto-finder-0.54.0 /path/outside/the/repo RUN_ID claude-sonnet-5-5
cbench agent-judge --run results/agents/suite-e/RUN_ID --corpus /path/outside/the/repo/corpus --model claude-sonnet-5-5
cbench agent-score --run results/agents/suite-e/RUN_ID --corpus /path/outside/the/repo/corpus --inventory results/agents/suite-e/inventory
```

The scans need a SCANOSS API key. The published inventories under `suite-e/inventory/` let arms B and C run without one. The [run record](suite-e/2026-12-21-claude-sonnet-5-5/README.md) has the exact commands, versions and deviations of this run set.
