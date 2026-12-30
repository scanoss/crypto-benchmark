#!/usr/bin/env bash
# Recreate the working directories for the published real track. No scanner,
# agent or key generator runs here. WORK is a fresh, external directory.
set -euo pipefail
if [[ $# != 1 || -z $1 ]]; then echo "usage: $0 WORK" >&2; exit 2; fi
work=$(realpath -m "$1")
root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"
case "$work/" in "$root"/*) echo 'use a WORK directory outside the repository' >&2; exit 2 ;; esac
for path in real cand-java cand-python; do
	if [[ -e $work/$path ]]; then echo "already exists: $work/$path" >&2; exit 2; fi
done
mkdir -p "$work"/{real,cand-java,cand-python}
export GOMAXPROCS=2 GOTOOLCHAIN=go1.27.5

# Match the package selection of cbench dep-key. Copy the full directory of
# each module providing at least one package, once, to make it visible to A/C.
go_deps() {
	local app=$1 target=$2 main=$3
	local list=$target.modules
	(cd "$app" && GOWORK=off GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go list -mod=readonly -deps \
		-f '{{with .Module}}{{if not .Main}}{{.Path}}@{{.Version}}{{"\t"}}{{.Dir}}{{end}}{{end}}' "$main") |
		LC_ALL=C sort -u >"$list"
	while IFS=$'\t' read -r name dir; do
		[[ -n $name ]] || continue
		[[ $name != /* && /$name/ != */../* && -d $dir ]] || { echo "invalid module: $name" >&2; exit 1; }
		mkdir -p "$target/$(dirname "$name")"
		cp -R "$dir" "$target/$name"
	done <"$list"
}

# Read only the pinned program records. The entry points below mirror the
# protocol's human-readable main descriptions.
programs() {
	awk '/^programs:/ {programs=1}
		programs && /^  [a-z]+-r-/ {id=$1; sub(/:$/, "", id)}
		programs && /^    repository:/ {url=$2}
		programs && /^    commit:/ {print id,url,$2}' corpus/suite-e-real.yaml
}
mapfile -t records < <(programs)
[[ ${#records[@]} == 9 ]] || { echo "unexpected program count" >&2; exit 1; }
for record in "${records[@]}"; do
	read -r id url sha <<<"$record"
	entry=$work/real/$id
	slug=${url#https://github.com/}
	slug=${slug//\//__}
	echo "preparing $id"
	git init -q "$entry/app"
	git -C "$entry/app" remote add origin "$url"
	git -C "$entry/app" fetch --quiet --depth=1 origin "$sha"
	git -C "$entry/app" checkout -q --detach FETCH_HEAD
	[[ $(git -C "$entry/app" rev-parse HEAD) == "$sha" ]] || exit 1
	case $id in
	go-*)
		case $id in
		go-r-open-code-review) main=./cmd/opencodereview ;;
		go-r-prometheus) main=./cmd/prometheus ;;
		go-r-memos) main=./cmd/memos ;;
		go-r-rclone | go-r-gitea) main=. ;;
		*) exit 2 ;;
		esac
		go_deps "$entry/app" "$entry/deps" "$main"
		mv "$entry/deps.modules" "$work/$id.modules"
		;;
	java-*)
		case $id in
		java-r-halo) module=application; main=run.halo.app.Application ;;
		java-r-conductor) module=server; main=com.netflix.conductor.Conductor ;;
		*) exit 2 ;;
		esac
		dest=$work/cand-java/$slug.21
		CBENCH_SOURCES_ONLY=1 scripts/suite-e-real-java.sh "$entry/app" "$module" "$main" "$dest" "$root"
		cp -R "$dest/deps" "$entry/deps"
		;;
	python-*)
		dest=$work/cand-python/$slug.3.12
		mkdir -p "$dest"
		PYTHON_VERSION=3.12 scripts/suite-e-real-python.sh "$entry/app" "$entry/deps" "$dest/venv"
		uv pip install --quiet --python "$dest/venv/bin/python" --only-binary :all: pip==26.3.1
		;;
	*) echo "unknown entry $id" >&2; exit 2 ;;
	esac
done
