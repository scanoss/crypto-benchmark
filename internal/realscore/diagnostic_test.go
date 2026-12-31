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
		if got := e.inventoryReasons(tc.in, e.Score(tc.in).Hits); !slices.Equal(got, tc.want) {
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
	if bytes.Count(b.Bytes(), []byte("\n")) != 4 || !bytes.Contains(b.Bytes(), []byte("e\tC\t3\t1\tno_component\t\ttrue\ttrue\n")) {
		t.Fatal(b.String())
	}
	f := inventory.Finding{Origin: inventory.OriginDependency, Component: "pkg:golang/x.org/a@v1", File: "b.go", StartLine: 10, EndLine: 10, Family: "SHA-1", Reachability: reachable}
	wrongFamily := f
	wrongFamily.Algorithm = "RSA"
	inv := inventory.File{SchemaVersion: inventory.SchemaVersion, Entry: "e", Findings: []inventory.Finding{{Origin: "project"}, f, wrongFamily, f}}
	for i := range inv.Findings {
		inv.Findings[i].ID = i + 1
	}
	data, err = inventory.Marshal(inv)
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "e.json"), string(data))
	b.Reset()
	if err := WriteEvidence(&b, dir, map[string]*Entry{"e": e}, []Result{r}); err != nil || !bytes.Contains(b.Bytes(), []byte("e\tC\t3\t1\tcorrect\t2,4\ttrue\ttrue\n")) {
		t.Fatalf("matching findings: %s (%v)", b.String(), err)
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
		got := e.inventoryReasons(cs, e.Score(cs).Hits)
		second := "assigned_elsewhere"
		if len(cs) > 1 {
			second = "wrong"
		}
		if got[0] != "correct" || got[1] != second {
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

func TestWriteInventoryEvidence(t *testing.T) {
	e := goEntry(t)
	dir := t.TempDir()
	data, err := inventory.Marshal(inventory.File{SchemaVersion: inventory.SchemaVersion, Entry: "e", Findings: []inventory.Finding{
		{Origin: inventory.OriginDependency, Component: "pkg:golang/x.org/a@v1", File: "b.go", StartLine: 10, EndLine: 10, Family: "SHA-1", Reachability: reachable},
	}})
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "e.json"), string(data))
	var b bytes.Buffer
	if err := WriteInventoryEvidence(&b, dir, "e", e); err != nil {
		t.Fatal(err)
	}
	if got, want := b.String(), "entry\tsite\tinventory\texact\texact_right\ne\t1\tcorrect\ttrue\ttrue\ne\t2\tno_overlap\tfalse\tfalse\ne\t3\tno_component\tfalse\tfalse\n"; got != want {
		t.Fatal(got)
	}
}

func TestUnlocatedInventoryOrdinals(t *testing.T) {
	f := inventory.Finding{Origin: inventory.OriginDependency, Component: "pkg:golang/x.org/a@v1", File: "a@v1/sub/f.go", StartLine: 10, EndLine: 12}
	c := claim("x.org/a", "sub/f.go", 11, "SHA-1", reachable)
	wide := c
	wide.End = wide.Start + suitee.MaxClaimSpan
	if got := inventoryOrdinals(wide, []inventory.Finding{f}); got != "1" || overlap(wide, f.StartLine, f.EndLine) {
		t.Fatalf("provenance and scoring must distinguish overlong claims: %s", got)
	}
	for _, tc := range []struct {
		component, file string
		line            int
		want            string
	}{
		{c.Component, c.File, 11, "1,2"},
		{"pkg:golang/x.org/a@v1", f.File, 10, "1,2"},
		{"x.org/a@v2", c.File, 10, ""},
		{"pkg:other/x.org/a@v1", c.File, 10, ""},
		{c.Component, "f.go", 11, ""},
		{c.Component, c.File, 13, ""},
		{"", c.File, 10, ""},
	} {
		got := inventoryOrdinals(claim(tc.component, tc.file, tc.line, "SHA-1", reachable), []inventory.Finding{f, f})
		if got != tc.want {
			t.Errorf("%+v: got %s", tc, got)
		}
	}
}
