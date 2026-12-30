#!/usr/bin/env bash
# Prepares everything suite E needs and runs its agents (METHODOLOGY.md,
# "Suite E"). Every step is skipped when its output exists, so a rerun
# continues where an earlier one stopped.
#
#   scripts/run-agent-suite-e.sh CF_BIN WORK RUN_ID MODEL [agent-run flags...]
#
# CF_BIN must match scripts/crypto-finder-v1.sh; its scans need a SCANOSS API key
# (SCANOSS_API_KEY or crypto-finder's config). The public dependency
# fixtures use hybrid scans and send pinned dependencies and call sites to
# the service. WORK must be outside the
# repository: the agents work there, and the ground truth must not be
# reachable from it. Steps:
#
#   1. WORK/bin/cbench             go build
#   2. WORK/corpus/<id>            cbench fetch, the repo entries of corpus/suite-e.yaml
#   3. WORK/deps/<id>              scripts/prepare-suite-b.sh, the deps entries
#   4. WORK/scan/SET/<id>.*        crypto-finder scan; the exact
#                                  command is in <id>.command
#   5. results/agents/suite-e/inventory-SET/<id>.json   cbench agent-inventory
#      results/agents/suite-e/inventory-SET/scans.tsv   seconds and findings per scan
#   6. results/agents/suite-e/RUN_ID                cbench agent-run
#
# Pass --inventory DIR to generate or reuse another inventory outside the
# published set. Setup, the agent and the resume check must use the same files.
# It does not judge or score. Run those next, as it prints at the end.
set -euo pipefail

if [ $# -lt 4 ]; then
	echo "usage: $0 CF_BIN WORK RUN_ID MODEL [agent-run flags...]" >&2
	exit 2
fi
cf=$(realpath "$1")
work=$(realpath -m "$2")
run_id=$3
model=$4
shift 4
root=$(cd "$(dirname "$0")/.." && pwd)

case "$run_id" in
'' | */* | .* | inventory | inventory-*) echo "$0: RUN_ID must be a plain name, got '$run_id'" >&2; exit 2 ;;
esac
case "$work/" in
"$root"/*) echo "$0: WORK ($work) is inside the repository ($root); use a directory outside it" >&2; exit 2 ;;
esac
# shellcheck source=crypto-finder-v1.sh
source "$root/scripts/crypto-finder-v1.sh"
require_release "$cf"
# Resolve the inventory from the caller's directory before changing cwd.
# Passing this flag twice would let the agent bypass setup and verification.
inv=results/agents/suite-e/inventory-$SCAN_SET
args=()
while (( $# )); do
	case $1 in
	--inventory|-inventory)
		shift
		[[ -n ${1:-} ]] || { echo "missing --inventory directory" >&2; exit 2; }
		inv=$(realpath -m "$1")
		;;
	--inventory=*|-inventory=*)
		[[ -n ${1#*=} ]] || { echo "missing --inventory directory" >&2; exit 2; }
		inv=$(realpath -m "${1#*=}")
		;;
	*) args+=("$1") ;;
	esac
	shift
done
cd "$root"
scan_dir=$work/scan/$SCAN_SET
run=results/agents/suite-e/$run_id
if [[ -f $run/runs.jsonl || ( -d $run/runs && ! -f $run/scan-set.txt ) ]]; then
	echo "$0: refusing to modify a scored or historical run set" >&2
	exit 1
fi
if [[ -f $run/scan-set.txt && $(cat "$run/scan-set.txt") != "$SCAN_SET" ]]; then
	echo "$0: the run set uses another scanner or ruleset" >&2
	exit 1
fi
mkdir -p "$work/bin" "$scan_dir"
cbench=$work/bin/cbench

ids() {
	awk -v want="$1" '
		/^  - id: / { track = $3 }
		track == want && /^      - [a-z0-9-]+$/ { print $2 }
	' corpus/suite-e.yaml
}
manifest_path() {
	awk -v want="$1" '/^  - id: / { id = $3 } id == want && /^    path: / { print $2 }' corpus/manifest.yaml
}

repo_ids=$(ids repo)
deps_ids=$(ids deps)
if [[ -z $repo_ids || -z $deps_ids ]]; then
	echo "$0: no entries read from corpus/suite-e.yaml" >&2
	exit 1
fi

CGO_ENABLED=0 go build -o "$cbench" ./cmd/cbench

missing=()
for id in $repo_ids; do
	[ -d "$work/corpus/$id" ] || missing+=("$id")
done
if [ ${#missing[@]} -gt 0 ]; then
	"$cbench" fetch --dest "$work/corpus" --only "$(IFS=,; echo "${missing[*]}")"
fi

for id in $repo_ids; do
	sha=$(awk -v want="$id" '/^  - id: / { id = $3 } id == want && /^    sha: / { print $2 }' corpus/manifest.yaml)
	check_checkout "$work/corpus/$id" "$sha"
done

prepare() {
	local id=$1 dir=$work/deps/$1
	[ -f "$dir/.prepared" ] && return 0
	if [[ -e $dir ]]; then echo "unfinished preparation at $dir" >&2; return 1; fi
	scripts/prepare-suite-b.sh "$(manifest_path "$id")" "$dir" >"$work/deps-$id.log" 2>&1 || {
		echo "prepare failed for $id (see $work/deps-$id.log)" >&2
		return 1
	}
	touch "$dir/.prepared"
}
mkdir -p "$work/deps"
# Limit preparation as well as scanning to one entry at a time.
for id in $deps_ids; do prepare "$id"; done

mkdir -p "$inv"
for id in $repo_ids $deps_ids; do
	if [[ -f $inv/$id.json ]]; then
		check_inventory "$id" "$inv/$id.json"
		if [[ -f $inv/scans.tsv ]]; then continue; fi
	fi
	if [[ -f $inv/scans.tsv ]]; then
		echo "incomplete published inventory: $id is missing" >&2
		exit 1
	fi
	base=$scan_dir/$id
	if [[ $id == *-b-* ]]; then
		scan_entry "$cf" "$base" "$work/deps/$id/app" deps
	else
		scan_entry "$cf" "$base" "$work/corpus/$id" tests
	fi
	if [[ $id == *-b-* ]] && failed_dependency_scan "$base"; then
		scripts/empty-dependency-result.sh inventory "$id" "$base" "$inv/$id.tmp"
	else
		"$cbench" agent-inventory --entry "$id" --input "$base.interim.json" \
			--callgraph "$base.callgraph.json" --out "$inv/$id.tmp"
	fi
	check_inventory "$id" "$inv/$id.tmp"
	mv "$inv/$id.tmp" "$inv/$id.json"
done

if [[ ! -f $inv/scans.tsv ]]; then
	{
		printf 'entry\tseconds\tfindings\n'
		for id in $repo_ids $deps_ids; do
			printf '%s\t%s\t%s\n' "$id" "$(cat "$scan_dir/$id.seconds")" "$(jq '.findings|length' "$inv/$id.json")"
		done
	} >"$inv/scans.tsv.tmp"
	mv "$inv/scans.tsv.tmp" "$inv/scans.tsv"
fi

mkdir -p "$run"
mapfile -t all_ids < <(printf '%s\n' "$repo_ids" "$deps_ids")
record_scan_inputs "$inv" "$run" "${all_ids[@]}"
echo "$SCAN_SET" >"$run/scan-set.txt"
"$cbench" agent-run --out "$run" --model "$model" \
	--corpus "$work/corpus" --deps "$work/deps" --inventory "$inv" "${args[@]}"

echo 'After collecting the complete run set:'
printf '%q ' "$cbench" agent-judge --run "$run" --corpus "$work/corpus" --model "$model" --parallel 2
echo
printf '%q ' "$cbench" agent-score --require-complete --run "$run" --corpus "$work/corpus" --inventory "$inv"
echo
