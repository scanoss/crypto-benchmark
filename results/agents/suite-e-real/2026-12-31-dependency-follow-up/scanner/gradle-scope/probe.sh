#!/usr/bin/env bash
# Resolve the same commit using a disposable copy of the prepared Gradle cache.
set -euo pipefail
umask 077
here=$(cd "$(dirname "$0")" && pwd)
cf=${1:?missing scanner checkout}
app=${2:?missing Conductor checkout}
cache=${3:?missing prepared Gradle home}
dest=${4:?missing output directory}
pin=2c1efd15087552403bc8081e5fe59b24e9cb5c87
image=$(cat "$here/../conductor/final-tagged/image")
test "$(git -C "$app" rev-parse HEAD)" = "$pin"
test -d "$cache/wrapper" && test -d "$cache/caches" || exit 1
mkdir "$dest"
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
mkdir -p "$work/app" "$work/build-user/.gradle"
cp -a --reflink=auto "$cache/caches" "$cache/wrapper" "$work/build-user/.gradle/"
git -C "$app" archive "$pin" | tar -xf - -C "$work/app"
git -C "$cf" show v1.12.0:internal/dependency/gradle_export.init.gradle > "$work/workspace.gradle"
# The second export differs only in project and classpath selection.
sed -e "/^        def projectRootKey = /i\        if (project.projectDir.absolutePath != '/app/server') return" \
    -e "s/\['runtimeClasspath', 'compileClasspath'\]/['runtimeClasspath']/" \
    "$work/workspace.gradle" > "$work/scoped.gradle"
grep -q -F "if (project.projectDir.absolutePath != '/app/server') return" "$work/scoped.gradle"
grep -q -F "def classpathNames = ['runtimeClasspath']" "$work/scoped.gradle"
for mode in workspace scoped; do
    docker run --rm --init --pull=never --network none --memory 3g --memory-swap 3g \
        --cpus 1 --cpu-shares 128 --oom-score-adj 500 --cap-drop ALL \
        --user "$(id -u):$(id -g)" -e HOME=/out/build-user \
        -e GRADLE_USER_HOME=/out/build-user/.gradle -e MAVEN_CONFIG=/out/build-user/.m2 \
        -v "$work/build-user:/out/build-user" -v "$work/app:/app" -w /app \
        -v "$work/$mode.gradle:/export.gradle:ro" -v "$here/runtime.gradle:/runtime.gradle:ro" \
        -v "$(realpath "$dest"):/results" "$image" \
        timeout --kill-after=20s 380 sh ./gradlew --init-script /export.gradle \
        --init-script /runtime.gradle -q --offline --max-workers=1 --no-parallel \
        --no-daemon --no-configuration-cache --console=plain \
        "-Dscanoss.crypto.finder.output=/results/$mode.json" scanossCryptoFinderExport cbenchRuntime
done
cmp "$dest/workspace.json.runtime" "$dest/scoped.json.runtime"
