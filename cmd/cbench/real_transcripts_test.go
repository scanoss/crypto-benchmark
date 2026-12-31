package main

import (
	"math"
	"path/filepath"
	"testing"

	"github.com/scanoss/crypto-benchmark/internal/agentscore"
	"github.com/scanoss/crypto-benchmark/internal/check"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

// Parse the public session files independently of the score. Checking the
// answer alone would miss a dropped final usage event after a notification.
func TestRealFollowUpTranscripts(t *testing.T) {
	const follow = "../../results/agents/suite-e-real/2026-12-31-dependency-follow-up"
	rep := &check.Report{}
	prices := suitee.LoadPricing("../..", rep)
	if len(rep.Problems) != 0 {
		t.Fatal(rep.Problems)
	}
	for cohort, size := range map[string]int{
		"control": 54, "coverage": 27,
		"go-recovery/control": 12, "go-recovery/coverage": 6,
		"java-recovery/control": 6, "java-recovery/coverage": 3,
	} {
		dir := filepath.Join(follow, cohort)
		rs, err := agentscore.LoadRunSet(dir)
		if err != nil {
			t.Fatal(err)
		}
		if len(rs.Runs) != size || rs.Incomplete != 0 {
			t.Errorf("%s: %d completed, %d incomplete, want %d", cohort, len(rs.Runs), rs.Incomplete, size)
		}
		for _, run := range rs.Runs {
			t.Run(cohort+"/"+run.Key().Dir(), func(t *testing.T) {
				rec := run.Record
				if err := checkFollowUpTranscript(dir, run); err != nil {
					t.Fatal(err)
				}
				var cost float64
				for model, tokens := range rec.Tokens {
					price, err := prices.Cost(model, tokens)
					if err != nil {
						t.Fatal(err)
					}
					cost += price
				}
				if rec.PricingDate != prices.Retrieved || math.Abs(cost-rec.CostUSD) > 1e-9 {
					t.Error("published cost does not match tokens and price table")
				}
			})
		}
	}
}
