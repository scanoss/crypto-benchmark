#!/usr/bin/env bash
# Runs crypto-finder on every suite B pair entry of the given languages and
# writes one prediction file per entry.
#
#   scripts/run-crypto-finder-suite-b.sh CF_BIN PREDICTIONS_DIR LANG...
#
# Each entry is first built by scripts/prepare-suite-b.sh into
# work/suite-b/SET/<entry>. The scan is a dependency scan of the built app,
# pinned to the release and ruleset in crypto-finder-v1.sh, and
# needs a SCANOSS API key (SCANOSS_API_KEY or crypto-finder's config).
# The exact command of every scan goes to work/suite-b/SET/<entry>/scan.command.
set -euo pipefail

if [ $# -lt 3 ]; then
	echo "usage: $0 CF_BIN PREDICTIONS_DIR LANG..." >&2
	exit 2
fi
cf=$(realpath "$1")
preds=$(realpath -m "$2")
shift 2
root=$(cd "$(dirname "$0")/.." && pwd)
# shellcheck source=crypto-finder-v1.sh
source "$root/scripts/crypto-finder-v1.sh"
require_release "$cf"
mkdir -p "$preds/crypto-finder"
cd "$root"

for lang in "$@"; do
	for dir in fixtures/"$lang"/suite-b/*/app-*; do
		scenario=$(basename "$(dirname "$dir")")
		variant=${dir##*app-}
		id="$lang-b-$scenario-$variant"
		work="$root/work/suite-b/$SCAN_SET/$id"
		scripts/prepare-suite-b.sh "$dir" "$work"
		scan_entry "$cf" "$work/scan" "$work/app" deps
		go run ./cmd/cbench adapt crypto-finder --entry "$id" --input "$work/scan.interim.json" \
			--callgraph "$work/scan.callgraph.json" --out "$preds/crypto-finder/$id.json"
		echo "scanned $id"
	done
done
