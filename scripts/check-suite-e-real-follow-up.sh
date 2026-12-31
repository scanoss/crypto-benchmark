#!/usr/bin/env bash
# Replay the published dependency scores against the prepared source trees.
# No live scanner, service, agent or login is needed.
set -euo pipefail
if [[ $# != 2 ]]; then
	echo "usage: $0 CBENCH PREPARED_DEPS" >&2
	exit 2
fi
bin=$(realpath "$1")
deps=$(realpath "$2")
cd "$(dirname "$0")/.."
root=results/agents/suite-e-real
original=$root/2026-12-22-claude-sonnet-5-5-container
inv=$root/inventory-v1.11.1-v2.0.18-hybrid
follow=$root/2026-12-31-dependency-follow-up
recovered=$follow/scanner/patched
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT

# The separate call-index audit works exclusively on copies. No typed
# span can change the input to the ordinary replay below.
proof=$follow/evidence/third-party
scope=$work/scope
mkdir -p "$scope"/{groundtruth/E,corpus}
cp corpus/suite-e-real.yaml "$scope/corpus/"
cp -R groundtruth/E/real "$scope/groundtruth/E/"
for entry in go-r-gitea go-r-rclone; do
	cut -f1-5 "$proof/$entry.tsv" >>"$scope/groundtruth/E/real/$entry.calls.tsv"
done
printf 'cohort\tentry\tarm\trepetition\tassessed\tsupported\textra_support\n' >"$work/support.tsv"

# Check every list of proposed additions without loading a scoring key.
proposals() {
	local src=$1 inventory=$2 table=$3 entry rep expected actual
	while IFS=$'\t' read -r entry rep expected; do
		actual=$("$bin" agent-additions --language "${entry%%-*}" --deps "$deps/$entry/deps" \
			--inventory "$inventory/$entry.json" --answer "$src/runs/real/$entry/dep-reach-real/A/$rep/answer.md" |
			jq -er '.proposals | map(.inventory_ordinal) | join(",")')
		if [[ ${actual:--} != "$expected" ]]; then
			echo "$entry A/$rep proposals differ" >&2
			exit 1
		fi
	done < <(tail -n +2 "$table" | cut -f1,2,14)
}

replay() {
	local src=$1 inventory=$2 evidence=$3 id=$4
	shift 4
	local dest=$work/$id/${src##*/}
	mkdir -p "$dest"
	cp -R "$src/runs" "$dest/"
	local cmd=("$bin" real-score --deps "$deps" --run "$dest" --inventory "$inventory" "$@")
	"${cmd[@]}"
	cmp "$dest/score.md" "$src/score.md"
	cmp "$dest/runs.jsonl" "$src/runs.jsonl"
	"${cmd[@]}" --diagnose >"$dest/sites.tsv"
	cmp "$dest/sites.tsv" "$evidence.tsv"
	"${cmd[@]}" --unlocated >"$dest/unlocated.tsv"
	cmp "$dest/unlocated.tsv" "$evidence-unlocated.tsv"
	"${cmd[@]}" --component-check >"$dest/components.tsv"
	awk -v label="$id" -v OFS='\t' 'NR==1 {if(label=="original") print "cohort",$0;next} {print label,$0}' \
		"$dest/components.tsv" >>"$work/components.tsv"
	if [[ $id == *control ]]; then
		"${cmd[@]}" --supplement-check >"$dest/additions.tsv"
		cmp "$dest/additions.tsv" "${evidence%/*}/additions.tsv"
		proposals "$src" "$inventory" "$dest/additions.tsv"
	fi
	# Only after all frozen outputs have matched, change the call index
	# in the scratch copy and verify that no other score or selection moves.
	local extra=()
	"${cmd[@]}" --root "$scope"
	if [[ $id == *control ]]; then
		"${cmd[@]}" --root "$scope" --supplement-check >"$dest/expanded.tsv"
		extra=("$dest/additions.tsv" "$dest/expanded.tsv")
	fi
	python3 "$proof/compare.py" "$id" "$src/runs.jsonl" "$dest/runs.jsonl" "${extra[@]}" >>"$work/support.tsv"
	echo "$id matches"
}

cohort() {
	local dir=$1 source=$2 prefix=$3
	local annotated=$work/${prefix}inventory
	scripts/suite-e-real-coverage.py "$source" "$annotated"
	cmp "$annotated/inventories.sha256" "$dir/coverage-inventories.sha256"
	(cd "$annotated" && sha256sum --status -c inventories.sha256)
	replay "$dir/control" "$source" "$dir/evidence/control" "${prefix}control" --follow-up "${prefix}control"
	replay "$dir/coverage" "$annotated" "$dir/evidence/coverage" "${prefix}coverage" --follow-up "${prefix}coverage"
}

# The diagnostic scans have separate denominators and never replace agent inputs.
scans() {
	local folder=$1 suffix=$2 entry count expected
	(cd "$folder" && sha256sum --status -c inventories.sha256)
	while read -r entry count; do
		test -s "$folder/commands/$entry.txt"
		jq -e --arg entry "$entry" --argjson count "$count" \
			'.entry == $entry and (.findings | length) == $count' "$folder/$entry.json" >/dev/null
		expected="$folder/$entry$suffix.tsv"
		"$bin" real-score --inventory-entry "$entry" --deps "$deps" --inventory "$folder" >"$work/scanner.tsv"
		cmp "$work/scanner.tsv" "$expected"
	done < <(awk 'NR>1 {print $1, $5}' "$folder/scans.tsv")
}

scans "$follow/scanner/release" -release
scans "$follow/scanner/early-limit" -release
scans "$recovered" ""
for dir in "$follow"/scanner/{conductor,go-warm}/*/; do
	dest=$(mktemp -d "$work/scan.XXXXXXXX")
	cp -R "$dir." "$dest/"
	while read -r entry; do
		python3 "$follow/scanner/restore.py" "$dir" "$entry" >"$dest/$entry.json"
	done < <(awk 'NR>1 {print $1}' "$dir/scans.tsv")
	scans "$dest" ""
done
echo "Scanner inventories and site records match."

(cd "$inv" && sha256sum --status -c inventories.sha256)
replay "$original" "$inv" "$follow/evidence/original" original --require-complete
cohort "$follow" "$inv" ""
cohort "$follow/go-recovery" "$recovered" go-
cohort "$follow/java-recovery" "$follow/scanner/conductor/final-tagged" java-
cmp "$work/support.tsv" "$proof/support.tsv"
cmp "$work/components.tsv" "$follow/evidence/components.tsv"
go_evidence=$follow/go-recovery/evidence
python3 "$go_evidence/check-modules.py" "$deps" >"$work/modules.tsv"
cmp "$work/modules.tsv" "$go_evidence/modules.tsv"
gradle=$follow/scanner/gradle-scope
python3 "$gradle/compare.py" check "$deps/java-r-conductor/deps" >"$work/inventory.tsv"
cmp "$work/inventory.tsv" "$gradle/inventory.tsv"
python3 "$gradle/citations.py" "$deps/java-r-conductor/deps" >"$work/citations.tsv"
cmp "$work/citations.tsv" "$gradle/citations.tsv"
python3 "$gradle/check.py"
python3 scripts/summarize-suite-e-real.py "$original" "$follow/evidence" \
	--follow-up "$follow" --go-recovery "$follow/go-recovery" --java-recovery "$follow/java-recovery" >"$work/tables.md"
cmp "$work/tables.md" "$follow/tables.md"
echo "All dependency follow-up tables match."
