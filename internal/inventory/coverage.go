package inventory

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// DependencyCoverage describes the scan, never the answer key. Presence of
// this optional record opts an inventory into the follow-up tool contract.
type DependencyCoverage struct {
	Target     string   `json:"target"`
	State      string   `json:"state"`
	ScanExit   int      `json:"scan_exit"`
	OOMKills   *int     `json:"oom_kills,omitempty"`
	Reported   []string `json:"reported"`
	Unanswered *int     `json:"unanswered_all_ecosystems,omitempty"`
}

var packageTypes = map[string]string{
	"go": "golang", "java": "maven", "python": "pypi", "rust": "cargo",
	"node": "npm", "csharp": "nuget", "ruby": "gem",
}

func (c DependencyCoverage) validate() error {
	if packageTypes[c.Target] == "" {
		return fmt.Errorf("inventory: unknown target ecosystem %q", c.Target)
	}
	want := "reported"
	if c.ScanExit != 0 {
		want = "scan_failed"
	} else if !slices.Contains(c.Reported, c.Target) {
		want = "ecosystem_missing"
	}
	if c.State != want {
		return fmt.Errorf("inventory: inconsistent coverage state %q, want %q", c.State, want)
	}
	return nil
}

// The same caveat is visible before a query and in its results, including
// failed scans with no records and polyglot scans missing one ecosystem.
func (c DependencyCoverage) guidance() string {
	const source = "When source is available, first do an independent search across the dependency tree and trace uses from the requested entry point. Use the inventory as a second pass. Keep source-backed uses absent from it. Missing records and unknown reachability do not establish unreachability."
	switch c.State {
	case "scan_failed":
		return "The scan failed. Zero findings give no evidence about the project. " + source
	case "ecosystem_missing":
		return "The scan returned no dependency data for " + c.Target + ". Findings in other ecosystems cannot establish coverage for this target. " + source
	default:
		return "The scanner reported " + c.Target + " dependencies. It can miss packages, calls and paths. It can include components outside the active build. " + source
	}
}

// A search page is an index. Keep full matches, dependency paths and chains
// available by the original ID without sending them on every broad search.
func (f File) coverageSearch(raw json.RawMessage) map[string]any {
	var q struct {
		Query
		Ecosystem string `json:"ecosystem"`
	}
	if err := decodeArgs(raw, &q); err != nil {
		return textResult("bad arguments: "+err.Error(), true)
	}
	prefix := ""
	if q.Ecosystem != "" {
		kind, ok := packageTypes[strings.ToLower(q.Ecosystem)]
		if !ok {
			return textResult("bad arguments: unknown ecosystem "+q.Ecosystem, true)
		}
		prefix = "pkg:" + kind + "/"
	}
	hits, total := f.selectPage(q.Query, prefix)
	const pageBytes = 20 * 1024
	size := 0
	for i := range hits {
		hits[i].CallChain, hits[i].Route = nil, nil
		hits[i].DependencyPath = nil
		hits[i].Match = ""
		hits[i].API = ""
		hits[i].Library = ""
		b, err := json.Marshal(hits[i])
		if err != nil {
			return textResult(err.Error(), true)
		}
		size += len(b) + 1
		// Always advance, even if a single source path exceeds the budget.
		if i > 0 && size > pageBytes {
			hits = hits[:i]
			break
		}
	}
	offset := max(q.Offset, 0)
	result := map[string]any{"total": total, "offset": offset, "findings": hits}
	if len(hits) > 0 && offset+len(hits) < total {
		result["next_offset"] = offset + len(hits)
	}
	return f.withCoverage(result)
}

func (f File) withCoverage(result map[string]any) map[string]any {
	if c := f.Coverage; c != nil {
		result["dependency_coverage"] = c
		result["guidance"] = c.guidance()
	}
	return textResult(result, false)
}
