# Scans of the real-dependencies track

crypto-finder 1.9.0, ruleset `crypto-cards` v2.0.18. `ENTRY` is the entry id and `DEPS` the directory that holds the entries. The seconds and findings of each scan are in `scans.tsv`. The machine has 32 threads and 92 GB of memory, and other work ran on it at the same time. Two scans ran at once.

```bash
# Go, and Python with VIRTUAL_ENV=<the entry's virtual environment> set
crypto-finder scan --ruleset-version v2.0.18 --scan-dependencies --offline --offline-cache-dir <empty directory> --timeout 2h --export-callgraph ENTRY.callgraph.json --output ENTRY.interim.json DEPS/ENTRY/app

# prometheus, memos, rclone, gitea and conductor: the same with
--offline-memory-mb 24576

# Java, on a copy of app/, in maven:3.9-eclipse-temurin-21
# 1. with a network and no secret: crypto-finder's own Gradle export script fills the Gradle cache
sh ./gradlew --init-script gradle_export.init.gradle -q --no-parallel --no-daemon --console=plain -Dscanoss.crypto.finder.output=/tmp/pre.json scanossCryptoFinderExport
# 2. with --network none and Gradle offline: the scan command above

# Every entry
cbench agent-inventory --entry ENTRY --input ENTRY.interim.json --callgraph ENTRY.callgraph.json --out ENTRY.json
```
