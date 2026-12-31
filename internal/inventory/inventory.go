// Package inventory normalizes one crypto-finder scan (interim report plus
// call graph export) into the inventory file that the Suite E agent arms
// read, and serves it over the Model Context Protocol (see mcp.go).
//
// The interim report's rule ids, rule messages and ruleset name belong to a
// private ruleset. Build never copies them: the decoding structs below do
// not declare those fields.
package inventory

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/scanoss/crypto-benchmark/internal/check"
)

// SchemaVersion is the version of File.
const SchemaVersion = "1"

const (
	maxMatchBytes = 300
	maxChainLen   = 12

	OriginProject    = "project"
	OriginDependency = "dependency"
)

// File is the normalized inventory of one entry: what the inventory tool serves.
type File struct {
	Coverage      *DependencyCoverage `json:"dependency_coverage,omitempty"`
	SchemaVersion string              `json:"schema_version"`
	Entry         string              `json:"entry"`
	Tool          Tool                `json:"tool"`
	Findings      []Finding           `json:"findings"`
}

// Tool identifies the scanner and the ruleset version that made the inventory.
type Tool struct {
	Name            string `json:"name"`
	Version         string `json:"version"`
	RulesetVersion  string `json:"ruleset_version,omitempty"`
	RulesetChecksum string `json:"ruleset_checksum,omitempty"`
}

type Finding struct {
	ID             int      `json:"id"`
	File           string   `json:"file"`
	StartLine      int      `json:"start_line"`
	EndLine        int      `json:"end_line"`
	AssetType      string   `json:"asset_type"`
	Primitive      string   `json:"primitive,omitempty"`
	Algorithm      string   `json:"algorithm,omitempty"`
	Family         string   `json:"family,omitempty"`
	Mode           string   `json:"mode,omitempty"`
	Padding        string   `json:"padding,omitempty"`
	Hash           string   `json:"hash,omitempty"`
	ParameterSet   string   `json:"parameter_set,omitempty"`
	MaterialType   string   `json:"material_type,omitempty"`
	Operation      string   `json:"operation,omitempty"`
	Library        string   `json:"library,omitempty"`
	API            string   `json:"api,omitempty"`
	Match          string   `json:"match,omitempty"`
	Origin         string   `json:"origin"`
	Component      string   `json:"component,omitempty"`
	PQCStatus      string   `json:"pqc_status,omitempty"`
	Reachability   string   `json:"reachability"`
	DependencyPath []string `json:"dependency_path,omitempty"`
	CallChain      []string `json:"call_chain,omitempty"`
	// Route replaces CallChain in a file built with routes.
	Route     []Step `json:"route,omitempty"`
	EntryKind string `json:"entry_kind,omitempty"`
}

// Step is one function of the first call chain, from the first one the export
// names to the one that holds the finding.
type Step struct {
	Function string `json:"function"`
	// File and Line are the function's declaration. Component is empty in the
	// application's own code.
	File      string `json:"file,omitempty"`
	Line      int    `json:"line,omitempty"`
	Component string `json:"component,omitempty"`
	// CalledAt is the line of the call in the previous step's file. It is zero
	// on the first step and where the export has no line, as for an import.
	CalledAt int `json:"called_at,omitempty"`
	// Conditions are what this function checks before the call to the next
	// step, or before the cryptographic call on the last one. Empty means the
	// source has none. Absent means the export did not record them.
	Conditions []Condition `json:"conditions,omitzero"`
}

// Condition is one condition as the source writes it.
type Condition struct {
	Kind       string `json:"kind"` // if, else, case, default or after_exit
	Expression string `json:"expression,omitempty"`
	Subject    string `json:"subject,omitempty"`
	Negated    bool   `json:"negated,omitempty"`
	Line       int    `json:"line"`
}

// The decoding structs are lenient (unknown fields allowed) and declare only
// what the inventory reads.
type interimReport struct {
	Tool struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	} `json:"tool"`
	Rules struct {
		Version        string `json:"version"`
		ChecksumSHA256 string `json:"checksum_sha256"`
	} `json:"rules"`
	Findings []struct {
		FilePath string `json:"file_path"`
		Assets   []struct {
			StartLine      int               `json:"start_line"`
			EndLine        int               `json:"end_line"`
			Match          string            `json:"match"`
			Metadata       map[string]string `json:"metadata"`
			FindingID      string            `json:"finding_id"`
			OccurrenceKey  string            `json:"occurrence_key"`
			Source         string            `json:"source"`
			DependencyInfo *struct {
				PURL string `json:"purl"`
			} `json:"dependency_info"`
			PQC *struct {
				Status string `json:"status"`
			} `json:"pqc"`
		} `json:"cryptographic_assets"`
	} `json:"findings"`
}

type callgraph struct {
	FindingGraphs []findingGraph `json:"finding_graphs"`
	Functions     []struct {
		FunctionName   string `json:"function_name"`
		FilePath       string `json:"file_path"`
		StartLine      int    `json:"start_line"`
		DependencyInfo *struct {
			PURL string `json:"purl"`
		} `json:"dependency_info"`
	} `json:"functions"`
}

type findingGraph struct {
	FindingID     string `json:"finding_id"`
	OccurrenceKey string `json:"occurrence_key"`
	Reachability  string `json:"reachability"`
	Dependency    *struct {
		Path []struct {
			PURL    string `json:"purl"`
			Module  string `json:"module"`
			Version string `json:"version"`
		} `json:"path"`
	} `json:"dependency"`
	CallChains [][]chainStep `json:"call_chains"`
	// CallChainIndexes names the function of every step, the first included.
	// A step alone names only the function a recorded call enters.
	CallChainIndexes [][]int `json:"call_chain_indexes"`
}

type chainStep struct {
	RootKind  string `json:"root_kind"`
	EntryCall *struct {
		FunctionName string `json:"function_name"`
		Line         int    `json:"line"`
	} `json:"entry_call"`
	CryptoCall *struct {
		FunctionName string `json:"function_name"`
	} `json:"crypto_call"`
	Conditions []Condition `json:"conditions"`
}

type graphKey struct{ findingID, occurrenceKey string }

var hex64 = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)

// Build normalizes an interim report and, when callgraphJSON is not empty,
// its call graph export. Without a call graph every finding is "unknown".
//
// CallChain keeps the form of the first published inventories: it leaves out
// the function a chain starts at, and every step without a recorded call.
// BuildWithRoutes keeps them.
func Build(entry string, interimJSON, callgraphJSON []byte) (File, error) {
	return normalize(entry, interimJSON, callgraphJSON, false)
}

// BuildWithRoutes is Build with Finding.Route in place of Finding.CallChain.
func BuildWithRoutes(entry string, interimJSON, callgraphJSON []byte) (File, error) {
	return normalize(entry, interimJSON, callgraphJSON, true)
}

func normalize(entry string, interimJSON, callgraphJSON []byte, routes bool) (File, error) {
	var rep interimReport
	if err := json.Unmarshal(interimJSON, &rep); err != nil {
		return File{}, fmt.Errorf("inventory: interim report: %w", err)
	}
	if rep.Tool.Name != "crypto-finder" {
		return File{}, fmt.Errorf("inventory: interim report tool.name is %q, want %q", rep.Tool.Name, "crypto-finder")
	}
	graphs := map[graphKey]findingGraph{}
	var cg callgraph
	if len(callgraphJSON) > 0 {
		if err := json.Unmarshal(callgraphJSON, &cg); err != nil {
			return File{}, fmt.Errorf("inventory: call graph: %w", err)
		}
		for _, g := range cg.FindingGraphs {
			k := graphKey{g.FindingID, g.OccurrenceKey}
			if _, dup := graphs[k]; !dup {
				graphs[k] = g
			}
		}
	}

	checksum := rep.Rules.ChecksumSHA256
	if hex64.MatchString(checksum) {
		checksum = "sha256:" + strings.ToLower(checksum)
	}
	f := File{
		SchemaVersion: SchemaVersion,
		Entry:         entry,
		Tool:          Tool{Name: rep.Tool.Name, Version: rep.Tool.Version, RulesetVersion: rep.Rules.Version, RulesetChecksum: checksum},
		Findings:      []Finding{},
	}
	for _, rf := range rep.Findings {
		for _, a := range rf.Assets {
			md := a.Metadata
			get := func(k string) string { return strings.TrimSpace(md[k]) }
			fd := Finding{
				File:         strings.TrimPrefix(strings.ReplaceAll(rf.FilePath, `\`, "/"), "./"),
				StartLine:    a.StartLine,
				EndLine:      max(a.StartLine, a.EndLine),
				AssetType:    strings.ToLower(get("assetType")),
				Primitive:    strings.ToLower(get("algorithmPrimitive")),
				Algorithm:    first(get("algorithmName"), get("algorithmFamily")),
				Family:       get("algorithmFamily"),
				Mode:         get("algorithmMode"),
				Padding:      get("algorithmPadding"),
				Hash:         first(get("algorithmHashFunction"), get("hashAlgorithm")),
				ParameterSet: first(get("algorithmParameterSetIdentifier"), get("curve")),
				MaterialType: get("materialType"),
				Operation:    first(get("operation"), get("cryptoFunction")),
				Library:      get("library"),
				API:          get("api"),
				Match:        capBytes(strings.TrimSpace(a.Match), maxMatchBytes),
				Reachability: "unknown",
			}
			switch a.Source {
			case "", "direct":
				fd.Origin = OriginProject
			case "dependency":
				if a.DependencyInfo == nil || a.DependencyInfo.PURL == "" {
					return File{}, fmt.Errorf("inventory: dependency finding in %s:%d has no dependency_info.purl", rf.FilePath, a.StartLine)
				}
				fd.Origin = OriginDependency
				fd.Component = a.DependencyInfo.PURL
			default:
				return File{}, fmt.Errorf("inventory: finding in %s:%d has source %q, want direct or dependency", rf.FilePath, a.StartLine, a.Source)
			}
			if a.PQC != nil {
				fd.PQCStatus = a.PQC.Status
			}
			if g, ok := graphs[graphKey{a.FindingID, a.OccurrenceKey}]; ok {
				applyGraph(&fd, g)
				if routes {
					route, err := cg.route(g)
					if err != nil {
						return File{}, fmt.Errorf("inventory: finding in %s:%d: %w", rf.FilePath, a.StartLine, err)
					}
					fd.CallChain, fd.Route = nil, route
				}
			}
			f.Findings = append(f.Findings, fd)
		}
	}
	sortFindings(f.Findings)
	for i := range f.Findings {
		f.Findings[i].ID = i + 1
	}
	return f, nil
}

func applyGraph(fd *Finding, g findingGraph) {
	switch g.Reachability {
	case "reachable", "unreachable":
		fd.Reachability = g.Reachability
	}
	if g.Dependency != nil {
		for _, p := range g.Dependency.Path {
			switch {
			case p.PURL != "":
				fd.DependencyPath = append(fd.DependencyPath, p.PURL)
			case p.Module != "":
				fd.DependencyPath = append(fd.DependencyPath, strings.TrimSuffix(p.Module+"@"+p.Version, "@"))
			}
		}
	}
	if len(g.CallChains) == 0 {
		return
	}
	for _, s := range g.CallChains[0] {
		if fd.EntryKind == "" {
			fd.EntryKind = s.RootKind
		}
		if s.EntryCall != nil {
			fd.CallChain = appendName(fd.CallChain, s.EntryCall.FunctionName)
		}
		if s.CryptoCall != nil {
			fd.CallChain = appendName(fd.CallChain, s.CryptoCall.FunctionName)
		}
	}
	if len(fd.CallChain) > maxChainLen {
		fd.CallChain = fd.CallChain[:maxChainLen]
	}
}

// route is g's first call chain with every function the export names.
func (cg *callgraph) route(g findingGraph) ([]Step, error) {
	if len(g.CallChains) == 0 || len(g.CallChainIndexes) == 0 {
		return nil, nil
	}
	chain, indexes := g.CallChains[0], g.CallChainIndexes[0]
	if len(chain) != len(indexes) {
		return nil, fmt.Errorf("call chain has %d steps and %d indexes", len(chain), len(indexes))
	}
	steps := make([]Step, 0, len(chain))
	for i, index := range indexes {
		if index < 0 || index >= len(cg.Functions) {
			return nil, fmt.Errorf("call chain index %d is outside the %d functions", index, len(cg.Functions))
		}
		fn := cg.Functions[index]
		s := Step{Function: fn.FunctionName, File: fn.FilePath, Line: fn.StartLine, Conditions: chain[i].Conditions}
		if fn.DependencyInfo != nil {
			s.Component = fn.DependencyInfo.PURL
		}
		if i > 0 && chain[i].EntryCall != nil {
			s.CalledAt = chain[i].EntryCall.Line
		}
		steps = append(steps, s)
	}
	return steps, nil
}

func appendName(chain []string, name string) []string {
	if name == "" || (len(chain) > 0 && chain[len(chain)-1] == name) {
		return chain
	}
	return append(chain, name)
}

func first(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// capBytes cuts s to at most n bytes without splitting a UTF-8 sequence.
func capBytes(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

func sortFindings(fs []Finding) {
	rank := func(o string) int {
		if o == OriginProject {
			return 0
		}
		return 1
	}
	sort.SliceStable(fs, func(i, j int) bool {
		a, b := fs[i], fs[j]
		if ra, rb := rank(a.Origin), rank(b.Origin); ra != rb {
			return ra < rb
		}
		if a.Component != b.Component {
			return a.Component < b.Component
		}
		if a.File != b.File {
			return a.File < b.File
		}
		if a.StartLine != b.StartLine {
			return a.StartLine < b.StartLine
		}
		if a.EndLine != b.EndLine {
			return a.EndLine < b.EndLine
		}
		if a.AssetType != b.AssetType {
			return a.AssetType < b.AssetType
		}
		return a.Algorithm < b.Algorithm
	})
}

// Marshal returns the indented, newline-terminated JSON of f.
func Marshal(f File) ([]byte, error) {
	if f.Findings == nil {
		f.Findings = []Finding{}
	}
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// Parse reads an inventory file strictly: an unknown field is an error.
func Parse(data []byte) (File, error) {
	var f File
	if err := check.DecodeStrictJSON(data, &f); err != nil {
		return File{}, fmt.Errorf("inventory: %w", err)
	}
	if f.SchemaVersion != SchemaVersion {
		return File{}, fmt.Errorf("inventory: schema_version %q, want %q", f.SchemaVersion, SchemaVersion)
	}
	if f.Coverage != nil {
		if err := f.Coverage.validate(); err != nil {
			return File{}, err
		}
	}
	return f, nil
}

// Query filters findings; every non-empty field must match.
type Query struct {
	Algorithm    string `json:"algorithm"`
	File         string `json:"file"`
	Primitive    string `json:"primitive"`
	AssetType    string `json:"asset_type"`
	Origin       string `json:"origin"`
	Component    string `json:"component"`
	Reachability string `json:"reachability"`
	PQCStatus    string `json:"pqc_status"`
	Limit        int    `json:"limit"`
	Offset       int    `json:"offset"`
}

const (
	defaultLimit = 50
	maxLimit     = 200
)

var nameCleaner = strings.NewReplacer("-", "", "_", "", " ", "")

func normName(s string) string { return nameCleaner.Replace(strings.ToLower(s)) }

// Select returns the page of findings matching q and the number of matches
// before paging.
func (f File) Select(q Query) (matches []Finding, total int) {
	return f.selectPage(q, "")
}

func (f File) selectPage(q Query, prefix string) (matches []Finding, total int) {
	limit := q.Limit
	if limit <= 0 {
		limit = defaultLimit
	}
	limit = min(limit, maxLimit)
	offset := max(q.Offset, 0)
	algo := normName(q.Algorithm)
	matches = []Finding{}
	for _, fd := range f.Findings {
		if prefix != "" && (fd.Origin != OriginDependency || !strings.HasPrefix(fd.Component, prefix)) {
			continue
		}
		if algo != "" && !strings.Contains(normName(fd.Algorithm), algo) &&
			!strings.Contains(normName(fd.Family), algo) && !strings.Contains(normName(fd.Hash), algo) {
			continue
		}
		if q.File != "" && !strings.Contains(fd.File, q.File) {
			continue
		}
		if !eq(q.Primitive, fd.Primitive) || !eq(q.AssetType, fd.AssetType) || !eq(q.Origin, fd.Origin) ||
			!eq(q.Component, fd.Component) || !eq(q.Reachability, fd.Reachability) || !eq(q.PQCStatus, fd.PQCStatus) {
			continue
		}
		if total >= offset && len(matches) < limit {
			matches = append(matches, fd)
		}
		total++
	}
	return matches, total
}

func eq(want, got string) bool { return want == "" || strings.EqualFold(want, got) }

// Summary counts the findings along the dimensions a reader filters on.
type Summary struct {
	Findings     int            `json:"findings"`
	Files        int            `json:"files"`
	AssetTypes   map[string]int `json:"asset_types"`
	Primitives   map[string]int `json:"primitives"`
	Algorithms   map[string]int `json:"algorithms"`
	Origins      map[string]int `json:"origins"`
	Components   map[string]int `json:"components"`
	Reachability map[string]int `json:"reachability"`
	PQCStatus    map[string]int `json:"pqc_status"`
}

// Summary counts f's findings. A finding without a value for a dimension
// counts under "none".
func (f File) Summary() Summary {
	s := Summary{
		Findings:   len(f.Findings),
		AssetTypes: map[string]int{}, Primitives: map[string]int{}, Algorithms: map[string]int{},
		Origins: map[string]int{}, Components: map[string]int{}, Reachability: map[string]int{}, PQCStatus: map[string]int{},
	}
	files := map[[2]string]bool{}
	for _, fd := range f.Findings {
		files[[2]string{fd.Component, fd.File}] = true
		for m, v := range map[*map[string]int]string{
			&s.AssetTypes: fd.AssetType, &s.Primitives: fd.Primitive, &s.Algorithms: fd.Algorithm,
			&s.Origins: fd.Origin, &s.Components: fd.Component, &s.Reachability: fd.Reachability, &s.PQCStatus: fd.PQCStatus,
		} {
			if v == "" {
				v = "none"
			}
			(*m)[v]++
		}
	}
	s.Files = len(files)
	return s
}
