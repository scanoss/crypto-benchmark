package agentscore

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

func TestTableRoundTripAndKey(t *testing.T) {
	var table Table
	table.Set(Row{"b", "q", "z.go", 5, 6, "RSA", VerdictSupported, "ok"})
	table.Set(Row{"a", "q", "z.go", 5, 6, " rsa", VerdictUnsupported, "line one\nline two\twith tab"})
	table.Set(Row{"a", "q", "a.go", 9, 9, "RSA", VerdictIndirect, "calls helper"})
	// Same key as the second row except for the case of the algorithm: replaces it.
	table.Set(Row{"a", "q", "z.go", 5, 6, "RSA ", VerdictSupported, "second thoughts"})
	if table.Len() != 3 {
		t.Fatalf("len %d, want 3: the algorithm is compared lowercased and trimmed", table.Len())
	}
	path := filepath.Join(t.TempDir(), "adjudication.tsv")
	if err := table.Write(path); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if lines[0] != "entry\tquestion\tfile\tstart\tend\talgorithm\tverdict\treason" || len(lines) != 4 {
		t.Fatalf("file:\n%s", data)
	}
	if !strings.HasPrefix(lines[1], "a\tq\ta.go\t") || !strings.HasPrefix(lines[2], "a\tq\tz.go\t") || !strings.HasPrefix(lines[3], "b\t") {
		t.Errorf("rows are not sorted:\n%s", data)
	}
	back, err := ReadTable(path)
	if err != nil {
		t.Fatal(err)
	}
	row, ok := back.Lookup("a", "q", suitee.Claim{File: "z.go", Start: 5, End: 6, Algorithm: "rsa"})
	if !ok || row.Verdict != VerdictSupported || row.Reason != "second thoughts" {
		t.Errorf("lookup %+v %v", row, ok)
	}
	if _, ok := back.Lookup("a", "other", suitee.Claim{File: "z.go", Start: 5, End: 6, Algorithm: "rsa"}); ok {
		t.Error("the question is part of the key")
	}
	if tab, err := ReadTable(filepath.Join(t.TempDir(), "missing.tsv")); err != nil || tab.Len() != 0 {
		t.Errorf("a missing file is an empty table: %v %d", err, tab.Len())
	}
}

func scoredResult(entry, question, arm string, rep int, outcome Outcome, c suitee.Claim) RunResult {
	rec := suitee.Record{RunKey: suitee.RunKey{Track: suitee.TrackRepo, Entry: entry, Question: question, Arm: arm, Repetition: rep}}
	return RunResult{Run: Run{Record: rec}, Score: RunScore{Scored: []ScoredClaim{{Claim: c, Outcome: outcome}}}}
}

func TestPendingDeduplicatesAndGroups(t *testing.T) {
	c1 := suitee.Claim{File: "a.go", Start: 1, End: 2, Algorithm: "RSA", What: "signature"}
	c1b := suitee.Claim{File: "a.go", Start: 1, End: 2, Algorithm: "rsa", What: "key"}
	c2 := suitee.Claim{File: "a.go", Start: 9, End: 9, Algorithm: "MD5"}
	c3 := suitee.Claim{File: "b.go", Start: 3, End: 3, Algorithm: "MD5"}
	results := []RunResult{
		scoredResult("e", "pk-audit", "A", 1, PendingOutcome, c1),
		scoredResult("e", "pk-audit", "B", 2, PendingOutcome, c1b),
		scoredResult("e", "pk-audit", "C", 3, PendingOutcome, c2),
		scoredResult("e", "pk-audit", "A", 1, PendingOutcome, c3),
		scoredResult("e", "pk-audit", "A", 1, Matched, suitee.Claim{File: "m.go", Start: 1, End: 1}),
		scoredResult("e", "md5-sha1", "A", 1, PendingOutcome, c1),
	}
	groups := Pending(results)
	if len(groups) != 3 {
		t.Fatalf("groups %+v", groups)
	}
	if g := groups[0]; g.Question != "md5-sha1" || len(g.Claims) != 1 {
		t.Errorf("first group %+v", g)
	}
	if g := groups[1]; g.File != "a.go" || len(g.Claims) != 2 || g.Claims[0].Start != 1 {
		t.Errorf("second group %+v", g)
	}
	if g := groups[2]; g.File != "b.go" || len(g.Claims) != 1 {
		t.Errorf("third group %+v", g)
	}
}

func testJudgeInput() JudgeInput {
	return JudgeInput{
		Question:        func(id string) string { return "QUESTION-TEXT of " + id },
		UseDefinition:   "What a use is. USE-TEXT",
		AssetDefinition: "ASSET-TEXT",
		Workdir:         func(entry string) string { return "/checkout/" + entry },
	}
}

func replyFor(n int, verdict string) string {
	var items []string
	for i := 1; i <= n; i++ {
		items = append(items, fmt.Sprintf(`{"n": %d, "verdict": %q, "reason": "r%d"}`, i, verdict, i))
	}
	return "Reading the file.\n```json\n{\"verdicts\": [" + strings.Join(items, ",") + "]}\n```"
}

func TestJudgePromptIsBlindAndComplete(t *testing.T) {
	var mu sync.Mutex
	var prompts, systems, dirs []string
	adj := func(ctx context.Context, workdir, system, prompt string) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		prompts, systems, dirs = append(prompts, prompt), append(systems, system), append(dirs, workdir)
		return replyFor(2, VerdictSupported), nil
	}
	g := Group{Entry: "go-c-ollama", Question: suitee.PKAudit, File: "auth/auth.go", Claims: []GroupClaim{
		{Start: 12, End: 14, Algorithm: "RSA", What: "signature"},
		{Start: 30, End: 30, Algorithm: "ECDSA", What: "key-generation", Sample: true},
	}}
	res := Judge(context.Background(), []Group{g}, adj, 2, testJudgeInput())
	if len(res.Failed) != 0 || len(res.Verdicts) != 2 {
		t.Fatalf("%+v", res)
	}
	p := prompts[0]
	for _, want := range []string{"QUESTION-TEXT of pk-audit", "USE-TEXT", "ASSET-TEXT", "auth/auth.go", "1. lines 12-14", `algorithm "RSA"`, "2. lines 30", "supported_indirect", "same family"} {
		if !strings.Contains(p, want) {
			t.Errorf("prompt lacks %q", want)
		}
	}
	for _, banned := range []string{"arm", "Arm", "repetition", "run ", "sonnet", "claude", "inventory", "sample", "Sample"} {
		if strings.Contains(p+systems[0], banned) {
			t.Errorf("prompt or system prompt names %q", banned)
		}
	}
	if dirs[0] != "/checkout/go-c-ollama" {
		t.Errorf("workdir %q", dirs[0])
	}
	if !res.Verdicts[1].Claim.Sample {
		t.Error("the sample flag travels with the verdict")
	}
}

func TestJudgeRetriesOnceThenLeavesTheGroupFailed(t *testing.T) {
	calls := 0
	bad := func(ctx context.Context, w, s, p string) (string, error) {
		calls++
		return "I could not decide.", nil
	}
	g := Group{Entry: "e", Question: "pqc-ready", File: "a.go", Claims: []GroupClaim{{Start: 1, End: 1, Algorithm: "RSA"}}}
	res := Judge(context.Background(), []Group{g}, bad, 1, testJudgeInput())
	if calls != 2 || len(res.Failed) != 1 || len(res.Verdicts) != 0 {
		t.Errorf("calls %d, %+v", calls, res)
	}

	calls = 0
	flaky := func(ctx context.Context, w, s, p string) (string, error) {
		calls++
		if calls == 1 {
			return replyFor(1, VerdictSupported), nil // lacks the second claim
		}
		return replyFor(2, VerdictUnsupported), nil
	}
	g.Claims = append(g.Claims, GroupClaim{Start: 5, End: 5, Algorithm: "RSA"})
	res = Judge(context.Background(), []Group{g}, flaky, 1, testJudgeInput())
	if calls != 2 || len(res.Failed) != 0 || len(res.Verdicts) != 2 || res.Verdicts[0].Result != VerdictUnsupported {
		t.Errorf("calls %d, %+v", calls, res)
	}

	calls = 0
	errs := func(ctx context.Context, w, s, p string) (string, error) {
		calls++
		return "", fmt.Errorf("rate limited")
	}
	res = Judge(context.Background(), []Group{g}, errs, 1, testJudgeInput())
	if calls != 2 || len(res.Failed) != 1 {
		t.Errorf("calls %d, %+v", calls, res)
	}
}

func TestJudgeParsesLenientReplies(t *testing.T) {
	g := Group{Entry: "e", Question: "pqc-ready", File: "a.go", Claims: []GroupClaim{{Start: 1, End: 1}, {Start: 2, End: 2}, {Start: 3, End: 3}}}
	replies := map[string]string{
		"bool":   "```json\n{\"verdicts\": [{\"n\": 1, \"supported\": true}, {\"n\": 2, \"supported\": false, \"reason\": \"x\"}, {\"n\": 3, \"verdict\": \"Supported-Indirect\"}]}\n```\ndone",
		"bare":   "{\"verdicts\": [{\"n\": 1, \"verdict\": \"supported\"}, {\"n\": 2, \"verdict\": \"unsupported\"}, {\"n\": 3, \"verdict\": \"supported_indirect\"}]}",
		"two":    "```json\n{\"verdicts\": []}\n```\n" + "```json\n{\"verdicts\": [{\"n\": 1, \"verdict\": \"supported\"}, {\"n\": 2, \"verdict\": \"unsupported\"}, {\"n\": 3, \"verdict\": \"supported_indirect\"}]}\n```",
		"string": "```json\n{\"verdicts\": [{\"n\": \"1\", \"verdict\": \"supported\"}, {\"n\": 2, \"verdict\": \"unsupported\"}, {\"n\": 3, \"verdict\": \"supported_indirect\"}]}\n```",
	}
	for name, reply := range replies {
		vs, ok := parseVerdicts(reply, g)
		if !ok || len(vs) != 3 {
			t.Errorf("%s: ok=%v %v", name, ok, vs)
			continue
		}
		if vs[0].Result != VerdictSupported || vs[1].Result != VerdictUnsupported || vs[2].Result != VerdictIndirect {
			t.Errorf("%s: %v", name, vs)
		}
	}
	if _, ok := parseVerdicts("```json\n{\"verdicts\": [{\"n\": 1, \"verdict\": \"maybe\"}]}\n```", g); ok {
		t.Error("an unknown verdict value is no verdict")
	}
}

func TestPromptFingerprintTracksEveryFixedText(t *testing.T) {
	a := testJudgeInput()
	b := testJudgeInput()
	b.AssetDefinition = "other"
	if a.PromptSHA256() == b.PromptSHA256() || a.PromptSHA256() != testJudgeInput().PromptSHA256() {
		t.Error("the fingerprint must depend on the definitions and be stable")
	}
}

func TestSectionAndUseDefinition(t *testing.T) {
	md := "# T\n\n## What is an asset\n\nBody one.\n\n- item\n\n## Next\n\nOther.\n"
	got, ok := Section(md, "What is an asset")
	if !ok || got != "Body one.\n\n- item" {
		t.Errorf("section %q %v", got, ok)
	}
	if _, ok := Section(md, "Missing"); ok {
		t.Error("missing heading")
	}
	sys := "Intro.\n\nWhat a use is. One call.\nMore of it.\n\nAnswer format. x"
	if got, ok := UseDefinition(sys); !ok || got != "What a use is. One call.\nMore of it." {
		t.Errorf("use definition %q %v", got, ok)
	}
}
