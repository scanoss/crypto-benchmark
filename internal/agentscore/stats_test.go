package agentscore

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/scanoss/crypto-benchmark/internal/corpus"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

func TestNewDistMedianOfAnEvenCountIsTheMeanOfTheMiddleTwo(t *testing.T) {
	d := NewDist([]float64{4, 1, 3, 10})
	if d.N != 4 || d.Median != 3.5 || d.Min != 1 || d.Max != 10 {
		t.Errorf("%+v", d)
	}
	if d := NewDist([]float64{5, 1, 3}); d.Median != 3 {
		t.Errorf("%+v", d)
	}
	if d := NewDist(nil); d.ok() || fmtDist(d, 3) != "n/a" {
		t.Errorf("no values is n/a: %+v", d)
	}
}

func TestRatioIsNilInJSONWhenTheDenominatorIsZero(t *testing.T) {
	b, _ := json.Marshal(map[string]Ratio{"a": {0, 0}, "b": {1, 4}})
	if string(b) != `{"a":null,"b":0.25}` {
		t.Errorf("%s", b)
	}
}

func depsResult(entry, arm string, rep int, s RunScore) RunResult {
	rec := suitee.Record{RunKey: suitee.RunKey{Track: suitee.TrackDeps, Entry: entry, Question: suitee.DepReach, Arm: arm, Repetition: rep}}
	return RunResult{Run: Run{Record: rec}, Score: s}
}

func TestRenderPairRuleAndFalseReachable(t *testing.T) {
	manifest := corpus.Manifest{Entries: []corpus.Entry{
		{ID: "go-b-p-reachable", Suite: corpus.SuiteB, Pair: &corpus.Pair{Partner: "go-b-p-unreachable", Variant: corpus.Reachable}},
		{ID: "go-b-p-unreachable", Suite: corpus.SuiteB, Pair: &corpus.Pair{Partner: "go-b-p-reachable", Variant: corpus.Unreachable}},
	}}
	in := ReportInput{
		Protocol: suitee.Protocol{Repetitions: 2, Arms: []suitee.Arm{{ID: "A"}}, Tracks: []suitee.Track{{ID: suitee.TrackDeps, Questions: []string{suitee.DepReach}}}},
		Manifest: manifest,
		Results: []RunResult{
			// Repetition 1: every reachable asset hit and nothing falsely reachable: right.
			depsResult("go-b-p-reachable", "A", 1, RunScore{ReachExpected: 2, ReachHit: 2}),
			depsResult("go-b-p-unreachable", "A", 1, RunScore{UnreachExpected: 1, FalseReachable: 0}),
			// Repetition 2: the unreachable variant's dead asset is claimed reachable: wrong.
			depsResult("go-b-p-reachable", "A", 2, RunScore{ReachExpected: 2, ReachHit: 2}),
			depsResult("go-b-p-unreachable", "A", 2, RunScore{UnreachExpected: 1, FalseReachable: 1}),
		},
	}
	report := Render(in)
	if !strings.Contains(report, "| A | 1/2 | 0.500 | 1/2 | 0.500 |") {
		t.Errorf("pairs and false reachable:\n%s", report)
	}
}
