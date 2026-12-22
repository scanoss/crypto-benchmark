# Scans of the real-dependencies track

crypto-finder 0.54.0, ruleset v1.48.0. `ENTRY` is the entry id and `DEPS` the directory that holds the entries. The seconds and findings of each scan are in `scans.tsv`.

```bash
# Go, and Python with VIRTUAL_ENV=<the entry's virtual environment> set
crypto-finder scan --ruleset-version v1.48.0 --scan-dependencies --no-dependency-findings-api --findings-cache none --timeout 2h --export-callgraph ENTRY.callgraph.json --output ENTRY.interim.json DEPS/ENTRY/app

# Python, before the second scan: the environments had no pip
VIRTUAL_ENV=<environment> uv pip install --only-binary :all: pip

# Java, on a copy of app/, in maven:3.9-eclipse-temurin-21 (halo) and -25 (conductor)
# 1. with a network and no secret: crypto-finder's own Gradle export script fills the Gradle cache
sh ./gradlew --init-script gradle_export.init.gradle -q --no-parallel --no-daemon --console=plain -Dscanoss.crypto.finder.output=/tmp/pre.json scanossCryptoFinderExport
# 2. with --network none and Gradle offline: the scan command above

# Every entry
cbench agent-inventory --entry ENTRY --input ENTRY.interim.json --callgraph ENTRY.callgraph.json --out ENTRY.json
```
