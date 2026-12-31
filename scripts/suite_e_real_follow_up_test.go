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
