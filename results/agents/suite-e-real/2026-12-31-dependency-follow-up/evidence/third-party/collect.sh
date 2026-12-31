#!/usr/bin/env bash
# From the benchmark root. Use copies for Go's module-update mode.
set -euo pipefail
if [[ $# != 2 ]]; then
	echo "usage: $0 PREPARED_DEPS NEW_OUTPUT" >&2
	exit 2
fi
root=$(realpath "$1")
out=$(realpath -m "$2")
mkdir "$out"
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
export GOTOOLCHAIN=go1.27.5 GOPROXY=off GOMAXPROCS=1 GOFLAGS=-p=1
bin=$(go env GOROOT)/bin
export PATH="$bin:$PATH"
go version
CGO_ENABLED=0 go build -o "$scratch/circl" ./scripts/depkey/circl
for entry in go-r-gitea go-r-rclone; do
	pin=$(awk -v program="$entry:" '/^  [a-z]+-r-/ {active=($1==program)} active && /^    commit: /{print $2}' corpus/suite-e-real.yaml)
	test "$(git -C "$root/$entry/app" rev-parse HEAD)" = "$pin"
	mkdir "$scratch/$entry"
	git -C "$root/$entry/app" archive HEAD | tar -xf - -C "$scratch/$entry"
	"$scratch/circl" "$scratch/$entry" "groundtruth/E/real/$entry.packages.txt" >"$out/$entry.tsv"
	wc -l <"$out/$entry.tsv"
done
