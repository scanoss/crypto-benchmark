package agentscore

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/scanoss/crypto-benchmark/internal/corpus"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

const filesYAML = `schema_version: "1"
entry: go-c-x
scope:
  kind: files
  files: [a.go]
assets:
  - id: gt-0001
    file: a.go
    lines: [3, 3]
    asset_type: algorithm
    primitive: hash
    algorithm: MD5
    origin: project
    reachable: unknown
`

type runSpec struct {
	arm      string
	rep      int
	answer   string
	cost     float64
	seconds  float64
	calls    int
	network  int
	outside  int
	noAnswer bool
}

func md5Answer(lines ...[3]any) string {
	var cs []string
	for _, l := range lines {
		b, _ := json.Marshal(map[string]any{"file": "a.go", "lines": []int{l[0].(int), l[0].(int)}, "algorithm": "MD5", "what": "hash", "verdict": l[1]})
		cs = append(cs, string(b))
	}
	return "Done.\n```json\n{\"claims\": [" + strings.Join(cs, ",") + "]}\n```\n"
}

// scoreFixture is a root with ground truth, a checkout, a protocol, and a
// run set with the given runs for go-c-x / md5-sha1.
func scoreFixture(t *testing.T, runs []runSpec) (*Env, RunSet, string) {
	t.Helper()
	f := newFixture(t)
	f.write(t, "groundtruth/C/go-c-x.yaml", filesYAML)
	checkout := t.TempDir()
	if err := os.MkdirAll(filepath.Join(checkout, "go-c-x"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(checkout, "go-c-x", "a.go"), []byte(strings.Repeat("x\n", 20)), 0o644); err != nil {
		t.Fatal(err)
	}
	f.manifest.Entries[0].Language = corpus.Go
	f.protocol.Questions = []suitee.Question{{ID: suitee.MD5SHA1, Prompt: "Where is MD5?", Verdicts: []string{"safe", "unsafe"}}}
	f.protocol.Arms = []suitee.Arm{{ID: "A", Code: true}, {ID: "B", Inventory: true}, {ID: "C", Code: true, Inventory: true}}
	f.protocol.Tracks = []suitee.Track{{ID: suitee.TrackRepo, Questions: []string{suitee.MD5SHA1}, Entries: []string{"go-c-x"}}}
	f.protocol.Repetitions = 3
	f.protocol.SystemPrompt = "Intro.\n\nWhat a use is. A call.\n\nAnswer format."

	set := filepath.Join(t.TempDir(), "set-1")
	for _, r := range runs {
		key := suitee.RunKey{Track: suitee.TrackRepo, Entry: "go-c-x", Question: suitee.MD5SHA1, Arm: r.arm, Repetition: r.rep}
		dir := filepath.Join(set, filepath.FromSlash(key.Dir()))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		rec := suitee.Record{
			RunKey: key, Agent: "claude-code", Model: "m", Status: suitee.StatusOK, Seconds: r.seconds, CostUSD: r.cost,
			Tokens:    map[string]suitee.Tokens{"m": {Input: 100, Output: 10, CacheRead: 1000}},
			ToolCalls: map[string]int{"Read": r.calls}, NetworkCalls: r.network, OutsideCalls: r.outside,
		}
		data, _ := json.Marshal(rec)
		if err := os.WriteFile(filepath.Join(dir, suitee.RecordFile), data, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, suitee.AnswerFile), []byte(r.answer), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	env := NewEnvFrom(f.root, checkout, f.protocol, f.manifest)
	rs, err := LoadRunSet(set)
	if err != nil {
		t.Fatal(err)
	}
	return env, rs, set
}

func standardRuns() []runSpec {
	return []runSpec{
		{arm: "A", rep: 1, answer: md5Answer([3]any{3, "safe"}), cost: 1, seconds: 10, calls: 5},
		{arm: "A", rep: 2, answer: "I give up.", cost: 2, seconds: 20, calls: 7, network: 2},
		{arm: "A", rep: 3, answer: md5Answer([3]any{15, "safe"}), cost: 3, seconds: 30, calls: 9, outside: 1},
		{arm: "B", rep: 1, answer: md5Answer([3]any{3, "unsafe"}), cost: 0.5, seconds: 4, calls: 2},
		{arm: "B", rep: 2, answer: md5Answer([3]any{3, "safe"}), cost: 0.5, seconds: 6, calls: 2},
		{arm: "B", rep: 3, answer: md5Answer([3]any{3, "safe"}), cost: 0.5, seconds: 8, calls: 2},
	}
}

func TestLoadRunSetSkipsIncompleteDirectories(t *testing.T) {
	_, rs, set := scoreFixture(t, standardRuns())
	if len(rs.Runs) != 6 || rs.Incomplete != 0 || rs.ID != "set-1" {
		t.Fatalf("%d runs, %d incomplete, id %q", len(rs.Runs), rs.Incomplete, rs.ID)
	}
	if err := os.MkdirAll(filepath.Join(set, "runs/repo/go-c-x/md5-sha1/A/4"), 0o755); err != nil {
		t.Fatal(err)
	}
	rs, err := LoadRunSet(set)
	if err != nil || len(rs.Runs) != 6 || rs.Incomplete != 1 {
		t.Errorf("%v %d runs %d incomplete", err, len(rs.Runs), rs.Incomplete)
	}
	if k := rs.Runs[0].Key(); k.Arm != "A" || k.Repetition != 1 {
		t.Errorf("runs are sorted by key: %+v", k)
	}
	if _, err := LoadRunSet(t.TempDir()); err == nil {
		t.Error("a directory without runs/ is an error")
	}
}

func TestScoreAllAndRender(t *testing.T) {
	env, rs, set := scoreFixture(t, standardRuns())
	var table Table
	table.Set(Row{"go-c-x", suitee.MD5SHA1, "a.go", 15, 15, "MD5", VerdictUnsupported, "a comment"})
	env.Table = table
	results, err := env.ScoreAll(rs)
	if err != nil {
		t.Fatal(err)
	}
	byKey := map[string]RunScore{}
	for _, r := range results {
		k := r.Run.Key()
		byKey[k.Arm+strconv.Itoa(k.Repetition)] = r.Score
	}
	if s := byKey["A1"]; s.ItemsFound != 1 || s.VerdictCorrect != 0 {
		// The checked-in label for gt-0001 is "safe", so A1's verdict is right.
		if s.VerdictCorrect != 1 {
			t.Errorf("A1 %+v", s)
		}
	}
	if s := byKey["A2"]; s.AnswerBlock || s.Claims != 0 {
		t.Errorf("A2 %+v", s)
	}
	if s := byKey["A3"]; s.Unsupported != 1 || s.ItemsFound != 0 {
		t.Errorf("A3 %+v", s)
	}
	if s := byKey["A1"]; s.FilesExpected != 1 || s.FilesFound != 1 {
		t.Errorf("files recall in A1: %+v", s)
	}

	items, err := BuildItems(env, results, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].ByArm["A"] != (ArmCount{Runs: 3, Found: 1, Near: 1}) || items[0].ByArm["B"].Found != 3 {
		t.Errorf("items %+v", items)
	}

	in := ReportInput{RunSet: rs, Results: results, Protocol: env.Protocol, Manifest: env.Manifest, Items: items,
		Scans: map[string]float64{"go-c-x": 100}, Agreement: Agreement(nil)}
	report := Render(in)
	if again := Render(in); again != report {
		t.Error("the report must be deterministic")
	}
	for _, want := range []string{
		"### Question md5-sha1",
		// A: found 1/3, recall median 0 [0, 1]; precision runs 1, 0 -> median 0.5, one run without claims.
		"| A | 3 | 1/3 | 0.333 | 0.000 [0.000, 1.000] | 1/2 | 0.500 | 0.500 [0.000, 1.000] | 0.500 | 1 |",
		// B: all found, precision 1, scan added to seconds: median 6 + 100.
		"| B | 3 | 3/3 | 1.000 | 1.000 [1.000, 1.000] | 3/3 | 1.000 | 1.000 [1.000, 1.000] | 1.000 | 0 |",
		"| A | 2.000 [1.000, 3.000] | 20.0 [10.0, 30.0] | n/a | 7.0 [5.0, 9.0] | 1110 [1110, 1110] |",
		"| B | 0.500 [0.500, 0.500] | 6.0 [4.0, 8.0] | 106.0 [104.0, 108.0] | 2.0 [2.0, 2.0] |",
		"| B - A | +1.000 | +0.667 | +0.500 | +0.500 | -1.500 |",
		"| B vs A | 1 | 0 | 0 | 1 | 0 | 0 |",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("score.md lacks %q\n%s", want, report)
		}
	}
	// Contamination: the two runs are listed by key and kept in the scores.
	for _, want := range []string{"runs/repo/go-c-x/md5-sha1/A/2 | 2 | 0 |", "runs/repo/go-c-x/md5-sha1/A/3 | 0 | 1 |"} {
		if !strings.Contains(report, want) {
			t.Errorf("score.md lacks the contaminated run %q", want)
		}
	}
	if strings.Contains(report, "pending adjudication") {
		t.Error("nothing is pending")
	}

	if err := WriteRunsJSONL(filepath.Join(set, "runs.jsonl"), results); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(set, "runs.jsonl"))
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 6 {
		t.Fatalf("%d lines", len(lines))
	}
	var first map[string]any
	if err := json.Unmarshal([]byte(lines[1]), &first); err != nil {
		t.Fatal(err)
	}
	if first["arm"] != "A" || first["repetition"] != float64(2) || first["claim_precision"] != nil || first["recall"] != float64(0) {
		t.Errorf("line 2: %v", first)
	}
	if first["tokens_total"] != float64(1110) || first["tool_calls_total"] != float64(7) || first["answer_block"] != false || first["network_commands"] != float64(2) {
		t.Errorf("line 2: %v", first)
	}
	if err := WriteItems(filepath.Join(set, "items.tsv"), items, []string{"A", "B", "C"}); err != nil {
		t.Fatal(err)
	}
	tsv, _ := os.ReadFile(filepath.Join(set, "items.tsv"))
	if !strings.Contains(string(tsv), "gt-0001\ta.go\t3\t3\tMD5\tsafe\tn/a\t1/3\t1/3\t3/3\t3/3\tn/a\tn/a") {
		t.Errorf("items.tsv:\n%s", tsv)
	}
}

func TestRenderListsPendingAndNAForEmptyDenominators(t *testing.T) {
	env, rs, _ := scoreFixture(t, []runSpec{
		{arm: "A", rep: 1, answer: md5Answer([3]any{15, "safe"}), cost: 1, seconds: 1, calls: 1},
	})
	results, err := env.ScoreAll(rs)
	if err != nil {
		t.Fatal(err)
	}
	report := Render(ReportInput{RunSet: rs, Results: results, Protocol: env.Protocol, Manifest: env.Manifest})
	if !strings.Contains(report, "1 claims are pending adjudication") {
		t.Errorf("missing the pending note:\n%s", report)
	}
	if !strings.Contains(report, "| A | 1 | 0/1 | 0.000 | 0.000 [0.000, 0.000] | 0/0 | n/a | n/a | n/a | 1 |") {
		t.Errorf("an empty precision denominator is n/a, not 0:\n%s", report)
	}
}

func TestRenderMissesByCause(t *testing.T) {
	yes, no := true, false
	in := ReportInput{
		Protocol: suitee.Protocol{Arms: []suitee.Arm{{ID: "A"}, {ID: "B", Inventory: true}}},
		Results: []RunResult{
			scoredResult("e", "q", "A", 1, Matched, suitee.Claim{}),
			scoredResult("e", "q", "B", 1, Matched, suitee.Claim{}),
		},
		Items: []ItemRow{
			{Item: Item{Asset: algAsset("1", "f", 1, 1, "RSA")}, InInventory: &no, ByArm: map[string]ArmCount{"A": {Runs: 3}, "B": {Runs: 3}}},
			{Item: Item{Asset: algAsset("2", "f", 1, 1, "RSA")}, InInventory: &yes, ByArm: map[string]ArmCount{"A": {Runs: 3, Near: 1}, "B": {Runs: 3, Near: 2}}},
			{Item: Item{Asset: algAsset("3", "f", 1, 1, "RSA")}, InInventory: &yes, ByArm: map[string]ArmCount{"A": {Runs: 3, Found: 1}, "B": {Runs: 3}}},
		},
	}
	report := Render(in)
	for _, want := range []string{
		"| A | not claimed | 2 | 1 |",
		"| B | not in the inventory | 1 | 0 |",
		"| B | in the inventory, not claimed | 2 | 1 |",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("lacks %q\n%s", want, report)
		}
	}
}

func TestJudgeRunSetIsIdempotentAndRecordsItsConfiguration(t *testing.T) {
	env, rs, set := scoreFixture(t, []runSpec{
		{arm: "A", rep: 1, answer: md5Answer([3]any{15, "safe"}, [3]any{3, "safe"}), cost: 1, seconds: 1, calls: 1},
		{arm: "B", rep: 1, answer: md5Answer([3]any{15, "safe"}), cost: 1, seconds: 1, calls: 1},
	})
	calls := 0
	adj := func(ctx context.Context, workdir, system, prompt string) (string, error) {
		calls++
		n := strings.Count(prompt, "\n1. lines") + strings.Count(prompt, "\n2. lines")
		return replyFor(n, VerdictUnsupported), nil
	}
	in := testJudgeInput()
	in.Workdir = func(entry string) string { return filepath.Join(env.CorpusDir, entry) }
	opts := JudgeOptions{Model: "judge-model", Effort: "low", Parallel: 2}

	dry, err := JudgeRunSet(context.Background(), env, rs, adj, in, JudgeOptions{DryRun: true})
	if err != nil || dry.Claims != 1 || dry.Groups != 1 || dry.SampleClaims != 1 || calls != 0 {
		t.Fatalf("dry run %+v %v calls %d", dry, err, calls)
	}
	if _, err := os.Stat(filepath.Join(set, AdjudicationFile)); err == nil {
		t.Fatal("a dry run writes nothing")
	}

	sum, err := JudgeRunSet(context.Background(), env, rs, adj, in, opts)
	if err != nil || sum.Judged != 2 || len(sum.Failed) != 0 {
		t.Fatalf("%+v %v", sum, err)
	}
	if calls != 1 {
		t.Errorf("one group, one session: %d calls", calls)
	}
	table, _ := ReadTable(filepath.Join(set, AdjudicationFile))
	if table.Len() != 1 {
		t.Errorf("table %d rows: the sample claim does not enter the table", table.Len())
	}
	agree, _ := ReadAgreement(filepath.Join(set, AgreementFile))
	if len(agree) != 2 {
		t.Fatalf("agreement rows %+v", agree)
	}
	var meta JudgeMeta
	data, _ := os.ReadFile(filepath.Join(set, JudgeMetaFile))
	if err := json.Unmarshal(data, &meta); err != nil || meta.Model != "judge-model" || meta.Effort != "low" || meta.PromptSHA256 != in.PromptSHA256() {
		t.Errorf("meta %+v %v", meta, err)
	}

	env2, rs2, _ := scoreFixtureReload(t, env, set)
	sum, err = JudgeRunSet(context.Background(), env2, rs2, adj, in, opts)
	if err != nil || sum.Judged != 0 || calls != 1 {
		t.Errorf("a rerun judges nothing: %+v %v calls %d", sum, err, calls)
	}
	// Another configuration over an adjudicated run set is refused.
	// The table has rows, so nothing is pending; force work by clearing the sample.
	_ = os.Remove(filepath.Join(set, AgreementFile))
	other := opts
	other.Model = "another"
	if _, err := JudgeRunSet(context.Background(), env2, rs2, adj, in, other); err == nil {
		t.Error("one run set, one adjudicator configuration")
	}
}

func scoreFixtureReload(t *testing.T, env *Env, set string) (*Env, RunSet, string) {
	t.Helper()
	rs, err := LoadRunSet(set)
	if err != nil {
		t.Fatal(err)
	}
	return NewEnvFrom(env.Root, env.CorpusDir, env.Protocol, env.Manifest), rs, set
}
