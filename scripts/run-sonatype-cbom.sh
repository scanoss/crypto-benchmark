#!/usr/bin/env bash
# scripts/run-sonatype-cbom.sh ENTRY_DIR OUT.json [--include-tests]
# Set SONATYPE_CBOM to the installed executable if it is outside PATH.
# Use a fresh output path outside the entry for each mode. Keep the native
# OUT.json and OUT.extras.json together for reachability analysis. OUT.json.log
# holds diagnostics and OUT.json.command records the binary, collectors and scan.
set -euo pipefail

if [[ $# != 2 && $# != 3 || $2 != *.json || $# == 3 && $3 != --include-tests ]]; then
	echo "usage: $0 ENTRY_DIR OUT.json [--include-tests]" >&2
	exit 2
fi
entry=$(realpath "$1")
out=$(realpath -m "$2")
extras=${out%.json}.extras.json
if [[ ! -d $entry || $out == "$entry/"* ]]; then
	echo "Choose an entry directory and an output path outside it" >&2
	exit 2
fi
for file in "$out" "$extras" "$out.log" "$out.command"; do
	if [[ -e $file || -L $file ]]; then
		echo "Refusing to overwrite $file" >&2
		exit 1
	fi
done

cli=$(command -v "${SONATYPE_CBOM:-sonatype-cbom}") || {
	echo "Set SONATYPE_CBOM to the Sonatype CBOM executable" >&2
	exit 1
}
mkdir -p "$(dirname "$out")"
scan=("$cli" scan "$entry" --cbom "$out" "${@:3}")
{
	sha256sum "$cli"
	"$cli" collectors
	printf '%q ' "${scan[@]}"
	printf '\n'
} >"$out.command" 2>"$out.log"

trap 'rm -f -- "$out" "$extras"' EXIT
"${scan[@]}" >>"$out.log" 2>&1
if [[ ! -s $out || ! -s $extras ]]; then
	echo "Incomplete Sonatype output. See $out.log" >&2
	exit 1
fi
trap - EXIT
