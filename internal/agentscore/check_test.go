package agentscore

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/scanoss/crypto-benchmark/internal/check"
	"github.com/scanoss/crypto-benchmark/internal/corpus"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

const poolYAML = `schema_version: "1"
entry: go-c-x-pool
scope:
  kind: pool
assets:
  - id: gt-0001
    file: a.go
    lines: [3, 3]
    asset_type: algorithm
    primitive: hash
    algorithm: MD5
    origin: project
    reachable: unknown
  - id: gt-0002
    file: a.go
    lines: [5, 5]
    asset_type: algorithm
    primitive: signature
    algorithm: RSA
    origin: project
    reachable: unknown
  - id: gt-0003
    file: a.go
    lines: [7, 7]
    asset_type: algorithm
    primitive: signature
    algorithm: RSA
    parameters:
      key_size: 2048
    origin: project
    reachable: unknown
  - id: gt-0004
    file: a.go
    lines: [9, 9]
    asset_type: algorithm
    primitive: hash
    algorithm: SHA-256
    origin: project
    reachable: unknown
`

const noLabelPoolYAML = `schema_version: "1"
entry: go-c-y-pool
scope:
  kind: pool
assets:
  - id: gt-0001
    file: a.go
    lines: [9, 9]
    asset_type: algorithm
    primitive: hash
    algorithm: SHA-256
    origin: project
    reachable: unknown
`

const goodLabels = `schema_version: "1"
entry: go-c-x
labels:
  - asset: gt-0001
    question: md5-sha1
    label: safe
    notes: "cache key"
  - asset: gt-0002
    question: pk-audit
    label: flagged
    notes: "x"
`

type suiteEFixture struct {
	root     string
	manifest corpus.Manifest
	protocol suitee.Protocol
}

func newFixture(t *testing.T) suiteEFixture {
	t.Helper()
	root := t.TempDir()
	write := func(rel, content string) {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("groundtruth/C/go-c-x-pool.yaml", poolYAML)
	write("groundtruth/C/go-c-y-pool.yaml", noLabelPoolYAML)
	write("groundtruth/E/go-c-x.yaml", goodLabels)
	return suiteEFixture{
		root: root,
		manifest: corpus.Manifest{Entries: []corpus.Entry{
			{ID: "go-c-x", Suite: corpus.SuiteC}, {ID: "go-c-y", Suite: corpus.SuiteC}, {ID: "go-b-z", Suite: corpus.SuiteB},
		}},
		protocol: suitee.Protocol{Tracks: []suitee.Track{
			{ID: suitee.TrackRepo, Questions: []string{suitee.PQCReady, suitee.MD5SHA1, suitee.PKAudit}, Entries: []string{"go-c-x", "go-c-y"}},
		}},
	}
}

func (f suiteEFixture) write(t *testing.T, rel, content string) {
	t.Helper()
	p := filepath.Join(f.root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func (f suiteEFixture) check() []string {
	var r check.Report
	Check(f.root, f.protocol, f.manifest, &r)
	var out []string
	for _, p := range r.Problems {
		out = append(out, p.String())
	}
	return out
}

func wantProblem(t *testing.T, problems []string, substr string) {
	t.Helper()
	for _, p := range problems {
		if strings.Contains(p, substr) {
			return
		}
	}
	t.Errorf("no problem mentions %q: %v", substr, problems)
}

func TestCheckAcceptsACompleteFixture(t *testing.T) {
	if problems := newFixture(t).check(); len(problems) != 0 {
		t.Errorf("%v", problems)
	}
}

func TestCheckMissingLabelFileWhereLabelsAreNeeded(t *testing.T) {
	f := newFixture(t)
	if err := os.Remove(filepath.Join(f.root, "groundtruth/E/go-c-x.yaml")); err != nil {
		t.Fatal(err)
	}
	problems := f.check()
	wantProblem(t, problems, "go-c-x needs labels")
	wantProblem(t, problems, "1 for md5-sha1")
	wantProblem(t, problems, "1 for pk-audit")
	for _, p := range problems {
		if strings.Contains(p, "go-c-y") {
			t.Errorf("an entry that needs no labels needs no file: %s", p)
		}
	}
}

func TestCheckMissingLabels(t *testing.T) {
	f := newFixture(t)
	f.write(t, "groundtruth/E/go-c-x.yaml", "schema_version: \"1\"\nentry: go-c-x\nlabels:\n  - asset: gt-0002\n    question: pk-audit\n    label: flagged\n")
	problems := f.check()
	wantProblem(t, problems, "no md5-sha1 label for expected asset gt-0001")
	if len(problems) != 1 {
		t.Errorf("gt-0003's label is derivable and gt-0002's is given: %v", problems)
	}
}

func TestCheckLabelDefects(t *testing.T) {
	defects := map[string]struct{ labels, want string }{
		"unknown asset": {
			"  - asset: gt-9999\n    question: md5-sha1\n    label: safe\n", "not an asset of go-c-x-pool.yaml"},
		"not expected for the question": {
			"  - asset: gt-0004\n    question: md5-sha1\n    label: safe\n", "gt-0004 is not an expected asset for md5-sha1"},
		"contradicts a derivable label": {
			"  - asset: gt-0003\n    question: pk-audit\n    label: allowed\n", "contradicts the derived label \"flagged\""},
		"duplicate": {
			"  - asset: gt-0001\n    question: md5-sha1\n    label: unsafe\n", "duplicate label"},
		"value of another question": {
			"  - asset: gt-0001\n    question: pk-audit\n    label: safe\n", "not one of"},
		"question without labels": {
			"  - asset: gt-0001\n    question: pqc-ready\n    label: safe\n", "takes no labels"},
	}
	for name, d := range defects {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			f.write(t, "groundtruth/E/go-c-x.yaml", goodLabels+d.labels)
			wantProblem(t, f.check(), d.want)
		})
	}
}

func TestCheckDerivableLabelMayRepeatTheDerivation(t *testing.T) {
	f := newFixture(t)
	f.write(t, "groundtruth/E/go-c-x.yaml", goodLabels+"  - asset: gt-0003\n    question: pk-audit\n    label: flagged\n")
	if problems := f.check(); len(problems) != 0 {
		t.Errorf("%v", problems)
	}
}

func TestCheckLabelFileShape(t *testing.T) {
	f := newFixture(t)
	f.write(t, "groundtruth/E/go-c-x.yaml", strings.Replace(goodLabels, "entry: go-c-x", "entry: go-c-q", 1))
	wantProblem(t, f.check(), "does not match the file name")
	f.write(t, "groundtruth/E/go-c-x.yaml", strings.Replace(goodLabels, "notes:", "comment:", 1))
	wantProblem(t, f.check(), "field comment not found")
	f.write(t, "groundtruth/E/go-c-x.yaml", strings.Replace(goodLabels, `"1"`, `"2"`, 1))
	wantProblem(t, f.check(), "schema_version")
}

func TestCheckEntryProblems(t *testing.T) {
	f := newFixture(t)
	f.protocol.Tracks[0].Entries = append(f.protocol.Tracks[0].Entries, "go-c-missing", "go-b-z", "go-c-nogt")
	f.manifest.Entries = append(f.manifest.Entries, corpus.Entry{ID: "go-c-nogt", Suite: corpus.SuiteC})
	problems := f.check()
	wantProblem(t, problems, `"go-c-missing" is not a manifest entry`)
	wantProblem(t, problems, `"go-b-z" is in suite B; track repo takes suite C`)
	wantProblem(t, problems, "go-c-nogt-pool.yaml")
}

func TestCheckStrayLabelFile(t *testing.T) {
	f := newFixture(t)
	f.write(t, "groundtruth/E/go-c-other.yaml", strings.Replace(goodLabels, "go-c-x", "go-c-other", 1))
	wantProblem(t, f.check(), `"go-c-other" is not an entry of a suite E track`)
}

func TestCheckDepsEntryNeedsGroundTruthAndKnownReachability(t *testing.T) {
	f := newFixture(t)
	if err := os.Remove(filepath.Join(f.root, "groundtruth/E/go-c-x.yaml")); err != nil {
		t.Fatal(err)
	}
	f.protocol.Tracks = []suitee.Track{{ID: suitee.TrackDeps, Questions: []string{suitee.DepReach}, Entries: []string{"go-b-z"}}}
	wantProblem(t, f.check(), "go-b-z.yaml")
	f.write(t, "groundtruth/B/go-b-z.yaml", `schema_version: "1"
entry: go-b-z
scope:
  kind: exhaustive
assets:
  - id: gt-0001
    file: c.go
    lines: [1, 1]
    asset_type: algorithm
    algorithm: HMAC
    origin: dependency
    component: pkg:golang/example.com/z@v1
    reachable: unknown
`)
	wantProblem(t, f.check(), "unknown reachability")
	f.write(t, "groundtruth/B/go-b-z.yaml", `schema_version: "1"
entry: go-b-z
scope:
  kind: exhaustive
assets:
  - id: gt-0001
    file: c.go
    lines: [1, 1]
    asset_type: algorithm
    algorithm: HMAC
    origin: dependency
    component: pkg:golang/example.com/z@v1
    reachable: true
    depth: 1
`)
	if problems := f.check(); len(problems) != 0 {
		t.Errorf("%v", problems)
	}
}
