package realscore

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"

	"github.com/scanoss/crypto-benchmark/internal/agentscore"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

// WriteEvidence reuses the ordinary one-to-one matcher. Site is the one-based
// position in the entry's labelled key. No scanner finding ID is required.
func WriteEvidence(out io.Writer, dir string, entries map[string]*Entry, results []Result) error {
	w := csv.NewWriter(out)
	w.Comma = '\t'
	if err := w.Write([]string{"entry", "arm", "repetition", "site", "inventory", "exact", "exact_right"}); err != nil {
		return err
	}
	reasons := map[string][]string{}
	for _, r := range results {
		id := r.Record.Entry
		e := entries[id]
		if e == nil || len(e.Items) != len(r.Score.Hits) {
			return fmt.Errorf("realscore: missing key or incomplete hits for %s", id)
		}
		if _, ok := reasons[id]; !ok {
			claims, err := inventoryClaims(dir, id)
			if err != nil {
				return err
			}
			reasons[id] = e.inventoryReasons(claims, e.Score(claims).Hits)
		}
		for i, h := range r.Score.Hits {
			if err := w.Write([]string{id, r.Record.Arm, strconv.Itoa(r.Record.Repetition), strconv.Itoa(i + 1), reasons[id][i], strconv.FormatBool(h.Exact), strconv.FormatBool(h.ExactRight)}); err != nil {
				return err
			}
		}
	}
	w.Flush()
	return w.Error()
}

// Describe which part of the evidence is absent. A component with no
// findings need not be absent from the scan. Duplicate claims cannot
// turn a one-to-one miss into a hit.
func (e *Entry) inventoryReasons(claims []suitee.Claim, hits []Hit) []string {
	modules := map[string]bool{}
	files := map[place][]suitee.Claim{}
	for _, c := range claims {
		if m, _, ok := e.component(c.Component); ok {
			modules[m] = true
		}
		if p, ok := e.locate(c); ok {
			modules[p.module] = true
			files[p] = append(files[p], c)
		}
	}
	out := make([]string, len(e.Items))
	for i, h := range hits {
		it := e.Items[i]
		candidates := files[place{it.Module, it.File}]
		switch {
		case h.ExactRight:
			out[i] = "correct"
		case !modules[it.Module]:
			out[i] = "no_component"
		case len(candidates) == 0:
			out[i] = "no_file"
		default:
			out[i] = evidenceReason(it, h, candidates)
		}
	}
	return out
}

func evidenceReason(it Item, h Hit, candidates []suitee.Claim) string {
	var onLine, wrong, unknown bool
	for _, c := range candidates {
		if !overlap(c, it.Lines[0], it.Lines[1]) {
			continue
		}
		onLine = true
		if !share(it.families, agentscore.Families(c.Algorithm)) {
			continue
		}
		if !h.Exact {
			return "assigned_elsewhere"
		}
		// The matcher consumes correct verdicts first. A correct
		// candidate for another site is not a contrary verdict here.
		if c.Verdict == it.Label {
			continue
		}
		switch c.Verdict {
		case reachable, unreachable:
			wrong = true
		default:
			unknown = true
		}
	}
	switch {
	case wrong && unknown:
		return "mixed"
	case wrong:
		return "wrong"
	case unknown:
		return "unknown"
	case onLine:
		return "other_family"
	default:
		return "no_overlap"
	}
}

// WriteInventoryEvidence measures what one scan makes available without
// ever loading an agent's answer or changing an existing score.
func WriteInventoryEvidence(out io.Writer, dir, id string, e *Entry) error {
	claims, err := inventoryClaims(dir, id)
	if err != nil {
		return err
	}
	hits := e.Score(claims).Hits
	reasons := e.inventoryReasons(claims, hits)
	w := csv.NewWriter(out)
	w.Comma = '\t'
	if err := w.Write([]string{"entry", "site", "inventory", "exact", "exact_right"}); err != nil {
		return err
	}
	for i, hit := range hits {
		if err := w.Write([]string{id, strconv.Itoa(i + 1), reasons[i], strconv.FormatBool(hit.Exact), strconv.FormatBool(hit.ExactRight)}); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}
