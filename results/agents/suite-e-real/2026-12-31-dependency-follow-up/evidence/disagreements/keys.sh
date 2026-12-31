#!/usr/bin/env bash
# Run from the repository root with WORK/real prepared and WORK/check empty.
# Use copies because dep-key's type checker runs Go in module-update mode.
set -euo pipefail
: "${WORK:?set WORK to the prepared data root}"
export GOTOOLCHAIN=go1.27.5
CGO_ENABLED=0 go build -o "$WORK/callback-cbench" ./cmd/cbench
mkdir -p "$WORK/check"
for entry in go-r-gitea go-r-prometheus; do
    cp -a --reflink=auto "$WORK/real/$entry/app" "$WORK/check/$entry"
done

systemd-run --user --scope --quiet -p MemoryMax=8G -p MemorySwapMax=0 \
    -p CPUQuota=90% -p CPUWeight=10 -p IOWeight=10 nice -n 18 bash -s "$WORK" <<'RUN'
set -eu
export GOTOOLCHAIN=go1.27.5 GOFLAGS=-p=1 GOMAXPROCS=1 GOMEMLIMIT=5600MiB GOPROXY=off
bin=$(go env GOROOT)/bin
export PATH="$bin:$PATH"
go version
for entry in go-r-gitea go-r-prometheus; do
    main=.
    if [[ $entry == go-r-prometheus ]]; then main=./cmd/prometheus; fi
    echo "$entry $main"
    "$1/callback-cbench" dep-key --function-literals --dir "$1/check/$entry" --main "$main" --out "$1/check/$entry.json"
    jq -r '.[] |select(.function|contains(".func@"))|[.module,.file,.lines[0],.label]|@tsv' "$1/check/$entry.json"
done
RUN
