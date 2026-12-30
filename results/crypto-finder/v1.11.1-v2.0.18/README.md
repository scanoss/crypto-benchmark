# Crypto Finder v1.11.1 on the published corpus

The [replication protocol](../../../METHODOLOGY.md#crypto-finder-v1-replication) and [hybrid amendment](https://github.com/scanoss/crypto-benchmark/commit/a0962a2) were recorded before collection on 2026-12-30. These measurements use the [published release](https://github.com/scanoss/crypto-finder/releases/tag/v1.11.1) with ruleset `v2.0.18`. The [original results](../../README.md) stay at their original versions. Several things changed together, including the scanner, ruleset and dependency analysis. Differences between releases cannot identify the effect of any one change.

## Operation counts

Recall counts the share of the key matched by a prediction. Precision counts the share of in-scope, non-duplicate predictions that matched. The two change columns are percentage points against the corresponding frozen configuration. A and B originally used v0.54.0. C used v0.53.1. All three used ruleset v1.48.0.

| Measurement | Entries | TP / FP / FN | Recall | Precision | Δ recall | Δ precision |
|---|---:|---:|---:|---:|---:|---:|
| [A · library uses](suite-a/score.md) | 79 | 1,412 / 14 / 4 | 99.7% | 99.0% | -0.07 | -0.35 |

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

## Time and resource limits

The runner uses one scanner at a time with a two-hour timeout, 12 GiB of cgroup memory, no swap and up to two CPU cores. The shared-host guard waited for three readings ten seconds apart before launching each scan. That wait, checkout and package preparation are outside the scanner timer. Times are elapsed whole seconds. A shared production service, local cache order and host load can change them.

| Scan | Attempts | Median [min, max], seconds | Sum, seconds |
|---|---:|---:|---:|
| [A · library uses](A.tsv) | 79 | 2 [1, 5] | 188 |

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
