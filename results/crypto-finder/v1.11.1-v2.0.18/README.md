# Crypto Finder v1.11.1 on the published corpus

The [replication protocol](../../../METHODOLOGY.md#crypto-finder-v1-replication) and [hybrid amendment](https://github.com/scanoss/crypto-benchmark/commit/a0962a2) were recorded before collection on 2026-12-30. These measurements use the [published release](https://github.com/scanoss/crypto-finder/releases/tag/v1.11.1) with ruleset `v2.0.18`. The [original results](../../README.md) stay at their original versions. Several things changed together, including the scanner, ruleset and dependency analysis. Differences between releases cannot identify the effect of any one change.

## Operation counts

Recall counts the share of the key matched by a prediction. Precision counts the share of in-scope, non-duplicate predictions that matched. The two change columns are percentage points against the corresponding frozen configuration. A and B originally used v0.54.0. C used v0.53.1. All three used ruleset v1.48.0.

| Measurement | Entries | TP / FP / FN | Recall | Precision | Δ recall | Δ precision |
|---|---:|---:|---:|---:|---:|---:|
| [A · library uses](suite-a/score.md) | 79 | 1,412 / 14 / 4 | 99.7% | 99.0% | -0.07 | -0.35 |
| [B · installed dependencies](suite-b/score.md) | 90 | 62 / 0 / 42 | 59.6% | 100.0% | -40.38 | +0.00 |
| [C · sampled files, default](suite-c/score.md) | 10 | 115 / 6 / 99 | 53.7% | 95.0% | +3.27 | +1.94 |
| [C · sampled files, tests included](suite-c-include-tests/score.md) | 10 | 210 / 10 / 4 | 98.1% | 95.5% | +12.15 | +2.53 |
| [C · pool, default](suite-c-pool/score.md) | 10 | 438 / 17 / 555 | 44.1% | 96.3% | -0.60 | +1.39 |
| [C · pool, tests included](suite-c-pool-include-tests/score.md) | 10 | 955 / 47 / 38 | 96.2% | 95.3% | +7.55 | +0.17 |

The C sample covers labelled files at ten pinned commits. Pool recall is relative to known sites found by the original tools and searches. It can overstate whole-project recall. Both scopes use the same scanner output for each configuration. Pool predictions outside the evaluation frame do not enter precision. The default configuration and the one with tests are separate measurements.

## A · Library coverage

The five languages contain 1,416 labelled operations. At object level, 1,011 of 1,015 objects matched with 14 false positives. See [the language and target-cell tables](suite-a/tables.md) for both levels. The other tools retain their archived pilots.

| Language | TP / FP / FN | Recall | Precision |
|---|---:|---:|---:|
| Go | 201 / 1 / 1 | 99.5% | 99.5% |
| Java | 349 / 2 / 0 | 100.0% | 99.4% |
| JavaScript | 373 / 1 / 0 | 100.0% | 99.7% |
| Python | 294 / 6 / 1 | 99.7% | 98.0% |
| Rust | 195 / 4 / 2 | 99.0% | 98.0% |

The object-level targets pass in 26 of 30 cells, down from 28. All four failed cells measure protocol precision, in Python, Rust, Java and the combined row. The scanner matched one fewer operation and produced five more unmatched predictions overall. These are differences against the same key.

- **Location.** The Go key labels the salt at [the SSID assignment on line 13](../../../fixtures/go/x-crypto-pbkdf2/wpa-psk/main.go#L13-L14). The scanner reports it at the call on line 14. With zero line tolerance, that is one miss and one false positive.
- **Missing uses and material.** The [Paramiko fingerprint](../../../fixtures/python/paramiko/keygen/main.py#L8) misses its SHA-256 label. Two private-key labels in ring, [Ed25519](../../../fixtures/rust/ring/src/bin/ed25519.rs#L6) and [ECDSA](../../../fixtures/rust/ring/src/bin/ecdsa_p256.rs#L6), were also missed in the original pilot.
- **Additional predictions.** The [Rust OpenSSL signature](../../../fixtures/rust/openssl/src/bin/ecdsa_p256.rs#L12-L13) now matches, and its serialization contributes a separate unmatched prediction. The remaining new false positives occur at [secret generation](../../../fixtures/javascript/jose/jwe-dir/main.js#L4), [a TLS configuration call](../../../fixtures/java/stdlib/src/main/java/bench/TlsContext.java#L14) and [a curve lookup](../../../fixtures/java/bcprov-jdk15on/src/main/java/bench/EcdsaP256.java#L19). An unmatched prediction can describe real cryptographic context outside the key's definition of a use.

## B · Reachability in dependency pairs

The same library operation appears in two applications. A correct pair needs both the positive and negative verdict. The scanner distinguished **26 of 45 pairs**. All 62 detected sites had the correct verdict, including 28 reachable and 34 unreachable sites. The other 42 sites were missing from the predictions. Of these, 19 were reachable and 23 were unreachable.

The [earlier run](../suite-b/README.md) distinguished 45 of 45. It used v0.54.0 with `--no-dependency-findings-api` to scan the unpublished libraries locally. This replication changes the dependency mode, scanner and ruleset together. The 19-pair difference cannot be attributed to the new engine alone.

| Language | Correct pairs | Missed sites | No verdict | Wrong verdict | Correct verdict | Reachable recall | Reachable precision |
|---|---:|---:|---:|---:|---:|---:|---:|
| Go | 0 / 10 | 22 | 0 | 0 | 0 | 0.0% | n/a |
| Java | 8 / 8 | 0 | 0 | 0 | 22 | 100.0% | 100.0% |
| JavaScript | 8 / 8 | 0 | 0 | 0 | 18 | 100.0% | 100.0% |
| Python | 10 / 10 | 0 | 0 | 0 | 22 | 100.0% | 100.0% |
| Rust | 0 / 9 | 20 | 0 | 0 | 0 | 0.0% | n/a |

The four site counts partition the reachability key. A missed site has no matching prediction. A matched site can lack a verdict or have either a wrong or correct verdict. Reachable recall includes every labelled reachable site in its denominator.

[Terminal dependency events](suite-b/dependencies/) for the 90 applications include 58 `completed`, 14 `failed`, 18 `unavailable`.

The counters cover 788 dependency instances in completed phases. The API supplied 634 answers, local analysis supplied 140, and 14 instances went unanswered. Counts include non-target libraries. A response can contain no finding or an unknown verdict. The API share is not a measure of reachability accuracy.

### Which fixtures were local paths?

The [resolution rows](suite-b/resolution.tsv) count skipped dependencies independently of the answer-source counters. A completed phase can scan zero dependencies when all of them are local paths. For such a phase, the source counters can be absent, giving `unavailable` in the hybrid summary. Missing counters do not imply an API miss. Local paths are a subset of unpinned dependencies. The counts below are exploratory and do not change any score.

| Language | Completed phases | Zero dependencies scanned | Entries with skipped local paths | Local path instances |
|---|---:|---:|---:|---:|
| Go | 20/20 | 18 | 20/20 | 40 |
| Java | 16/16 | 0 | 0/16 | 0 |
| JavaScript | 16/16 | 0 | 0/16 | 0 |
| Python | 20/20 | 0 | 0/20 | 0 |
| Rust | 4/18 | 0 | 4/4 | 8 |

In **14 Rust applications**, the API returned `INVALID_REQUEST` because the request contained no direct dependency. The `no_direct_dependency` diagnostic selects that specific response in the log. It was added after the first Rust failures. For example, the [direct fixture](../../../fixtures/rust/suite-b/direct/app-reachable/Cargo.toml) reaches a registry crate through a [local path crate](../../../fixtures/rust/suite-b/direct/liba/Cargo.toml). The [client](https://github.com/scanoss/crypto-finder/blob/b786fcbb7b93a1b0bb7ec007da93e2874c9542d9/internal/cli/scan_application_reach.go#L507-L515) removes the local crate before sending the request. The remaining packages are still [transitive](https://github.com/scanoss/crypto-finder/blob/b786fcbb7b93a1b0bb7ec007da93e2874c9542d9/internal/engine/application_reachability.go#L132-L159). This is a rejected request, so the number of packages the API could answer is unknown. These applications retain their full expected asset counts and contribute no predictions. In the [score](suite-b/score.md), the second configuration is the same release and ruleset on those failures. It lacks `ruleset_source` because no successful report supplied that field.

In the other four Rust applications, [Axum](../../../fixtures/rust/suite-b/handler-axum/app-reachable/Cargo.toml) and [Actix](../../../fixtures/rust/suite-b/handler-actix/app-reachable/Cargo.toml) add direct packages from the registry. The API answered requests for those applications. In all four, the two local libraries were still skipped. The [Go projects](../../../fixtures/go/suite-b/direct/app-reachable/go.mod) also use local replacements. All 20 completed, but skipped the local target libraries. This explains why a successful scan still missed the target sites.

To reproduce these rows from the original progress logs after a fresh run, use this command at the repository root. Only the phase, counts and a fixed diagnostic label leave the raw logs.

```sh
series=v1.11.1-v2.0.18
printf 'entry\tphase\tscanned\tskipped\tunpinned\tlocal_paths\tdiagnostic\n'
while IFS=$'\t' read -r suite id seconds; do
  [[ $suite == suite-b ]] || continue
  printf '%s\t' "$id"
  jq -Rnr -f scripts/suite-b-progress.jq <"$WORK/scan/$series/$id.log"
done <"$WORK/publish/$series/B.tsv"
```

These fixtures deliberately include unpublished libraries. The result measures both whether a dependency entered the inventory and whether a detected use got the right verdict. It cannot estimate coverage for applications that use only published packages.

## C · Effect of including tests

Including test files added 95 matches on the 214 sampled operations and four false positives. All four remaining misses are in [one yt-dlp data generator](https://github.com/yt-dlp/yt-dlp/blob/412e7f0a4b0588fe884a02b344ac66a06538475b/devscripts/generate_aes_testdata.py#L22-L43). The key marks an initialization vector at line 29 and three calls to a wrapper that runs OpenSSL at lines 31, 37 and 43. Of the ten false positives in the sample, seven are protocols, two are certificates and one is an algorithm.

On the broader pool, 33 of the 38 remaining misses are in yt-dlp. The other five are in Caveman (three), freeCodeCamp (one) and Clash Verge Rev (one). The pool scores omit 146 predictions outside the registered language and path scope by default and 223 with tests. An in-scope finding on a use missing from the frozen pool counts as a false positive, even if a future annotation could support it. The comparison measures how much of this key is found when tests are included. It cannot estimate recall on production paths alone.

| Entry | Sampled TP / FP / FN, default | Sampled TP / FP / FN, tests included | Pool TP / FP / FN, default | Pool TP / FP / FN, tests included |
|---|---:|---:|---:|---:|
| `go-c-caveman` | 12 / 0 / 18 | 30 / 0 / 0 | 103 / 0 / 155 | 255 / 11 / 3 |
| `go-c-ollama` | 14 / 0 / 17 | 31 / 0 / 0 | 42 / 0 / 67 | 109 / 5 / 0 |
| `java-c-jadx` | 2 / 0 / 0 | 2 / 0 / 0 | 7 / 0 / 0 | 7 / 0 / 0 |
| `java-c-mall` | 1 / 0 / 0 | 1 / 0 / 0 | 4 / 0 / 0 | 4 / 0 / 0 |
| `javascript-c-firecrawl` | 6 / 0 / 30 | 36 / 1 / 0 | 95 / 0 / 202 | 297 / 2 / 0 |
| `javascript-c-freecodecamp` | 17 / 0 / 4 | 21 / 0 / 0 | 20 / 1 / 30 | 49 / 1 / 1 |
| `python-c-graphify` | 12 / 0 / 4 | 16 / 0 / 0 | 45 / 0 / 13 | 58 / 0 / 0 |
| `python-c-yt-dlp` | 21 / 5 / 24 | 41 / 8 / 4 | 70 / 13 / 84 | 121 / 22 / 33 |
| `rust-c-cc-switch` | 21 / 1 / 2 | 23 / 1 / 0 | 40 / 3 / 3 | 43 / 6 / 0 |
| `rust-c-clash-verge-rev` | 9 / 0 / 0 | 9 / 0 / 0 | 12 / 0 / 1 | 12 / 0 / 1 |

## Time and resource limits

The runner uses one scanner at a time with a two-hour timeout, 12 GiB of cgroup memory, no swap and up to two CPU cores. The shared-host guard waited for three readings ten seconds apart before launching each scan. That wait, checkout and package preparation are outside the scanner timer. Times are elapsed whole seconds. A shared production service, local cache order and host load can change them.

| Scan | Attempts | Median [min, max], seconds | Sum, seconds |
|---|---:|---:|---:|
| [A · library uses](A.tsv) | 79 | 2 [1, 5] | 188 |
| [B · installed dependencies](B.tsv) | 90 | 3 [1, 24] | 425 |
| [C · sampled files, default](C.tsv) | 10 | 18.5 [9, 100] | 313 |
| [C · sampled files, tests included](C.tsv) | 10 | 23.5 [10, 132] | 458 |

## Reproduce the scores

The [binary version](version.txt) and [binary digest](binary.sha256) refer to the extracted Linux amd64 executable. The archive SHA-256 is `1d52a05635a1377e9fc6d4c168d7a05d825611633e9f6eb67933dacfe01b0752`. The ruleset SHA-256 is `5b13bae0ec8fe34641f68a0dfdfba6d7e464f2006607d21513bbbcb6003ba9e4`.

Each measurement has `commands/`, `predictions/crypto-finder/`, `score.json` and `score.md`. The command records substitute `CF`, `WORK`, `ROOT`, `JAVA_HOME` and `HOME` for machine-local paths. The original reports and call graphs stay outside the repository. The command below uses only the committed normalized data. Run it at the repository root with Bash and Go.

```sh
set -eo pipefail
series=results/crypto-finder/v1.11.1-v2.0.18
for dir in "$series"/suite-*; do
  for format in md json; do
    go run ./cmd/cbench score --tool crypto-finder --predictions "$dir/predictions" --format "$format" |
      cmp - "$dir/score.$format"
  done
done
go run ./scripts/scoreboard | cmp - "$series/suite-a/tables.md"
```

To scan again, use the [runner and prerequisites](../../../README.md#run-a-tool-yourself) with a new external work directory. The default hybrid scan sends the public B applications' dependency information and call sites to the SCANOSS API and can analyze unresolved packages locally. The API dataset can change after the recorded date.
