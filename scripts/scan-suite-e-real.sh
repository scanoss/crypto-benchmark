#!/usr/bin/env bash
# Generate the nine real-track inventories in sequence. WORK holds real/,
# cand-java/ and cand-python/ as described in the real-track run record.
# CF_SOURCE is a crypto-finder checkout that includes the release tag.
# Use an external OUT for reproduction. No raw scanner reports are published.
set -euo pipefail
umask 077
if [[ $# != 4 ]]; then
	echo "usage: $0 CF_BIN WORK CF_SOURCE OUT" >&2
	exit 2
fi
cf=$(realpath "$1")
work=$(realpath "$2")
src=$(realpath "$3")
out=$(realpath -m "$4")
root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"
# shellcheck source=crypto-finder-v1.sh
source scripts/crypto-finder-v1.sh
require_release "$cf"
case "$work/" in "$root"/*) echo 'use a WORK directory outside the repository' >&2; exit 2 ;; esac
# On a shared Linux host the hard cap alone cannot protect workloads
# already using most of RAM. This optional admission check runs before
# preparation and before the timer, so waiting never consumes scan time.
memory_pressure_low() {
	[[ ! -r /proc/pressure/memory ]] ||
		awk '$1 == "some" {split($3, pair, "="); exit !(pair[2] + 0 < 1)}' /proc/pressure/memory
}
wait_for_memory() {
	local floor=${CBENCH_MIN_AVAILABLE_MIB:-0} available good=0
	if [[ ! $floor =~ ^(0|[1-9][0-9]*)$ ]]; then
		echo "CBENCH_MIN_AVAILABLE_MIB must be a non-negative integer" >&2
		exit 2
	fi
	(( floor > 0 )) || return 0
	if (( floor > $(awk '/^MemTotal:/ {print int($2/1024)}' /proc/meminfo) )); then
		echo "requested headroom exceeds host memory" >&2
		exit 2
	fi
	while (( good < 3 )); do
		available=$(awk '/^MemAvailable:/ {print int($2/1024)}' /proc/meminfo)
		# Available memory can rebound for a few seconds after an OOM kill.
		# Wait until stalls also subside over the one-minute PSI window.
		if (( available >= floor )) && memory_pressure_low; then
			good=$((good+1))
		else
			good=0
		fi
		if (( good < 3 )); then sleep 10; fi
	done
}

wait_for_memory
raw=$work/scan-real/$SCAN_SET
project=$work/real
cap=$root/scripts/capped-scan.sh
mkdir -p "$raw" "$out/commands"
exec 9>"$raw/lock"
flock -n 9 || { echo "another scan is active" >&2; exit 1; }
git -C "$src" show "v$CF_VERSION:internal/dependency/gradle_export.init.gradle" >"$raw/export.gradle"
CGO_ENABLED=0 go build -o "$raw/cbench" ./cmd/cbench
image=maven:3.9-eclipse-temurin-21
docker image inspect "$image" --format '{{.Id}}' >"$raw/image"
"$cf" version >"$raw/version"
sha256sum "$cf" | awk '{print $1 "  crypto-finder"}' >"$raw/binary.sha256"
flags=(--ruleset-version "$RS_VERSION" --scan-dependencies --offline --offline-memory-mb 8192 --timeout 2h)
ids=(go-r-open-code-review python-r-strix java-r-halo python-r-moneyprinterturbo
	go-r-memos go-r-rclone go-r-gitea go-r-prometheus java-r-conductor)

commit() {
	awk -v program="$1:" '/^  [a-z]+-r-/ {active=($1==program)} active && /^    commit: /{print $2}' corpus/suite-e-real.yaml
}
venv() {
	case $1 in
	python-r-strix) echo "$work/cand-python/usestrix__strix.3.12/venv" ;;
	python-r-moneyprinterturbo) echo "$work/cand-python/harry0703__MoneyPrinterTurbo.3.12/venv" ;;
	esac
}
java_cache() {
	case $1 in
	java-r-halo) echo "$work/cand-java/halo-dev__halo.21/home/.gradle" ;;
	java-r-conductor) echo "$work/cand-java/conductor-oss__conductor.21/home/.gradle" ;;
	esac
}
# Catch missing build inputs before the first timed scan.
for id in "${ids[@]}"; do
	check_checkout "$project/$id/app" "$(commit "$id")"
	test -d "$project/$id/deps"
	case $id in
	python-*) "$(venv "$id")/bin/python" -m pip --version >/dev/null ;;
	java-*) test -d "$(java_cache "$id")" ;;
	esac
done

# One private, shell-escaped command and one portable copy. A key, if needed,
# is passed only by environment. No secret value is part of argv.
record() {
	local file=$1
	shift
	printf '%q ' "$@" | sed 's/ $//' >>"$file"
	echo >>"$file"
}
host_scan() {
	local id=$1 dir=$2
	local -a envs=() cmd
	if [[ $id == python-* ]]; then envs=("VIRTUAL_ENV=$(venv "$id")"); fi
	cmd=(systemd-run --user --scope --quiet -p MemoryMax=12G -p MemorySwapMax=0
		-p CPUQuota=200% -p CPUWeight=10 -p IOWeight=10 nice -n 15
		env "TMPDIR=$dir/tmp" "${envs[@]}" "$cap" "$dir/out" "$cf" scan "${flags[@]}"
		--offline-cache-dir "$dir/mined" --export-callgraph "$dir/out/graph.json"
		--output "$dir/out/report.json" "$project/$id/app")
	record "$dir/command" "${cmd[@]}"
	"${cmd[@]}" >"$dir/scan.log" 2>&1 || status=$?
}

# Resolve Gradle before exposing the scanner and its leased cache. The timed
# container runs with no network. Use disposable copies of the build trees.
java_scan() {
	local id=$1 dir=$2
	local -a common prepare cmd
	local lease="$HOME/.scanoss/crypto-finder/cache/rulesets/crypto-cards/$RS_VERSION"
	local cache="$dir/cache/rulesets/crypto-cards"
	mkdir -p "$dir/build-user" "$cache"
	cp -a --reflink=auto "$project/$id/app" "$dir/app"
	cp -a --reflink=auto "$(java_cache "$id")" "$dir/build-user/.gradle"
	common=(--rm --init --memory 12g --memory-swap 12g --cpus 2 --cpu-shares 128 --oom-score-adj 500
		--user "$(id -u):$(id -g)" -e HOME=/out/build-user -e GRADLE_USER_HOME=/out/build-user/.gradle
		-e MAVEN_CONFIG=/out/build-user/.m2 -v "$dir/build-user:/out/build-user" -v "$dir/tmp:/tmp"
		-v "$dir/app:/app" -w /app)
	prepare=(docker run "${common[@]}" -v "$raw/export.gradle:/export.gradle:ro"
		"$image" timeout --kill-after=20s 3000 sh ./gradlew --init-script /export.gradle -q
		--no-parallel --no-daemon --console=plain -Dscanoss.crypto.finder.output=/tmp/pre.json scanossCryptoFinderExport)
	record "$dir/command" "${prepare[@]}"
	local t=$SECONDS
	"${prepare[@]}" >"$dir/gradle.log" 2>&1
	echo "$((SECONDS-t))" >"$dir/prepare-seconds"
	wait_for_memory
	mkdir -p "$dir/build-user/.gradle/init.d"
	echo 'gradle.startParameter.offline = true' >"$dir/build-user/.gradle/init.d/offline.gradle"
	cp -a "$lease" "$cache/"
	cmd=(docker run "${common[@]}" --network none -e SCANOSS_API_KEY
		-v "$dir/cache:/out/build-user/.scanoss/crypto-finder/cache" -v "$dir/out:/out/scan"
		-v "$dir/mined:/mined" -v "$cf:/usr/local/bin/crypto-finder:ro" -v "$cap:/capped-scan.sh:ro"
		"$image" /capped-scan.sh /out/scan crypto-finder scan "${flags[@]}" --offline-cache-dir /mined
		--export-callgraph /out/scan/graph.json --output /out/scan/report.json /app)
	record "$dir/command" "${cmd[@]}"
	SCANOSS_API_KEY="${SCANOSS_API_KEY:-$(jq -er .api_key "$HOME/.scanoss/crypto-finder/config.json")}" \
		"${cmd[@]}" >"$dir/scan.log" 2>&1 || status=$?
	rm -f "$cache/$RS_VERSION/bundle.enc" "$cache/$RS_VERSION/lease.json"
}

scan() {
	local id=$1 dir=$raw/$1 status=0
	if [[ ! -f $dir/out/exit ]]; then
		if [[ -e $dir ]]; then
			echo "incomplete attempt in $dir, inspect it before continuing" >&2
			exit 1
		fi
		wait_for_memory
		mkdir -p "$dir"/{mined,tmp,out}
		date -u +%FT%TZ >"$dir/start"
		echo 0 >"$dir/prepare-seconds"
		echo "$(cat "$dir/start") scanning $id"
		case $id in
		java-*) java_scan "$id" "$dir" ;;
		*) host_scan "$id" "$dir" ;;
		esac
		test -e "$dir/out/started" || { echo "$id failed before the timed scan" >&2; exit 1; }
		if [[ ! -f $dir/out/exit ]]; then
			# The kernel can also terminate the wrapper on a memory kill.
			if [[ $status != 137 ]]; then echo "interrupted scan: $id" >&2; exit 1; fi
			echo "$(( $(date +%s) - $(stat -c %Y "$dir/out/started") ))" >"$dir/out/seconds"
			echo unknown >"$dir/out/peak"
			echo unknown >"$dir/out/swap"
			echo unknown >"$dir/out/oom"
			echo "$status" >"$dir/out/exit"
		fi
	fi
	status=$(cat "$dir/out/exit")
	if [[ $status == 0 ]]; then
		check_report "$dir/out/report.json"
		"$raw/cbench" agent-inventory --entry "$id" --input "$dir/out/report.json" \
			--callgraph "$dir/out/graph.json" --out "$dir/inventory.json"
	else
		# A failed or timed out scan remains in the denominator with zero findings.
		jq -n --arg id "$id" --arg v "$CF_VERSION" --arg rs "$RS_VERSION" --arg sha "sha256:$RS_SHA256" \
			'{schema_version:"1",entry:$id,tool:{name:"crypto-finder",version:$v,ruleset_version:$rs,ruleset_checksum:$sha},findings:[]}' >"$dir/inventory.json"
	fi
	check_inventory "$id" "$dir/inventory.json"
	cp "$dir/inventory.json" "$out/$id.json"
	python3 - "$cf" "$work" "$root" "$HOME" "$dir/command" >"$out/commands/$id.txt" <<'PY'
from pathlib import Path
import sys
text = Path(sys.argv[-1]).read_text()
for path, name in zip(sys.argv[1:5], ["CF", "WORK", "ROOT", "HOME"]):
    text = text.replace(path, "$"+"{"+name+"}")
print(text, end="")
PY
	local count
	count=$(jq '.findings|length' "$out/$id.json")
	printf '%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n' "$id" "$(cat "$dir/start")" "$(cat "$dir/prepare-seconds")" \
		"$(cat "$dir/out/seconds")" "$count" "$status" "$(cat "$dir/out/peak")" \
		"$(cat "$dir/out/swap")" "$(cat "$dir/out/oom")" >>"$raw/scans.tsv"
	echo "$id exit $status, $(cat "$dir/out/seconds")s"
}
printf 'entry\tstarted_utc\tgradle_seconds\tseconds\tfindings\texit\tpeak_bytes\tswap_peak_bytes\toom_kills\n' >"$raw/scans.tsv"
for id in "${ids[@]}"; do scan "$id"; done
cp "$raw"/{scans.tsv,version,binary.sha256,image} "$out/"
echo "All nine scan outcomes recorded"
