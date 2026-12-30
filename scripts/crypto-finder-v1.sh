# shellcheck shell=bash
# Shared by the scanner and agent runners. Change the pins in a dated
# methodology revision before measuring another release.
readonly CF_VERSION=1.11.1
readonly RS_VERSION=v2.0.18
readonly RS_SHA256=5b13bae0ec8fe34641f68a0dfdfba6d7e464f2006607d21513bbbcb6003ba9e4
# shellcheck disable=SC2034 # Consumed by the runners that source this file.
readonly SCAN_SET=v$CF_VERSION-$RS_VERSION

# Optional Linux admission check on shared hosts. Waiting happens before
# the per-scan timer and never changes which entries count.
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

require_release() {
	local first version
	version=$("$1" version 2>&1) || { echo "cannot run crypto-finder version" >&2; return 1; }
	first=${version%%$'\n'*}
	if [[ $first != "crypto-finder version $CF_VERSION" && $first != "crypto-finder version v$CF_VERSION" ]]; then
		echo "$0: want crypto-finder $CF_VERSION, got '$first'" >&2
		return 1
	fi
}

# A versioned directory alone cannot prove the identity of a resumed scan.
check_report() {
	jq -e --arg v "$CF_VERSION" --arg rs "$RS_VERSION" --arg sha "$RS_SHA256" '
		.tool.name == "crypto-finder" and .tool.version == $v and
		.rules.version == $rs and .rules.checksum_sha256 == $sha
	' "$1" >/dev/null || { echo "wrong scanner or ruleset in $1" >&2; return 1; }
}

check_inventory() {
	jq -e --arg id "$1" --arg v "$CF_VERSION" --arg rs "$RS_VERSION" --arg sha "sha256:$RS_SHA256" '
		.entry == $id and .tool.name == "crypto-finder" and .tool.version == $v and
		.tool.ruleset_version == $rs and .tool.ruleset_checksum == $sha and
		(.findings | type) == "array"
	' "$2" >/dev/null || { echo "wrong or incomplete inventory in $2" >&2; return 1; }
}

# A terminal dependency error is different from a missing executable or
# an invalid invocation. Retain the former and do not manufacture a scan.
dependency_phase_failed() {
	jq -Rne 'any(inputs | fromjson? | objects; .event == "scan_progress" and
			.schema_version == "1" and .phase == "dependencies" and .status == "failed")' <"$1" >/dev/null
}

failed_dependency_scan() {
	local base=$1
	[[ -s $base.seconds && -s $base.exit && -e $base.mode &&
		$(cat "$base.mode") == "$SCAN_SET-hybrid" && $(cat "$base.exit") =~ ^[1-9][0-9]*$ ]] &&
		dependency_phase_failed "$base.log"
}

# Call in a fresh scan directory. Keep the command and raw reports outside
# the checkout. The .seconds file is the last write and marks completion.
scan_entry() {
	local cf=$1 base=$2 target=$3 mode=$4
	local -a envs=() flags=() cmd
	if [[ -f $base.seconds ]]; then
		if [[ $mode == deps ]] && failed_dependency_scan "$base"; then return 0; fi
		if [[ $mode == deps && (! -f $base.mode || $(cat "$base.mode") != "$SCAN_SET-hybrid") ]]; then
			echo "not a verified hybrid dependency scan: $base" >&2
			return 1
		fi
		[[ -s $base.callgraph.json && -s $base.interim.json ]] || { echo "incomplete scan: $base" >&2; return 1; }
		check_report "$base.interim.json"
		return
	fi
	wait_for_memory
	mkdir -p "$(dirname "$base")"
	case $mode in
	deps)
		mapfile -t envs <"$(dirname "$target")/scan.env"
		local cache
		cache=${5:-$(dirname "$base")/mined}
		mkdir -p "$cache"
		flags=(--scan-dependencies --progress --api-url https://api.scanoss.com
			--offline-cache-dir "$cache" --offline-memory-mb 8192)
		;;
	tests) flags=(--include-tests --export-callgraph-project-reachability) ;;
	default) flags=(--export-callgraph-project-reachability) ;;
	*) echo "unknown scan mode: $mode" >&2; return 2 ;;
	esac
	cmd=(env "${envs[@]}" "$cf" scan --ruleset-version "$RS_VERSION" "${flags[@]}" --timeout 2h
		--export-callgraph "$base.callgraph.json" --output "$base.interim.json" "$target")
	printf '%q ' "${cmd[@]}" | sed 's/ $//' >"$base.command"
	echo >>"$base.command"
	SECONDS=0
	local rc=0
	"${cmd[@]}" >"$base.log" 2>&1 || rc=$?
	local elapsed=$SECONDS
	echo "$rc" >"$base.exit"
	if [[ $mode == deps ]]; then echo "$SCAN_SET-hybrid" >"$base.mode"; fi
	if (( rc != 0 )); then
		if [[ $mode == deps ]] && dependency_phase_failed "$base.log"; then
			echo "$elapsed" >"$base.seconds"
			echo "dependency phase failed for $target, retaining the entry (exit $rc)" >&2
			return 0
		fi
		echo "scan failed for $target (see $base.log)" >&2
		return 1
	fi
	check_report "$base.interim.json" || return 1
	test -s "$base.callgraph.json" || return 1
	echo "$elapsed" >"$base.seconds"
	echo "scanned $target in ${elapsed}s"
}

check_checkout() {
	local path=$1 sha=$2
	if [[ $(git -C "$path" rev-parse HEAD) != "$sha" || -n $(git -C "$path" status --porcelain --untracked-files=normal) ]]; then
		echo "checkout $path is dirty or does not match $sha" >&2
		return 1
	fi
}

# A service refresh can change a file without changing either version.
# Keep the time table as well as the agent inputs fixed across resumes.
record_scan_inputs() {
	local inventory=$1 run=$2 digest id
	shift 2
	local -a files=(scans.tsv)
	for id; do files+=("$id.json"); done
	digest=$(cd "$inventory" && sha256sum -- "${files[@]}") || return 1
	if [[ -f $run/inventories.sha256 ]]; then
		if ! cmp -s "$run/inventories.sha256" <<<"$digest"; then
			echo "inventory or scan timing changed since the first session" >&2
			return 1
		fi
	elif [[ -d $run/runs ]]; then
		echo "cannot verify the original inventories for $run" >&2
		return 1
	else
		printf '%s\n' "$digest" >"$run/inventories.sha256"
	fi
}
