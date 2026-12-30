package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"

	"github.com/scanoss/crypto-benchmark/internal/agentscore"
	"github.com/scanoss/crypto-benchmark/internal/check"
)

const defaultInventoryDir = "results/agents/suite-e/inventory"

// loadScoreEnv loads the protocol, manifest and ground truth that scoring
// reads, and the run set with its adjudication table.
func loadScoreEnv(root, runDir, corpusDir string, stderr io.Writer) (*agentscore.Env, agentscore.RunSet, error) {
	r := &check.Report{}
	env := agentscore.NewEnv(root, corpusDir, r)
	if r.HasErrors() {
		printReport(r, stderr)
		return nil, agentscore.RunSet{}, errors.New("the protocol or the manifest is invalid; run cbench validate")
	}
	rs, err := agentscore.LoadRunSet(runDir)
	if err != nil {
		return nil, rs, err
	}
	if env.Table, err = agentscore.ReadTable(filepath.Join(runDir, agentscore.AdjudicationFile)); err != nil {
		return nil, rs, err
	}
	return env, rs, nil
}

// runAgentJudge adjudicates the pending claims of a run set and judges the
// ground-truth agreement sample.
func runAgentJudge(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("cbench agent-judge", flag.ContinueOnError)
	fs.SetOutput(stderr)
	runDir := fs.String("run", "", "run set directory (holds runs/)")
	corpusDir := fs.String("corpus", "", "directory of the repo track's checkouts, DIR/<entry>")
	model := fs.String("model", "", "adjudicator model; empty leaves the choice to the agent")
	effort := fs.String("effort", "", "adjudicator effort; empty leaves the choice to the agent")
	parallel := fs.Int("parallel", 4, "adjudicator sessions at once")
	root := fs.String("root", ".", "benchmark repository root")
	dry := fs.Bool("dry-run", false, "only print how many groups and claims are pending")
	if fs.Parse(args) != nil {
		return 2
	}
	if *runDir == "" || *corpusDir == "" || *parallel < 1 {
		fmt.Fprintln(stderr, "agent-judge: --run and --corpus are required and --parallel must be at least 1")
		return 2
	}
	env, rs, err := loadScoreEnv(*root, *runDir, *corpusDir, stderr)
	if err != nil {
		return exitOn(err, stderr)
	}
	in, err := judgeInput(*root, env, *corpusDir)
	if err != nil {
		return exitOn(err, stderr)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	sum, err := agentscore.JudgeRunSet(ctx, env, rs, claudeAdjudicator(*model, *effort), in,
		agentscore.JudgeOptions{Model: *model, Effort: *effort, Parallel: *parallel, DryRun: *dry})
	if err != nil {
		return exitOn(err, stderr)
	}
	if *dry {
		fmt.Fprintln(stdout, sum)
		return 0
	}
	fmt.Fprintf(stdout, "%s; judged %d claims\n", sum, sum.Judged)
	if len(sum.Failed) > 0 {
		for _, g := range sum.Failed {
			fmt.Fprintf(stderr, "agent-judge: no usable verdicts for %s %s %s (%d claims); left pending\n", g.Entry, g.Question, g.File, len(g.Claims))
		}
		return 1
	}
	return 0
}

func judgeInput(root string, env *agentscore.Env, corpusDir string) (agentscore.JudgeInput, error) {
	use, ok := agentscore.UseDefinition(env.Protocol.SystemPrompt)
	if !ok {
		return agentscore.JudgeInput{}, errors.New("corpus/suite-e.yaml: the system prompt has no \"What a use is.\" paragraph")
	}
	guide, err := os.ReadFile(filepath.Join(root, "docs", "annotation-guide.md"))
	if err != nil {
		return agentscore.JudgeInput{}, err
	}
	asset, ok := agentscore.Section(string(guide), "What is an asset")
	if !ok {
		return agentscore.JudgeInput{}, errors.New("docs/annotation-guide.md: no \"What is an asset\" section")
	}
	return agentscore.JudgeInput{
		Question: func(id string) string {
			q, _ := env.Protocol.Question(id)
			return q.Prompt
		},
		UseDefinition:   use,
		AssetDefinition: asset,
		Workdir:         func(entry string) string { return filepath.Join(corpusDir, entry) },
	}, nil
}

// claudeAdjudicator runs one read-only Claude Code session per group, in the
// checkout, with the environment of a fresh agent.
func claudeAdjudicator(model, effort string) agentscore.Adjudicator {
	return func(ctx context.Context, workdir, system, prompt string) (string, error) {
		args := []string{"-p", "--safe-mode", "--strict-mcp-config", "--no-session-persistence", "--output-format", "json"}
		if model != "" {
			args = append(args, "--model", model)
		}
		if effort != "" {
			args = append(args, "--effort", effort)
		}
		args = append(args, "--system-prompt", system, "--tools", "Read,Grep,Glob", "--allowedTools", "Read Grep Glob",
			"--permission-mode", "dontAsk", prompt)
		cmd := exec.CommandContext(ctx, "claude", args...)
		cmd.Dir = workdir
		cmd.Env = judgeEnv(os.Environ())
		var out, errb bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &errb
		if err := cmd.Run(); err != nil {
			return "", fmt.Errorf("claude: %w: %s", err, strings.TrimSpace(errb.String()))
		}
		var reply struct {
			Result  string `json:"result"`
			IsError bool   `json:"is_error"`
		}
		if err := json.Unmarshal(out.Bytes(), &reply); err != nil {
			return "", fmt.Errorf("claude: output is not JSON: %w", err)
		}
		if reply.IsError {
			return "", fmt.Errorf("claude: %s", reply.Result)
		}
		return reply.Result, nil
	}
}

// judgeEnv drops every variable whose name starts with CLAUDE, so the session
// uses the logged-in subscription and not a parent session's state, and turns
// the nested-session guard off.
func judgeEnv(env []string) []string {
	var out []string
	for _, kv := range env {
		if !strings.HasPrefix(kv, "CLAUDE") {
			out = append(out, kv)
		}
	}
	return append(out, "CLAUDE_CODE_DISABLE_NESTED_SESSION_ID=1")
}

// runAgentScore scores a run set and writes runs.jsonl, items.tsv and score.md.
func runAgentScore(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("cbench agent-score", flag.ContinueOnError)
	fs.SetOutput(stderr)
	runDir := fs.String("run", "", "run set directory (holds runs/)")
	corpusDir := fs.String("corpus", "", "directory of the repo track's checkouts, DIR/<entry>")
	inventory := fs.String("inventory", "", "inventory directory, holding <entry>.json and scans.tsv (relative paths are under --root)")
	root := fs.String("root", ".", "benchmark repository root")
	if fs.Parse(args) != nil {
		return 2
	}
	if *runDir == "" || *corpusDir == "" {
		fmt.Fprintln(stderr, "agent-score: --run and --corpus are required")
		return 2
	}
	invDir := *inventory
	if invDir == "" {
		invDir = defaultInventoryDir // the frozen run sets predate scan-set.txt
		marker, err := os.ReadFile(filepath.Join(*runDir, "scan-set.txt"))
		if err == nil {
			set := strings.TrimSpace(string(marker))
			if set == "" || filepath.Base(set) != set {
				return exitOn(errors.New("invalid scan-set.txt"), stderr)
			}
			invDir += "-" + set
		} else if !os.IsNotExist(err) {
			return exitOn(err, stderr)
		}
	}
	if !filepath.IsAbs(invDir) {
		invDir = filepath.Join(*root, invDir)
	}
	env, rs, err := loadScoreEnv(*root, *runDir, *corpusDir, stderr)
	if err != nil {
		return exitOn(err, stderr)
	}
	if err := agentscore.VerifyInventories(rs.Runs, invDir); err != nil {
		return exitOn(err, stderr)
	}
	results, err := env.ScoreAll(rs)
	if err != nil {
		return exitOn(err, stderr)
	}
	items, err := agentscore.BuildItems(env, results, invDir)
	if err != nil {
		return exitOn(err, stderr)
	}
	scans, err := agentscore.LoadScans(filepath.Join(invDir, agentscore.ScansFile))
	if err != nil {
		return exitOn(err, stderr)
	}
	agree, err := agentscore.ReadAgreement(filepath.Join(*runDir, agentscore.AgreementFile))
	if err != nil {
		return exitOn(err, stderr)
	}
	in := agentscore.ReportInput{
		RunSet: rs, Results: results, Protocol: env.Protocol, Manifest: env.Manifest, Items: items,
		Scans: scans, Agreement: agentscore.Agreement(agree), Judge: readJudgeMeta(*runDir),
	}
	var armIDs []string
	for _, a := range env.Protocol.Arms {
		armIDs = append(armIDs, a.ID)
	}
	for _, step := range []error{
		agentscore.WriteRunsJSONL(filepath.Join(*runDir, "runs.jsonl"), results),
		agentscore.WriteItems(filepath.Join(*runDir, "items.tsv"), items, armIDs),
		os.WriteFile(filepath.Join(*runDir, "score.md"), []byte(agentscore.Render(in)), 0o644),
	} {
		if step != nil {
			return exitOn(step, stderr)
		}
	}
	pending := 0
	for _, res := range results {
		pending += res.Score.Pending
	}
	fmt.Fprintf(stdout, "scored %d runs; wrote runs.jsonl, items.tsv and score.md in %s\n", len(results), *runDir)
	if pending > 0 {
		fmt.Fprintf(stdout, "note: %d claims are pending adjudication and count in neither supported nor unsupported; run cbench agent-judge and score again\n", pending)
	}
	return 0
}

func readJudgeMeta(runDir string) *agentscore.JudgeMeta {
	data, err := os.ReadFile(filepath.Join(runDir, agentscore.JudgeMetaFile))
	if err != nil {
		return nil
	}
	var m agentscore.JudgeMeta
	if json.Unmarshal(data, &m) != nil {
		return nil
	}
	return &m
}
