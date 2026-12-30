#!/usr/bin/env bash
# Reproduce A, B and both configurations of C. Never write into a previous
# published result. Suite B sends public dependency and call site data to
# the production API and uses the CLI’s local fallback. The scan directory is shared with run-agent-suite-e.sh.
set -euo pipefail

if [[ $# -lt 2 || $# -gt 3 || ! ${3:-all} =~ ^(A|B|C|all)$ ]]; then
	echo "usage: $0 CF_BIN WORK [A|B|C|all]" >&2
	exit 2
fi
root=$(cd "$(dirname "$0")/.." && pwd)
cf=$(realpath "$1")
work=$(realpath -m "$2")
cd "$root"
# shellcheck source=crypto-finder-v1.sh
source scripts/crypto-finder-v1.sh
selected=${3:-all}
case "$work/" in "$root"/*) echo "use a WORK directory outside the repository" >&2; exit 2 ;; esac
require_release "$cf"
scans=$work/scan/$SCAN_SET
out=$work/publish/$SCAN_SET
mkdir -p "$work/bin" "$scans" "$out"
cbench=$work/bin/cbench
CGO_ENABLED=0 go build -o "$cbench" ./cmd/cbench
"$cf" version >"$out/version.txt"
sha256sum "$cf" | awk '{print $1 "  crypto-finder"}' >"$out/binary.sha256"

# The raw command remains next to the report. Replace local paths in the
# public copy just as the agent harness does for its transcripts.
adapt_entry() {
	local series=$1 entry=$2 base=$3 dir=$out/$1
	mkdir -p "$dir/predictions/crypto-finder" "$dir/commands"
	local -a adapt=("$cbench" adapt crypto-finder --entry "$entry" --input "$base.interim.json"
		--callgraph "$base.callgraph.json" --out "$dir/predictions/crypto-finder/$entry.json")
	if [[ $series == suite-b ]] && failed_dependency_scan "$base"; then
		adapt=(scripts/empty-dependency-result.sh prediction "$entry" "$base" "$dir/predictions/crypto-finder/$entry.json")
	fi
	"${adapt[@]}"
	{
		cat "$base.command"
		printf '%q ' "${adapt[@]}" | sed 's/ $//'
		echo
	} | python3 -c '
import sys
command=sys.stdin.read()
for value, name in zip(sys.argv[1:], ["CF","WORK","ROOT","JAVA_HOME","HOME"]):
    if value: command=command.replace(value, "$"+"{"+name+"}")
sys.stdout.write(command)
' "$cf" "$work" "$root" "${JAVA_HOME:-}" "$HOME" >"$dir/commands/$entry.txt"
	printf '%s\t%s\t%s\n' "$series" "$entry" "$(cat "$base.seconds")" >>"$times"
}

run_entry() {
	local id=$1 suite=$2 path=$3 sha=$4 base=$scans/$1
	case $suite in
	A)
		scan_entry "$cf" "$base" "$root/$path" tests
		adapt_entry suite-a "$id" "$base"
		;;
	B)
		local dest=$work/deps/$id
		if [[ ! -f $dest/.prepared ]]; then
			if [[ -e $dest ]]; then echo "unfinished preparation at $dest" >&2; return 1; fi
			scripts/prepare-suite-b.sh "$path" "$dest" >"$work/deps-$id.log" 2>&1
			touch "$dest/.prepared"
		fi
		scan_entry "$cf" "$base" "$dest/app" deps
		adapt_entry suite-b "$id" "$base"
		mkdir -p "$out/suite-b/dependencies"
		jq -Rn -f scripts/hybrid-stats.jq <"$base.log" >"$out/suite-b/dependencies/$id.json"
		;;
	C)
		local checkout=$work/corpus/$id
		if [[ ! -d $checkout ]]; then "$cbench" fetch --dest "$work/corpus" --only "$id"; fi
		check_checkout "$checkout" "$sha"
		scan_entry "$cf" "$base.default" "$checkout" default
		adapt_entry suite-c "$id" "$base.default"
		adapt_entry suite-c-pool "$id-pool" "$base.default"
		scan_entry "$cf" "$base" "$checkout" tests
		adapt_entry suite-c-include-tests "$id" "$base"
		adapt_entry suite-c-pool-include-tests "$id-pool" "$base"
		;;
	esac
}

mkdir -p "$work/deps"
for suite in A B C; do
	[[ $selected == all || $selected == "$suite" ]] || continue
	times=$out/$suite.tsv.tmp
	printf 'series\tentry\tseconds\n' >"$times"
	# One record per checkout. C's second key (-pool) uses the same scan.
	while read -r entry path sha; do
		run_entry "$entry" "$suite" "$path" "$sha"
	done < <(awk -v want="$suite" '
		/^  - id:/ {id=$3}
		/^    suite:/ {suite=$2}
		suite==want && /^    path:/ {print id,$2,"-"}
		suite==want && /^    sha:/ && id !~ /-pool$/ {print id,"-",$2}
	' corpus/manifest.yaml)
	case $suite in A) expected=79 ;; B) expected=90 ;; C) expected=40 ;; esac
	[[ $(wc -l <"$times") -eq $((expected+1)) ]] || { echo "incomplete suite $suite" >&2; exit 1; }
	mv "$times" "$out/$suite.tsv"
	for dir in "$out/suite-${suite,,}"*; do
		[[ -d $dir ]] || continue
		for fmt in md json; do
			"$cbench" score --tool crypto-finder --predictions "$dir/predictions" --format "$fmt" --out "$dir/score.$fmt"
		done
	done
done
echo "Review publishable output in $out"
