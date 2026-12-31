#!/usr/bin/env bash
# Build the original instrumentation without editing either source tree.
set -euo pipefail

if [[ $# != 5 || ( $1 != load && $1 != stitch ) ]]; then
	echo "usage: $0 load|stitch CLI_SRC REACH_SRC NEW_WORK_DIR OUTPUT_BINARY" >&2
	exit 2
fi
phase=$1
cli=$(realpath "$2")
engine=$(realpath "$3")
work=$(realpath -m "$4")
out=$(realpath -m "$5")
here=$(cd "$(dirname "$0")" && pwd)
mkdir "$work"
cd "$work"
mkdir -p cli/internal/cli cli/internal/offline
cp "$cli/internal/cli/scan_offline.go" cli/internal/cli/
cp "$cli/internal/offline/offline.go" cli/internal/offline/
git apply --no-index --unidiff-zero "$here/load/overlay.patch"
flags=()
if [[ $phase == stitch ]]; then
	mkdir -p engine/graphfrag
	cp "$engine/graphfrag/stitch.go" engine/graphfrag/
	git apply --no-index --unidiff-zero "$here/stitch/overlay.patch"
	cp "$cli/go.mod" cf-exp.mod
	cp "$cli/go.sum" cf-exp.sum
	flags+=("-modfile=$work/cf-exp.mod")
else
	gofmt -w cli/internal/*/*.go
fi

python3 - "$cli" "$engine" >overlay.json <<'PY'
import json
from pathlib import Path
import sys

files = {str(Path(source) / path.relative_to(folder)): str(path.absolute())
         for folder, source in zip(["cli", "engine"], sys.argv[1:])
         for path in Path(folder).rglob("*.go")}
print(json.dumps({"Replace": files}))
PY

cd "$cli"
if [[ $phase == stitch ]]; then
	go mod edit "${flags[@]}" -replace="github.com/scanoss/reach=$engine"
fi
go build "${flags[@]}" -overlay "$work/overlay.json" \
	-ldflags "-X github.com/scanoss/crypto-finder/internal/version.Version=1.12.0+diagnose.4353df60 -X github.com/scanoss/crypto-finder/internal/version.GitCommit=4353df60e6bd3758acc7e0266a226f404ca58d4d" \
	-o "$out" ./cmd/crypto-finder
