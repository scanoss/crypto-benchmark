package agentscore

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

const (
	VerdictSupported   = "supported"
	VerdictIndirect    = "supported_indirect"
	VerdictUnsupported = "unsupported"
)

// AdjudicationFile and JudgeMetaFile live in the run set directory.
const (
	AdjudicationFile = "adjudication.tsv"
	JudgeMetaFile    = "judge.json"
)

var adjudicationHeader = []string{"entry", "question", "file", "start", "end", "algorithm", "verdict", "reason"}

// claimKey identifies a distinct claim of an entry and question: file,
// lines and algorithm, whichever run and arm made it.
type claimKey struct {
	Entry, Question, File string
	Start, End            int
	Algorithm             string // lowercased, trimmed
}

func keyOf(entry, question string, c suitee.Claim) claimKey {
	return claimKey{entry, question, c.File, c.Start, c.End, strings.ToLower(strings.TrimSpace(c.Algorithm))}
}

func (k claimKey) String() string {
	return strings.Join([]string{k.Entry, k.Question, k.File, strconv.Itoa(k.Start), strconv.Itoa(k.End), k.Algorithm}, "\t")
}

func cmpKey(a, b claimKey) int {
	for _, c := range []int{
		strings.Compare(a.Entry, b.Entry), strings.Compare(a.Question, b.Question), strings.Compare(a.File, b.File),
		a.Start - b.Start, a.End - b.End, strings.Compare(a.Algorithm, b.Algorithm),
	} {
		if c != 0 {
			return c
		}
	}
	return 0
}

type Row struct {
	Entry, Question, File string
	Start, End            int
	Algorithm             string
	Verdict               string
	Reason                string
}

func (r Row) key() claimKey {
	return claimKey{r.Entry, r.Question, r.File, r.Start, r.End, strings.ToLower(strings.TrimSpace(r.Algorithm))}
}

// Supported reports a verdict that counts as supported in the headline figure.
func (r Row) Supported() bool { return r.Verdict == VerdictSupported || r.Verdict == VerdictIndirect }

// Table is adjudication.tsv. The zero Table is empty and usable.
type Table struct{ rows map[claimKey]Row }

// Lookup finds the verdict on a claim of an entry and question.
func (t Table) Lookup(entry, question string, c suitee.Claim) (Row, bool) {
	r, ok := t.rows[keyOf(entry, question, c)]
	return r, ok
}

// Set stores a row, replacing one with the same key.
func (t *Table) Set(r Row) {
	if t.rows == nil {
		t.rows = map[claimKey]Row{}
	}
	r.Algorithm = strings.TrimSpace(r.Algorithm)
	r.Reason = oneLine(r.Reason)
	t.rows[r.key()] = r
}

func (t Table) Len() int { return len(t.rows) }

// Rows returns the rows in the order the file keeps them.
func (t Table) Rows() []Row {
	out := make([]Row, 0, len(t.rows))
	for _, r := range t.rows {
		out = append(out, r)
	}
	slices.SortStableFunc(out, func(a, b Row) int { return cmpKey(a.key(), b.key()) })
	return out
}

func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// ReadTable reads adjudication.tsv. A missing file is an empty table.
func ReadTable(path string) (Table, error) {
	var t Table
	rows, err := readTSV(path, adjudicationHeader)
	if err != nil {
		return t, err
	}
	for i, f := range rows {
		start, e1 := strconv.Atoi(f[3])
		end, e2 := strconv.Atoi(f[4])
		if e1 != nil || e2 != nil {
			return Table{}, fmt.Errorf("%s: row %d: lines are not numbers", path, i+2)
		}
		t.Set(Row{f[0], f[1], f[2], start, end, f[5], f[6], f[7]})
	}
	return t, nil
}

// Write writes the table sorted, with one header row.
func (t Table) Write(path string) error {
	var rows [][]string
	for _, r := range t.Rows() {
		rows = append(rows, []string{r.Entry, r.Question, r.File, strconv.Itoa(r.Start), strconv.Itoa(r.End), r.Algorithm, r.Verdict, r.Reason})
	}
	return writeTSV(path, adjudicationHeader, rows)
}

// readTSV reads a tab-separated file with the given header and returns the
// data rows, each padded to the header's width. A missing file has none.
func readTSV(path string, header []string) ([][]string, error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	var rows [][]string
	for n := 0; sc.Scan(); n++ {
		line := strings.TrimRight(sc.Text(), "\r")
		if n == 0 {
			if line != strings.Join(header, "\t") {
				return nil, fmt.Errorf("%s: header is %q, want %q", path, line, strings.Join(header, "\t"))
			}
			continue
		}
		if line == "" {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) > len(header) {
			return nil, fmt.Errorf("%s: row %d has %d columns, want %d", path, n+1, len(fields), len(header))
		}
		for len(fields) < len(header) {
			fields = append(fields, "")
		}
		rows = append(rows, fields)
	}
	return rows, sc.Err()
}

func writeTSV(path string, header []string, rows [][]string) error {
	var b strings.Builder
	b.WriteString(strings.Join(header, "\t") + "\n")
	for _, r := range rows {
		for i := range r {
			r[i] = strings.NewReplacer("\t", " ", "\n", " ", "\r", " ").Replace(r[i])
		}
		b.WriteString(strings.Join(r, "\t") + "\n")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

type GroupClaim struct {
	Start, End int
	Algorithm  string
	What       string
	// Sample marks a claim drawn for the ground-truth agreement sample. It is
	// never shown to the adjudicator.
	Sample bool
}

// Group is the claims about one file of one entry and question: one prompt.
type Group struct {
	Entry, Question, File string
	Claims                []GroupClaim
}

// Pending collects the pending claims of scored runs, deduplicated by key
// and grouped by entry, question and file.
func Pending(results []RunResult) []Group {
	seen := map[claimKey]GroupClaim{}
	for _, res := range results {
		for _, sc := range res.Score.Scored {
			if sc.Outcome != PendingOutcome {
				continue
			}
			k := keyOf(res.Run.Record.Entry, res.Run.Record.Question, sc.Claim)
			if _, dup := seen[k]; !dup {
				seen[k] = GroupClaim{Start: sc.Claim.Start, End: sc.Claim.End, Algorithm: sc.Claim.Algorithm, What: sc.Claim.What}
			}
		}
	}
	return groupClaims(seen)
}

func groupClaims(claims map[claimKey]GroupClaim) []Group {
	keys := make([]claimKey, 0, len(claims))
	for k := range claims {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, cmpKey)
	var groups []Group
	for _, k := range keys {
		if n := len(groups); n == 0 || groups[n-1].Entry != k.Entry || groups[n-1].Question != k.Question || groups[n-1].File != k.File {
			groups = append(groups, Group{Entry: k.Entry, Question: k.Question, File: k.File})
		}
		g := &groups[len(groups)-1]
		g.Claims = append(g.Claims, claims[k])
	}
	return groups
}

// Adjudicator runs one adjudicating agent session with read-only access to
// workdir and returns its final message.
type Adjudicator func(ctx context.Context, workdir, system, prompt string) (string, error)

// JudgeSystemPrompt is the fixed system prompt of the adjudicator.
const JudgeSystemPrompt = `You review claims about the cryptography of one software project. You can read the project's files and nothing else. Judge each claim from the code you read, never from the claim's own wording, and never report a use you have not seen in a file.`

const judgePromptTemplate = `A reviewer was asked this question about the project in your working directory:

QUESTION
%s

DEFINITION OF A USE
%s

DEFINITION OF AN ASSET
%s

Below are claims about the file %s. Each gives the lines of the call, the algorithm and what the use is. Read the file, and the project functions it calls where a claim needs it.

CLAIMS
%s

Decide each claim with these rules.
- supported: on the claimed lines, or within %d lines of them, the code performs a use that belongs in the answer to the question, directly: the call itself, in this file, is the use.
- supported_indirect: the claimed lines hold a direct call to a project function whose body performs the use. Follow one hop only: the function the claimed lines call, not its callees and not its callers.
- unsupported: anything else, including a claim on an import, a type, a constant, a comment or a configuration value.
Also check that the claimed algorithm is the one the use employs, the same family of algorithm (RSA and RSA-OAEP, SHA-1 and HMAC-SHA1, ECDH and X25519); when it is not, the claim is unsupported. What the claim says the use is (signature, key-generation, ...) is a description and not a test: a claim that names the right algorithm on lines that use it is supported, whichever operation the lines perform.

End your message with one fenced json block in this shape, with one entry per claim and nothing after it:

` + "```json\n" + `{"verdicts": [{"n": 1, "verdict": "supported", "reason": "one sentence"}]}` + "\n```"

// JudgeInput carries what a prompt holds besides the claims.
type JudgeInput struct {
	// Question returns the full prompt of a question.
	Question func(id string) string
	// UseDefinition is the system prompt's "What a use is" paragraph.
	UseDefinition string
	// AssetDefinition is the annotation guide's "What is an asset" section.
	AssetDefinition string
	// Workdir returns the checkout of an entry.
	Workdir func(entry string) string
}

// PromptSHA256 fingerprints every fixed text an adjudication session saw.
func (in JudgeInput) PromptSHA256() string {
	h := sha256.New()
	for _, s := range []string{JudgeSystemPrompt, judgePromptTemplate, in.UseDefinition, in.AssetDefinition} {
		fmt.Fprintf(h, "%d:%s", len(s), s)
	}
	return hex.EncodeToString(h.Sum(nil))
}

func (in JudgeInput) prompt(g Group) string {
	var claims strings.Builder
	for i, c := range g.Claims {
		lines := strconv.Itoa(c.Start)
		if c.End != c.Start {
			lines += "-" + strconv.Itoa(c.End)
		}
		fmt.Fprintf(&claims, "%d. lines %s, algorithm %q, what: %s\n", i+1, lines, c.Algorithm, oneLine(c.What))
	}
	return fmt.Sprintf(judgePromptTemplate, in.Question(g.Question), in.UseDefinition, in.AssetDefinition, g.File, strings.TrimRight(claims.String(), "\n"), suitee.NearLines)
}

// Verdict is the adjudicator's decision on one claim of a group.
type Verdict struct {
	Group  Group
	Claim  GroupClaim
	Result string // one of the Verdict constants
	Reason string
}

// JudgeResult holds what Judge decided and the groups it could not.
type JudgeResult struct {
	Verdicts []Verdict
	Failed   []Group
}

// Judge asks the adjudicator about every group, parallel at a time. A group
// whose reply does not parse, or lacks a claim, is asked once more and then
// left in Failed.
func Judge(ctx context.Context, groups []Group, adj Adjudicator, parallel int, in JudgeInput) JudgeResult {
	parallel = max(parallel, 1)
	type outcome struct {
		verdicts []Verdict
		ok       bool
	}
	outs := make([]outcome, len(groups))
	sem := make(chan struct{}, parallel)
	var wg sync.WaitGroup
	for i, g := range groups {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			for attempt := 0; attempt < 2 && ctx.Err() == nil; attempt++ {
				reply, err := adj(ctx, in.Workdir(g.Entry), JudgeSystemPrompt, in.prompt(g))
				if err != nil {
					continue
				}
				if vs, ok := parseVerdicts(reply, g); ok {
					outs[i] = outcome{vs, true}
					return
				}
			}
		}()
	}
	wg.Wait()
	var res JudgeResult
	for i, o := range outs {
		if o.ok {
			res.Verdicts = append(res.Verdicts, o.verdicts...)
		} else {
			res.Failed = append(res.Failed, groups[i])
		}
	}
	return res
}

// parseVerdicts reads the reply of one group. It is not ok when the reply
// holds no verdicts block or lacks a claim of the group.
func parseVerdicts(reply string, g Group) ([]Verdict, bool) {
	var items []json.RawMessage
	found := false
	blocks := fencedBlocks(reply)
	for i := len(blocks) - 1; i >= 0 && !found; i-- {
		items, found = decodeObject(blocks[i], "verdicts", identity)
	}
	objs := topLevelObjects(reply)
	for i := len(objs) - 1; i >= 0 && !found; i-- {
		items, found = decodeObject(objs[i], "verdicts", identity)
	}
	if !found {
		return nil, false
	}
	byN := map[int]Verdict{}
	for _, raw := range items {
		var m map[string]json.RawMessage
		if json.Unmarshal(raw, &m) != nil {
			continue
		}
		n, ok := intOf(m["n"])
		if !ok || n < 1 || n > len(g.Claims) {
			continue
		}
		v, ok := verdictOf(m)
		if !ok {
			continue
		}
		byN[n] = Verdict{Group: g, Claim: g.Claims[n-1], Result: v, Reason: oneLine(textField(m["reason"]))}
	}
	if len(byN) != len(g.Claims) {
		return nil, false
	}
	out := make([]Verdict, 0, len(byN))
	for n := 1; n <= len(g.Claims); n++ {
		out = append(out, byN[n])
	}
	return out, true
}

func identity(x []json.RawMessage) []json.RawMessage { return x }

// verdictOf reads "verdict": a string, or "supported": a boolean.
func verdictOf(m map[string]json.RawMessage) (string, bool) {
	if v := strings.ToLower(strings.TrimSpace(textField(m["verdict"]))); v != "" {
		v = strings.NewReplacer("-", "_", " ", "_").Replace(v)
		switch v {
		case VerdictSupported, VerdictIndirect, VerdictUnsupported:
			return v, true
		}
		return "", false
	}
	var b bool
	if json.Unmarshal(m["supported"], &b) == nil {
		if b {
			return VerdictSupported, true
		}
		return VerdictUnsupported, true
	}
	return "", false
}

// Section returns the body of the markdown section with the given heading
// (without its "## "), up to the next heading of the same or a higher level.
func Section(markdown, heading string) (string, bool) {
	lines := strings.Split(markdown, "\n")
	for i, l := range lines {
		if !strings.HasPrefix(l, "## ") || strings.TrimSpace(l[3:]) != heading {
			continue
		}
		end := len(lines)
		for j := i + 1; j < len(lines); j++ {
			if strings.HasPrefix(lines[j], "## ") {
				end = j
				break
			}
		}
		return strings.TrimSpace(strings.Join(lines[i+1:end], "\n")), true
	}
	return "", false
}

// UseDefinition extracts the "What a use is." paragraph of a system prompt.
func UseDefinition(system string) (string, bool) {
	for _, para := range strings.Split(system, "\n\n") {
		if p := strings.TrimSpace(para); strings.HasPrefix(p, "What a use is.") {
			return p, true
		}
	}
	return "", false
}
