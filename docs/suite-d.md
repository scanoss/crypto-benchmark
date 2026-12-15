# Suite D — evidence by input source

Run from the repository root with OpenSSL, a JDK, a C compiler and libcrypto headers. Use a new directory for every run. Only scan the inputs subdirectory. A different short-lived public certificate is generated each time. The key, random password and source files for compiled samples are temporary.

```sh
root=work/suite-d
scripts/prepare-suite-d.sh "$root"
mkdir "$root/reports"
scripts/run-sonatype-cbom.sh "$root/inputs" "$root/reports/sonatype.json"
"$CF" scan --no-remote-rules --rules-dir "$RULESET/semgrep-rules" --cards-dir "$RULESET/cards" --output "$root/reports/cf.json" "$root/inputs"
python3 scripts/suite-d-evidence.py "$root" >"$root/evidence.tsv"
```

Check the case manifest and checksums before comparing tools. The evidence table joins native findings to exact file paths, including every occurrence on a shared component. A dash means no attributed evidence. Inspect native diagnostics before concluding that a collector supports or skips a format. Do not treat the number of labels as a score.

* For PEM and DER compare the certificate to certificate.txt. The trust stores contain the same public certificate. Distinguish detecting the container from reading its contents. An invalid file with the same extension is a negative control.
* The class and shared library contain calls. The corresponding negative samples contain only text. A string match is insufficient evidence of an operation.
* The source snippet tests detection in an isolated function. It does not measure provenance attribution. A commented directive is inactive. A dynamic variable leaves the selected protocol unknown.
* The Go fixtures distinguish a KEM operation from a hybrid TLS configuration. Record whether the pairing survives, in addition to the primitives. Neither a configuration nor a source finding proves a negotiated connection.
