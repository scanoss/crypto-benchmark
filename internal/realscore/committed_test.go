package realscore

import (
	"bytes"
	"encoding/csv"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/scanoss/crypto-benchmark/internal/check"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

// TestCommittedKeys reads the real protocol and the key of each entry, and
// checks that both annotators labelled exactly the sites drawn.
func TestCommittedKeys(t *testing.T) {
	root := filepath.Join("..", "..")
	rep := &check.Report{}
	proto := suitee.LoadFile(suitee.RealProtocolPath(root), rep)
	if rep.HasErrors() || len(proto.Programs) != 9 {
		t.Fatalf("%+v, %d programs", rep, len(proto.Programs))
	}
	main := suitee.Load(root, rep)
	if main.SystemPrompt != proto.SystemPrompt {
		t.Error("the system prompt differs from suite-e.yaml")
	}
	dir := filepath.Join(root, "groundtruth", "E", "real")
	expected := map[string]int{}
	for id, p := range proto.Programs {
		e, err := LoadEntry(dir, id, p.Language, t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		for _, it := range e.Items {
			expected[it.Label]++
			if len(it.families) == 0 {
				t.Errorf("%s: %s:%d has no algorithm family", id, it.File, it.Lines[0])
			}
		}
		var sample []struct{ Site string }
		if err := readJSON(filepath.Join(dir, "annotation", id+".sample.json"), &sample); err != nil {
			t.Fatal(err)
		}
		for _, n := range []string{"1", "2"} {
			var f struct{ Labels []struct{ Site string } }
			if err := readJSON(filepath.Join(dir, "annotation", id+".annotator-"+n+".json"), &f); err != nil {
				t.Fatal(err)
			}
			got := map[string]bool{}
			for _, l := range f.Labels {
				got[l.Site] = true
			}
			for _, s := range sample {
				if !got[s.Site] {
					t.Errorf("%s: annotator %s has no label for %s", id, n, s.Site)
				}
			}
		}
	}
	if expected[reachable] != 65 || expected[unreachable] != 202 {
		t.Errorf("expected items %v", expected)
	}
	if _, err := os.Stat(filepath.Join(dir, "annotation", "instructions.md")); err != nil {
		t.Error(err)
	}
}

// The gap list uses labelled site numbers. Rebuild it from the frozen
// labels and diagnostic rows, including sites no agent ever cited.
func TestCommittedInventoryGaps(t *testing.T) {
	root := filepath.Join("..", "..")
	rep := &check.Report{}
	proto := suitee.LoadFile(suitee.RealProtocolPath(root), rep)
	evidence := filepath.Join(root, "results", "agents", "suite-e-real", "2026-12-31-dependency-follow-up", "evidence")
	raw, err := os.ReadFile(filepath.Join(evidence, "original.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	in := csv.NewReader(bytes.NewReader(raw))
	in.Comma = '\t'
	rows, err := in.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	var want bytes.Buffer
	out := csv.NewWriter(&want)
	out.Comma = '\t'
	if err := out.Write([]string{"entry", "site", "inventory", "module", "version", "file", "start", "end", "callee", "algorithm"}); err != nil {
		t.Fatal(err)
	}
	keys := map[string]*Entry{}
	n := 0
	for _, r := range rows[1:] {
		if r[1] != "A" || r[2] != "1" {
			continue
		}
		switch r[4] {
		case "no_file", "no_overlap", "other_family", "assigned_elsewhere":
		default:
			continue
		}
		id := r[0]
		if keys[id] == nil {
			keys[id], err = LoadEntry(filepath.Join(root, "groundtruth", "E", "real"), id, proto.Programs[id].Language, t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
		}
		i, err := strconv.Atoi(r[3])
		if err != nil || i < 1 || i > len(keys[id].Items) {
			t.Fatal(r)
		}
		it := keys[id].Items[i-1]
		if err := out.Write([]string{id, r[3], r[4], it.Module, it.Version, it.File, strconv.Itoa(it.Lines[0]), strconv.Itoa(it.Lines[1]), it.Callee, it.Algorithm}); err != nil {
			t.Fatal(err)
		}
		n++
	}
	out.Flush()
	data, err := os.ReadFile(filepath.Join(evidence, "gaps.tsv"))
	if err != nil || out.Error() != nil || n != 61 || !bytes.Equal(want.Bytes(), data) {
		t.Fatalf("published gap list differs from %d selected sites: %v / %v", n, err, out.Error())
	}
}
