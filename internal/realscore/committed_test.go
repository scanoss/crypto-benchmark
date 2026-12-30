package realscore

import (
	"os"
	"path/filepath"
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
