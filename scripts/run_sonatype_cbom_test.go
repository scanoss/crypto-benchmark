package scripts

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const fakeSonatype = `#!/usr/bin/env bash
set -eu
if [[ $1 == collectors && $# == 1 ]]; then
	echo python
	exit 0
fi
[[ $1 == scan && $2 == "$ENTRY" && $3 == --cbom && $# == "$ARGC" ]]
if [[ $# == 5 ]]; then [[ $5 == --include-tests ]]; fi
echo 'scan log'
echo '{"components":[]}' > "$4"
case $RESULT in
	error) exit 9 ;;
	incomplete) exit 0 ;;
esac
echo '{"files":[]}' > "${4%.json}.extras.json"
`

func TestSonatypeRunner(t *testing.T) {
	for _, mode := range []string{"default", "include-tests", "error", "incomplete", "stale", "invalid"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			entry := filepath.Join(dir, "source tree")
			if err := os.Mkdir(entry, 0o755); err != nil {
				t.Fatal(err)
			}
			cli := filepath.Join(dir, "fake sonatype")
			if err := os.WriteFile(cli, []byte(fakeSonatype), 0o755); err != nil {
				t.Fatal(err)
			}
			out := filepath.Join(dir, "run data", "app.cbom.json")
			extras := strings.TrimSuffix(out, ".json") + ".extras.json"
			args := []string{"run-sonatype-cbom.sh", entry, out}
			argc := "4"
			switch mode {
			case "include-tests":
				args = append(args, "--include-tests")
				argc = "5"
			case "invalid":
				args = append(args, "--aws")
			case "stale":
				if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(extras, []byte("old"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.Command("bash", args...)
			cmd.Env = append(os.Environ(), "SONATYPE_CBOM="+cli, "ENTRY="+entry, "ARGC="+argc, "RESULT="+mode)
			log, err := cmd.CombinedOutput()
			if mode != "default" && mode != "include-tests" {
				if err == nil {
					t.Fatal("runner accepted invalid or incomplete scan")
				}
				if _, err := os.Stat(out); !os.IsNotExist(err) {
					t.Fatal("partial output left in place")
				}
				if mode == "stale" && readSonatype(t, extras) != "old" {
					t.Error("overwrote prior evidence")
				}
				if mode == "error" && !strings.Contains(readSonatype(t, out+".log"), "scan log") {
					t.Error("lost diagnostic log")
				}
				return
			}
			if err != nil {
				t.Fatalf("%v: %s", err, log)
			}
			if readSonatype(t, out) != "{\"components\":[]}\n" || readSonatype(t, extras) != "{\"files\":[]}\n" {
				t.Error("native artifacts changed")
			}
			record := readSonatype(t, out+".command")
			for _, want := range []string{fmt.Sprintf("%x", sha256.Sum256([]byte(fakeSonatype))), "python", "scan", "--cbom"} {
				if !strings.Contains(record, want) {
					t.Errorf("missing %q in %s", want, record)
				}
			}
			if strings.Contains(record, "--include-tests") != (mode == "include-tests") {
				t.Errorf("wrong mode in %s", record)
			}
		})
	}
}

func readSonatype(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
