package realscore

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/scanoss/crypto-benchmark/internal/agentscore"
	"github.com/scanoss/crypto-benchmark/internal/inventory"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

// WriteEvidence reuses the ordinary one-to-one matcher. Site is the one-based
// position in the entry's labelled key. Matching IDs refer to the public
// normalized inventory. No private scanner identifiers are needed.
func WriteEvidence(out io.Writer, dir string, entries map[string]*Entry, results []Result) error {
	w := csv.NewWriter(out)
	w.Comma = '\t'
	if err := w.Write([]string{"entry", "arm", "repetition", "site", "inventory", "matching_ids", "exact", "exact_right"}); err != nil {
		return err
	}
	reasons := map[string][]string{}
	matches := map[string][]string{}
	for _, r := range results {
		id := r.Record.Entry
		e := entries[id]
		if e == nil || len(e.Items) != len(r.Score.Hits) {
			return fmt.Errorf("realscore: missing key or incomplete hits for %s", id)
		}
		if _, ok := reasons[id]; !ok {
			inv, err := readInventory(dir, id)
			if err != nil {
				return err
			}
			claims, ids := dependencyClaims(inv)
			hits := e.Score(claims).Hits
			reasons[id] = e.inventoryReasons(claims, hits)
			matches[id] = e.matchingIDs(claims, ids, hits)
		}
		for i, h := range r.Score.Hits {
			if err := w.Write([]string{id, r.Record.Arm, strconv.Itoa(r.Record.Repetition), strconv.Itoa(i + 1), reasons[id][i], matches[id][i], strconv.FormatBool(h.Exact), strconv.FormatBool(h.ExactRight)}); err != nil {
				return err
			}
		}
	}
	w.Flush()
	return w.Error()
}

// Only sites with an exact one-to-one inventory hit are eligible. Multiple
// records can describe that site. Include every overlapping record from the
// same family so the page diagnostic is independent of tie breaking.
func (e *Entry) matchingIDs(claims []suitee.Claim, ids []int, hits []Hit) []string {
	byFile := map[place][]int{}
	for i, c := range claims {
		if p, ok := e.locate(c); ok && !strings.HasPrefix(c.File, "app/") && !e.ignored(p) {
			byFile[p] = append(byFile[p], i)
		}
	}
	out := make([]string, len(e.Items))
	for j, it := range e.Items {
		if !hits[j].Exact {
			continue
		}
		var matches []string
		for _, i := range byFile[place{it.Module, it.File}] {
			c := claims[i]
			if overlap(c, it.Lines[0], it.Lines[1]) && share(it.families, agentscore.Families(c.Algorithm)) {
				matches = append(matches, strconv.Itoa(ids[i]))
			}
		}
		out[j] = strings.Join(matches, ",")
	}
	return out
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

// WriteUnlocated traces claims that the scorer cannot locate back to the
// inventory visible to that run. It never gives credit for a match here.
func WriteUnlocated(out io.Writer, dir string, entries map[string]*Entry, rs agentscore.RunSet) error {
	w := csv.NewWriter(out)
	w.Comma = '\t'
	if err := w.Write([]string{"entry", "arm", "repetition", "claim", "component_resolved", "inventory_ordinals", "valid_span"}); err != nil {
		return err
	}
	loaded := map[string]inventory.File{}
	for _, r := range rs.Runs {
		k := r.Key()
		e := entries[k.Entry]
		if e == nil {
			return fmt.Errorf("realscore: missing key for %s", k.Entry)
		}
		claims, _ := agentscore.ParseAnswer(r.Answer)
		for j, c := range claims {
			if strings.HasPrefix(c.File, "app/") {
				continue
			}
			if _, ok := e.locate(c); ok {
				continue
			}
			var matches string
			if r.Record.Inventory != nil {
				f, ok := loaded[k.Entry]
				if !ok {
					var err error
					f, err = readInventory(dir, k.Entry)
					if err != nil {
						return err
					}
					loaded[k.Entry] = f
				}
				matches = inventoryOrdinals(c, f.Findings)
			}
			_, _, resolved := e.component(c.Component)
			if err := w.Write([]string{k.Entry, k.Arm, strconv.Itoa(k.Repetition), strconv.Itoa(j + 1), strconv.FormatBool(resolved), matches, strconv.FormatBool(c.Start > 0 && c.End >= c.Start && c.End-c.Start < suitee.MaxClaimSpan)}); err != nil {
				return err
			}
		}
	}
	w.Flush()
	return w.Error()
}

// Require the full module (including its version if supplied), relative
// path and overlapping lines. This is a conservative provenance check,
// independent of the claim's algorithm or verdict. Flag overlong spans
// separately. An overlap is evidence of a possible source even when the
// span exceeds the scoring limit.
func inventoryOrdinals(c suitee.Claim, findings []inventory.Finding) string {
	name := purl.ReplaceAllString(c.Component, "")
	if name == "" || c.File == "" || c.Start <= 0 || c.End < c.Start {
		return ""
	}
	var matches []string
	for i, f := range findings {
		if f.Origin != inventory.OriginDependency || f.StartLine <= 0 || f.EndLine < c.Start || c.End < f.StartLine {
			continue
		}
		full := purl.ReplaceAllString(f.Component, "")
		unpinned, _, _ := strings.Cut(full, "@")
		if name != full && name != unpinned {
			continue
		}
		if strings.HasPrefix(c.Component, "pkg:") && !strings.HasPrefix(f.Component, strings.SplitN(c.Component, "/", 2)[0]+"/") {
			continue
		}
		file := f.File
		if strings.HasPrefix(f.Component, "pkg:golang/") {
			if _, archive, ok := strings.Cut(full, "/"); ok {
				file = strings.TrimPrefix(file, archive+"/")
			}
		}
		if c.File == f.File || c.File == file {
			matches = append(matches, strconv.Itoa(i+1))
		}
	}
	return strings.Join(matches, ",")
}
