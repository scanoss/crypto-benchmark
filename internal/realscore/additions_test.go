package realscore

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/scanoss/crypto-benchmark/internal/agentscore"
	"github.com/scanoss/crypto-benchmark/internal/corpus"
	"github.com/scanoss/crypto-benchmark/internal/inventory"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

func sampleAddition() inventory.Finding {
	return inventory.Finding{Origin: inventory.OriginDependency, AssetType: "algorithm", Component: "pkg:golang/x.org/a@v1", File: "a@v1/b.go", StartLine: 2, EndLine: 3, Algorithm: "SHA-1", Reachability: reachable, Match: "  sha1.Sum(\n  b)  "}
}

func TestAdditionRequiresPackageVersionAndExactSource(t *testing.T) {
	for _, tc := range []struct {
		lang                 corpus.Language
		dir, component, file string
	}{
		{corpus.Go, "x.org/a@v1", "pkg:golang/x.org/a@v1", "a@v1/b.go"},
		{corpus.Go, "x.org/Team/Example@v1", "pkg:golang/x.org/team/example@v1", "b.go"},
		{corpus.Java, "org.x/demo@1.2", "pkg:maven/org.x/demo@1.2", "b.go"},
		{corpus.Python, "Demo_Pkg@2", "pkg:pypi/demo-pkg@2", "b.go"},
	} {
		deps := t.TempDir()
		write(t, filepath.Join(deps, tc.dir, "b.go"), "line1\r\ncall := sha1.Sum(\r\n  b)\r\n")
		if err := os.Symlink("b.go", filepath.Join(deps, tc.dir, "link.go")); err != nil {
			t.Fatal(err)
		}
		s := newSourceIndex(tc.lang)
		if err := s.indexFiles(deps); err != nil {
			t.Fatal(err)
		}
		f := sampleAddition()
		f.Component, f.File = tc.component, tc.file
		findings := []inventory.Finding{f}
		for _, change := range []func(*inventory.Finding){
			func(x *inventory.Finding) { x.Component += "0" },
			func(x *inventory.Finding) { x.Component, _, _ = strings.Cut(x.Component, "@") },
			func(x *inventory.Finding) { x.Component = "pkg:npm/" + strings.SplitN(x.Component, "/", 2)[1] },
			func(x *inventory.Finding) { x.Origin = "project" },
			func(x *inventory.Finding) { x.File = "link.go" },
			func(x *inventory.Finding) { x.File = "../b.go" },
			func(x *inventory.Finding) { x.File = "moved/b.go" },
			func(x *inventory.Finding) { x.Algorithm = ""; x.Family = "SHA-1" },
			func(x *inventory.Finding) { x.Algorithm = "SHA-256" },
			func(x *inventory.Finding) { x.Reachability = "unknown" },
			func(x *inventory.Finding) { x.AssetType = "certificate" },
			func(x *inventory.Finding) { x.StartLine = 0 },
			func(x *inventory.Finding) { x.EndLine = 2 },
			func(x *inventory.Finding) { x.EndLine = 4 },
			func(x *inventory.Finding) { x.Match = "sha1.Sum" },
			func(x *inventory.Finding) { x.Match = "sha1.Sum(b)" },
		} {
			g := f
			change(&g)
			findings = append(findings, g)
		}
		got, err := s.sourceCandidates(findings)
		if err != nil || len(got) != 1 || got[0].ordinal != 1 || got[0].p.file != "b.go" {
			t.Errorf("%s: %+v, %v", tc.component, got, err)
		}
		write(t, filepath.Join(deps, tc.dir+"other", "b.go"), "")
		if err := s.indexFiles(deps); err != nil {
			t.Fatal(err)
		}
		if got, err := s.sourceCandidates(findings); err != nil || len(got) != 0 {
			t.Errorf("%s: ambiguous archive accepted: %+v, %v", tc.component, got, err)
		}
	}
}

func TestAdditionsKeepOriginalClaimsAndFirstOverlappingCandidate(t *testing.T) {
	deps := t.TempDir()
	write(t, filepath.Join(deps, "x.org/a@v1/b.go"), "sha1.Sum(b)\nsha1.Sum(\n  b)\nsha1.Sum(b)\n"+strings.Repeat("x\n", 22))
	s := newSourceIndex(corpus.Go)
	if err := s.indexFiles(deps); err != nil {
		t.Fatal(err)
	}
	first := sampleAddition()
	last := first
	last.File, last.Match, last.StartLine, last.EndLine = "b.go", "sha1.Sum(b)", 4, 4
	duplicate := last
	duplicate.Reachability = unreachable
	wide := last
	wide.StartLine, wide.EndLine = 1, 21
	candidates, err := s.sourceCandidates([]inventory.Finding{wide, first, last, duplicate})
	if err != nil || len(candidates) != 3 {
		t.Fatal(candidates, err)
	}
	original := []suitee.Claim{claim("", "deps/x.org/a@v1/b.go", 3, "RSA", unreachable)}
	got, ord := s.supplement(original, candidates)
	if !slices.Equal(ord, []int{3}) || len(got) != 2 || got[0] != original[0] || got[1].Verdict != reachable || got[1].Start != 4 {
		t.Fatalf("%v %v", got, ord)
	}
	original[0].Start = 0
	if _, ord := s.supplement(original, candidates); !slices.Equal(ord, []int{2, 3}) {
		t.Fatal(ord)
	}
}

func TestAdditionAuditKeepsIgnoredCandidatesInOutput(t *testing.T) {
	deps, dir := t.TempDir(), t.TempDir()
	write(t, filepath.Join(deps, "x.org/a@v1/b.go"), "one\nsha1.Sum(\n  b)\n")
	e := &Entry{sourceIndex: newSourceIndex(corpus.Go)}
	if err := e.indexFiles(deps); err != nil {
		t.Fatal(err)
	}
	data, err := inventory.Marshal(inventory.File{SchemaVersion: inventory.SchemaVersion, Entry: "sample", Findings: []inventory.Finding{sampleAddition()}})
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "sample.json"), string(data))
	var out bytes.Buffer
	rs := agentscore.RunSet{}
	for _, arm := range []string{"A", "C"} {
		rs.Runs = append(rs.Runs, agentscore.Run{Record: suitee.Record{RunKey: suitee.RunKey{Entry: "sample", Arm: arm, Repetition: 1}}, Answer: `{"claims":[]}`})
	}
	if err := WriteAdditions(&out, dir, map[string]*Entry{"sample": e}, rs); err != nil {
		t.Fatal(err)
	}
	if bytes.Count(out.Bytes(), []byte("\n")) != 2 || !strings.HasSuffix(out.String(), "\t1\t1\t1\n") {
		t.Fatal(out.String())
	}

	noFindings, err := inventory.Marshal(inventory.File{SchemaVersion: inventory.SchemaVersion, Entry: "sample", Findings: []inventory.Finding{}})
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "sample.json"), string(noFindings))
	out.Reset()
	if err := WriteAdditions(&out, dir, map[string]*Entry{"sample": e}, rs); err != nil || !strings.HasSuffix(out.String(), "\t0\t0\t-\n") {
		t.Fatalf("no additions: %v: %s", err, out.String())
	}
}
