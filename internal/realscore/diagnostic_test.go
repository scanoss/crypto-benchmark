package realscore

import (
	"bytes"
	"path/filepath"
	"slices"
	"testing"

	"github.com/scanoss/crypto-benchmark/internal/inventory"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

func TestEvidenceClassifiesGapsWithoutChangingMatches(t *testing.T) {
	e := goEntry(t)
	found := claim("x.org/a", "b.go", 10, "SHA-1", reachable)
	wrong := claim("x.org/a", "b.go", 20, "SHA-1", reachable)
	unknown := claim("x.org/a/sub", "c.go", 5, "RSA", "unknown")
	for _, tc := range []struct {
		in   []suitee.Claim
		want []string
	}{
		{nil, []string{"no_component", "no_component", "no_component"}},
		{[]suitee.Claim{found, wrong, unknown}, []string{"correct", "wrong", "unknown"}},
		{[]suitee.Claim{found, claim("x.org/a", "b.go", 20, "RSA", reachable), claim("x.org/a/sub", "else.go", 5, "RSA", "unknown")}, []string{"correct", "other_family", "no_file"}},
		{[]suitee.Claim{found}, []string{"correct", "no_overlap", "no_component"}},
		{[]suitee.Claim{found, wrong, claim("x.org/a", "b.go", 20, "SHA-1", "unknown")}, []string{"correct", "mixed", "no_component"}},
	} {
		if got := e.inventoryReasons(tc.in); !slices.Equal(got, tc.want) {
			t.Errorf("got %v, want %v", got, tc.want)
		}
	}
}

func TestWriteEvidence(t *testing.T) {
	e := goEntry(t)
	dir := t.TempDir()
	data, err := inventory.Marshal(inventory.File{SchemaVersion: inventory.SchemaVersion, Entry: "e"})
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "e.json"), string(data))
	r := Result{Record: suitee.Record{RunKey: suitee.RunKey{Entry: "e", Arm: "C", Repetition: 3}}, Score: e.Score([]suitee.Claim{claim("x.org/a", "b.go", 10, "SHA-1", reachable)})}
	var b bytes.Buffer
	if err := WriteEvidence(&b, dir, map[string]*Entry{"e": e}, []Result{r}); err != nil {
		t.Fatal(err)
	}
	if bytes.Count(b.Bytes(), []byte("\n")) != 4 || !bytes.Contains(b.Bytes(), []byte("e\tC\t3\t1\tno_component\ttrue\ttrue\n")) {
		t.Fatal(b.String())
	}
	r.Score.Hits = nil
	if err := WriteEvidence(&b, dir, map[string]*Entry{"e": e}, []Result{r}); err == nil {
		t.Fatal("missing hits accepted")
	}
}

func TestInventoryAssignmentIsOneToOne(t *testing.T) {
	e := goEntry(t)
	e.Items[1] = e.Items[0]
	c := claim("x.org/a", "b.go", 10, "SHA-1", reachable)
	wrong := claim("x.org/a", "b.go", 10, "SHA-1", unreachable)
	for _, cs := range [][]suitee.Claim{{c}, {c, wrong}, {wrong, c}} {
		got := e.inventoryReasons(cs)
		if got[0] != "correct" || got[1] != "assigned_elsewhere" {
			t.Fatal(got)
		}
	}
}

func TestCheckCoverage(t *testing.T) {
	dir := t.TempDir()
	const id = "go-r-example"
	inv := inventory.File{SchemaVersion: inventory.SchemaVersion, Entry: id}
	store := func() {
		data, err := inventory.Marshal(inv)
		if err != nil {
			t.Fatal(err)
		}
		write(t, filepath.Join(dir, id+".json"), string(data))
	}
	store()
	if CheckCoverage(dir, id, false) != nil || CheckCoverage(dir, id, true) == nil {
		t.Fatal("wrong control cohort")
	}
	inv.Coverage = &inventory.DependencyCoverage{Target: "go", State: "scan_failed", ScanExit: 137}
	store()
	if CheckCoverage(dir, id, true) != nil || CheckCoverage(dir, id, false) == nil {
		t.Fatal("wrong coverage cohort")
	}
	inv.Coverage.Target = "java"
	store()
	if CheckCoverage(dir, id, true) == nil {
		t.Fatal("wrong ecosystem accepted")
	}
}
