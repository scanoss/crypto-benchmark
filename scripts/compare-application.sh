#!/usr/bin/env bash
# Run from the repository root. This sends application reachability requests
# to the SCANOSS API using the CLI's configured credential. Use only with
# permission to submit these fixtures. No key belongs in this script.
set -euo pipefail
if [[ $# != 3 || -e $3 ]]; then
  echo 'usage: compare-application.sh CF_BINARY RULESET_ROOT NEW_OUTPUT_DIR' >&2
  exit 2
fi
cf=$(realpath "$1")
# shellcheck source=crypto-finder-v1.sh
source scripts/crypto-finder-v1.sh
require_release "$cf"
rules=$(realpath "$2")
root=$(realpath -m "$3")
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local GOMAXPROCS=4
mkdir -p "$root/bench"
"$cf" version >"$root/bench/version"
for fixture in golang-jwt-v5 x-crypto-bcrypt x-crypto-ssh go-ethereum-crypto; do
  for run in api1 hybrid1 local1 local2 api2 hybrid2 hybrid3 local3 api3; do
    case "$run" in
      api*) flags=(--no-offline-fallback) ;;
      hybrid*) flags=() ;;
      local*) flags=(--offline) ;;
    esac
    dir="$root/$run-$fixture/online/default/go-$fixture"
    mkdir -p "$dir"
    SCANOSS_PHASE_TIMINGS="$dir/phases" /usr/bin/time -f '%e %U %S %M %x' -o "$dir/time" \
      "$cf" scan --api-url https://api.scanoss.com --scan-dependencies "${flags[@]}" \
      --offline-memory-mb 3072 --offline-cache-dir "$root/$run-$fixture/mined" \
      --no-remote-rules --rules-dir "$rules/cards" --cards-dir "$rules/cards" \
      --export-callgraph "$dir/cg.json" --output "$dir/report.json" "fixtures/go/$fixture" >"$dir/log" 2>&1
  done
done
python3 scripts/summarize-application.py "$root"
