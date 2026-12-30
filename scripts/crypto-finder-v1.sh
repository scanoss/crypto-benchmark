# shellcheck shell=bash
# Shared by the scanner and agent runners. Change the pins in a dated
# methodology revision before measuring another release.
readonly CF_VERSION=1.11.1
readonly RS_VERSION=v2.0.18
readonly RS_SHA256=5b13bae0ec8fe34641f68a0dfdfba6d7e464f2006607d21513bbbcb6003ba9e4
# shellcheck disable=SC2034 # Consumed by the runners that source this file.
readonly SCAN_SET=v$CF_VERSION-$RS_VERSION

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

# Call in a fresh scan directory. Keep the command and raw reports outside
# the checkout. The .seconds file is the last write and marks completion.
scan_entry() {
	local cf=$1 base=$2 target=$3 mode=$4
	local -a envs=() flags=() cmd
	if [[ -f $base.seconds && -s $base.callgraph.json && -s $base.interim.json ]]; then
		check_report "$base.interim.json"
		return
	fi
	mkdir -p "$(dirname "$base")"
	case $mode in
	deps)
		mapfile -t envs <"$(dirname "$target")/scan.env"
		local cache
		cache=$(mktemp -d "$base.cache.XXXXXXXX")
		flags=(--scan-dependencies --offline --offline-cache-dir "$cache" --offline-memory-mb 8192)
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
	if ! "${cmd[@]}" >"$base.log" 2>&1; then
		echo "scan failed for $target (see $base.log)" >&2
		return 1
	fi
	local elapsed=$SECONDS
	check_report "$base.interim.json"
	test -s "$base.callgraph.json"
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
