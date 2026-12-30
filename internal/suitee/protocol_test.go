package suitee

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/scanoss/crypto-benchmark/internal/check"
	"github.com/scanoss/crypto-benchmark/internal/corpus"
)

func TestRepositoryProtocol(t *testing.T) {
	r := &check.Report{}
	p := Load("../..", r)
	if len(r.Problems) != 0 {
		t.Fatalf("problems: %v", r.Problems)
	}
	if len(p.Questions) != 4 || len(p.Arms) != 3 || len(p.Tracks) != 2 || p.Repetitions != 3 {
		t.Fatalf("got %d questions, %d arms, %d tracks, %d repetitions", len(p.Questions), len(p.Arms), len(p.Tracks), p.Repetitions)
	}
	repo, _ := p.Track(TrackRepo)
	deps, _ := p.Track(TrackDeps)
	if len(repo.Entries) != 10 || len(deps.Entries) != 30 {
		t.Fatalf("entries: repo %d, deps %d", len(repo.Entries), len(deps.Entries))
	}
	for _, lang := range []corpus.Language{corpus.Java, corpus.JavaScript} {
		for _, tr := range p.Tracks {
			if s := p.SystemPromptFor(tr, lang); strings.Contains(s, "{{") {
				t.Fatalf("unfilled placeholder in %s/%s prompt", tr.ID, lang)
			}
		}
	}
	if want := fmt.Sprintf("A claim spans at most %d lines", MaxClaimSpan); !strings.Contains(p.SystemPrompt, want) {
		t.Fatalf("system prompt does not state %q", want)
	}
	js := p.SystemPromptFor(repo, corpus.JavaScript)
	if !strings.Contains(js, "JavaScript and TypeScript source files (.js, .jsx") {
		t.Fatalf("scope not filled: %s", js)
	}
}

func TestKeyDir(t *testing.T) {
	k := RunKey{Track: "repo", Entry: "go-c-x", Question: PKAudit, Arm: "B", Repetition: 2}
	if got, want := k.Dir(), "runs/repo/go-c-x/pk-audit/B/2"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

const validProtocol = `schema_version: "1"
repetitions: 3
system_prompt: "audit. Scope. {{scope}}"
questions:
  - {id: q1, prompt: "p1"}
  - {id: q2, prompt: "p2", verdicts: [a, b]}
arms:
  - {id: A, name: code, code: true}
  - {id: B, name: inv, inventory: true}
tracks:
  - {id: t1, scope: "{{language}} {{extensions}}", questions: [q1, q2], entries: [e1]}
  - {id: t2, scope: "s", questions: [q1], entries: [e2]}
`

func TestProtocolDefects(t *testing.T) {
	cases := []struct {
		name, from, to, want string
	}{
		{"valid", "", "", ""},
		{"schema", `schema_version: "1"`, `schema_version: "2"`, "schema_version"},
		{"repetitions", "repetitions: 3", "repetitions: 0", "repetitions"},
		{"empty prompt", `system_prompt: "audit. Scope. {{scope}}"`, `system_prompt: ""`, "system_prompt: is empty"},
		{"no scope placeholder", "audit. Scope. {{scope}}", "audit.", "{{scope}}"},
		{"duplicate question", "{id: q2, prompt", "{id: q1, prompt", "duplicate question id"},
		{"duplicate arm", "{id: B, name: inv", "{id: A, name: inv", "duplicate arm id"},
		{"duplicate track", "{id: t2,", "{id: t1,", "duplicate track id"},
		{"unknown question", "questions: [q1], entries: [e2]", "questions: [nope], entries: [e2]", "unknown question"},
		{"arm without code or inventory", "{id: B, name: inv, inventory: true}", "{id: B, name: inv}", "neither code nor inventory"},
		{"unknown key", "repetitions: 3", "repetitions: 3\nextra: 1", "extra"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			data := strings.Replace(validProtocol, c.from, c.to, 1)
			r := &check.Report{}
			Parse("suite-e.yaml", []byte(data), r)
			if c.want == "" {
				if len(r.Problems) != 0 {
					t.Fatalf("unexpected problems: %v", r.Problems)
				}
				return
			}
			for _, p := range r.Problems {
				if strings.Contains(p.String(), c.want) {
					return
				}
			}
			t.Fatalf("no problem mentions %q: %v", c.want, r.Problems)
		})
	}
}

func TestRepositoryPricing(t *testing.T) {
	r := &check.Report{}
	p := LoadPricing("../..", r)
	if len(r.Problems) != 0 {
		t.Fatalf("problems: %v", r.Problems)
	}
	if p.Retrieved != "2026-12-21" {
		t.Fatalf("retrieved %q", p.Retrieved)
	}
}

func TestPricingCost(t *testing.T) {
	r := &check.Report{}
	p := LoadPricing("../..", r)
	near := func(got, want float64) bool { return math.Abs(got-want) < 1e-9 }

	got, err := p.Cost("claude-sonnet-5-5", Tokens{Input: 1_000_000, Output: 100_000, CacheWrite5m: 200_000, CacheWrite1h: 100_000, CacheRead: 500_000})
	if err != nil || !near(got, 2.00+1.00+0.50+0.40+0.05) {
		t.Fatalf("sonnet cost %v, %v", got, err)
	}
	small, err := p.Cost("claude-haiku-5-5", Tokens{Input: 50_000, Output: 10_000})
	if err != nil || !near(small, 0.005+0.005) {
		t.Fatalf("haiku small tier %v, %v", small, err)
	}
	// 90k + 10k = 100k still holds the first tier; one more token switches.
	edge, _ := p.Cost("claude-haiku-5-5", Tokens{Input: 90_000, CacheRead: 10_000})
	over, _ := p.Cost("claude-haiku-5-5", Tokens{Input: 90_000, CacheRead: 10_001})
	if !near(edge, 0.009+0.0001) || !near(over, 0.045+10_001*0.05/1e6) {
		t.Fatalf("tier edge %v, over %v", edge, over)
	}
	if _, err := p.Cost("claude-unknown-9", Tokens{Input: 1}); err == nil {
		t.Fatal("unknown model priced")
	}
}

func TestPricingDefects(t *testing.T) {
	row := "{id: m, input: 1, output: 1, cache_write_5m: 1, cache_write_1h: 1, cache_read: 1}"
	cases := map[string]string{
		"missing price":  "{id: m, input: 1}",
		"never applies":  row + "\n  - " + row,
		"negative price": "{id: m, input: -1, output: 1, cache_write_5m: 1, cache_write_1h: 1, cache_read: 1}",
	}
	for name, models := range cases {
		r := &check.Report{}
		ParsePricing("p.yaml", []byte("schema_version: \"1\"\nretrieved: 2026-01-01\nmodels:\n  - "+models+"\n"), r)
		if !r.HasErrors() {
			t.Errorf("%s: no problem reported", name)
		}
	}
}
