#!/usr/bin/env bash
# Run the two missing-pin scenarios against the unmodified CLI sources.
set -euo pipefail
if [[ $# != 2 ]]; then
	echo "usage: $0 CLI_SRC PUBLIC_TREES" >&2
	exit 2
fi
root=$(realpath "$1")
trees=$(realpath "$2")
here=$(realpath "$(dirname "$0")")
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
cd "$root"
test "$(git rev-parse HEAD)" = 36b6bf099ae9a694c22860a8a72b426411b97c78
test ! -e internal/cli/zz_plan_test.go
jq -n --arg key "$root/internal/cli/zz_plan_test.go" --arg src "$here/plan_test.go.txt" \
	'{Replace:{($key):$src}}' >"$work/overlay.json"
# The Go module cache can change the number of edges. Do not fetch any module.
PUBLIC_TREES="$trees" GOPROXY=off go test -count=1 -overlay "$work/overlay.json" \
	-run '^TestLocalRecoveryPlan$' -v ./internal/cli |
	awk '/^=== RUN .*\// {split($3, names, "/"); label=names[2]}
	     /zz_plan_test.go:.*pins=/ {printf "%s %s %s %s %s %s\n", label, $2, $3, $4, $5, $6}'
