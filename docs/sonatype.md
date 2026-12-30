# Compare Sonatype Guide CBOM with Crypto Finder

See the [December 2026 comparison](../results/sonatype-comparison/README.md) for the measured results.

The [preview](https://help.sonatype.com/en/getting-started-with-sonatype-guide-cbom-cli.html)
requires a Guide account for download. Install the official package, put
`sonatype-cbom` on PATH and record its release from the package. Use the same
binary for both modes. Keep the executable and raw logs outside published results.

## Check one source entry

From the repository root, choose a fresh directory for each run. Replace VERSION
with the release you recorded. The runner records the executable SHA-256,
collectors and exact scan command. It keeps both JSON files and the scan log.

```sh
run=$(mktemp -d)
entry=fixtures/python/stdlib
scripts/run-sonatype-cbom.sh "$entry" "$run/default.json"
scripts/run-sonatype-cbom.sh "$entry" "$run/tests.json" --include-tests
for mode in default tests; do
  go run ./cmd/cbench adapt cbom --tool sonatype-cbom --tool-version VERSION \
    --entry python-stdlib --source-root "$(realpath "$entry")" \
    --input "$run/$mode.json" --out "$run/$mode/sonatype-cbom/python-stdlib.json"
done
```

Check the scanned-file list in each extras file. Compare individual source
occurrences with the adapted predictions and inspect every dropped location.
A grouped algorithm can have multiple occurrences. Resolve mapping errors before
scoring. Run both modes separately on the same Suite A entries and pinned Suite C
checkouts for each tool. Report unsupported languages separately. Start with
Suite C sampled files. Adjudicate new pool findings and rescore all tools in a
new dated run before comparing whole repositories.

## Check transitive reachability

Reproduce the [v1.11.1 hybrid measurement](../results/crypto-finder/v1.11.1-v2.0.18/README.md) from saved predictions. The [original score](../results/crypto-finder/suite-b/score.md) and the separate December comparison retain their recorded versions.

```sh
go run ./cmd/cbench validate
go run ./cmd/cbench score --tool crypto-finder \
  --predictions results/crypto-finder/v1.11.1-v2.0.18/suite-b/predictions |
  diff -u results/crypto-finder/v1.11.1-v2.0.18/suite-b/score.md -
```

Start with [the Python pair](../fixtures/python/suite-b/transitive).
Prepare each variant using [the Suite B procedure](../scripts/prepare-suite-b.sh).
Run the scanner on the prepared app with its installed dependencies available.
Scanning the parent directory as one project would make the libraries look
like application code. Record which dependencies the scanner actually read.

In the reachable variant, main calls run, which calls library A, which calls
library B. The other app leaves the operation in place without calling it.
The [hybrid replication](../results/crypto-finder/v1.11.1-v2.0.18/suite-b/resolution.tsv)
skipped local Go libraries and the API rejected the Rust transitive requests.
Use the following SHA-512 sites from the [original local predictions](../results/crypto-finder/suite-b/predictions/crypto-finder)
as references for the five pairs. Both variants must identify the same site.

| Language | Library B site | Reachable app | Unreachable app |
|---|---|---|---|
| Go | libb.go line 6 | true | false |
| Java | Digests.java line 11 | true | false |
| JavaScript | index.js line 4 | true | false |
| Python | libb/__init__.py line 5 | true | false |
| Rust | src/lib.rs line 4 | true | false |

The [generic adapter](../internal/adapter/cbom/README.md#reachability) always
sets `reachability_reported` to false. Inspect the native [Sonatype evidence](https://help.sonatype.com/en/understanding-cbom-findings.html)
for both variants before mapping a verdict. Verify the app root, component,
occurrence and verdict semantics. Keep unknown, missing verdict, missing asset
and unsupported language separate. A missing call chain alone cannot establish
unreachability. Leave reachability unscored until the mapping has paired tests.

Repeat for all 45 pairs. Report pairs correct and attempted by language,
verdict coverage, false reachable counts, depth and distance where available.
Keep the historical baseline separate from any new scanner run.
