package agentscore

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/scanoss/crypto-benchmark/internal/check"
	"github.com/scanoss/crypto-benchmark/internal/corpus"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

// Run is one agent run read from a run set.
type Run struct {
	Record suitee.Record
	Answer string
}

func (r Run) Key() suitee.RunKey { return r.Record.RunKey }

// RunSet is the runs/ tree of one directory.
type RunSet struct {
	ID  string // the directory's name; it seeds the agreement samples
	Dir string
	// Runs are sorted by key.
	Runs []Run
	// Incomplete counts run directories without run.json, which are skipped.
	Incomplete int
}

func compareKeys(a, b suitee.RunKey) int {
	return cmpAll(
		strings.Compare(a.Track, b.Track), strings.Compare(a.Entry, b.Entry),
		strings.Compare(a.Question, b.Question), strings.Compare(a.Arm, b.Arm),
		a.Repetition-b.Repetition,
	)
}

func cmpAll(cs ...int) int {
	for _, c := range cs {
		if c != 0 {
			return c
		}
	}
	return 0
}

func subdirs(dir string) ([]string, error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range ents {
		if e.IsDir() {
			out = append(out, e.Name())
		}
	}
	return out, nil
}

// LoadRunSet reads runs/<track>/<entry>/<question>/<arm>/<n>/run.json and
// answer.md under dir. A run directory without run.json is incomplete.
func LoadRunSet(dir string) (RunSet, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return RunSet{}, err
	}
	rs := RunSet{ID: filepath.Base(abs), Dir: dir}
	var walk func(path string, depth int) error
	walk = func(path string, depth int) error {
		names, err := subdirs(path)
		if err != nil {
			if os.IsNotExist(err) && depth == 0 {
				return fmt.Errorf("agentscore: %s has no runs directory", dir)
			}
			return err
		}
		for _, n := range names {
			p := filepath.Join(path, n)
			if depth < 4 {
				if err := walk(p, depth+1); err != nil {
					return err
				}
				continue
			}
			run, ok, err := readRun(p)
			switch {
			case err != nil:
				return err
			case !ok:
				rs.Incomplete++
			default:
				rs.Runs = append(rs.Runs, run)
			}
		}
		return nil
	}
	if err := walk(filepath.Join(dir, "runs"), 0); err != nil {
		return RunSet{}, err
	}
	slices.SortFunc(rs.Runs, func(a, b Run) int { return compareKeys(a.Key(), b.Key()) })
	return rs, nil
}

func readRun(dir string) (Run, bool, error) {
	data, err := os.ReadFile(filepath.Join(dir, suitee.RecordFile))
	if os.IsNotExist(err) {
		return Run{}, false, nil
	}
	if err != nil {
		return Run{}, false, err
	}
	var rec suitee.Record
	if err := json.Unmarshal(data, &rec); err != nil {
		return Run{}, false, fmt.Errorf("agentscore: %s: %w", filepath.Join(dir, suitee.RecordFile), err)
	}
	if want := filepath.ToSlash(dir); !strings.HasSuffix(want, rec.RunKey.Dir()) {
		return Run{}, false, fmt.Errorf("agentscore: %s holds the record of %s", dir, rec.RunKey.Dir())
	}
	answer, err := os.ReadFile(filepath.Join(dir, suitee.AnswerFile))
	if err != nil && !os.IsNotExist(err) {
		return Run{}, false, err
	}
	return Run{Record: rec, Answer: string(answer)}, true, nil
}

type RunResult struct {
	Run   Run
	Score RunScore
}

// Env holds what scoring reads besides the run set: ground truth, labels,
// the manifest, the checkouts and the adjudication table.
type Env struct {
	Root      string // the benchmark repository
	Protocol  suitee.Protocol
	Manifest  corpus.Manifest
	CorpusDir string // checkouts of the repo track, CorpusDir/<entry>
	Table     Table

	keys      map[string]Key
	filesKeys map[string]Key
	filesGT   map[string][]string
	comps     map[string][]string
	lines     map[string]lineInfo
}

type lineInfo struct {
	n      int
	exists bool
}

// NewEnv loads the protocol and manifest under root.
func NewEnv(root, corpusDir string, r *check.Report) *Env {
	return NewEnvFrom(root, corpusDir, suitee.Load(root, r), corpus.Load(root, "", r))
}

// NewEnvFrom builds an Env from a protocol and a manifest already loaded.
func NewEnvFrom(root, corpusDir string, p suitee.Protocol, m corpus.Manifest) *Env {
	return &Env{
		Root: root, Protocol: p, Manifest: m, CorpusDir: corpusDir,
		keys: map[string]Key{}, filesKeys: map[string]Key{}, filesGT: map[string][]string{},
		comps: map[string][]string{}, lines: map[string]lineInfo{},
	}
}

// Key returns the key of one entry and question, building it once.
func (e *Env) Key(track, entry, question string) (Key, error) {
	id := track + "/" + entry + "/" + question
	if k, ok := e.keys[id]; ok {
		return k, nil
	}
	var r check.Report
	k, err := LoadKey(e.Root, track, entry, question, &r)
	if err != nil {
		return Key{}, err
	}
	e.keys[id] = k
	if track == suitee.TrackDeps {
		if gt, err := LoadGroundTruth(e.Root, track, entry); err == nil {
			e.comps[entry] = gt.Scope.Components
		}
	}
	return k, nil
}

// filesView returns the files-scope key of an entry and question and the
// files that ground truth covers.
func (e *Env) filesView(entry, question string) (Key, []string, error) {
	id := entry + "/" + question
	if k, ok := e.filesKeys[id]; ok {
		return k, e.filesGT[entry], nil
	}
	gt, err := LoadFilesGroundTruth(e.Root, entry)
	if err != nil {
		return Key{}, nil, err
	}
	k, err := BuildKey(suitee.TrackRepo, question, gt, Labels{})
	if err != nil {
		return Key{}, nil, err
	}
	e.filesKeys[id], e.filesGT[entry] = k, gt.Scope.Files
	return k, gt.Scope.Files, nil
}

func (e *Env) fileLines(entry string) func(string) (int, bool) {
	return func(path string) (int, bool) {
		id := entry + "/" + path
		if li, ok := e.lines[id]; ok {
			return li.n, li.exists
		}
		li := lineInfo{}
		if filepath.IsLocal(path) {
			if data, err := os.ReadFile(filepath.Join(e.CorpusDir, entry, filepath.FromSlash(path))); err == nil {
				li = lineInfo{n: countLines(data), exists: true}
			}
		}
		e.lines[id] = li
		return li.n, li.exists
	}
}

// countLines counts the lines of a file; a last line without a newline counts.
func countLines(data []byte) int {
	n := bytes.Count(data, []byte("\n"))
	if len(data) > 0 && data[len(data)-1] != '\n' {
		n++
	}
	return n
}

// Score scores one run against the key of its entry and question.
func (e *Env) Score(run Run) (RunResult, error) {
	k := run.Key()
	key, err := e.Key(k.Track, k.Entry, k.Question)
	if err != nil {
		return RunResult{}, fmt.Errorf("agentscore: %s: key: %w", k.Dir(), err)
	}
	claims, ok := ParseAnswer(run.Answer)
	in := RunInput{
		Track: k.Track, Key: key, Claims: claims, AnswerBlock: ok,
		Components: e.comps[k.Entry], Adjudication: e.Table,
	}
	if k.Track == suitee.TrackRepo {
		entry, found := e.Manifest.Lookup(k.Entry)
		if !found {
			return RunResult{}, fmt.Errorf("agentscore: %s: %q is not a manifest entry", k.Dir(), k.Entry)
		}
		in.Language = entry.Language
		if e.CorpusDir != "" {
			in.FileLines = e.fileLines(k.Entry)
		}
		fk, files, err := e.filesView(k.Entry, k.Question)
		if err != nil {
			return RunResult{}, fmt.Errorf("agentscore: %s: files-scope key: %w", k.Dir(), err)
		}
		in.FilesKey, in.FilesScope = fk, files
	}
	return RunResult{Run: run, Score: ScoreRun(in)}, nil
}

// ScoreAll scores every run of a run set.
func (e *Env) ScoreAll(rs RunSet) ([]RunResult, error) {
	out := make([]RunResult, 0, len(rs.Runs))
	for _, run := range rs.Runs {
		res, err := e.Score(run)
		if err != nil {
			return nil, err
		}
		out = append(out, res)
	}
	return out, nil
}

// TokensTotal sums every token kind over the models of a record.
func TokensTotal(rec suitee.Record) int {
	n := 0
	for _, t := range rec.Tokens {
		n += t.Input + t.Output + t.CacheWrite5m + t.CacheWrite1h + t.CacheRead
	}
	return n
}

// ToolCallsTotal sums all tool calls in a record.
func ToolCallsTotal(rec suitee.Record) int {
	n := 0
	for _, c := range rec.ToolCalls {
		n += c
	}
	return n
}

// runLine is one line of runs.jsonl: the record, the counts and the ratios.
type runLine struct {
	suitee.Record
	RunScore
	Recall             Ratio `json:"recall"`
	RecallNear         Ratio `json:"recall_near"`
	FilesRecallR       Ratio `json:"files_recall"`
	ClaimPrecision     Ratio `json:"claim_precision"`
	StrictClaimPrec    Ratio `json:"claim_precision_strict"`
	VerdictAccuracyR   Ratio `json:"verdict_accuracy"`
	VerdictAccuracyAll Ratio `json:"verdict_accuracy_all"`
	TokensTotal        int   `json:"tokens_total"`
	ToolCallsTotal     int   `json:"tool_calls_total"`
}

// WriteRunsJSONL writes one line per run, sorted by key.
func WriteRunsJSONL(path string, results []RunResult) error {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	for _, res := range results {
		s := res.Score
		line := runLine{
			Record: res.Run.Record, RunScore: s,
			Recall: s.Recall(), RecallNear: s.RecallNear(), FilesRecallR: s.FilesRecall(),
			ClaimPrecision: s.ClaimPrecision(), StrictClaimPrec: s.StrictPrecision(),
			VerdictAccuracyR: s.VerdictAccuracy(), VerdictAccuracyAll: s.VerdictAccuracyAll(),
			TokensTotal: TokensTotal(res.Run.Record), ToolCallsTotal: ToolCallsTotal(res.Run.Record),
		}
		if err := enc.Encode(line); err != nil {
			return err
		}
	}
	return os.WriteFile(path, b.Bytes(), 0o644)
}
