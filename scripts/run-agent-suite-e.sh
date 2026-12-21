#!/usr/bin/env bash
# Prepares everything suite E needs and runs its agents (METHODOLOGY.md,
# "Suite E"). Every step is skipped when its output exists, so a rerun
# continues where an earlier one stopped.
#
#   scripts/run-agent-suite-e.sh CF_BIN WORK RUN_ID MODEL [agent-run flags...]
#
# CF_BIN must be crypto-finder 0.54.0; its scans need a SCANOSS API key
# (SCANOSS_API_KEY or crypto-finder's config). WORK must be outside the
# repository: the agents work there, and the ground truth must not be
# reachable from it. Steps:
#
#   1. WORK/bin/cbench             go build
#   2. WORK/corpus/<id>            cbench fetch, the repo entries of corpus/suite-e.yaml
#   3. WORK/deps/<id>              scripts/prepare-suite-b.sh, the deps entries
#   4. WORK/scan/<id>.*            crypto-finder scan, ruleset v1.48.0; the exact
#                                  command is in <id>.command
#   5. results/agents/suite-e/inventory/<id>.json   cbench agent-inventory
#      results/agents/suite-e/inventory/scans.tsv   seconds and findings per scan
#   6. results/agents/suite-e/RUN_ID                cbench agent-run
#
# It does not judge or score. Run those next, as it prints at the end.
set -euo pipefail

readonly CF_VERSION=0.54.0
readonly RS_VERSION=v1.48.0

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
'' | */* | .*) echo "$0: RUN_ID must be a plain name, got '$run_id'" >&2; exit 2 ;;
esac
case "$work/" in
"$root"/*) echo "$0: WORK ($work) is inside the repository ($root); use a directory outside it" >&2; exit 2 ;;
esac
first=$("$cf" version 2>&1 | head -n1 || true)
if ! grep -Eq "(^|[^0-9.])v?${CF_VERSION//./\\.}([^0-9.]|$)" <<<"$first"; then
	echo "$0: want crypto-finder $CF_VERSION, got '$first'" >&2
	exit 1
fi

cd "$root"
mkdir -p "$work/bin" "$work/scan"
inv=results/agents/suite-e/inventory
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
[ -n "$repo_ids" ] && [ -n "$deps_ids" ] || { echo "$0: no entries read from corpus/suite-e.yaml" >&2; exit 1; }

[ -x "$cbench" ] || CGO_ENABLED=0 go build -o "$cbench" ./cmd/cbench

missing=()
for id in $repo_ids; do
	[ -d "$work/corpus/$id" ] || missing+=("$id")
done
if [ ${#missing[@]} -gt 0 ]; then
	"$cbench" fetch --dest "$work/corpus" --only "$(IFS=,; echo "${missing[*]}")"
fi

prepare() {
	local id=$1 dir=$work/deps/$1
	[ -f "$dir/.prepared" ] && return 0
	scripts/prepare-suite-b.sh "$(manifest_path "$id")" "$dir" >"$work/deps-$id.log" 2>&1 || {
		echo "prepare failed for $id (see $work/deps-$id.log)" >&2
		return 1
	}
	touch "$dir/.prepared"
}
mkdir -p "$work/deps"
# Java builds share one Maven repository, so they run one at a time.
for id in $deps_ids; do
	case $id in java-*) prepare "$id" ;; esac
done
failed=0
for id in $deps_ids; do
	case $id in java-*) continue ;; esac
	while [ "$(jobs -rp | wc -l)" -ge 4 ]; do wait -n || failed=1; done
	prepare "$id" &
done
for pid in $(jobs -rp); do wait "$pid" || failed=1; done
[ "$failed" -eq 0 ] || exit 1

scan() {
	local id=$1 cmd
	[ -f "$work/scan/$id.interim.json" ] && [ -f "$work/scan/$id.callgraph.json" ] && return 0
	if [ -d "$work/deps/$id" ]; then
		cmd=(env $(cat "$work/deps/$id/scan.env") "$cf" scan --ruleset-version "$RS_VERSION"
			--scan-dependencies --no-dependency-findings-api --findings-cache none
			--export-callgraph "$work/scan/$id.callgraph.json" --output "$work/scan/$id.interim.json" "$work/deps/$id/app")
	else
		cmd=("$cf" scan --ruleset-version "$RS_VERSION" --include-tests --export-callgraph-project-reachability
			--export-callgraph "$work/scan/$id.callgraph.json" --output "$work/scan/$id.interim.json" "$work/corpus/$id")
	fi
	# The scan writes to its final names, so a failed one must not leave them.
	printf '%q ' "${cmd[@]}" | sed 's/ $//' >"$work/scan/$id.command"
	echo >>"$work/scan/$id.command"
	SECONDS=0
	if ! "${cmd[@]}" >"$work/scan/$id.log" 2>&1; then
		rm -f "$work/scan/$id.interim.json" "$work/scan/$id.callgraph.json"
		echo "scan failed for $id (see $work/scan/$id.log)" >&2
		return 1
	fi
	echo "$SECONDS" >"$work/scan/$id.seconds"
	echo "scanned $id in ${SECONDS}s"
}

mkdir -p "$inv"
for id in $repo_ids $deps_ids; do
	[ -f "$inv/$id.json" ] && continue
	scan "$id"
	"$cbench" agent-inventory --entry "$id" --input "$work/scan/$id.interim.json" \
		--callgraph "$work/scan/$id.callgraph.json" --out "$inv/$id.json"
done

# What the scan cost per entry: the report adds it to the inventory arms' time.
if [ ! -f "$inv/scans.tsv" ]; then
	{
		printf 'entry\tseconds\tfindings\n'
		for id in $repo_ids $deps_ids; do
			printf '%s\t%s\t%s\n' "$id" "$(cat "$work/scan/$id.seconds")" "$(grep -c '^      "id": ' "$inv/$id.json" || true)"
		done
	} >"$inv/scans.tsv.tmp"
	mv "$inv/scans.tsv.tmp" "$inv/scans.tsv"
fi

"$cbench" agent-run --out "results/agents/suite-e/$run_id" --model "$model" \
	--corpus "$work/corpus" --deps "$work/deps" --inventory "$inv" "$@"

cat <<NEXT
agent-run done. Next:
  $cbench agent-judge --run results/agents/suite-e/$run_id --corpus $work/corpus
  $cbench agent-score --run results/agents/suite-e/$run_id --corpus $work/corpus
NEXT
