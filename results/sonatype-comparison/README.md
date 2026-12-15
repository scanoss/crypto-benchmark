# Sonatype Guide CBOM 1.1.1 and SCANOSS Crypto Finder 1.7.0

15 December 2026 · Linux x86-64 · [benchmark revision](https://github.com/scanoss/crypto-benchmark/tree/74d327a557d220db86e355cacb676322aadc887c)

On the 142 sampled files from ten repositories, Crypto Finder located 115 of
214 annotated assets and Sonatype located 73. Including tests raised those
counts to 210 and 121. Sonatype also identified certificates and trust stores
that Crypto Finder missed in a separate inventory experiment.

SCANOSS develops Crypto Finder and maintains this benchmark. The fixtures are
known to its developers. The [historical baseline](../../README.md#results-at-a-glance)
uses different releases. This comparison publishes aggregate measurements only.
Reproducing the scores requires access to both scanners and the specified Cards.

## Source locations

| Suite and mode | Crypto Finder matched | Recall | Precision | Sonatype matched | Recall | Precision |
|---|---:|---:|---:|---:|---:|---:|
| A, default | 1,412 / 1,416 | 99.7% | 99.0% | 265 / 1,416 | 18.7% | 87.2% |
| A, include tests | 1,412 / 1,416 | 99.7% | 99.0% | 265 / 1,416 | 18.7% | 87.2% |
| C, default | 115 / 214 | 53.7% | 95.0% | 73 / 214 | 34.1% | 92.4% |
| C, include tests | 210 / 214 | 98.1% | 95.5% | 121 / 214 | 56.5% | 93.8% |

[Counts by language](scores.csv) include true positives, false positives,
misses and duplicates. Recall is TP / (TP + FN). Precision is TP / (TP + FP).
The scorer counts duplicates separately. It applies the repository's
[matching rules](../../METHODOLOGY.md) with zero line tolerance, including
Suite A anchors. Each mode uses the same denominator, including test files.

A covers 79 controlled examples. C scores only the annotated files in the
sample, excluding the discovery pool. The two Java projects contribute just
three assets. Sonatype matched no Rust assets in A and 16 in C. A zero in
one suite cannot establish a language support boundary.

The CBOM adapter skipped 237 Sonatype components without occurrence locations
and 15 occurrences without line numbers per A mode. In C these counts were
68 and 0 by default, 79 and 14 with tests. These are adapter diagnostics
across scan roots, including files outside the sample. A package indication
alone earns no line match. This metric cannot assess a complete asset inventory.

## B · Can the application reach a dependency?

We scanned each of 90 prepared app roots with dependencies installed. Each pair
keeps the operation in a library and changes the path from the app. In the
transitive case the app calls A, A calls B, and B performs SHA-512. Scanning
all three directories as one project would change the question.

| Language | Crypto Finder correct pairs | Correct depth | Correct distance |
|---|---:|---:|---:|
| Go | 10/10 | 22/22 | 20/22 |
| Java | 8/8 | 22/22 | 22/22 |
| JavaScript | 8/8 | 18/18 | 18/18 |
| Python | 10/10 | 22/22 | 22/22 |
| Rust | 9/9 | 20/20 | 20/20 |
| Total | 45/45 | 104/104 | 102/104 |

Crypto Finder used local dependency analysis for these synthetic packages.
It classified 47 reachable and 57 unreachable sites correctly, including
all five transitive pairs. There were no false reachable verdicts.

**Sonatype reachability remains unscored.** In each mode the 90 native
summaries reported zero code occurrences. Per-report distinct package
algorithm counts summed to 62, with possible repetition across apps.
There was no located dependency operation to compare across variants.
The generic CBOM adapter also has no verdict mapping. These observations
cannot establish what Sonatype can infer for other dependency layouts.

## D · What survives outside a source tree?

[Eleven positive/control pairs](../../docs/suite-d.md) were scanned together.
The table reports evidence attributed to the positive file unless stated otherwise.
A dash means no attributed evidence. These exploratory cases carry no points.

| Input | Crypto Finder | Sonatype |
|---|---|---|
| PEM and DER | — | Certificate identity in both |
| JKS | — | Store and certificate |
| PKCS#12 | — | Container only |
| JVM bytecode | — | SHA-256 in both operation and text-only control with javap |
| Native shared library | — | — |
| Isolated Python function | SHA-256 | SHA-256 |
| Active TLS configuration | — | TLS 1.3 |
| Dynamic configuration | — | — |
| Go KEM | ML-KEM-768 | ML-KEM-768 |
| Go hybrid TLS | X25519MLKEM768 as a pair | X25519 and ML-KEM-768 separately |

Sonatype classified both invalid store controls as PKCS#12. Without javap
it reported neither class file. Crypto Finder reported none of the 11 controls.
An isolated function tests detection only. The hybrid example tests configuration,
and does not prove that a connection negotiated the algorithm.

## Application service experiment

This separate Crypto Finder experiment uses four Go projects with published
dependencies. Each cell gives median wall seconds over three runs followed by
dependency findings and reachable findings in parentheses. Counts were stable
within each mode. [All 36 samples](application.tsv) include unknowns, peak RSS
in KiB and request and fallback times in milliseconds.

| Fixture | Local | API only | Hybrid |
|---|---:|---:|---:|
| JWT | 4.38 (53 / 3) | 2.34 (53 / 3) | 2.60 (53 / 3) |
| bcrypt | 8.37 (430 / 5) | 2.90 (427 / 5) | 3.03 (427 / 5) |
| SSH | 27.19 (430 / 19) | 3.75 (427 / 19) | 3.78 (427 / 19) |
| Ethereum | 44.91 (402 / 6) | 2.65 (4 / 0) | 45.78 (402 / 6) |

On Ethereum all four API-only findings were unknown. Hybrid spent a median
42.67 seconds in local fallback. On bcrypt and SSH the online modes returned
three fewer unreachable findings each. Equal counts do not prove identical
sites. These are observations under concurrent load on four pinned CPUs with
a fresh mining cache per run. Server contents, network and host load can change.
Do not use these times to rank the two scanners.

## Reproduction

Use the linked benchmark revision, Go, Python with PyYAML, and the
[Sonatype setup](../../docs/sonatype.md). Put JDK 21 tools on PATH for class
files. Crypto Finder links Reach 0.81.0 and used Cards 2.0.15. SHA-256 values
identify the Linux executables and the CLI-reported Cards checksum.

| Input | SHA-256 |
|---|---|
| Crypto Finder | `ddcdfb419627122beacfb81187e834a902d95c77a9a69049c57db1dfb57ca055` |
| Sonatype | `907ab7da6a25e6a135d526e73c131eb729aad1fcee79159c1d77811c5ad60fc3` |
| Cards | `eba76e1239a40893de959510a9b47422cd961fef6b88663ac250c9e4b70e9817` |

Build cbench from the repository root. Set CF to the executable, CARDS to the
Cards directory and RUN to a new absolute output directory. Use the
[manifest](../../corpus/manifest.yaml) paths for A and clean pinned checkouts
from `cbench fetch` for C, omitting IDs ending in `-pool`. For B run
`scripts/prepare-suite-b.sh "$path" "work/suite-b/$id"` and use its app
subdirectory as the entry. Run the following Bash function once per ID and
mode with arguments suite, mode, ID and entry directory.

```bash
mkdir -p work
go build -o ./work/cbench ./cmd/cbench
export GOMAXPROCS=4
scan_entry() (
  set -eu
  suite=$1 mode=$2 id=$3 entry=$4
  root="$RUN/$suite/$mode"
  out="$root/raw/$id"
  mkdir -p "$out" "$root/sonatype-cbom/predictions/sonatype-cbom" "$root/crypto-finder/predictions/crypto-finder"
  flags=()
  if [[ $mode == tests ]]; then flags+=(--include-tests); fi
  scripts/run-sonatype-cbom.sh "$entry" "$out/son.json" "${flags[@]}"
  ./work/cbench adapt cbom --tool sonatype-cbom --tool-version 1.1.1 \
    --entry "$id" --source-root "$(realpath "$entry")" --input "$out/son.json" \
    --out "$root/sonatype-cbom/predictions/sonatype-cbom/$id.json"
  if [[ $suite == B ]]; then
    if [[ $mode == tests ]]; then exit 0; fi
    while read -r line; do
      if [[ -n $line ]]; then export "$line"; fi
    done <"work/suite-b/$id/scan.env"
    flags+=(--scan-dependencies --offline --offline-cache-dir "$RUN/mined"
            --offline-memory-mb 3072)
  else
    flags+=(--export-callgraph-project-reachability)
  fi
  "$CF" scan --no-remote-rules --rules-dir "$CARDS" --cards-dir "$CARDS" \
    "${flags[@]}" --export-callgraph "$out/cg.json" --output "$out/cf.json" "$entry"
  ./work/cbench adapt crypto-finder --entry "$id" --input "$out/cf.json" \
    --callgraph "$out/cg.json" --out "$root/crypto-finder/predictions/crypto-finder/$id.json"
)
```

Score each directory separately. Use the aggregation helper shipped with this
report. Inspect B native summaries and the pair discrimination section separately.

```bash
for dir in "$RUN"/{A,B,C}/{default,tests}/{crypto-finder,sonatype-cbom}; do
  [[ -d "$dir/predictions" ]] || continue
  ./work/cbench score --tool "${dir##*/}" --predictions "$dir/predictions" \
    --format json --out "$dir/score.json"
done
python3 scripts/sonatype-scores.py "$RUN" > "$RUN/scores.csv"
```

For D follow the [generator and evidence procedure](../../docs/suite-d.md).
For the separate online experiment, only with permission to send these fixtures
to the SCANOSS API and a configured credential, run
`scripts/compare-application.sh "$CF" "$(dirname "$CARDS")" "$RUN/app"`.
