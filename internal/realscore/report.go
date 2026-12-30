package realscore

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/scanoss/crypto-benchmark/internal/agentscore"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

// Result is one scored run.
type Result struct {
	Record suitee.Record
	Answer bool // the answer has a claims block
	Score  Score
	entry  *Entry
}

// Row is one line of runs.jsonl.
type Row struct {
	suitee.Record
	HasClaims    bool `json:"has_claims"`
	Expected     int  `json:"items_expected"`
	Named        int  `json:"items_named"`
	NamedRight   int  `json:"items_named_right_verdict"`
	Exact        int  `json:"items_exact"`
	ExactRight   int  `json:"items_exact_right_verdict"`
	Claims       int  `json:"claims"`
	Supported    int  `json:"claims_supported"`
	Unsupported  int  `json:"claims_unsupported"`
	InCryptoFile int  `json:"claims_in_crypto_file"`
	Unlocated    int  `json:"claims_unlocated"`
	Ignored      int  `json:"claims_ignored"`
	// These two aliases match the original Suite E exact-location fields.
	Found            int              `json:"items_found"`
	Recall           agentscore.Ratio `json:"recall"`
	RecallNamed      agentscore.Ratio `json:"recall_named"`
	RecallNamedRight agentscore.Ratio `json:"recall_named_right_verdict"`
	RecallExact      agentscore.Ratio `json:"recall_exact"`
	RecallExactRight agentscore.Ratio `json:"recall_exact_right_verdict"`
	Precision        agentscore.Ratio `json:"claim_precision"`
	TokensTotal      int              `json:"tokens_total"`
	ToolCallsTotal   int              `json:"tool_calls_total"`
}

// ScoreRuns scores every run of a set.
func ScoreRuns(rs agentscore.RunSet, entries map[string]*Entry) ([]Result, error) {
	var out []Result
	for _, r := range rs.Runs {
		e := entries[r.Record.Entry]
		if e == nil {
			return nil, fmt.Errorf("realscore: run %s is of an unknown entry", r.Key().Dir())
		}
		claims, ok := agentscore.ParseAnswer(r.Answer)
		out = append(out, Result{r.Record, ok, e.Score(claims), e})
	}
	return out, nil
}

// counts are the hits over the items that keep says.
type counts struct{ expected, named, namedRight, exact, exactRight int }

func (r Result) counts(keep func(Item) bool) counts {
	var c counts
	add := func(n *int, b bool) {
		if b {
			*n++
		}
	}
	for i, it := range r.entry.Items {
		if keep(it) {
			h := r.Score.Hits[i]
			c.expected++
			add(&c.named, h.Named)
			add(&c.namedRight, h.NamedRight)
			add(&c.exact, h.Exact)
			add(&c.exactRight, h.ExactRight)
		}
	}
	return c
}

func all(Item) bool { return true }

func WriteRows(path string, results []Result) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	enc := json.NewEncoder(w)
	for _, r := range results {
		c, s := r.counts(all), r.Score
		recall := func(n int) agentscore.Ratio { return agentscore.Ratio{Num: n, Den: c.expected} }
		row := Row{
			Record: r.Record, HasClaims: r.Answer, Expected: c.expected,
			Named: c.named, NamedRight: c.namedRight, Exact: c.exact, ExactRight: c.exactRight,
			Claims: s.Claims, Supported: s.Supported, Unsupported: s.Unsupported, InCryptoFile: s.InCryptoFile,
			Unlocated: s.Unlocated, Ignored: s.Ignored, Found: c.exact, Recall: recall(c.exact),
			RecallNamed: recall(c.named), RecallNamedRight: recall(c.namedRight),
			RecallExact: recall(c.exact), RecallExactRight: recall(c.exactRight),
			Precision:   agentscore.Ratio{Num: s.Supported, Den: s.Claims},
			TokensTotal: agentscore.TokensTotal(r.Record), ToolCallsTotal: agentscore.ToolCallsTotal(r.Record),
		}
		if err := enc.Encode(row); err != nil {
			f.Close()
			return err
		}
	}
	if err := w.Flush(); err != nil {
		return err
	}
	return f.Close()
}

func ratio(n, d int) string {
	if d == 0 {
		return "n/a"
	}
	return fmt.Sprintf("%.3f (%d/%d)", float64(n)/float64(d), n, d)
}

func dist(vs []float64, dec int) string {
	if len(vs) == 0 {
		return "n/a"
	}
	d := agentscore.NewDist(vs)
	return fmt.Sprintf("%.*f [%.*f, %.*f]", dec, d.Median, dec, d.Min, dec, d.Max)
}

// Render writes score.md. Both recalls are in every table that has one.
func Render(id string, results []Result, entries map[string]*Entry, arms []suitee.Arm) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Suite E real dependencies: %s\n\nWritten by `cbench real-score`. Recalls are pooled over the runs.\n", id)
	table := func(title string, keepRun func(Result) bool, keepItem func(Item) bool) {
		fmt.Fprintf(&b, "\n%s\n\n| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |\n|---|---|---|---|---|---|\n", title)
		for _, a := range arms {
			var t counts
			n := 0
			for _, r := range results {
				if r.Record.Arm != a.ID || !keepRun(r) {
					continue
				}
				n++
				c := r.counts(keepItem)
				t.expected += c.expected
				t.named += c.named
				t.namedRight += c.namedRight
				t.exact += c.exact
				t.exactRight += c.exactRight
			}
			fmt.Fprintf(&b, "| %s %s | %d | %s | %s | %s | %s |\n", a.ID, a.Name, n, ratio(t.named, t.expected), ratio(t.namedRight, t.expected),
				ratio(t.exact, t.expected), ratio(t.exactRight, t.expected))
		}
	}
	anyRun := func(Result) bool { return true }
	b.WriteString("\n## Recall\n")
	table("All labels.", anyRun, all)
	table("Computed labels alone.", anyRun, func(i Item) bool { return !i.Annotated })
	table("Uses the application reaches.", anyRun, func(i Item) bool { return i.Label == reachable })
	table("Uses it never reaches.", anyRun, func(i Item) bool { return i.Label == unreachable })
	ids := make([]string, 0, len(entries))
	var langs []string
	for id, e := range entries {
		ids = append(ids, id)
		if !slices.Contains(langs, string(e.Language)) {
			langs = append(langs, string(e.Language))
		}
	}
	slices.Sort(ids)
	slices.Sort(langs)
	b.WriteString("\n## Recall by language\n")
	for _, l := range langs {
		table(l+".", func(r Result) bool { return string(r.entry.Language) == l }, all)
	}
	b.WriteString("\n## Recall by entry\n")
	for _, id := range ids {
		table("`"+id+"`.", func(r Result) bool { return r.Record.Entry == id }, all)
	}

	b.WriteString("\n## Claims\n\nPrecision counts a claim as right when its lines call a cryptographic package. The next column asks only for a file that does.\n\n" +
		"| Arm | Claims | Precision, exact line | Precision, file | No such file | Ignored | Runs without a claims block |\n|---|---|---|---|---|---|---|\n")
	for _, a := range arms {
		var s Score
		none := 0
		for _, r := range results {
			if r.Record.Arm != a.ID {
				continue
			}
			s.Claims += r.Score.Claims
			s.Supported += r.Score.Supported
			s.InCryptoFile += r.Score.InCryptoFile
			s.Unlocated += r.Score.Unlocated
			s.Ignored += r.Score.Ignored
			if !r.Answer {
				none++
			}
		}
		fmt.Fprintf(&b, "| %s | %d | %s | %s | %d | %d | %d |\n", a.ID, s.Claims, ratio(s.Supported, s.Claims), ratio(s.InCryptoFile, s.Claims), s.Unlocated, s.Ignored, none)
	}

	writeComparison(&b, results, arms)
	b.WriteString("\n## Cost, time and tool calls\n\nMedian and range per run. The scan is not included.\n\n| Arm | USD | Seconds | Tool calls | Not ok |\n|---|---|---|---|---|\n")
	for _, a := range arms {
		var usd, sec, calls []float64
		bad := 0
		for _, r := range results {
			if r.Record.Arm != a.ID {
				continue
			}
			n := 0
			for _, c := range r.Record.ToolCalls {
				n += c
			}
			usd, sec, calls = append(usd, r.Record.CostUSD), append(sec, r.Record.Seconds), append(calls, float64(n))
			if r.Record.Status != suitee.StatusOK {
				bad++
			}
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %d |\n", a.ID, dist(usd, 3), dist(sec, 1), dist(calls, 0), bad)
	}

	b.WriteString("\n## Items\n\nTimes each item was named and given at its exact line, both with the right verdict, by arm.\n\n| Entry | Use | Algorithm | Label | From |")
	for _, a := range arms {
		fmt.Fprintf(&b, " %s named | %s exact |", a.ID, a.ID)
	}
	b.WriteString("\n|---|---|---|---|---|" + strings.Repeat("---|---|", len(arms)) + "\n")
	for _, id := range ids {
		for i, it := range entries[id].Items {
			from := "computed"
			if it.Annotated {
				from = "annotators"
			}
			fmt.Fprintf(&b, "| `%s` | `%s@%s` `%s:%d` | %s | %s | %s |", id, it.Module, it.Version, it.File, it.Lines[0], it.Algorithm, it.Label, from)
			for _, a := range arms {
				named, exact, n := 0, 0, 0
				for _, r := range results {
					if r.Record.Arm == a.ID && r.Record.Entry == id {
						n++
						if r.Score.Hits[i].NamedRight {
							named++
						}
						if r.Score.Hits[i].ExactRight {
							exact++
						}
					}
				}
				fmt.Fprintf(&b, " %d/%d | %d/%d |", named, n, exact, n)
			}
			b.WriteString("\n")
		}
	}
	return b.String()
}
