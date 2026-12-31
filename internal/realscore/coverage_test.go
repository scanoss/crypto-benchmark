package realscore

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/scanoss/crypto-benchmark/internal/inventory"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

func TestInventoryBreakdown(t *testing.T) {
	e := goEntry(t)
	entries := map[string]*Entry{"e": e}
	dir := t.TempDir()
	store := func(entry string, findings ...inventory.Finding) {
		t.Helper()
		data, err := inventory.Marshal(inventory.File{SchemaVersion: inventory.SchemaVersion, Entry: entry, Findings: findings})
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "e.json"), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	record := func(arm string, claims ...suitee.Claim) Result {
		return Result{Record: suitee.Record{RunKey: suitee.RunKey{Entry: "e", Arm: arm}}, entry: e, Score: e.Score(claims)}
	}
	results := []Result{
		record("A", claim("x.org/a", "b.go", 10, "SHA-1", reachable)),
		record("B", claim("x.org/a", "b.go", 20, "SHA-1", unreachable)),
		record("B"),
		record("C", claim("x.org/a/sub", "c.go", 6, "RSA", reachable)),
	}
	report := func() string {
		t.Helper()
		text, err := InventoryBreakdown(dir, entries, results)
		if err != nil {
			t.Fatal(err)
		}
		return text
	}
	store("wrong")
	if _, err := InventoryBreakdown(dir, entries, results); err == nil {
		t.Fatal("mismatched inventory entry accepted")
	}
	store("e")
	if got := report(); !strings.Contains(got, "| No exact match | 3 | 0.333 (1/3) | 0.167 (1/6) | 0.333 (1/3) |") || !strings.Contains(got, "| Exact, correct verdict | 0 | n/a | n/a | n/a |") {
		t.Fatal(got)
	}
	candidate := inventory.Finding{Origin: inventory.OriginDependency, Component: "pkg:golang/x.org/a@v1", File: "b.go", StartLine: 10, EndLine: 10, Family: "SHA-1", Reachability: "unknown"}
	right := candidate
	right.Reachability = reachable
	other := candidate
	other.StartLine, other.EndLine = 20, 20
	inApp := inventory.Finding{Origin: inventory.OriginProject, File: "c.go", StartLine: 6, EndLine: 6, Algorithm: "RSA", Reachability: reachable}
	store("e", candidate, right, other, inApp)
	got := report()
	for _, want := range []string{
		"| No exact match | 1 | 0.000 (0/1) | 0.000 (0/2) | 1.000 (1/1) |",
		"| Exact, wrong or unknown verdict | 1 | 0.000 (0/1) | 0.500 (1/2) | 0.000 (0/1) |",
		"| Exact, correct verdict | 1 | 1.000 (1/1) | 0.000 (0/2) | 0.000 (0/1) |",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}

	results = results[3:]
	if got := report(); !strings.Contains(got, "| Inventory evidence | Sites | C |\n|---|---:|---:|") || !strings.Contains(got, "| No exact match | 1 | 1.000 (1/1) |\n") {
		t.Fatalf("single-condition report includes other arms: %s", got)
	}
}
