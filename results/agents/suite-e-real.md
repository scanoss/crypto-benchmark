# Suite E · Cryptography inside real dependencies

[Run record](suite-e-real/2026-12-22-claude-sonnet-5-5-container/README.md) · [Full score](suite-e-real/2026-12-22-claude-sonnet-5-5-container/score.md) · [All 135 rows](suite-e-real/2026-12-22-claude-sonnet-5-5-container/runs.jsonl) · [Inventory and scan records](suite-e-real/inventory-v1.11.1-v2.0.18-hybrid/README.md) · [Follow-up investigation](suite-e-real-diagnosis.md)

**The agent answered faster with an inventory and found fewer sites. Adding the inventory to code reduced median time from 136.1 to 79.2 seconds and estimated median cost from USD 0.425 to 0.390. Exact recall fell from 60.5% to 47.9% and claim precision from 89.1% to 81.5%.**

The agent answered [one fixed question](../../corpus/suite-e-real.yaml) about nine public applications. Which cryptographic calls inside their dependencies can the application reach from its entry point, and which does it never reach? It had a read-only checkout and shell (A), a read-only inventory tool (B), or both (C). Each arm ran five times per application. The same Claude Code 2.1.352 container image and `claude-sonnet-5-5` model name were used throughout.

## What the agent found

The [protocol](../../METHODOLOGY.md#suite-e-real-dependencies) gives equal weight to two views. A **named** match requires the module, file and algorithm family. An **exact** match also requires overlapping source lines. The verdict columns require the correct reachability label as well. Each claim can match one site. Percentages pool over 267 labelled sites × 5 repetitions per arm, including unanswered questions.

| Arm | Named | Named + verdict | Exact | Exact + verdict | Supported / assessed claims | Unlocated | Ignored |
|---|---:|---:|---:|---:|---:|---:|---:|
| A | 61.9% | 50.6% | 60.5% | 49.3% | 2539/2850 (89.1%) | 0 | 662 |
| B | 25.9% | 21.0% | 25.3% | 20.9% | 922/1311 (70.3%) | 237 | 1257 |
| C | 49.0% | 37.1% | 47.9% | 36.3% | 2010/2466 (81.5%) | 210 | 1704 |

Claim precision measures whether a cited line overlaps a cryptographic call in the language-specific call index. It does not certify the algorithm or the reachability verdict. Unlocatable claims count against precision. Claims known to be outside the build or the scoring scope are ignored and counted. A run without an assessed claim has undefined precision. It still contributes its expected sites to pooled recall.

### Computed labels alone

The key contains 65 reachable and 202 unreachable sites. Analysis supplied 158 labels. Two model annotators had to agree on the other 109. The table below restricts the key to the computed labels. No model judges the answers on this track.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| A no inventory | 45 | 0.527 (416/790) | 0.453 (358/790) | 0.522 (412/790) | 0.448 (354/790) |
| B inventory only | 45 | 0.235 (186/790) | 0.219 (173/790) | 0.234 (185/790) | 0.218 (172/790) |
| C inventory and code | 45 | 0.418 (330/790) | 0.330 (261/790) | 0.415 (328/790) | 0.328 (259/790) |

## Run-to-run variation

Each entry is the median [minimum, maximum] over 45 sessions per arm, excluding undefined precision. USD uses the [2026-12-21 price table](../../corpus/suite-e-pricing.yaml). These values estimate agent usage at list prices. They exclude inventory generation, the scanner service, local compute and review. Tool counts include inventory queries.

| Arm | Named recall | Exact recall | Claim precision | Defined | USD | Seconds | Tool calls |
|---|---:|---:|---:|---:|---:|---:|---:|
| A | 0.667 [0.194, 0.900] | 0.649 [0.194, 0.838] | 0.947 [0.714, 1.000] | 45 | 0.425 [0.211, 1.651] | 136.1 [53.7, 504.3] | 16 [9, 43] |
| B | 0.280 [0.000, 0.900] | 0.280 [0.000, 0.850] | 0.721 [0.000, 1.000] | 40 | 0.259 [0.003, 0.850] | 37.1 [4.0, 179.6] | 8 [1, 17] |
| C | 0.611 [0.000, 0.900] | 0.611 [0.000, 0.850] | 0.946 [0.540, 1.000] | 44 | 0.390 [0.107, 1.318] | 79.2 [34.0, 340.7] | 12 [6, 26] |

### Changes from code only

Recall and precision changes use pooled percentage points. Resource changes subtract medians. A negative resource change means the agent used less.

| Comparison | Named | Named + verdict | Exact | Exact + verdict | Precision | USD | Seconds | Tool calls |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| B − A | -36.0 | -29.5 | -35.2 | -28.4 | -18.8 | -0.166 | -99.0 | -8 |
| C − A | -12.9 | -13.5 | -12.7 | -13.0 | -7.6 | -0.035 | -56.9 | -4 |

Collection dates in UTC were 2026-12-22 for A, 2026-12-30 for B and 2026-12-30 for C. A ran with up to four sessions and without the later container limits. B and C ran at most two at a time with one CPU and 3 GiB each. Provider pauses are outside session time. The CLI has no temperature control. Model routing and load can change between dates. Time differences are descriptive.

## Where matches stopped

The first three count columns partition misses when the full location and verdict are required. The counts describe what was missing in an answer. They do not prove why the agent made that choice.

| Arm | No named match | Named only, lines missed | Exact, verdict missed | Exact, right verdict |
|---|---|---|---|---|
| A | 509 | 18 | 150 | 658 |
| B | 989 | 8 | 59 | 279 |
| C | 681 | 15 | 154 | 485 |

### What the inventory could supply

This exploratory breakdown was registered before the inventory sessions. It reuses the scoring matcher on the archived inventory and groups the 267 sites once. Each arm column counts exact answers with the correct verdict over opportunities in that group. A never saw the inventory. Availability does not imply a tool query actually retrieved the record.

| Inventory evidence | Sites | A | B | C |
|---|---:|---:|---:|---:|
| No exact match | 161 | 0.352 (283/805) | 0.000 (0/805) | 0.174 (140/805) |
| Exact, wrong or unknown verdict | 58 | 0.552 (160/290) | 0.152 (44/290) | 0.383 (111/290) |
| Exact, correct verdict | 48 | 0.896 (215/240) | 0.979 (235/240) | 0.975 (234/240) |

The inventory gave an exact location and correct verdict for 48 of the 267 sites. On those sites C gained 19 correct answers over A. C lost 49 on sites with an incorrect or unknown inventory verdict and 143 on sites with no exact inventory match. These three differences sum to the 173 fewer correct answers overall. The groups differ in difficulty, and the same sites recur in five repetitions.

### Which applications accounted for the difference?

The [entry scores](suite-e-real/2026-12-22-claude-sonnet-5-5-container/score.md#recall-by-entry) show that C found fewer exact locations than A on eight of the nine applications. The two Java applications account for 125 of the net 169 fewer exact matches. One of them, Conductor, had an empty inventory. MoneyPrinterTurbo was the exception, with 77 exact matches for C and 71 for A across 100 opportunities. Claim precision also varied by application. In C, 119 of 210 claims that could not be located came from Gitea, 69 from Strix and 22 from Prometheus.

### A reply followed by a notification

In [rclone, arm C, repetition 4](suite-e-real/2026-12-22-claude-sonnet-5-5-container/runs/real/go-r-rclone/dep-reach-real/C/4/), the client emitted a complete answer and then a short notification about a background job. The [runner](../../internal/agentrun/claudecode.go#L237-L247) stores the final result. That notification has no claims block. The published score keeps all 36 expected items as misses for this run, with undefined precision. It retains the full elapsed time and final cumulative token counts. The transcript still contains both events. Each of the other 134 transcripts contains one result event. Even 36 extra exact matches would leave the combined arm below the code-only arm.

**Post hoc sensitivity check.** Substituting just the first result in a temporary copy added 23 exact matches, eight with a correct verdict. C would have 49.6% exact recall (662/1,335), 36.9% exact recall with the correct verdict (493/1,335) and 81.6% claim precision (2,152/2,637). All three remain below A. No other row changed. The [first score](https://github.com/scanoss/crypto-benchmark/commit/59e2316) and all recorded inputs remain unchanged.

<details>
<summary>Reproduce the sensitivity check in Bash</summary>

Use the repository root and the prepared `WORK/real` trees from the [run record](suite-e-real/2026-12-22-claude-sonnet-5-5-container/README.md).

```bash
set -euo pipefail
export GOMAXPROCS=1 GOFLAGS=-p=1
root=results/agents/suite-e-real
run=$root/2026-12-22-claude-sonnet-5-5-container
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
copy="$tmp/${run##*/}"
mkdir "$copy"
cp -R "$run/runs" "$copy/"
sample="$copy/runs/real/go-r-rclone/dep-reach-real/C/4"
gzip -cd "$sample/transcript.jsonl.gz" | jq -ejs '
  [.[] | select(.type == "result")] |
  if length == 2 and (.[0].result | contains("\"claims\""))
  then .[0].result else error("unexpected transcript") end
' >"$sample/answer.md"
go run ./cmd/cbench real-score --require-complete --run "$copy" \
  --deps "$WORK/real" --inventory "$root/inventory-v1.11.1-v2.0.18-hybrid"
sed -n '5,13p;139,147p' "$copy/score.md"
```

</details>

## Time to prepare the evidence

The [hybrid run](suite-e-real/inventory-v1.11.1-v2.0.18-hybrid/README.md) used the published v1.11.1 release, ruleset v2.0.18, the production API and an initially empty shared cache for local fallback. Across eight completed scans, 2,225.8 of 2,423 seconds (91.9%) were spent in the dependency phase, which includes local analysis. The API answered 1,354 of 1,645 reported dependency instances. Another 192 were answered locally and 99 went unanswered. These totals exclude entire omitted ecosystems. One missing result can require work on other packages. Prometheus produced 99 new cache entries for one answer credited to local analysis.

Only six applications returned dependency data for the target ecosystem. Memos and rclone retained their secondary ecosystems but omitted Go. Their pinned manifests list 151 and 271 requirements respectively. The [v1.11.1 CLI](https://github.com/scanoss/crypto-finder/blob/b786fcbb7b93a1b0bb7ec007da93e2874c9542d9/internal/cli/scan_application_reach.go#L357-L424) records these as failed reachability plans. The saved progress codes cannot identify the precise request or response failure. MoneyPrinterTurbo omitted Rust but returned Python data. The kernel stopped Conductor during detection at 12 GiB after 56 seconds. It entered both inventory arms with an empty inventory. No application was dropped or rescanned to improve its result.

Across nine attempts, the scanner used 2,479 seconds plus 618 seconds to prepare Gradle inputs. A single question that requires a new inventory bears that upfront cost. The agent timings above model an inventory that already exists.

## How this differs from the dependency fixtures

The [separate v1 experiment](suite-e-v1.md#thirty-dependency-fixtures) asks about 15 pairs of small applications with controlled call paths. In its container runs, adding the inventory to code raised exact matches from 73 to 111 out of 132. Here the same comparison went from 808 to 639 out of 1,335. The dependency trees, answer keys and number of repetitions differ. Pooling the two tracks would hide this reversal.

## What this does not establish

- The [Snyk Evo CBOM experiment](https://snyk.io/blog/evo-cbom-post-quantum-benchmark/) used three access conditions and 108 runs on an internal estate. It asked broader migration questions. This track asks one dependency question on nine pinned projects. The models, services, keys and scoring denominators differ. The percentages do not rank the products.
- Claims are checked against source locations. No human agreement rate was measured here. Snyk's separate judge comparison with hand labels (338/348) cannot validate these keys.
- Five Go applications and two each in Python and Java are a small sample. The second Python application used the [documented exception](../../METHODOLOGY.md#suite-e-real-dependencies-in-java-and-python) of four unreachable sites after one of 60 candidates met the original filters. Dynamic calls and unlabelled sites remain outside the key. Some fixes were developed on this corpus.
- The service snapshot is mutable. The released tool can still exhaust 12 GiB, and the budget can affect what reaches the agent. Neither a supported citation nor a complete match establishes that a project is ready for post-quantum migration.
