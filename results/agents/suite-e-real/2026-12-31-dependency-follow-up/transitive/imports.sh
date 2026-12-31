#!/usr/bin/env bash
# From the benchmark root. Emit import edges for the five pinned Go programs.
set -euo pipefail
real=$(realpath "$1")
out=$(realpath -m "$2")
mkdir "$out"
export GOOS=linux GOARCH=amd64 CGO_ENABLED=0 GOWORK=off GOTOOLCHAIN=go1.27.5 GOMAXPROCS=1
for entry in go-r-gitea go-r-memos go-r-open-code-review go-r-prometheus go-r-rclone; do
    case "$entry" in
      go-r-open-code-review) main=./cmd/opencodereview ;;
      go-r-memos) main=./cmd/memos ;;
      go-r-prometheus) main=./cmd/prometheus ;;
      *) main=. ;;
    esac
    pin=$(awk -v program="$entry:" '/^  [a-z]+-r-/ {active=($1==program)} active && /^    commit: /{print $2}' corpus/suite-e-real.yaml)
    app=$real/$entry/app
    test "$(git -C "$app" rev-parse HEAD)" = "$pin"
    test -z "$(git -C "$app" status --porcelain --untracked-files=normal)"
    (cd "$app" && go list -p=1 -mod=readonly -deps -f '{{if .Module}}{{.ImportPath}}{{"\t"}}{{.Module.Path}}{{"\t"}}{{.Module.Version}}{{"\t"}}{{.Module.Main}}{{"\t"}}{{join .Imports " "}}{{end}}' "$main") > "$out/$entry.tsv"
done
