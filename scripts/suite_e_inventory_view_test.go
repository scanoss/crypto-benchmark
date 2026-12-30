package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestSuiteEInventoryView(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 unavailable")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "items.tsv")
	const header = "track\tin_inventory\tA_found\tA_near\tC_found\tC_near\n"
	const rows = "repo\ttrue\t1/3\t3/3\t2/3\t3/3\n" +
		"repo\ttrue\t0/2\t0/2\t2/2\t2/2\n" +
		"repo\tfalse\t3/3\t3/3\t0/3\t0/3\n" +
		"deps\ttrue\t1/3\t3/3\t2/3\t3/3\n" +
		"deps\tn/a\tn/a\tn/a\t0/3\t0/3\n"
	run := func(data string) (string, error) {
		if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command("python3", "suite-e-inventory-view.py", dir).CombinedOutput()
		return string(out), err
	}
	got, err := run(header + rows)
	if err != nil {
		t.Fatalf("%v: %s", err, got)
	}
	want := "track\tin_inventory\titems\tA\tC\n" +
		"deps\tn/a\t1\tn/a\t0/3\n" +
		"deps\ttrue\t1\t1/3\t2/3\n" +
		"repo\tfalse\t1\t3/3\t0/3\n" +
		"repo\ttrue\t2\t1/5\t4/5\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	for _, invalid := range []string{header, header + "repo\ttrue\t1/3\n", strings.Replace(header+rows, "true", "", 1)} {
		if _, err := run(invalid); err == nil {
			t.Error("accepted a missing status, row or field")
		}
	}
	for _, invalid := range []string{"4/3", "0/0", "1", "-1/3"} {
		if _, err := run(header + strings.Replace(rows, "1/3", invalid, 1)); err == nil {
			t.Errorf("accepted invalid count %q", invalid)
		}
	}
}
