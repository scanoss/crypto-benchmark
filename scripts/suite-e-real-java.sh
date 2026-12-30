#!/usr/bin/env bash
# Builds a Java program in a container, lays out its dependencies and computes
# its answer key (METHODOLOGY.md, "Suite E real dependencies").
#
#   scripts/suite-e-real-java.sh APP_DIR MODULE_DIR MAIN_CLASS OUT ASM_DIR
#
# ASM_DIR is only needed to recompute the key. Set CBENCH_SOURCES_ONLY=1
# to prepare the published programs without regenerating the frozen labels.
# MODULE_DIR, relative to APP_DIR, holds the class with the main method. The
# build runs in the JDK_IMAGE container (default maven:3.9-eclipse-temurin-21),
# which sees a copy of the checkout and OUT only. OUT gets:
#
#   build/              the copy the build ran in
#   home/               its Maven or Gradle home
#   classpath.tsv       the runtime classpath: group:artifact, version, jar
#   deps/<group>/<artifact>@<version>   the published sources of each jar
#   key.json            the key, from scripts/depkey/DepKey.java
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
app=$(realpath "$1") module=$2 main=$3 out=$(realpath -m "$4") asm=$(realpath "$5")
image=${JDK_IMAGE:-maven:3.9-eclipse-temurin-21}
[ ! -e "$out" ] || { echo "$0: $out exists" >&2; exit 2; }
mkdir -p "$out/home" "$out/deps"
cp -r "$app" "$out/build"
box() {
	timeout "${BUILD_TIMEOUT:-2400}" docker run --rm --init --memory 12g --memory-swap 12g --cpus 2 --cpu-shares 128 --user "$(id -u):$(id -g)" -e HOME=/out/home -e MAVEN_CONFIG=/out/home/.m2 -e GRADLE_USER_HOME=/out/home/.gradle \
		-e MAVEN_OPTS="-Duser.home=/out/home" -e CI=true -v "$out:/out" -w /out/build "$image" "$@"
}
if [ -f "$app/pom.xml" ]; then
	box mvn -B -ntp -DskipTests -Dmaven.test.skip.exec=true -Dmaven.javadoc.skip=true -Dgpg.skip -Dcheckstyle.skip -Dlicense.skip \
		-pl "$module" -am package org.apache.maven.plugins:maven-dependency-plugin:3.8.1:build-classpath \
		-Dmdep.outputFile=/out/classpath.txt -Dmdep.includeScope=runtime >"$out/build.log" 2>&1
	tr ':' '\n' <"$out/classpath.txt" | python3 -I -c '
import sys
for p in sys.stdin.read().split():
    if "/.m2/repository/" in p:
        g = p.split("/.m2/repository/")[1].split("/")
        print("{}:{}\t{}\t{}".format(".".join(g[:-3]), g[-3], g[-2], p))
    else:
        print("\t\t" + p)' >"$out/classpath.tsv"
	printf '\t\t%s\n' "/out/build/$module/target/classes" >>"$out/classpath.tsv"
else
	cat >"$out/init.gradle" <<'G'
allprojects { p ->
  afterEvaluate {
    if (p.projectDir.path == System.getenv("CBENCH_MODULE") && p.configurations.findByName("runtimeClasspath")) {
      p.tasks.register("cbenchClasspath") {
        def cp = p.configurations.runtimeClasspath
        dependsOn cp, "classes"
        doLast {
          def out = new File("/out/classpath.tsv")
          out.text = ""
          cp.incoming.artifacts.artifacts.each { a ->
            def id = a.id.componentIdentifier
            out << (id instanceof org.gradle.api.artifacts.component.ModuleComponentIdentifier ? "${id.group}:${id.module}\t${id.version}\t${a.file}\n" : "\t\t${a.file}\n")
          }
          p.sourceSets.main.output.files.findAll { it.exists() }.each { out << "\t\t${it}\n" }
        }
      }
    }
  }
}
G
	path=/out/build/$module; path=${path%/.}
	box env CBENCH_MODULE="$path" sh ./gradlew --no-daemon --no-configuration-cache -I /out/init.gradle cbenchClasspath >"$out/build.log" 2>&1
fi
: >"$out/deps.tsv"; appcp=
while IFS=$'\t' read -r -u 3 id version jar; do
	jar=${jar/#\/out/$out}
	[ -e "$jar" ] || continue
	if [ "$id" = - ]; then appcp=$appcp:$jar; continue; fi
	case $jar in *.jar) ;; *) continue ;; esac
	group=${id%%:*} artifact=${id#*:} dir=
	url=$group; url=${url//.//}/$artifact/$version/$artifact-$version-sources.jar
	for repo in https://repo1.maven.org/maven2 https://maven.google.com https://repo.jenkins-ci.org/public; do
		if curl -sfL --retry 2 -o "$out/sources.jar" "$repo/$url" && unzip -tqq "$out/sources.jar" >/dev/null 2>&1; then
			dir=$out/deps/$group/$artifact@$version
			mkdir -p "$dir"
			unzip -qqo "$out/sources.jar" -d "$dir" </dev/null || true
			break
		fi
	done
	printf '%s\t%s\t%s\t%s\n' "$id" "$version" "$jar" "$dir" >>"$out/deps.tsv"
done 3< <(sed 's/^\t\t/-\t-\t/' "$out/classpath.tsv")
echo "$appcp" >"$out/app.txt"
if [[ ${CBENCH_SOURCES_ONLY:-0} == 1 ]]; then exit 0; fi
java -Xmx12g -cp "$asm/*" "$root/scripts/depkey/DepKey.java" "$main" "${appcp#:}" "$out/deps.tsv" "$out/key.json"
