package realscore

import (
	"fmt"
	"strings"

	"github.com/scanoss/crypto-benchmark/internal/agentscore"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

// comparison keeps per-session distributions apart from pooled proportions.
type comparison struct {
	counts
	claims, supported                                     int
	namedRuns, exactRuns, precision, cost, seconds, calls []float64
}

func (s *comparison) add(r Result) {
	c := r.counts(all)
	s.expected += c.expected
	s.named += c.named
	s.namedRight += c.namedRight
	s.exact += c.exact
	s.exactRight += c.exactRight
	s.claims += r.Score.Claims
	s.supported += r.Score.Supported
	if c.expected > 0 {
		s.namedRuns = append(s.namedRuns, float64(c.named)/float64(c.expected))
		s.exactRuns = append(s.exactRuns, float64(c.exact)/float64(c.expected))
	}
	if r.Score.Claims > 0 {
		s.precision = append(s.precision, float64(r.Score.Supported)/float64(r.Score.Claims))
	}
	s.cost = append(s.cost, r.Record.CostUSD)
	s.seconds = append(s.seconds, r.Record.Seconds)
	s.calls = append(s.calls, float64(agentscore.ToolCallsTotal(r.Record)))
}

func delta(n, d, ref, den int) string {
	if d == 0 || den == 0 {
		return "n/a"
	}
	return fmt.Sprintf("%+.1f", 100*(float64(n)/float64(d)-float64(ref)/float64(den)))
}

func writeComparison(out *strings.Builder, results []Result, arms []suitee.Arm) {
	byArm := map[string]*comparison{}
	for _, r := range results {
		if byArm[r.Record.Arm] == nil {
			byArm[r.Record.Arm] = &comparison{}
		}
		byArm[r.Record.Arm].add(r)
	}
	out.WriteString("\n## Per-run distributions\n\nMedian [minimum, maximum]. Precision excludes runs without in-scope claims.\n\n" +
		"| Arm | Named recall | Exact recall | Claim precision | Runs with precision |\n|---|---|---|---|---|\n")
	for _, a := range arms {
		s := byArm[a.ID]
		if s == nil {
			continue
		}
		fmt.Fprintf(out, "| %s | %s | %s | %s | %d/%d |\n", a.ID, dist(s.namedRuns, 3), dist(s.exactRuns, 3), dist(s.precision, 3), len(s.precision), len(s.cost))
	}
	out.WriteString("\n## Where matches stop\n\nEach expected site in each run is counted once. The last column is a complete match. A missing verdict counts as incorrect.\n\n" +
		"| Arm | No named match | Named only, lines missed | Exact, verdict missed | Exact, right verdict |\n|---|---|---|---|---|\n")
	for _, a := range arms {
		s := byArm[a.ID]
		if s == nil {
			continue
		}
		fmt.Fprintf(out, "| %s | %d | %d | %d | %d |\n", a.ID, s.expected-s.named, s.named-s.exact, s.exact-s.exactRight, s.exactRight)
	}

	base := byArm["A"]
	if base == nil {
		return
	}
	out.WriteString("\n## Differences from code only\n\nPercentage points for pooled recall and precision, differences of medians for resource use. Time excludes the scan.\n\n" +
		"| Arms | Named | Named, right verdict | Exact | Exact, right verdict | Precision | USD | Seconds | Tool calls |\n|---|---|---|---|---|---|---|---|---|\n")
	median := func(v []float64) float64 { return agentscore.NewDist(v).Median }
	for _, a := range arms {
		s := byArm[a.ID]
		if a.ID == "A" || s == nil {
			continue
		}
		recall := func(n, ref int) string { return delta(n, s.expected, ref, base.expected) }
		fmt.Fprintf(out, "| %s−A | %s | %s | %s | %s | %s | %+.3f | %+.1f | %+.1f |\n", a.ID,
			recall(s.named, base.named), recall(s.namedRight, base.namedRight),
			recall(s.exact, base.exact), recall(s.exactRight, base.exactRight),
			delta(s.supported, s.claims, base.supported, base.claims),
			median(s.cost)-median(base.cost), median(s.seconds)-median(base.seconds), median(s.calls)-median(base.calls))
	}
}
