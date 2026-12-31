package realscore

import (
	"encoding/csv"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/scanoss/crypto-benchmark/internal/agentscore"
	"github.com/scanoss/crypto-benchmark/internal/corpus"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

// A review uses only the source tree. Positions are one-based in the
// answer's claims array. Conflicts are distinct from claims the frozen
// locator could not place at all.
type sourceReview struct {
	Unlocated []int `json:"unlocated_claims,omitempty"`
	Conflicts []int `json:"component_conflicts,omitempty"`
	Versions  []int `json:"version_conflicts,omitempty"`
}

// Require the full module name and an unambiguous archive. A bare artifact,
// a package path within a module or an omitted version is inconclusive.
func (s sourceIndex) differentVersion(component, module string) bool {
	key := s.normal(module)
	_, actual, ok := strings.Cut(s.archives[key], "@")
	if !ok || actual == "" {
		return false
	}
	coord := strings.TrimPrefix(purl.ReplaceAllString(strings.TrimSpace(component), ""), "deps/")
	coord, _, _ = strings.Cut(coord, "?")
	coord = strings.ReplaceAll(coord, "%2F", "/")
	name, supplied, pinned := strings.Cut(coord, "@")
	if !pinned && s.Language == corpus.Java && strings.Count(coord, ":") == 2 {
		i := strings.LastIndexByte(coord, ':')
		name, supplied = coord[:i], coord[i+1:]
	}
	return supplied != "" && !strings.ContainsAny(supplied, "/@") && s.normal(name) == key && supplied != actual
}

func (s sourceIndex) reviewSources(claims []suitee.Claim) sourceReview {
	var review sourceReview
	strict := s
	strict.rejectUnresolvedNames = true
	for i, c := range claims {
		if strings.HasPrefix(c.File, "app/") {
			continue
		}
		if p, ok := strict.locate(c); ok {
			if s.differentVersion(c.Component, p.module) {
				review.Versions = append(review.Versions, i+1)
			}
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

// Make only the selected citations unlocatable. Rematch the whole answer
// because another claim can take over the same site. Each check starts from
// the same unmodified answer and never writes a score back to a run.
func (e *Entry) appendCheck(row []string, claims []suitee.Claim, old Score, positions []int) []string {
	next := old
	list := "-"
	if len(positions) > 0 {
		copyClaims := slices.Clone(claims)
		indices := make([]string, len(positions))
		for i, n := range positions {
			indices[i] = strconv.Itoa(n)
			copyClaims[n-1].File = ""
		}
		next = e.Score(copyClaims)
		list = strings.Join(indices, ",")
	}
	row = append(row, strconv.Itoa(len(positions)), list)
	a := Result{entry: e, Score: old}.counts(all)
	b := Result{entry: e, Score: next}.counts(all)
	for _, delta := range []int{next.Unlocated - old.Unlocated, next.Ignored - old.Ignored, next.Supported - old.Supported, b.named - a.named, b.namedRight - a.namedRight, b.exact - a.exact, b.exactRight - a.exactRight} {
		row = append(row, strconv.Itoa(delta))
	}
	return row
}

// WriteComponentCheck reports the effects of rejecting borrowed file names
// and of rejecting citations to the wrong version of a known dependency.
func WriteComponentCheck(out io.Writer, entries map[string]*Entry, rs agentscore.RunSet) error {
	w := csv.NewWriter(out)
	w.Comma = '\t'
	header := []string{"entry", "arm", "repetition"}
	for _, prefix := range []string{"", "version_"} {
		for _, column := range []string{"conflicts", "claim_positions", "delta_unlocated", "delta_ignored", "delta_supported", "delta_named", "delta_named_right", "delta_exact", "delta_exact_right"} {
			header = append(header, prefix+column)
		}
	}
	if err := w.Write(header); err != nil {
		return err
	}
	for _, r := range rs.Runs {
		k := r.Key()
		e := entries[k.Entry]
		if e == nil {
			return fmt.Errorf("realscore: missing key for %s", k.Entry)
		}
		claims, _ := agentscore.ParseAnswer(r.Answer)
		review := e.reviewSources(claims)
		old := e.Score(claims)
		row := []string{k.Entry, k.Arm, strconv.Itoa(k.Repetition)}
		row = e.appendCheck(row, claims, old, review.Conflicts)
		row = e.appendCheck(row, claims, old, review.Versions)
		if err := w.Write(row); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}
