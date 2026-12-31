package scripts

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

func TestRealCoverageKeepsAllOriginalFindings(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 unavailable")
	}
	source := "../results/agents/suite-e-real/inventory-v1.11.1-v2.0.18-hybrid"
	target := t.TempDir()
	build := func() error {
		return exec.Command("python3", "suite-e-real-coverage.py", source, target).Run()
	}
	if err := build(); err != nil {
		t.Fatal(err)
	}
	if err := build(); err != nil {
		t.Fatal("identical rerun failed", err)
	}
	entries, err := filepath.Glob(filepath.Join(source, "*.json"))
	if err != nil || len(entries) != 9 {
		t.Fatalf("%v: %d entries", err, len(entries))
	}
	read := func(path string) map[string]any {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var result map[string]any
		if err := json.Unmarshal(data, &result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	states := map[string]int{}
	for _, src := range entries {
		dst := filepath.Join(target, filepath.Base(src))
		before, after := read(src), read(dst)
		c := after["dependency_coverage"].(map[string]any)
		states[c["state"].(string)]++
		delete(after, "dependency_coverage")
		if !reflect.DeepEqual(before, after) {
			t.Fatalf("inventory changed for %s", src)
		}
	}
	if !reflect.DeepEqual(states, map[string]int{"scan_failed": 1, "ecosystem_missing": 2, "reported": 6}) {
		t.Fatal(states)
	}
	name := filepath.Join(target, filepath.Base(entries[0]))
	if err := os.WriteFile(name, []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := build(); err == nil {
		t.Fatal("overwrote a changed input on resume")
	}
	if b, err := os.ReadFile(name); err != nil || !bytes.Equal(b, []byte("changed")) {
		t.Fatal("resume changed the old run")
	}
}

func TestRealDiagnosticTables(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 unavailable")
	}
	const parent = "../results/agents/suite-e-real"
	const original = parent + "/2026-12-22-claude-sonnet-5-5-container"
	const follow = parent + "/2026-12-31-dependency-follow-up"
	const evidence = follow + "/evidence"
	run := func(path string, extra ...string) ([]byte, error) {
		args := []string{"summarize-suite-e-real.py", original, path}
		return exec.Command("python3", append(args, extra...)...).CombinedOutput()
	}
	got, err := run(evidence)
	if err != nil {
		t.Fatalf("diagnostic report: %v: %s", err, got)
	}
	for _, want := range []string{"808/1335 (60.5%)", "639/1335 (47.9%)", "| No | 805 | 376 | 0 | 230 | -146 |", "| C | 1 | 1 | 210 | 1704 | 45 | 268/268 | 33 |",
		"| C | 7 [0, 21] | 210 | 246 | 2010/2256 (89.1%) |",
		"| java-r-halo | 0 | 0 | 0 | 0 | 9 | 20 |",
		"| C | 210 | 141 | 2 | 210 |",
	} {
		if !bytes.Contains(got, []byte(want)) {
			t.Errorf("archived report does not include %q", want)
		}
	}
	// A plausible-looking table must not be produced from partial, duplicated
	// or mis-scored opportunities even when all runs have a final status.
	raw, err := os.ReadFile(evidence + "/original.tsv")
	if err != nil {
		t.Fatal(err)
	}
	lines := bytes.SplitN(raw, []byte("\n"), 3)
	bad := t.TempDir()
	unlocated, err := os.ReadFile(evidence + "/original-unlocated.tsv")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bad, "original-unlocated.tsv"), unlocated, 0600); err != nil {
		t.Fatal(err)
	}
	for _, data := range [][]byte{
		bytes.Join([][]byte{lines[0], lines[2]}, []byte("\n")),
		append(append([]byte(nil), raw...), lines[1]...),
		bytes.Replace(raw, []byte("\ttrue\ttrue\n"), []byte("\tfalse\tfalse\n"), 1),
	} {
		if err := os.WriteFile(filepath.Join(bad, "original.tsv"), data, 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := run(bad); err == nil {
			t.Fatal("invalid diagnostic rows accepted")
		}
	}
}
