package agentrun

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/scanoss/crypto-benchmark/internal/check"
	"github.com/scanoss/crypto-benchmark/internal/corpus"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

func repoProtocol(t *testing.T) suitee.Protocol {
	t.Helper()
	r := &check.Report{}
	p := suitee.Load("../..", r)
	if len(r.Problems) != 0 {
		t.Fatal(r.Problems)
	}
	return p
}

func TestPlanSizeAndArmRotation(t *testing.T) {
	p := repoProtocol(t)
	plan, err := BuildPlan(p, Filter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan) != 540 {
		t.Fatalf("plan has %d runs, want 540", len(plan))
	}
	first := map[int]string{}
	for _, k := range plan {
		if k.Track == "repo" && k.Entry == "go-c-ollama" && k.Question == suitee.PQCReady {
			first[k.Repetition] += k.Arm
		}
	}
	for rep, want := range map[int]string{1: "ABC", 2: "BCA", 3: "CAB"} {
		if first[rep] != want {
			t.Errorf("repetition %d runs arms %q, want %q", rep, first[rep], want)
		}
	}
	small, err := BuildPlan(p, Filter{Tracks: []string{"deps"}, Arms: []string{"A", "C"}, Entries: []string{"go-b-depth3-reachable"}, Repetitions: 2})
	if err != nil || len(small) != 4 {
		t.Fatalf("filtered plan %v, %v", small, err)
	}
	if _, err := BuildPlan(p, Filter{Arms: []string{"Z"}}); err == nil {
		t.Fatal("unknown arm accepted")
	}
}

func TestParse(t *testing.T) {
	transcript := strings.Join([]string{
		`{"type":"system","subtype":"init","model":"m1"}`,
		`{"type":"assistant","message":{"content":[{"type":"thinking","thinking":"x"},{"type":"tool_use","id":"1","name":"Bash","input":{"command":"grep -r RSA /work/src && ls /srv/other"}}]}}`,
		`{"type":"user","message":{"content":[{"type":"tool_result","content":"x"}]}}`,
		`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"2","name":"Read","input":{"file_path":"/work/src/a.go"}},{"type":"tool_use","id":"3","name":"mcp__inventory__inventory_search","input":{"algorithm":"RSA"}}]}}`,
		`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"2","name":"Read","input":{"file_path":"/work/src/a.go"}}]}}`,
		`not json`,
		`{"type":"result","subtype":"success","is_error":false,"result":"done\n` + "```json\\n{}\\n```" + `","duration_api_ms":2500,"num_turns":3,"total_cost_usd":0.5,"permission_denials":[{"tool_name":"Bash"}],` +
			`"modelUsage":{"m1":{"inputTokens":10,"outputTokens":20,"cacheReadInputTokens":30,"cacheCreationInputTokens":40,"cacheCreationEphemeral5mInputTokens":15,"cacheCreationEphemeral1hInputTokens":25},` +
			`"m2":{"inputTokens":1,"outputTokens":2,"cacheReadInputTokens":3,"cacheCreationInputTokens":4,"cacheCreationEphemeral5mInputTokens":4,"cacheCreationEphemeral1hInputTokens":0}}}`,
	}, "\n")
	o, err := ClaudeCode{}.Parse(strings.NewReader(transcript))
	if err != nil {
		t.Fatal(err)
	}
	calls := o.ToolCalls()
	if calls["Bash"] != 1 || calls["Read"] != 1 || calls["mcp__inventory__inventory_search"] != 1 || len(o.Calls) != 3 {
		t.Errorf("calls %v", calls)
	}
	if got := o.Calls[0].Paths; len(got) != 2 || got[0] != "/work/src" || got[1] != "/srv/other" {
		t.Errorf("shell paths %v", got)
	}
	if want := (suitee.Tokens{Input: 10, Output: 20, CacheWrite5m: 15, CacheWrite1h: 25, CacheRead: 30}); o.Models["m1"] != want {
		t.Errorf("m1 tokens %+v", o.Models["m1"])
	}
	if len(o.Models) != 2 || o.Turns != 3 || o.APISeconds != 2.5 || o.CostUSD != 0.5 || o.Denials != 1 {
		t.Errorf("outcome %+v", o)
	}
	if !strings.HasPrefix(o.Answer, "done\n```json") || o.IsError || o.RateLimited || !o.HasResult {
		t.Errorf("answer or flags: %+v", o)
	}
}

func TestParseFailures(t *testing.T) {
	limited := `{"type":"rate_limit_event","rate_limit_info":{"status":"allowed"}}` + "\n" +
		`{"type":"rate_limit_event","rate_limit_info":{"status":"rejected","resetsAt":1800000000}}` + "\n"
	o, _ := ClaudeCode{}.Parse(strings.NewReader(limited))
	if !o.RateLimited || o.ResetsAt.Unix() != 1800000000 {
		t.Errorf("rejected event: %+v", o)
	}
	textual := `{"type":"result","subtype":"success","is_error":true,"result":"You've hit your usage limit"}`
	if o, _ := (ClaudeCode{}).Parse(strings.NewReader(textual)); !o.RateLimited || !o.IsError {
		t.Errorf("limit text: %+v", o)
	}
	failed := `{"type":"result","subtype":"error_max_budget_usd","is_error":true,"result":"over budget"}`
	if o, _ := (ClaudeCode{}).Parse(strings.NewReader(failed)); o.RateLimited || !o.IsError || o.Subtype != "error_max_budget_usd" {
		t.Errorf("error result: %+v", o)
	}
	if o, _ := (ClaudeCode{}).Parse(strings.NewReader("")); o.HasResult {
		t.Errorf("empty transcript has a result")
	}
}

func TestCommandFlags(t *testing.T) {
	argv, env := ClaudeCode{}.Command(Spec{Model: "m", Effort: "low", SystemPrompt: "sys", UserPrompt: "-q", Code: true,
		InventoryFile: "/inv/e.json", CbenchBin: "/bin/cbench", MaxBudgetUSD: 10})
	line := ShellQuote(argv)
	for _, want := range []string{"--strict-mcp-config", "--tools Bash,Read,Grep,Glob", "mcp__inventory__inventory_get",
		`"command":"/bin/cbench"`, "--effort low", "--max-budget-usd 10", "--permission-mode dontAsk"} {
		if !strings.Contains(line, want) {
			t.Errorf("command lacks %q: %s", want, line)
		}
	}
	if strings.Contains(line, "--safe-mode") || argv[len(argv)-2] != "--" || argv[len(argv)-1] != "-q" {
		t.Errorf("safe mode kills --mcp-config; prompt follows --: %v", argv)
	}
	t.Setenv("CLAUDE_FOO", "1")
	_, env = ClaudeCode{}.Command(Spec{})
	for _, kv := range env {
		if strings.HasPrefix(kv, "CLAUDE_FOO") {
			t.Errorf("CLAUDE variable leaked: %s", kv)
		}
	}
	argv, _ = ClaudeCode{}.Command(Spec{Model: "m"})
	if !strings.Contains(ShellQuote(argv), "--tools ''") || strings.Contains(ShellQuote(argv), " --mcp-config") {
		t.Errorf("no-tools arm: %v", argv)
	}
}

func TestSanitize(t *testing.T) {
	s := NewSanitizer([2]string{"/srv/u/src/work/e", "<workdir>"}, [2]string{"/srv/u", "<home>"}, [2]string{"/srv/u/out", "<root>"})
	got := s.String(`cd /srv/u/src/work/e && cat /srv/u/.ssh/x /srv/u/out/runs`)
	if got != "cd <workdir> && cat <home>/.ssh/x <root>/runs" {
		t.Errorf("got %q", got)
	}
	slug := NewSanitizer([2]string{"/srv/someone/.cache/work/e", "<workdir>"}, [2]string{"/srv/someone", "<home>"}, [2]string{"someone", "<user>"})
	got = slug.String(`drwxr-xr-x 2 someone someone . saved to /srv/someone/.claude/projects/-srv-someone--cache-work-e/out.txt`)
	if got != "drwxr-xr-x 2 <user> <user> . saved to <home>/.claude/projects/<workdir>/out.txt" {
		t.Errorf("got %q", got)
	}
	init := `{"type":"system","subtype":"init","cwd":"/w","model":"m","tools":[],"mcp_servers":[],"plugins":[{"path":"/h/p"}],"skills":["s"],"scratchpad_path":"/h/s","session_id":"x","messaging_socket_path":"/h/m"}`
	var m map[string]any
	if err := json.Unmarshal(ClaudeCode{}.Sanitize([]byte(init)), &m); err != nil {
		t.Fatal(err)
	}
	if len(m) != 7 || m["cwd"] != "/w" || m["plugins"] != nil || m["scratchpad_path"] != nil {
		t.Errorf("init keys %v", m)
	}
	other := `{"type":"assistant","plugins":1}`
	if string(ClaudeCode{}.Sanitize([]byte(other))) != other {
		t.Error("a non-init line changed")
	}
}

func TestQuote(t *testing.T) {
	if got := ShellQuote([]string{"a", "", "it's", "x y"}); got != `a '' 'it'\''s' 'x y'` {
		t.Errorf("got %s", got)
	}
}

const cannedOK = `{"type":"system","subtype":"init","cwd":"@WORKDIR@","model":"fake-model","tools":["Bash"],"mcp_servers":@SERVERS@,"plugins":[{"path":"@HOME@/.claude/p"}],"skills":["s"],"session_id":"s1","permissionMode":"dontAsk","claude_code_version":"9"}
{"type":"assistant","message":{"content":[{"type":"tool_use","id":"1","name":"Bash","input":{"command":"grep -r RSA @WORKDIR@"}},{"type":"tool_use","id":"2","name":"Bash","input":{"command":"curl https://example.com"}},{"type":"tool_use","id":"3","name":"Bash","input":{"command":"cat @HOME@/.ssh/id"}}]}}
{"type":"assistant","message":{"content":[{"type":"tool_use","id":"4","name":"Read","input":{"file_path":"@WORKDIR@/a.go"}},{"type":"tool_use","id":"5","name":"Grep","input":{"pattern":"/abs","path":"/srv/secret"}}]}}
{"type":"result","subtype":"success","is_error":false,"result":"found it in @WORKDIR@/a.go","duration_api_ms":1000,"num_turns":2,"total_cost_usd":0.9,"permission_denials":[],"modelUsage":{"fake-model":{"inputTokens":1000000,"outputTokens":100000,"cacheReadInputTokens":0,"cacheCreationInputTokens":0,"cacheCreationEphemeral5mInputTokens":0,"cacheCreationEphemeral1hInputTokens":0}}}
`

const cannedLimited = `{"type":"rate_limit_event","rate_limit_info":{"status":"rejected","resetsAt":1800000000}}
{"type":"result","subtype":"success","is_error":true,"result":"usage limit reached"}
`

const cannedUnpriced = `{"type":"result","subtype":"success","is_error":false,"result":"x","modelUsage":{"other-model":{"inputTokens":1}}}
`

// fakeAgent prints a canned transcript, with the work directory and the home
// directory filled in, and counts its invocations. Like the real agent, it
// reports the inventory tool as started only when the inventory file can be
// read from the run's work directory.
type fakeAgent struct {
	ClaudeCode
	canned, counter string
}

func (f fakeAgent) Name() string                            { return "fake" }
func (f fakeAgent) Version(context.Context) (string, error) { return "1.2.3", nil }
func (f fakeAgent) Command(s Spec) ([]string, []string) {
	script := `echo x >>"$COUNTER"; servers='[]'
if [ -n "$3" ]; then status=failed; [ -f "$3" ] && status=connected; servers='[{"name":"inventory","status":"'$status'"}]'; fi
sed "s#@WORKDIR@#$PWD#g; s#@HOME@#$HOME#g; s#@SERVERS@#$servers#g" "$CANNED"`
	return []string{"sh", "-c", script, "agent", s.UserPrompt, s.CbenchBin, s.InventoryFile}, append(os.Environ(), "COUNTER="+f.counter, "CANNED="+f.canned)
}

const miniProtocol = `schema_version: "1"
repetitions: 1
system_prompt: "sys {{scope}}"
questions:
  - {id: q1, prompt: "question one"}
arms:
  - {id: A, name: code, code: true}
  - {id: B, name: inventory, inventory: true}
tracks:
  - {id: repo, scope: "{{language}} {{extensions}}", questions: [q1], entries: [go-x]}
`

const miniPricing = `schema_version: "1"
retrieved: 2026-01-02
models:
  - {id: fake-model, input: 1.0, output: 2.0, cache_write_5m: 0, cache_write_1h: 0, cache_read: 0}
`

type fixture struct {
	cfg     Config
	root    string
	counter string
}

func newFixture(t *testing.T, canned string) fixture {
	t.Helper()
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh not available")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	base := t.TempDir()
	t.Setenv("HOME", filepath.Join(base, "home"))
	root := filepath.Join(base, "repo")
	checkout := filepath.Join(base, "corpus", "go-x")
	inv := filepath.Join(base, "inv")
	for _, d := range []string{root, checkout, inv} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if out, err := exec.Command("git", "-C", checkout, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	os.WriteFile(filepath.Join(inv, "go-x.json"), []byte(`{"tool":{"name":"crypto-finder","version":"0.54.0","ruleset_version":"v9","ruleset_checksum":"abc"},"findings":[]}`), 0o644)
	cannedFile := filepath.Join(base, "canned.jsonl")
	os.WriteFile(cannedFile, []byte(canned), 0o644)
	counter := filepath.Join(base, "count")

	r := &check.Report{}
	proto := suitee.Parse("p.yaml", []byte(miniProtocol), r)
	pricing := suitee.ParsePricing("pr.yaml", []byte(miniPricing), r)
	if len(r.Problems) != 0 {
		t.Fatal(r.Problems)
	}
	cfg := Config{
		Root: root, Out: filepath.Join(root, "results", "set"), Driver: fakeAgent{canned: cannedFile, counter: counter},
		Model: "fake-model", CorpusDir: filepath.Join(base, "corpus"), InventoryDir: inv, CbenchBin: "/opt/bin/cbench",
		Pricing: pricing, Protocol: proto, Stdout: io.Discard, Parallel: 2,
		Manifest: corpus.Manifest{Entries: []corpus.Entry{{ID: "go-x", Language: corpus.Go}}},
	}
	return fixture{cfg, root, counter}
}

func (f fixture) invocations() int {
	data, _ := os.ReadFile(f.counter)
	return strings.Count(string(data), "x")
}

func readGz(t *testing.T, path string) string {
	t.Helper()
	fh, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer fh.Close()
	zr, err := gzip.NewReader(fh)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(zr)
	return string(b)
}

func readRecord(t *testing.T, dir string) suitee.Record {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, suitee.RecordFile))
	if err != nil {
		t.Fatal(err)
	}
	var rec suitee.Record
	if err := json.Unmarshal(data, &rec); err != nil {
		t.Fatal(err)
	}
	return rec
}

func TestRunEndToEnd(t *testing.T) {
	f := newFixture(t, cannedOK)
	var stdout bytes.Buffer
	f.cfg.Stdout = &stdout
	if err := Run(context.Background(), f.cfg); err != nil {
		t.Fatal(err)
	}
	dirA := filepath.Join(f.cfg.Out, "runs/repo/go-x/q1/A/1")
	dirB := filepath.Join(f.cfg.Out, "runs/repo/go-x/q1/B/1")
	for _, d := range []string{dirA, dirB} {
		for _, name := range []string{suitee.CommandFile, suitee.TranscriptFile, suitee.AnswerFile, suitee.RecordFile} {
			if _, err := os.Stat(filepath.Join(d, name)); err != nil {
				t.Errorf("%v", err)
			}
		}
		if m, _ := filepath.Glob(filepath.Join(filepath.Dir(d), ".*.tmp")); len(m) != 0 {
			t.Errorf("temporary directory left: %v", m)
		}
	}
	rec := readRecord(t, dirA)
	if rec.Status != "ok" || rec.Agent != "fake" || rec.AgentVersion != "1.2.3" || rec.PricingDate != "2026-01-02" || rec.Turns != 2 {
		t.Errorf("record %+v", rec)
	}
	if rec.CostUSD != 1.0+0.2 || rec.CostReported != 0.9 {
		t.Errorf("cost %v, reported %v", rec.CostUSD, rec.CostReported)
	}
	if rec.ToolCalls["Bash"] != 3 || rec.ToolCalls["Read"] != 1 || rec.ToolCalls["Grep"] != 1 {
		t.Errorf("tool calls %v", rec.ToolCalls)
	}
	if rec.NetworkCalls != 1 || rec.OutsideCalls != 1 || rec.WorkdirDirty || rec.Inventory != nil {
		t.Errorf("network %d, outside %d, dirty %v, inventory %v", rec.NetworkCalls, rec.OutsideCalls, rec.WorkdirDirty, rec.Inventory)
	}
	if recB := readRecord(t, dirB); recB.Inventory == nil || recB.Inventory.RulesetVersion != "v9" || recB.Inventory.Tool != "crypto-finder" || len(recB.Inventory.SHA256) != 64 {
		t.Errorf("arm B inventory %+v", recB.Inventory)
	}
	if !strings.Contains(stdout.String(), "runs/repo/go-x/q1/A/1 ok") {
		t.Errorf("progress line missing: %q", stdout.String())
	}

	home, _ := os.UserHomeDir()
	workdir := filepath.Join(filepath.Dir(f.cfg.CorpusDir), "corpus", "go-x")
	for _, d := range []string{dirA, dirB} {
		var all strings.Builder
		all.WriteString(readGz(t, filepath.Join(d, suitee.TranscriptFile)))
		for _, name := range []string{suitee.CommandFile, suitee.AnswerFile, suitee.RecordFile} {
			b, _ := os.ReadFile(filepath.Join(d, name))
			all.Write(b)
		}
		for _, leak := range []string{home, workdir, f.root, "plugins", "skills"} {
			if strings.Contains(all.String(), leak) {
				t.Errorf("%s leaks %q", d, leak)
			}
		}
	}
	transcript := readGz(t, filepath.Join(dirA, suitee.TranscriptFile))
	if !strings.Contains(transcript, `"cwd":"<workdir>"`) || !strings.Contains(transcript, "<home>/.ssh/id") {
		t.Errorf("placeholders missing:\n%s", transcript)
	}
	answer, _ := os.ReadFile(filepath.Join(dirA, suitee.AnswerFile))
	if string(answer) != "found it in <workdir>/a.go" {
		t.Errorf("answer %q", answer)
	}
	cmdB, _ := os.ReadFile(filepath.Join(dirB, suitee.CommandFile))
	if !strings.Contains(string(cmdB), "<cbench>") || !strings.Contains(string(cmdB), "<inventory>/go-x.json") || !strings.Contains(string(cmdB), "question one") {
		t.Errorf("command.txt: %s", cmdB)
	}
	if f.invocations() != 2 {
		t.Fatalf("%d invocations", f.invocations())
	}

	// A rerun skips finished runs; a directory without run.json is redone.
	if err := os.Remove(filepath.Join(dirB, suitee.RecordFile)); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dirB, "junk"), []byte("x"), 0o644)
	if err := Run(context.Background(), f.cfg); err != nil {
		t.Fatal(err)
	}
	if f.invocations() != 3 {
		t.Errorf("%d invocations after rerun, want 3", f.invocations())
	}
	if _, err := os.Stat(filepath.Join(dirB, "junk")); err == nil {
		t.Error("incomplete directory kept its old files")
	}
	if readRecord(t, dirB).Status != "ok" {
		t.Error("incomplete run not redone")
	}
}

func TestRunWorkdirDirty(t *testing.T) {
	f := newFixture(t, cannedOK)
	f.cfg.Filter = Filter{Arms: []string{"A"}}
	os.WriteFile(filepath.Join(f.cfg.CorpusDir, "go-x", "new.txt"), []byte("x"), 0o644)
	if err := Run(context.Background(), f.cfg); err != nil {
		t.Fatal(err)
	}
	if !readRecord(t, filepath.Join(f.cfg.Out, "runs/repo/go-x/q1/A/1")).WorkdirDirty {
		t.Error("untracked file in the checkout not flagged")
	}
}

func TestRunRefusesCorpusInsideRoot(t *testing.T) {
	f := newFixture(t, cannedOK)
	inside := filepath.Join(f.root, "work", "corpus")
	if err := os.MkdirAll(filepath.Join(inside, "go-x"), 0o755); err != nil {
		t.Fatal(err)
	}
	f.cfg.CorpusDir = inside
	err := Run(context.Background(), f.cfg)
	if err == nil || !strings.Contains(err.Error(), "inside the repository") {
		t.Fatalf("got %v", err)
	}
	if f.invocations() != 0 {
		t.Error("an agent ran")
	}
	// A symlink to the inside does not get around it.
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(inside, link); err != nil {
		t.Fatal(err)
	}
	f.cfg.CorpusDir = link
	if err := Run(context.Background(), f.cfg); err == nil {
		t.Fatal("symlinked corpus directory inside root accepted")
	}
}

func TestRunRelativeInventoryDir(t *testing.T) {
	f := newFixture(t, cannedOK)
	t.Chdir(filepath.Dir(f.cfg.InventoryDir))
	f.cfg.InventoryDir = filepath.Base(f.cfg.InventoryDir)
	if err := Run(context.Background(), f.cfg); err != nil {
		t.Fatal(err)
	}
	if rec := readRecord(t, filepath.Join(f.cfg.Out, "runs/repo/go-x/q1/B/1")); rec.Status != "ok" {
		t.Errorf("status %q", rec.Status)
	}
}

func TestRunInventoryToolDownIsNotRecorded(t *testing.T) {
	f := newFixture(t, cannedOK)
	f.cfg.Parallel = 1
	f.cfg.Filter.Arms = []string{"B"}
	f.cfg.Driver = lostInventory{f.cfg.Driver.(fakeAgent)}
	err := Run(context.Background(), f.cfg)
	if err == nil || !strings.Contains(err.Error(), "inventory tool did not start") {
		t.Fatalf("got %v", err)
	}
	if m, _ := filepath.Glob(filepath.Join(f.cfg.Out, "runs", "*", "*", "*", "*", "*")); len(m) != 0 {
		t.Errorf("run without its inventory tool left %v", m)
	}
}

type lostInventory struct{ fakeAgent }

func (l lostInventory) Command(s Spec) ([]string, []string) {
	s.InventoryFile = filepath.Join(filepath.Dir(s.InventoryFile), "missing.json")
	return l.fakeAgent.Command(s)
}

func TestRunRateLimited(t *testing.T) {
	f := newFixture(t, cannedLimited)
	f.cfg.Parallel = 1
	err := Run(context.Background(), f.cfg)
	var rl *RateLimitedError
	if !errors.As(err, &rl) || rl.ResetsAt.Unix() != 1800000000 || !strings.Contains(err.Error(), time.Unix(1800000000, 0).UTC().Format(time.RFC3339)) {
		t.Fatalf("got %v", err)
	}
	if f.invocations() != 1 {
		t.Errorf("%d runs started after the limit, want 1", f.invocations())
	}
	if m, _ := filepath.Glob(filepath.Join(f.cfg.Out, "runs", "*", "*", "*", "*", "*")); len(m) != 0 {
		t.Errorf("rate limited run left %v", m)
	}
}

func TestRunUnpricedModelWritesNothing(t *testing.T) {
	f := newFixture(t, cannedUnpriced)
	f.cfg.Parallel = 1
	err := Run(context.Background(), f.cfg)
	if err == nil || !strings.Contains(err.Error(), "other-model") {
		t.Fatalf("got %v", err)
	}
	if m, _ := filepath.Glob(filepath.Join(f.cfg.Out, "runs", "*", "*", "*", "*", "*")); len(m) != 0 {
		t.Errorf("left %v", m)
	}
}

func TestRunRefusesUnpricedRequestedModel(t *testing.T) {
	f := newFixture(t, cannedOK)
	f.cfg.Model = "mystery"
	if err := Run(context.Background(), f.cfg); err == nil || f.invocations() != 0 {
		t.Fatalf("got %v after %d invocations", err, f.invocations())
	}
}

func TestRunTimeout(t *testing.T) {
	f := newFixture(t, cannedOK)
	f.cfg.Filter = Filter{Arms: []string{"B"}}
	f.cfg.Timeout = 300 * time.Millisecond
	f.cfg.Driver = sleeper{f.cfg.Driver.(fakeAgent)}
	if err := Run(context.Background(), f.cfg); err != nil {
		t.Fatal(err)
	}
	rec := readRecord(t, filepath.Join(f.cfg.Out, "runs/repo/go-x/q1/B/1"))
	if rec.Status != suitee.StatusTimeout || rec.Seconds > 10 {
		t.Errorf("record %+v", rec)
	}
}

type sleeper struct{ fakeAgent }

func (s sleeper) Command(Spec) ([]string, []string) {
	return []string{"sh", "-c", "sleep 30"}, os.Environ()
}

func TestNetworkCommand(t *testing.T) {
	for cmd, want := range map[string]bool{
		"curl -s https://x.org": true, "cd a && wget x": true, "/usr/bin/ssh host": true, "git clone u": true,
		"pip install x": true, "python -m pip3 download y": true, "go get a/b": true, "cat x | nc host 1": true,
		"cargo search rsa": true, "echo http://a": true,
		"cat ~/.ssh/id": false, "grep -r RSA src": false, "git log": false, "go build ./...": false, "ls sshd/": false,
	} {
		if got := networkCommand.MatchString(cmd); got != want {
			t.Errorf("%q: got %v, want %v", cmd, got, want)
		}
	}
}

func TestContamination(t *testing.T) {
	wd := []string{"/w/proj"}
	bash := func(cmd string) Call { return toolCall("Bash", mustJSON(map[string]any{"command": cmd})) }
	tool := func(name string, in map[string]any) Call { return toolCall(name, mustJSON(in)) }
	cases := []struct {
		name         string
		call         Call
		net, outside int
	}{
		{"curl", bash("curl -s https://x.org"), 1, 0},
		{"git clone", bash("git clone u"), 1, 0},
		{"pip install", bash("pip install x"), 1, 0},
		{"go get", bash("go get x/y"), 1, 0},
		{"go install", bash("go install x/y@latest"), 1, 0},
		{"cargo install", bash("cargo install x"), 1, 0},
		{"dev tcp", bash("exec 3<>/dev/tcp/1.2.3.4/80"), 1, 0},
		{"plain grep", bash("grep -rn RSA ."), 0, 0},
		{"ssh dir is no call", bash("ls .ssh/"), 0, 0},
		{"absolute inside", bash("cat /w/proj/a.go"), 0, 0},
		{"absolute outside", bash("cat /srv/x/secret"), 0, 1},
		{"two outside paths count once", bash("diff /srv/a /srv/b"), 0, 1},
		{"cd to the parent", bash("cd .. && ls"), 0, 1},
		{"relative path climbing out", bash("cat ../scan/x.json"), 0, 1},
		{"dots inside a name", bash("grep -rn 'a..b' . && ls ./x..y"), 0, 0},
		{"scratch and system", bash("cat /dev/null /tmp/x /usr/bin/env /bin/ls /etc/hosts"), 0, 0},
		{"read inside", tool("Read", map[string]any{"file_path": "/w/proj/a.go"}), 0, 0},
		{"read relative", tool("Read", map[string]any{"file_path": "src/a.go"}), 0, 0},
		{"read climbing out", tool("Read", map[string]any{"file_path": "../other/a.go"}), 0, 1},
		{"read outside", tool("Read", map[string]any{"file_path": "/srv/x/.ssh/id"}), 0, 1},
		{"grep path outside", tool("Grep", map[string]any{"pattern": "/abs", "path": "/srv"}), 0, 1},
		{"grep pattern is a regexp", tool("Grep", map[string]any{"pattern": "/etc/passwd"}), 0, 0},
		{"glob absolute outside", tool("Glob", map[string]any{"pattern": "/srv/**/*.go"}), 0, 1},
		{"glob relative", tool("Glob", map[string]any{"pattern": "**/*.go"}), 0, 0},
		{"inventory call", tool("mcp__inventory__inventory_search", map[string]any{"file": "/srv/x"}), 0, 0},
	}
	for _, c := range cases {
		if n, o := Contamination([]Call{c.call}, wd); n != c.net || o != c.outside {
			t.Errorf("%s: network %d outside %d, want %d %d", c.name, n, o, c.net, c.outside)
		}
	}
}

func mustJSON(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}

func TestEnvIsFixed(t *testing.T) {
	t.Setenv("SCANOSS_API_KEY", "k-secret")
	t.Setenv("CLAUDE_SESSION_THING", "1")
	t.Setenv("PARENT_ONLY", "1")
	t.Setenv("ANTHROPIC_API_KEY", "a-secret")
	_, env := ClaudeCode{}.Command(Spec{PathDirs: []string{"/opt/tools"}})
	got := strings.Join(envNames(env), " ")
	for _, bad := range []string{"SCANOSS_API_KEY", "CLAUDE_SESSION_THING", "PARENT_ONLY"} {
		if strings.Contains(got, bad) {
			t.Errorf("%s reached the agent: %s", bad, got)
		}
	}
	for _, want := range []string{"HOME", "PATH", "LANG", "ANTHROPIC_API_KEY", "CLAUDE_CODE_DISABLE_NESTED_SESSION_ID"} {
		if !strings.Contains(got, want) {
			t.Errorf("%s missing: %s", want, got)
		}
	}
	for _, kv := range env {
		if strings.HasPrefix(kv, "PATH=") && !strings.HasPrefix(kv, "PATH=/opt/tools:") || strings.HasPrefix(kv, "PATH=") && !strings.HasSuffix(kv, ":/usr/local/bin:/usr/bin:/bin") {
			t.Errorf("PATH %s", kv)
		}
	}
}

// envDumper runs a child with the real driver's environment and has it print that environment.
type envDumper struct {
	fakeAgent
	dump string
}

func (e envDumper) Command(s Spec) ([]string, []string) {
	return []string{"sh", "-c", `env >"$DUMP"; sed "s#@WORKDIR@#$PWD#g; s#@HOME@#$HOME#g" "$CANNED"`, "x"},
		append(ClaudeCode{}.env(s), "DUMP="+e.dump, "CANNED="+e.canned)
}

func TestParentVariableDoesNotReachChild(t *testing.T) {
	f := newFixture(t, cannedOK)
	t.Setenv("SCANOSS_API_KEY", "k-secret")
	t.Setenv("PARENT_ONLY", "1")
	dump := filepath.Join(t.TempDir(), "env.txt")
	f.cfg.Driver = envDumper{f.cfg.Driver.(fakeAgent), dump}
	f.cfg.Filter = Filter{Arms: []string{"B"}}
	if err := Run(context.Background(), f.cfg); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(dump)
	if strings.Contains(string(b), "SCANOSS_API_KEY") || strings.Contains(string(b), "PARENT_ONLY") || !strings.Contains(string(b), "HOME=") {
		t.Errorf("child environment:\n%s", b)
	}
	cmd, _ := os.ReadFile(filepath.Join(f.cfg.Out, "runs/repo/go-x/q1/B/1", suitee.CommandFile))
	if !strings.Contains(string(cmd), "# env: PATH LANG") || strings.Contains(string(cmd), "k-secret") || strings.Contains(string(cmd), "DUMP") && strings.Contains(string(cmd), "env.txt") {
		t.Errorf("command.txt env line: %s", cmd)
	}
}

func TestSettings(t *testing.T) {
	setting := func(s Spec) map[string]any {
		argv, _ := ClaudeCode{}.Command(s)
		for i, a := range argv {
			if a == "--settings" {
				var m map[string]any
				if err := json.Unmarshal([]byte(argv[i+1]), &m); err != nil {
					t.Fatal(err)
				}
				return m
			}
		}
		return nil
	}
	m := setting(Spec{Code: true})
	if p, _ := m["permissions"].(map[string]any); p["blockReadsOutsideWorkingDirectories"] != true || m["sandbox"] != nil {
		t.Errorf("code arm settings %v", m)
	}
	m = setting(Spec{Code: true, ShellSandbox: true})
	sb, _ := m["sandbox"].(map[string]any)
	if sb["enabled"] != true || sb["failIfUnavailable"] != true || sb["allowUnsandboxedCommands"] != false {
		t.Errorf("sandbox settings %v", m)
	}
	if setting(Spec{}) != nil {
		t.Error("an arm without code tools got settings")
	}
}

func TestSandboxUnavailableIsAnError(t *testing.T) {
	f := newFixture(t, cannedOK)
	f.cfg.Filter = Filter{Arms: []string{"A"}}
	f.cfg.ShellSandbox = true
	f.cfg.Driver = failing{f.cfg.Driver.(fakeAgent)}
	if err := Run(context.Background(), f.cfg); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(f.cfg.Out, "runs/repo/go-x/q1/A/1")
	rec := readRecord(t, dir)
	if rec.Status != suitee.StatusError || !strings.Contains(rec.Note, "sandbox required but unavailable") || !rec.ShellSandbox {
		t.Errorf("record %+v", rec)
	}
	cmd, _ := os.ReadFile(filepath.Join(dir, suitee.CommandFile))
	if !strings.Contains(string(cmd), "# shell_sandbox: true") {
		t.Errorf("command.txt: %s", cmd)
	}
}

type failing struct{ fakeAgent }

func (failing) Command(Spec) ([]string, []string) {
	return []string{"sh", "-c", "echo 'sandbox required but unavailable' >&2; exit 1"}, os.Environ()
}

func TestUsageCap(t *testing.T) {
	line := `{"type":"rate_limit_event","rate_limit_info":{"status":"allowed","resetsAt":1797863400,"unifiedWindows":{"five_hour":{"utilization":0.86,"resetsAt":1797863400},"seven_day":{"utilization":0.56,"resetsAt":1798009200}}}}`
	out, err := ClaudeCode{}.Parse(strings.NewReader(line + "\n"))
	if err != nil {
		t.Fatal(err)
	}
	if out.RateLimited {
		t.Error("an allowed rate limit event is not a rate limit")
	}
	if got := out.Usage["five_hour"]; got.Utilization != 0.86 || got.ResetsAt.Unix() != 1797863400 {
		t.Errorf("five_hour window: %+v", got)
	}
	var capped *UsageCapError
	if err := usageCap(map[string]float64{"five_hour": 0.85, "seven_day": 0.8}, out.Usage); !errors.As(err, &capped) || capped.Window != "five_hour" {
		t.Errorf("want a five_hour cap, got %v", err)
	}
	if err := usageCap(map[string]float64{"five_hour": 0.9, "seven_day": 0.8}, out.Usage); err != nil {
		t.Errorf("below every cap, got %v", err)
	}
	if err := usageCap(nil, out.Usage); err != nil {
		t.Errorf("no caps, got %v", err)
	}
}

func TestResultAfterTaskNotification(t *testing.T) {
	const answer = `{"type":"result","subtype":"success","result":"audit\n{\"claims\":[]}","num_turns":15,"duration_api_ms":2000,"modelUsage":{"m":{"outputTokens":42}}}`
	const notice = `{"type":"system","subtype":"task_notification"}`
	const trailing = `{"type":"result","subtype":"success","result":"That background job finished.","num_turns":1,"duration_api_ms":2300,"modelUsage":{"m":{"outputTokens":57}}}`
	const next = `{"type":"result","subtype":"success","result":"revised\n{\"claims\":[]}"}`
	const failed = `{"type":"result","subtype":"error","is_error":true,"result":"run failed"}`
	for _, tc := range []struct {
		name   string
		events []string
		want   string
	}{
		{"notice after answer", []string{answer, notice, `{"type":"system","subtype":"init"}`, trailing}, "audit\n{\"claims\":[]}"},
		{"notice before answer", []string{notice, answer, trailing}, "That background job finished."},
		{"revised claims", []string{answer, notice, next}, "revised\n{\"claims\":[]}"},
		{"failure", []string{answer, notice, failed}, "run failed"},
		{"no claims", []string{trailing, notice, trailing}, "That background job finished."},
		{"plain second result", []string{answer, trailing}, "That background job finished."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := (ClaudeCode{}).Parse(strings.NewReader(strings.Join(tc.events, "\n")))
			if err != nil || got.Answer != tc.want {
				t.Fatalf("answer %q, err %v, want %q", got.Answer, err, tc.want)
			}
			if tc.name == "notice after answer" && (got.Models["m"].Output != 57 || got.APISeconds != 2.3) {
				t.Fatalf("lost cumulative usage: %+v", got)
			}
		})
	}
}
