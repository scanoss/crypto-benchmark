package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fakeCF reports a crypto-finder version other than the pinned one and
// leaves a marker if the runner goes on to scan.
const fakeCF = `#!/usr/bin/env bash
if [ "${1:-}" = version ]; then echo "crypto-finder version ${FAKE_VERSION:-0.54.0}"; exit 0; fi
touch "$FAKE_MARKER"
`

func TestAgentSuiteERefusesWrongCryptoFinder(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash not available")
	}
	dir := t.TempDir()
	cf := filepath.Join(dir, "crypto-finder")
	if err := os.WriteFile(cf, []byte(fakeCF), 0o755); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(dir, "marker")
	work := filepath.Join(dir, "work")
	cmd := exec.Command("bash", "run-agent-suite-e.sh", cf, work, "r1", "m")
	cmd.Env = append(os.Environ(), "FAKE_MARKER="+marker)
	var errBuf strings.Builder
	cmd.Stderr = &errBuf
	if err := cmd.Run(); err == nil {
		t.Fatal("runner accepted crypto-finder 0.54.0")
	}
	if !strings.Contains(errBuf.String(), "want crypto-finder 1.11.1") {
		t.Errorf("stderr: %s", errBuf.String())
	}
	for _, p := range []string{marker, work} {
		if _, err := os.Stat(p); err == nil {
			t.Errorf("%s exists: the runner did something before refusing", p)
		}
	}
}

func TestAgentSuiteERefusesWorkInsideRepository(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash not available")
	}
	cmd := exec.Command("bash", "run-agent-suite-e.sh", "/bin/true", "../work-inside", "r1", "m")
	var errBuf strings.Builder
	cmd.Stderr = &errBuf
	if err := cmd.Run(); err == nil || !strings.Contains(errBuf.String(), "inside the repository") {
		t.Errorf("err %v, stderr %s", err, errBuf.String())
	}
}

func TestScannerReleasePin(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash not available")
	}
	dir := t.TempDir()
	cf := filepath.Join(dir, "crypto-finder")
	if err := os.WriteFile(cf, []byte(fakeCF), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		version string
		accept  bool
	}{
		{"1.11.1", true}, {"v1.11.1", true}, {"1.11.1-dev", false}, {"1.11.1-rc.1", false},
		{"0.54.0", false}, {"1.11.0", false}, {"1.11.10", false}, {"1.11.1 anything", false},
	} {
		t.Run(tc.version, func(t *testing.T) {
			cmd := exec.Command("bash", "-c", `source ./crypto-finder-v1.sh && require_release "$1"`, "test", cf)
			cmd.Env = append(os.Environ(), "FAKE_VERSION="+tc.version)
			out, err := cmd.CombinedOutput()
			if (err == nil) != tc.accept {
				t.Fatalf("version %s: %v, %s", tc.version, err, out)
			}
		})
	}
}

func TestSuiteBRefusesOldReleaseBeforePreparing(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash not available")
	}
	dir := t.TempDir()
	cf := filepath.Join(dir, "crypto-finder")
	if err := os.WriteFile(cf, []byte(fakeCF), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", "run-crypto-finder-suite-b.sh", cf, filepath.Join(dir, "preds"), "no-such-language")
	if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "want crypto-finder 1.11.1") {
		t.Fatalf("err %v, output %s", err, out)
	}
	if _, err := os.Stat(filepath.Join(dir, "preds")); !os.IsNotExist(err) {
		t.Error("wrong binary created output")
	}
}

func TestResumeRejectsUnpinnedReports(t *testing.T) {
	for _, tool := range []string{"bash", "jq"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " unavailable")
		}
	}
	base := filepath.Join(t.TempDir(), "entry")
	for _, ext := range []string{".seconds", ".callgraph.json"} {
		if err := os.WriteFile(base+ext, []byte("1"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		name, version, checksum string
		accept                  bool
	}{
		{"release", "1.11.1", "$RS_SHA256", true},
		{"dev", "1.11.1-dev", "$RS_SHA256", false},
		{"legacy", "0.54.0", "$RS_SHA256", false},
		{"different cards", "1.11.1", "stale", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command("bash", "-eu", "-c", `
			source ./crypto-finder-v1.sh
			sha=$RS_SHA256
			if [[ $3 == stale ]]; then sha=stale; fi
			jq -n --arg version "$2" --arg digest "$sha" --arg rs "$RS_VERSION" \
				'{tool:{name:"crypto-finder",version:$version},rules:{version:$rs,checksum_sha256:$digest}}' >"$1.interim.json"
			scan_entry /bin/false "$1" nowhere tests
			`, "test", base, tc.version, tc.checksum)
			out, err := cmd.CombinedOutput()
			if (err == nil) != tc.accept {
				t.Fatalf("%v: %s", err, out)
			}
		})
	}
}

func TestSharedHostAdmission(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash not available")
	}
	for _, tc := range []struct {
		floor    string
		want     string
		rejected bool
	}{
		{"0", "0", false},
		{"bad", "", true},
		{"-1", "", true},
		{"20", "4", false},
	} {
		t.Run(tc.floor, func(t *testing.T) {
			cmd := exec.Command("bash", "-eu", "-c", `
			source ./crypto-finder-v1.sh
			ticks=0
			sleep() { ticks=$((ticks+1)); if (( ticks > 4 )); then exit 90; fi; }
			# One stall after a healthy reading resets the consecutive count.
			memory_pressure_low() { (( ticks != 1 )); }
			awk() { echo 200; }
			CBENCH_MIN_AVAILABLE_MIB=$1 wait_for_memory
			echo "$ticks"
			`, "test", tc.floor)
			out, err := cmd.CombinedOutput()
			if tc.rejected {
				if err == nil || !strings.Contains(string(out), "non-negative integer") {
					t.Fatalf("expected invalid floor: %v %s", err, out)
				}
			} else if err != nil || strings.TrimSpace(string(out)) != tc.want {
				t.Fatalf("want %s ticks: %v %s", tc.want, err, out)
			}
		})
	}
}

func TestDependencyRunnerUsesHybridAndKeepsLocalFallbackCache(t *testing.T) {
	for _, name := range []string{"bash", "jq"} {
		if _, err := exec.LookPath(name); err != nil {
			t.Skip(name + " unavailable")
		}
	}
	work := t.TempDir()
	cf := filepath.Join(work, "cf")
	if err := os.WriteFile(cf, []byte(`#!/bin/bash
set -eu
printf '%s\n' "$@" >>"$ARGS"
while (( $# )); do
  case $1 in
    --export-callgraph) echo '{}' >"$2"; shift ;;
    --output) jq -n --arg rs "$RULES" --arg digest "$DIGEST" --arg v "$SCANNER" '{tool:{name:"crypto-finder",version:$v},rules:{version:$rs,checksum_sha256:$digest}}' >"$2"; shift ;;
  esac
  shift
done
`), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", "-eu", "-c", `
		source ./crypto-finder-v1.sh
		export CBENCH_MIN_AVAILABLE_MIB=0 SCANNER=$CF_VERSION DIGEST=$RS_SHA256 RULES=$RS_VERSION ARGS="$1/args"
		touch "$1/scan.env"
		scan_entry "$1/cf" "$1/first" "$1/app" deps
		scan_entry "$1/cf" "$1/second" "$1/app" deps
	`, "test", work)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	b, err := os.ReadFile(filepath.Join(work, "args"))
	if err != nil {
		t.Fatal(err)
	}
	args := strings.Split(strings.TrimSpace(string(b)), "\n")
	var caches []string
	for i, arg := range args {
		if arg == "--offline" || arg == "--no-offline-fallback" {
			t.Fatalf("forced non-hybrid mode %s", arg)
		}
		if arg == "--offline-cache-dir" {
			caches = append(caches, args[i+1])
		}
	}
	if len(caches) != 2 || caches[0] != caches[1] || strings.Count(string(b), "--progress\n") != 2 || strings.Count(string(b), "--scan-dependencies\n") != 2 {
		t.Fatalf("unexpected hybrid arguments %s", b)
	}
}

func TestHybridFailureIsRecordedWithoutRetryOrInventedReport(t *testing.T) {
	for _, name := range []string{"bash", "jq"} {
		if _, err := exec.LookPath(name); err != nil {
			t.Skip(name + " unavailable")
		}
	}
	work := t.TempDir()
	cf := filepath.Join(work, "cf")
	if err := os.WriteFile(cf, []byte(`#!/bin/bash
echo invocation >> "$MARKER"
echo '{"event":"scan_progress","schema_version":"1","phase":"dependencies","status":"failed"}' >&2
exit 1
`), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", "-eu", "-c", `
		source ./crypto-finder-v1.sh
		export CBENCH_MIN_AVAILABLE_MIB=0 MARKER=$1/count
		touch "$1/scan.env"
		scan_entry "$1/cf" "$1/entry" "$1/app" deps
		scan_entry "$1/cf" "$1/entry" "$1/app" deps
		[[ $(wc -l < "$1/count") == 1 && ! -f $1/entry.interim.json && ! -f $1/entry.callgraph.json ]]
		./empty-dependency-result.sh prediction go-b-example "$1/entry" "$1/pred.json"
		./empty-dependency-result.sh inventory go-b-example "$1/entry" "$1/inv.json"
		check_inventory go-b-example "$1/inv.json"
		jq -e '(.assets | length)==0 and .metadata.scan_exit=="1" and .reachability_reported' "$1/pred.json"
		jq -e '(.findings|length)==0' "$1/inv.json"
		if scan_entry /bin/false "$1/unstarted" "$1/app" deps; then exit 31; fi
		if ./empty-dependency-result.sh prediction go-b-other "$1/unstarted" "$1/other.json"; then exit 32; fi
	`, "test", work)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}

func TestResumeProtectsInventoryAndTimings(t *testing.T) {
	for _, name := range []string{"bash", "sha256sum", "cmp"} {
		if _, err := exec.LookPath(name); err != nil {
			t.Skip(name + " unavailable")
		}
	}
	dir := t.TempDir()
	cmd := exec.Command("bash", "-eu", "-c", `
  source ./crypto-finder-v1.sh
  mkdir "$1/inventory dir" "$1/run"
  cd "$1"
  printf 'one' >'inventory dir/one.json'
  printf 'two' >'inventory dir/two.json'
  printf 'time' >'inventory dir/scans.tsv'
  record_scan_inputs 'inventory dir' run one two
  mkdir run/runs
  (cd 'inventory dir' && sha256sum --status -c ../run/inventories.sha256)
  record_scan_inputs 'inventory dir' run one two
  cp run/inventories.sha256 before
  for f in one.json scans.tsv; do
   cp "inventory dir/$f" old
   printf 'replaced' >"inventory dir/$f"
   if record_scan_inputs 'inventory dir' run one two; then exit 10; fi
   cmp before run/inventories.sha256
   mv old "inventory dir/$f"
  done
  mv run/inventories.sha256 absent
  if record_scan_inputs 'inventory dir' run one two; then exit 11; fi
  test ! -f run/inventories.sha256
 `, "test", dir)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}

func TestAgentSuiteEUsesSelectedInventoryForSetupAndRun(t *testing.T) {
	for _, name := range []string{"bash", "sha256sum", "jq"} {
		if _, err := exec.LookPath(name); err != nil {
			t.Skip(name + " unavailable")
		}
	}
	dir := t.TempDir()
	cmd := exec.Command("bash", "-eu", "-c", `
  source ./crypto-finder-v1.sh
  mkdir -p "$1/project"/{scripts,corpus} "$1/work"/{deps/t-b-entry,corpus/t-c-entry} "$1/my inv" "$1/bin"
  cp crypto-finder-v1.sh run-agent-suite-e.sh "$1/project/scripts/"
  cd "$1"
  export PATH="$PWD/bin:$PATH" RUN_ARGS="$PWD/args" CBENCH_MIN_AVAILABLE_MIB=0
  cat >project/corpus/suite-e.yaml <<'YAML'
  - id: repo
      - t-c-entry
  - id: deps
      - t-b-entry
YAML
  printf '  - id: t-c-entry\n    sha: abc\n' >project/corpus/manifest.yaml
  touch work/deps/t-b-entry/.prepared
  printf '#!/bin/bash\nif [[ $3 == rev-parse ]]; then echo abc; fi\n' >bin/git
  printf '#!/bin/bash\nif [[ $1 == version ]]; then echo "crypto-finder version %s"; else exit 42; fi\n' "$CF_VERSION" >bin/cf
  cat >bin/go <<'BUILD'
#!/bin/bash
cp "$PWD/../bin/cbench" "$3"
BUILD
  cat >bin/cbench <<'RUN'
#!/bin/bash
[[ $1 == agent-run ]] || exit 44
printf '%s\n' "$@" >"$RUN_ARGS"
RUN
  chmod +x bin/*
  for id in t-b-entry t-c-entry; do
    jq -n --arg id "$id" --arg v "$CF_VERSION" --arg rs "$RS_VERSION" --arg sha "sha256:$RS_SHA256" \
      '{entry:$id,findings:[],tool:{name:"crypto-finder",version:$v,ruleset_version:$rs,ruleset_checksum:$sha}}' >"my inv/$id.json"
  done
  printf 'entry\tseconds\tfindings\nt-b-entry\t2\t0\nt-c-entry\t1\t0\n' >"my inv/scans.tsv"
  bash project/scripts/run-agent-suite-e.sh bin/cf work test-run model --inventory "my inv" --parallel 2
  test "$(grep -xc -- --inventory args)" = 1
  grep -Fxq -- "$PWD/my inv" args
  grep -Fxq -- --parallel args
  test ! -d "project/results/agents/suite-e/inventory-$SCAN_SET"
  (cd 'my inv' && sha256sum --status -c ../project/results/agents/suite-e/test-run/inventories.sha256)
  mv args first
  echo ' ' >>'my inv/t-b-entry.json'
  if bash project/scripts/run-agent-suite-e.sh bin/cf work test-run model --inventory="$PWD/my inv"; then exit 45; fi
  test ! -e args
 `, "test", dir)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}

// The preparation script replaces its output directory. In the language
// runner that directory also holds the command and raw scanner reports.
func TestSuiteBPreservesExistingScanDirectory(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash unavailable")
	}
	cmd := exec.Command("bash", "-eu", "-c", `
  source ./crypto-finder-v1.sh
  mkdir -p "$1/scripts" "$1/fixtures/go/suite-b/direct/app-reachable"
  cp crypto-finder-v1.sh run-crypto-finder-suite-b.sh "$1/scripts/"
  cd "$1"
  printf '#!/bin/bash\nif [[ $1 == version ]]; then echo "crypto-finder version %s"; else exit 42; fi\n' "$CF_VERSION" >cf
  printf '#!/bin/bash\ntouch prepared-again\nexit 41\n' >scripts/prepare-suite-b.sh
  chmod +x cf scripts/prepare-suite-b.sh
  raw="work/suite-b/$SCAN_SET/go-b-direct-reachable"
  mkdir -p "$raw"
  echo existing >"$raw/scan.command"
  for state in partial ready; do
    if [[ $state == ready ]]; then touch "$raw/.prepared" "$raw/scan.seconds"; fi
    if bash scripts/run-crypto-finder-suite-b.sh ./cf predictions go; then exit 10; fi
    test ! -f prepared-again
    test "$(cat "$raw/scan.command")" = existing
  done
 `, "test", t.TempDir())
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}
