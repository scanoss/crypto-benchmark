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
if [ "${1:-}" = version ]; then echo "crypto-finder version 0.53.1"; exit 0; fi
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
		t.Fatal("runner accepted crypto-finder 0.53.1")
	}
	if !strings.Contains(errBuf.String(), "want crypto-finder 0.54.0") {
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
