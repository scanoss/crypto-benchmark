package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/scanoss/crypto-benchmark/internal/agentrun"
	"github.com/scanoss/crypto-benchmark/internal/check"
	"github.com/scanoss/crypto-benchmark/internal/corpus"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

func splitList(s string) []string {
	var out []string
	for _, v := range strings.Split(s, ",") {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}

func runAgentRun(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("cbench agent-run", flag.ContinueOnError)
	fs.SetOutput(stderr)
	root := fs.String("root", ".", "benchmark repository root")
	protocol := fs.String("protocol", "", "protocol file (default ROOT/corpus/suite-e.yaml)")
	out := fs.String("out", "", "run set directory, e.g. results/agents/suite-e/RUN_ID")
	model := fs.String("model", "", "model the agent runs")
	agent := fs.String("agent", "claude-code", "agent driver")
	effort := fs.String("effort", "", "reasoning effort the agent is asked for")
	corpusDir := fs.String("corpus", "", "directory cbench fetch materialized repositories into (repo track)")
	depsDir := fs.String("deps", "", "directory of built entries, one per entry id (deps and real tracks)")
	invDir := fs.String("inventory", "", "directory of inventory files, <entry>.json")
	tracks := fs.String("track", "", "comma-separated tracks")
	entries := fs.String("entry", "", "comma-separated entry ids")
	questions := fs.String("question", "", "comma-separated question ids")
	arms := fs.String("arm", "", "comma-separated arm ids")
	reps := fs.Int("repetitions", 0, "repetitions of every run (default: the protocol's)")
	parallel := fs.Int("parallel", 1, "runs in parallel")
	timeout := fs.Duration("timeout", agentrun.DefaultTimeout, "time limit of one run")
	budget := fs.Float64("max-budget-usd", agentrun.DefaultBudgetUSD, "spending limit of one run")
	var pathDirs dirList
	fs.Var(&pathDirs, "path-dir", "extra directory on the agent's PATH (repeatable); the agent gets no other environment")
	sandbox := fs.Bool("shell-sandbox", false, "run the agent's shell in its sandbox (no network, writes confined); fails where the host forbids it")
	image := fs.String("container", "", "run each agent in a container of this image (docker/suite-e-agent), signed in with this machine's Claude Code login; needs a static cbench")
	stopAt := fs.String("stop-at-usage", "", "stop the run set once a usage window of the provider reaches a share, e.g. five_hour=0.85,seven_day=0.8; rerun to continue")
	dry := fs.Bool("dry-run", false, "print the plan and the first command, run nothing")
	if fs.Parse(args) != nil {
		return 2
	}
	if *out == "" || *model == "" {
		fmt.Fprintln(stderr, "agent-run: --out and --model are required")
		return 2
	}
	if *image != "" && (*sandbox || len(pathDirs) > 0 || *agent != "claude-code") {
		fmt.Fprintln(stderr, "agent-run: --container runs claude-code only, and excludes --shell-sandbox and --path-dir")
		return 2
	}
	driver, ok := agentrun.Drivers[*agent]
	if !ok {
		names := make([]string, 0, len(agentrun.Drivers))
		for n := range agentrun.Drivers {
			names = append(names, n)
		}
		sort.Strings(names)
		fmt.Fprintf(stderr, "agent-run: unknown --agent %q (have %s)\n", *agent, strings.Join(names, ", "))
		return 2
	}

	rep := &check.Report{}
	if *protocol == "" {
		*protocol = suitee.ProtocolPath(*root)
	}
	proto := suitee.LoadFile(*protocol, rep)
	pricing := suitee.LoadPricing(*root, rep)
	manifest := corpus.Load(*root, "", rep)
	if rep.HasErrors() {
		printReport(rep, stderr)
		return 1
	}
	self, err := os.Executable()
	if err != nil {
		return exitOn(err, stderr)
	}
	caps, err := parseUsageCaps(*stopAt)
	if err != nil {
		fmt.Fprintln(stderr, "agent-run:", err)
		return 2
	}
	cfg := agentrun.Config{
		Root: *root, Out: *out, Driver: driver, Model: *model, Effort: *effort,
		CorpusDir: *corpusDir, DepsDir: *depsDir, InventoryDir: *invDir, CbenchBin: self,
		PathDirs: pathDirs, ShellSandbox: *sandbox, Timeout: *timeout, MaxBudgetUSD: *budget, Parallel: *parallel,
		Filter: agentrun.Filter{Tracks: splitList(*tracks), Entries: splitList(*entries),
			Questions: splitList(*questions), Arms: splitList(*arms), Repetitions: *reps},
		Pricing: pricing, Protocol: proto, Manifest: manifest, Stdout: stdout, StopAtUsage: caps,
	}

	if *image != "" {
		cfg.Container = &agentrun.Container{Image: *image, Cbench: self, Token: agentrun.HostToken()}
	}

	if *dry {
		plan, err := agentrun.BuildPlan(proto, cfg.Filter)
		if err != nil {
			fmt.Fprintln(stderr, "agent-run:", err)
			return 2
		}
		for _, k := range plan {
			fmt.Fprintln(stdout, k.Dir())
		}
		spec, err := cfg.Resolve(plan[0])
		if err != nil {
			return exitOn(err, stderr)
		}
		argv, _ := driver.Command(spec)
		if cfg.Container != nil {
			argv, _ = cfg.Container.Command(driver, spec, "NAME", "")
		}
		fmt.Fprintf(stdout, "\n%d runs. first command, in %s:\n%s\n", len(plan), orDefault(spec.Workdir, "a fresh empty directory"), agentrun.ShellQuote(argv))
		return 0
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	start := time.Now()
	if err := agentrun.Run(ctx, cfg); err != nil {
		fmt.Fprintln(stderr, "agent-run:", err)
		var limited *agentrun.RateLimitedError
		var capped *agentrun.UsageCapError
		if errors.As(err, &limited) || errors.As(err, &capped) {
			return exitPaused
		}
		return 1
	}
	fmt.Fprintf(stdout, "done in %s\n", time.Since(start).Round(time.Second))
	return 0
}

// exitPaused is the exit code of a run set that a rate limit or a usage cap
// stopped: nothing failed, and a rerun continues it.
const exitPaused = 3

// parseUsageCaps reads "window=share,window=share".
func parseUsageCaps(s string) (map[string]float64, error) {
	caps := map[string]float64{}
	for _, part := range strings.Split(s, ",") {
		if part = strings.TrimSpace(part); part == "" {
			continue
		}
		name, value, ok := strings.Cut(part, "=")
		share, err := strconv.ParseFloat(value, 64)
		if !ok || name == "" || err != nil || share <= 0 || share > 1 {
			return nil, fmt.Errorf("--stop-at-usage: %q is not window=share with a share in (0, 1]", part)
		}
		caps[name] = share
	}
	return caps, nil
}

func orDefault(s, d string) string {
	if s == "" {
		return d
	}
	return s
}

type dirList []string

func (d *dirList) String() string { return strings.Join(*d, ",") }
func (d *dirList) Set(v string) error {
	abs, err := filepath.Abs(v)
	if err != nil {
		return err
	}
	*d = append(*d, abs)
	return nil
}
