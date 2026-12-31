package realscore

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/scanoss/crypto-benchmark/internal/agentscore"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

// A review uses only the source tree. Positions are one-based in the
// answer's claims array. Conflicts are distinct from claims the frozen
// locator could not place at all.
type sourceReview struct {
	Unlocated []int `json:"unlocated_claims,omitempty"`
	Conflicts []int `json:"component_conflicts,omitempty"`
}

func (s sourceIndex) reviewSources(claims []suitee.Claim) sourceReview {
	var review sourceReview
	strict := s
	strict.rejectUnresolvedNames = true
	for i, c := range claims {
		if strings.HasPrefix(c.File, "app/") {
			continue
		}
		if _, ok := strict.locate(c); ok {
			continue
		}
		if _, ok := s.locate(c); ok {
			review.Conflicts = append(review.Conflicts, i+1)
		} else {
			review.Unlocated = append(review.Unlocated, i+1)
		}
	}
	return review
}

// WriteComponentCheck compares the two location policies on identical
// claims. Rematch the entire answer because another claim can take over
// the same site. Never change the locator used for first-score replay.
func WriteComponentCheck(out io.Writer, entries map[string]*Entry, rs agentscore.RunSet) error {
	w := csv.NewWriter(out)
	w.Comma = '\t'
	if err := w.Write([]string{"entry", "arm", "repetition", "conflicts", "claim_positions", "delta_unlocated", "delta_ignored", "delta_supported", "delta_named", "delta_named_right", "delta_exact", "delta_exact_right"}); err != nil {
		return err
	}
	for _, r := range rs.Runs {
		k := r.Key()
		e := entries[k.Entry]
		if e == nil {
			return fmt.Errorf("realscore: missing key for %s", k.Entry)
		}
		claims, _ := agentscore.ParseAnswer(r.Answer)
		conflicts := e.reviewSources(claims).Conflicts
		positions := make([]string, len(conflicts))
		for i, n := range conflicts {
			positions[i] = strconv.Itoa(n)
		}
		list := "-"
		if len(positions) > 0 {
			list = strings.Join(positions, ",")
		}
		strict := *e
		strict.rejectUnresolvedNames = true
		old, next := e.Score(claims), strict.Score(claims)
		a := Result{entry: e, Score: old}.counts(all)
		b := Result{entry: &strict, Score: next}.counts(all)
		row := []string{k.Entry, k.Arm, strconv.Itoa(k.Repetition), strconv.Itoa(len(conflicts)), list}
		for _, delta := range []int{next.Unlocated - old.Unlocated, next.Ignored - old.Ignored, next.Supported - old.Supported, b.named - a.named, b.namedRight - a.namedRight, b.exact - a.exact, b.exactRight - a.exactRight} {
			row = append(row, strconv.Itoa(delta))
		}
		if err := w.Write(row); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}
