#!/usr/bin/env bash
# Runs crypto-finder on every suite B pair entry of the given languages and
# writes one prediction file per entry.
#
#   scripts/run-crypto-finder-suite-b.sh CF_BIN PREDICTIONS_DIR LANG...
#
# Each entry is first built by scripts/prepare-suite-b.sh into
# work/suite-b/SET/<entry>. The scan is a dependency scan of the built app,
# in default hybrid mode (sends dependency and call site data to the API),
# pinned to the release and ruleset in crypto-finder-v1.sh, and
# needs a SCANOSS API key (SCANOSS_API_KEY or crypto-finder's config).
# The exact command of every scan goes to work/suite-b/SET/<entry>/scan.command.
# Reuse prepared entries. Preparing again would erase that evidence.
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
		if [[ ! -f $work/.prepared ]]; then
			if [[ -e $work ]]; then
				echo "unfinished preparation at $work" >&2
				exit 1
			fi
			scripts/prepare-suite-b.sh "$dir" "$work"
			touch "$work/.prepared"
		fi
		scan_entry "$cf" "$work/scan" "$work/app" deps "$root/work/suite-b/$SCAN_SET/mined"
		if failed_dependency_scan "$work/scan"; then
			scripts/empty-dependency-result.sh prediction "$id" "$work/scan" "$preds/crypto-finder/$id.json"
		else
			go run ./cmd/cbench adapt crypto-finder --entry "$id" --input "$work/scan.interim.json" \
				--callgraph "$work/scan.callgraph.json" --out "$preds/crypto-finder/$id.json"
		fi
		echo "scanned $id"
	done
done
