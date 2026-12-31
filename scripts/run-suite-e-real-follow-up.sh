#!/usr/bin/env bash
# One matched triplet per entry and repetition. Control and coverage use
# separate roots because both inventory conditions use the protocol's C arm.
set -euo pipefail
umask 077
if [[ $# != 3 && ! ( $# == 4 && ( $4 == --go-recovery || $4 == --java-recovery ) ) ]]; then
	echo "usage: $0 CBENCH PREPARED_DEPS NEW_RUN_ROOT [--go-recovery|--java-recovery]" >&2
	exit 2
fi
bin=$(realpath "$1")
deps=$(realpath "$2")
out=$(realpath -m "$3")
cd "$(dirname "$0")/.."
source scripts/crypto-finder-v1.sh
export CBENCH_MIN_AVAILABLE_MIB=${CBENCH_MIN_AVAILABLE_MIB:-24576}
original=results/agents/suite-e-real/inventory-v1.11.1-v2.0.18-hybrid
protocol=corpus/suite-e-real.yaml
image=cbench-suite-e-agent:2.1.352
expected=sha256:0d99bc9e0471f0227c37ad4d9a48367d4e931ff6c4e863ff2cd36c328290313c
mapfile -t entries < <(awk '/^      - [a-z]+-r-/ { print $2 }' "$protocol")
[[ ${#entries[@]} == 9 ]]
if [[ ${4:-} == --go-recovery ]]; then
	original=results/agents/suite-e-real/2026-12-31-dependency-follow-up/scanner/patched
	entries=(go-r-memos go-r-rclone)
elif [[ ${4:-} == --java-recovery ]]; then
	original=results/agents/suite-e-real/2026-12-31-dependency-follow-up/scanner/conductor/final-tagged
	entries=(java-r-conductor)
fi
mkdir -p "$out"
exec 9>"$out/lock"
flock -n 9 || { echo "another follow-up is active" >&2; exit 1; }
scripts/suite-e-real-coverage.py "$original" "$out/inventory"
for dir in "$original" "$out/inventory"; do
	(cd "$dir" && sha256sum --status -c inventories.sha256)
done
for entry in "${entries[@]}"; do
	test -d "$deps/$entry/deps"
	pin=$(awk -v program="$entry:" '/^  [a-z]+-r-/ {active=($1==program)} active && /^    commit: /{print $2}' "$protocol")
	check_checkout "$deps/$entry/app" "$pin"
done
test "$(docker image inspect "$image" --format '{{.Id}}')" = "$expected"
inputs=$({
	sha256sum "$protocol" corpus/suite-e-pricing.yaml "$original/inventories.sha256"
	sha256sum <"$bin"
	sha256sum <"$out/inventory/inventories.sha256"
	echo "$expected"
})
if [[ -f $out/inputs ]]; then
	[[ $(cat "$out/inputs") == "$inputs" ]] || { echo "follow-up inputs changed" >&2; exit 1; }
else
	[[ ! -e $out/control && ! -e $out/coverage ]] || { echo "previous runs without a manifest" >&2; exit 1; }
	printf '%s\n' "$inputs" >"$out/inputs"
fi

conditions=(A C C+)
for rep in 1 2 3; do
	for entry in "${entries[@]}"; do
		for i in 0 1 2; do
			condition=${conditions[(i+rep-1)%3]}
			arm=${condition%+}
			run=$out/control
			inv=$original
			if [[ $condition == C+ ]]; then
				run=$out/coverage
				inv=$out/inventory
			fi
			[[ ! -e $run/runs/real/$entry/dep-reach-real/$arm/$rep/run.json ]] || continue
			wait_for_memory
			echo "$(date -u +%FT%TZ) $entry $condition $rep"
			# Earlier repetitions exist already. The runner skips those keys.
			"$bin" agent-run --protocol "$protocol" --container "$image" \
				--model claude-sonnet-5-5 --deps "$deps" --inventory "$inv" --out "$run" \
				--stop-at-usage five_hour=0.80,seven_day=0.92 --parallel 1 \
				--entry "$entry" --arm "$arm" --repetitions "$rep"
		done
	done
done
