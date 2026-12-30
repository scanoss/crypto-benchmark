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
