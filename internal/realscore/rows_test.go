package realscore

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestRealRowsKeepBothRecalls(t *testing.T) {
	entry := &Entry{Items: []Item{{}, {}}}
	r := Result{entry: entry, Score: Score{Hits: []Hit{
		{Named: true, Exact: true}, {Named: true, NamedRight: true},
	}}}
	path := filepath.Join(t.TempDir(), "rows")
	if err := WriteRows(path, []Result{r}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var row map[string]any
	if err := json.Unmarshal(data, &row); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]any{
		"items_found": 1.0, "recall": 0.5, "recall_named": 1.0, "recall_exact": 0.5,
		"recall_named_right_verdict": 0.5, "recall_exact_right_verdict": 0.0, "claim_precision": nil,
	} {
		if got, ok := row[key]; !ok || got != want {
			t.Errorf("%s: got %v, present %t, want %v", key, got, ok, want)
		}
	}
}
