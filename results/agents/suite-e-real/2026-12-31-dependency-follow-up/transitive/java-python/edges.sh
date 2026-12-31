#!/usr/bin/env bash
# Usage: edges.sh WORK OUT. Runs the pinned Java builds offline, one at a time,
# in a disposable copy of the Gradle cache that built the key.
set -euo pipefail
umask 077
here=$(cd "$(dirname "$0")" && pwd)
work=$(realpath "$1") out=$(realpath -m "$2")
mkdir "$out"
tmp=$(mktemp -d "$out/tmp.XXXXXX")
trap 'rm -rf -- "$tmp"' EXIT
edges() {
    local entry=$1 cand=$2 module=$3 image=$4
    local pin cache
    pin=$(awk -v program="$entry:" '/^  [a-z]+-r-/ {active=($1==program)} active && /^    commit: /{print $2}' corpus/suite-e-real.yaml)
    test "$(git -C "$work/real/$entry/app" rev-parse HEAD)" = "$pin"
    mkdir -p "$out/$entry" "$tmp/$entry/app" "$tmp/$entry/home/.gradle"
    git -C "$work/real/$entry/app" archive "$pin" | tar -xf - -C "$tmp/$entry/app"
    cache=$tmp/$entry/home
    (cd "$work/cand-java/$cand/home" && cp -a --reflink=auto .gradle/caches .gradle/wrapper "$cache/.gradle/")
    docker run --rm --init --pull=never --network none --memory 3g --memory-swap 3g --cpus 2 --cpu-shares 128 \
        --cap-drop ALL --user "$(id -u):$(id -g)" -e HOME=/out/home -e GRADLE_USER_HOME=/out/home/.gradle \
        -e CBENCH_MODULE="/out/build/$module" -v "$tmp/$entry/home:/out/home" -v "$tmp/$entry/app:/out/build" \
        -v "$here/edges.gradle:/edges.gradle:ro" -v "$out/$entry:/results" -w /out/build "$image" \
        timeout --kill-after=20s 600 sh ./gradlew --init-script /edges.gradle -q --offline --max-workers=1 \
        --no-parallel --no-daemon --no-configuration-cache --console=plain cbenchEdges
    cut -f1,2 "$work/cand-java/$cand/classpath.tsv" | awk -F'\t' '$1 {print $1 "@" $2}' | LC_ALL=C sort -u |
        diff - <(LC_ALL=C sort -u "$out/$entry/classpath.txt")
    rm -rf -- "${tmp:?}/$entry"
}
edges java-r-halo halo-dev__halo.21 application "${HALO_IMAGE:-maven:3.9-eclipse-temurin-21}"
edges java-r-conductor conductor-oss__conductor.25 server "${CONDUCTOR_IMAGE:-maven:3.9-eclipse-temurin-21}"
