package realscore

import (
	"strings"
	"testing"

	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

func TestComparisonUsesPooledDeltasAndDisjointMisses(t *testing.T) {
	e := &Entry{Items: make([]Item, 4)}
	makeResult := func(arm string, hits []Hit, n int, cost float64) Result {
		return Result{entry: e, Record: suitee.Record{RunKey: suitee.RunKey{Arm: arm}, CostUSD: cost},
			Score: Score{Hits: hits, Claims: n, Supported: n, InCryptoFile: n}}
	}
	a := makeResult("A", []Hit{{}, {Named: true}, {Named: true, Exact: true}, {Named: true, NamedRight: true, Exact: true, ExactRight: true}}, 0, 1.1)
	b := makeResult("B", []Hit{{Named: true}, {Named: true}, {Named: true}, {Named: true}}, 2, 0.6)
	var out strings.Builder
	writeComparison(&out, []Result{a, b}, []suitee.Arm{{ID: "A"}, {ID: "B"}, {ID: "C"}})
	for _, want := range []string{
		"| A | 1 | 1 | 1 | 1 |",
		"| B | 0 | 4 | 0 | 0 |",
		"| B−A | +25.0 | -25.0 | -50.0 | -25.0 | n/a | -0.500 |",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q in %s", want, out.String())
		}
	}
	if strings.Contains(out.String(), "C−A") {
		t.Fatal("absent arm has a delta")
	}
}
