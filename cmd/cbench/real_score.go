package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/scanoss/crypto-benchmark/internal/agentrun"
	"github.com/scanoss/crypto-benchmark/internal/agentscore"
	"github.com/scanoss/crypto-benchmark/internal/check"
	"github.com/scanoss/crypto-benchmark/internal/realscore"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

// runRealScore scores a run set of suite E's real-dependencies track.
func runRealScore(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("cbench real-score", flag.ContinueOnError)
	fs.SetOutput(stderr)
	run := fs.String("run", "", "run set directory (holds runs/)")
	deps := fs.String("deps", "", "directory of the laid-out entries, <entry>/deps")
	inv := fs.String("inventory", "", "verify served inventory digests against this directory")
	complete := fs.Bool("require-complete", false, "require the full protocol, fixed agent and matching inventories")
	root := fs.String("root", ".", "benchmark repository root")
	if fs.Parse(args) != nil {
		return 2
	}
	if *run == "" || *deps == "" {
		fmt.Fprintln(stderr, "real-score: --run and --deps are required")
		return 2
	}
	rep := &check.Report{}
	proto := suitee.LoadFile(suitee.RealProtocolPath(*root), rep)
	if rep.HasErrors() {
		printReport(rep, stderr)
		return 1
	}
	entries := map[string]*realscore.Entry{}
	for id, p := range proto.Programs {
		e, err := realscore.LoadEntry(filepath.Join(*root, "groundtruth", "E", "real"), id, p.Language, filepath.Join(*deps, id, "deps"))
		if err != nil {
			return exitOn(err, stderr)
		}
		entries[id] = e
	}
	rs, err := agentscore.LoadRunSet(*run)
	if err != nil {
		return exitOn(err, stderr)
	}
	if *complete {
		if *inv == "" {
			fmt.Fprintln(stderr, "real-score: --require-complete needs --inventory")
			return 2
		}
		if err := checkRealSet(proto, rs); err != nil {
			return exitOn(err, stderr)
		}
	}
	if *inv != "" {
		if err := agentscore.VerifyInventories(rs.Runs, *inv); err != nil {
			return exitOn(err, stderr)
		}
	}
	results, err := realscore.ScoreRuns(rs, entries)
	if err != nil {
		return exitOn(err, stderr)
	}
	md := realscore.Render(rs.ID, results, entries, proto.Arms)
	if *complete {
		breakdown, err := realscore.InventoryBreakdown(*inv, entries, results)
		if err != nil {
			return exitOn(err, stderr)
		}
		md += breakdown
	}
	if err := realscore.WriteRows(filepath.Join(*run, "runs.jsonl"), results); err != nil {
		return exitOn(err, stderr)
	}
	if err := os.WriteFile(filepath.Join(*run, "score.md"), []byte(md), 0o644); err != nil {
		return exitOn(err, stderr)
	}
	fmt.Fprintf(stdout, "scored %d runs, %d incomplete; wrote runs.jsonl and score.md in %s\n", len(results), rs.Incomplete, *run)
	return 0
}

// checkRealSet keeps partial or mixed-version data out of a published score.
func checkRealSet(p suitee.Protocol, rs agentscore.RunSet) error {
	plan, err := agentrun.BuildPlan(p, agentrun.Filter{})
	if err != nil {
		return err
	}
	if rs.Incomplete != 0 || len(rs.Runs) != len(plan) || len(rs.Runs) == 0 {
		return fmt.Errorf("real-score: have %d runs and %d incomplete, want %d complete runs", len(rs.Runs), rs.Incomplete, len(plan))
	}
	pending := make(map[suitee.RunKey]bool, len(plan))
	for _, k := range plan {
		pending[k] = true
	}
	first := rs.Runs[0].Record
	var scanner *suitee.InventoryRef
	for _, run := range rs.Runs {
		k, r := run.Key(), run.Record
		if !pending[k] {
			return fmt.Errorf("real-score: unexpected or duplicate run %s", k.Dir())
		}
		delete(pending, k)
		if r.Model != first.Model || r.Agent != first.Agent || r.AgentVersion != first.AgentVersion || r.Container != first.Container || r.Effort != first.Effort || r.PricingDate != first.PricingDate {
			return fmt.Errorf("real-score: different agent, model, effort or prices in %s", k.Dir())
		}
		arm, _ := p.Arm(k.Arm)
		if arm.Inventory != (r.Inventory != nil) {
			return fmt.Errorf("real-score: incorrect inventory access in %s", k.Dir())
		}
		if ref := r.Inventory; ref != nil {
			if scanner == nil {
				scanner = ref
			}
			if ref.Tool != scanner.Tool || ref.ToolVersion != scanner.ToolVersion || ref.RulesetVersion != scanner.RulesetVersion || ref.RulesetChecksum != scanner.RulesetChecksum {
				return fmt.Errorf("real-score: different scanner or ruleset in %s", k.Dir())
			}
		}
	}
	return nil
}
