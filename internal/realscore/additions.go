package realscore

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/scanoss/crypto-benchmark/internal/agentscore"
	"github.com/scanoss/crypto-benchmark/internal/corpus"
	"github.com/scanoss/crypto-benchmark/internal/inventory"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

type candidate struct {
	ordinal int
	p       place
	claim   suitee.Claim
}

func validSpan(start, end int) bool {
	return start > 0 && end >= start && end-start < suitee.MaxClaimSpan
}

func requested(name string) bool {
	f := agentscore.Families(name)
	return f[agentscore.FamRSA] || f[agentscore.FamDSA] || f[agentscore.FamEC] || f[agentscore.FamCurve] || f[agentscore.FamMD5] || f[agentscore.FamSHA1]
}

// sourceLocation requires a pinned package and a path in that exact
// archive. Agent claims may be more loosely specified than additions.
func (s *sourceIndex) sourceLocation(f inventory.Finding) (place, string, bool) {
	prefix := map[corpus.Language]string{corpus.Go: "pkg:golang/", corpus.Java: "pkg:maven/", corpus.Python: "pkg:pypi/"}[s.Language]
	coord, ok := strings.CutPrefix(f.Component, prefix)
	if !ok || prefix == "" || !fs.ValidPath(f.File) {
		return place{}, "", false
	}
	name, version, pinned := strings.Cut(coord, "@")
	key := s.normal(name)
	dir := s.archives[key]
	_, actual, found := strings.Cut(dir, "@")
	if !pinned || version == "" || !found || version != actual {
		return place{}, "", false
	}
	module := s.modules[key]
	file := f.File
	if !s.holds(module, file) {
		file, ok = s.goArchiveFile(module, f.Component, file)
		if !ok {
			return place{}, "", false
		}
	}
	return place{module, file}, filepath.Join(dir, filepath.FromSlash(file)), true
}

func normalizeCRLF(text string) string { return strings.ReplaceAll(text, "\r\n", "\n") }

// Read each file once per consecutive group of records. A malformed span
// or non-regular file is ineligible. A source tree read error fails replay.
func (s *sourceIndex) sourceCandidates(findings []inventory.Finding) ([]candidate, error) {
	root, err := os.OpenRoot(s.deps)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	var candidates []candidate
	var last string
	var lines []string
	for i, f := range findings {
		if f.Origin != inventory.OriginDependency || f.AssetType != "algorithm" || !requested(f.Algorithm) ||
			(f.Reachability != reachable && f.Reachability != unreachable) || !validSpan(f.StartLine, f.EndLine) || !strings.Contains(f.Match, "(") {
			continue
		}
		p, path, ok := s.sourceLocation(f)
		if !ok {
			continue
		}
		if path != last {
			info, err := root.Lstat(path)
			if err != nil {
				return nil, err
			}
			if !info.Mode().IsRegular() {
				continue
			}
			data, err := root.ReadFile(path)
			if err != nil {
				return nil, err
			}
			lines = strings.Split(strings.TrimSuffix(normalizeCRLF(string(data)), "\n"), "\n")
			last = path
		}
		if f.EndLine > len(lines) || !strings.Contains(strings.Join(lines[f.StartLine-1:f.EndLine], "\n"), strings.TrimSpace(normalizeCRLF(f.Match))) {
			continue
		}
		c := suitee.Claim{Component: f.Component, File: p.file, Start: f.StartLine, End: f.EndLine, Algorithm: f.Algorithm, Verdict: f.Reachability}
		candidates = append(candidates, candidate{i + 1, p, c})
	}
	return candidates, nil
}

// Preserve the first claim at a location, even when a later one disagrees.
func (s *sourceIndex) supplement(claims []suitee.Claim, extra []candidate) ([]suitee.Claim, []int) {
	merged := slices.Clone(claims)
	seen := map[place][]span{}
	for _, c := range claims {
		if p, ok := s.locate(c); ok && validSpan(c.Start, c.End) {
			seen[p] = append(seen[p], span{c.Start, c.End})
		}
	}
	var ordinals []int
	for _, item := range extra {
		p, c := item.p, item.claim
		if slices.ContainsFunc(seen[p], func(x span) bool { return overlap(c, x.from, x.to) }) {
			continue
		}
		seen[p] = append(seen[p], span{c.Start, c.End})
		merged = append(merged, c)
		ordinals = append(ordinals, item.ordinal)
	}
	return merged, ordinals
}

// WriteAdditions replays a separate, deterministic pass over code-only
// answers. It never writes claims back to a run or changes its score.
func WriteAdditions(out io.Writer, dir string, entries map[string]*Entry, rs agentscore.RunSet) error {
	w := csv.NewWriter(out)
	w.Comma = '\t'
	if err := w.Write([]string{"entry", "repetition", "expected", "original_exact", "original_right", "original_supported", "original_claims", "merged_exact", "merged_right", "merged_supported", "merged_claims", "added", "added_ignored", "inventory_ordinals"}); err != nil {
		return err
	}
	cache := map[string][]candidate{}
	for _, r := range rs.Runs {
		k := r.Key()
		if k.Arm != "A" {
			continue
		}
		e := entries[k.Entry]
		if e == nil {
			return fmt.Errorf("realscore: missing key for %s", k.Entry)
		}
		if _, ok := cache[k.Entry]; !ok {
			inv, err := readInventory(dir, k.Entry)
			if err != nil {
				return err
			}
			cache[k.Entry], err = e.sourceCandidates(inv.Findings)
			if err != nil {
				return fmt.Errorf("realscore: verify inventory for %s: %w", k.Entry, err)
			}
		}
		claims, _ := agentscore.ParseAnswer(r.Answer)
		merged, ordinals := e.supplement(claims, cache[k.Entry])
		original, augmented := e.Score(claims), e.Score(merged)
		row := []string{k.Entry, strconv.Itoa(k.Repetition), strconv.Itoa(len(e.Items))}
		for _, score := range []Score{original, augmented} {
			n := Result{entry: e, Score: score}.counts(all)
			row = append(row, strconv.Itoa(n.exact), strconv.Itoa(n.exactRight), strconv.Itoa(score.Supported), strconv.Itoa(score.Claims))
		}
		positions := make([]string, len(ordinals))
		for i, ordinal := range ordinals {
			positions[i] = strconv.Itoa(ordinal)
		}
		list := "-"
		if len(positions) > 0 {
			list = strings.Join(positions, ",")
		}
		row = append(row, strconv.Itoa(len(ordinals)), strconv.Itoa(augmented.Ignored-original.Ignored), list)
		if err := w.Write(row); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}

// WriteProposals runs the same selection as the replay with no answer key.
// The scanner's verdict remains a proposal for a reviewer. Literal source
// verification checks the location and does not prove a path from an entry.
func WriteProposals(out io.Writer, lang corpus.Language, deps string, inv inventory.File, answer string) error {
	claims, ok := agentscore.ParseAnswer(answer)
	if !ok {
		return fmt.Errorf("agent-additions: expected an answer with a claims array")
	}
	s := newSourceIndex(lang)
	if err := s.indexFiles(deps); err != nil {
		return fmt.Errorf("agent-additions: index dependency sources: %w", err)
	}
	if len(s.archives) == 0 {
		return fmt.Errorf("agent-additions: no versioned dependency directories in %q", deps)
	}
	extra, err := s.sourceCandidates(inv.Findings)
	if err != nil {
		return fmt.Errorf("agent-additions: verify dependency sources: %w", err)
	}
	merged, ordinals := s.supplement(claims, extra)
	type proposal struct {
		Ordinal   int    `json:"inventory_ordinal"`
		Component string `json:"component"`
		File      string `json:"file"`
		Start     int    `json:"start_line"`
		End       int    `json:"end_line"`
		Algorithm string `json:"algorithm"`
		Verdict   string `json:"inventory_verdict"`
	}
	items := make([]proposal, len(ordinals))
	for i, c := range merged[len(claims):] {
		items[i] = proposal{ordinals[i], c.Component, c.File, c.Start, c.End, c.Algorithm, c.Verdict}
	}
	return json.NewEncoder(out).Encode(struct {
		Entry     string     `json:"entry"`
		Proposals []proposal `json:"proposals"`
		sourceReview
	}{inv.Entry, items, s.reviewSources(claims)})
}
