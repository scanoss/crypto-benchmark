package main

import (
	"compress/gzip"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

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
	project := fs.String("inventory-entry", "", "measure inventory evidence for one entry without scoring agent runs")
	additions := fs.Bool("supplement-check", false, "audit source-checked additions to code-only answers (TSV, read only, requires a control follow-up)")
	components := fs.Bool("component-check", false, "audit file matches with an unresolved component or a conflicting version (TSV, read only)")
	unlocated := fs.Bool("unlocated", false, "trace claims without a matching source file to served inventory positions (TSV, read only)")
	diagnose := fs.Bool("diagnose", false, "write site evidence as TSV to stdout without changing the saved score (requires --inventory)")
	follow := fs.String("follow-up", "", "require control (A/C) or coverage (C+) runs, with go- or java- prefix for a recovery check")
	complete := fs.Bool("require-complete", false, "require the full protocol, fixed agent and matching inventories")
	root := fs.String("root", ".", "benchmark repository root")
	if fs.Parse(args) != nil {
		return 2
	}
	switch *follow {
	case "":
	case "control", "coverage", "go-control", "go-coverage", "java-control", "java-coverage":
		*complete = true
	default:
		fmt.Fprintln(stderr, "real-score: --follow-up must be control or coverage, optionally prefixed by go- or java-")
		return 2
	}
	if *components && (*diagnose || *additions || *unlocated || *project != "" || *inv == "") {
		fmt.Fprintln(stderr, "real-score: --component-check requires --inventory and no other diagnostic")
		return 2
	}
	if *additions && (!strings.HasSuffix(*follow, "control") || *diagnose || *unlocated || *project != "") {
		fmt.Fprintln(stderr, "real-score: --supplement-check requires a control follow-up and no other diagnostic")
		return 2
	}
	if *complete && *inv == "" {
		fmt.Fprintln(stderr, "real-score: a complete run set requires --inventory")
		return 2
	}
	if *unlocated && (*diagnose || *inv == "") {
		fmt.Fprintln(stderr, "real-score: --unlocated requires --inventory and cannot be combined with --diagnose")
		return 2
	}
	if *diagnose && *inv == "" {
		fmt.Fprintln(stderr, "real-score: --diagnose requires --inventory")
		return 2
	}
	if *project != "" {
		if *run != "" || *complete || *diagnose || *unlocated || *inv == "" || *deps == "" {
			fmt.Fprintln(stderr, "real-score: --inventory-entry takes only --deps, --inventory and an optional --root")
			return 2
		}
	} else if *run == "" || *deps == "" {
		fmt.Fprintln(stderr, "real-score: --run and --deps are required")
		return 2
	}
	rep := &check.Report{}
	proto := suitee.LoadFile(suitee.RealProtocolPath(*root), rep)
	if rep.HasErrors() {
		printReport(rep, stderr)
		return 1
	}
	if *follow != "" {
		proto = followUpProtocol(proto, *follow)
	}
	entries := map[string]*realscore.Entry{}
	for id, p := range proto.Programs {
		if *project != "" && id != *project {
			continue
		}
		e, err := realscore.LoadEntry(filepath.Join(*root, "groundtruth", "E", "real"), id, p.Language, filepath.Join(*deps, id, "deps"))
		if err != nil {
			return exitOn(err, stderr)
		}
		entries[id] = e
	}
	if *project != "" {
		if entries[*project] == nil {
			fmt.Fprintln(stderr, "real-score: unknown inventory entry", *project)
			return 2
		}
		return exitOn(realscore.WriteInventoryEvidence(stdout, *inv, *project, entries[*project]), stderr)
	}
	rs, err := agentscore.LoadRunSet(*run)
	if err != nil {
		return exitOn(err, stderr)
	}
	if *complete {
		if err := checkRealSet(proto, rs); err != nil {
			return exitOn(err, stderr)
		}
	}
	if *inv != "" {
		if err := agentscore.VerifyInventories(rs.Runs, *inv); err != nil {
			return exitOn(err, stderr)
		}
	}
	if *follow != "" {
		for _, run := range rs.Runs {
			if err := checkFollowUpTranscript(rs.Dir, run); err != nil {
				return exitOn(err, stderr)
			}
		}
		for id := range entries {
			if err := realscore.CheckCoverage(*inv, id, strings.HasSuffix(*follow, "coverage")); err != nil {
				return exitOn(err, stderr)
			}
		}
	}
	if *components {
		return exitOn(realscore.WriteComponentCheck(stdout, entries, rs), stderr)
	}
	if *additions {
		return exitOn(realscore.WriteAdditions(stdout, *inv, entries, rs), stderr)
	}
	if *unlocated {
		return exitOn(realscore.WriteUnlocated(stdout, *inv, entries, rs), stderr)
	}
	results, err := realscore.ScoreRuns(rs, entries)
	if err != nil {
		return exitOn(err, stderr)
	}
	if *diagnose {
		return exitOn(realscore.WriteEvidence(stdout, *inv, entries, results), stderr)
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
	return checkRunPlan(p, rs, nil)
}

// followUpProtocol narrows the run plan, leaving all key and scoring rules
// unchanged. C+ has the same access permissions and run key as C.
func followUpProtocol(p suitee.Protocol, cohort string) suitee.Protocol {
	p.Repetitions = 3
	if group, condition, ok := strings.Cut(cohort, "-"); ok {
		cohort = condition
		entries := map[string][]string{
			"go":   {"go-r-memos", "go-r-rclone"},
			"java": {"java-r-conductor"},
		}[group]
		p.Tracks = slices.Clone(p.Tracks)
		p.Tracks[0].Entries = entries
		p.Programs = maps.Clone(p.Programs)
		maps.DeleteFunc(p.Programs, func(id string, _ suitee.Program) bool {
			return !slices.Contains(entries, id)
		})
	}
	var arms []suitee.Arm
	for _, arm := range p.Arms {
		if arm.ID == "C" || (arm.ID == "A" && cohort == "control") {
			if cohort == "coverage" {
				arm.Name = "code and coverage-aware inventory (C+)"
			}
			arms = append(arms, arm)
		}
	}
	p.Arms = arms
	return p
}

// The follow-up can have a notification after a valid answer. Re-parse the
// stream with the same rule and check both the answer and final usage.
func checkFollowUpTranscript(dir string, run agentscore.Run) error {
	r := run.Record
	f, err := os.Open(filepath.Join(dir, run.Key().Dir(), suitee.TranscriptFile))
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gz.Close()
	out, err := (agentrun.ClaudeCode{}).Parse(gz)
	if err != nil {
		return err
	}
	if !out.Started || out.InventoryUp != (r.Arm != "A") {
		return fmt.Errorf("real-score: transcript disagrees with inventory access in %s", run.Key().Dir())
	}
	if !out.HasResult || out.Answer != run.Answer || out.CostUSD != r.CostReported ||
		out.Turns != r.Turns || out.APISeconds != r.APISeconds || out.Denials != r.Denials ||
		!maps.Equal(out.Models, r.Tokens) || !maps.Equal(out.ToolCalls(), r.ToolCalls) {
		return fmt.Errorf("real-score: transcript disagrees with saved answer or usage in %s", run.Key().Dir())
	}
	return nil
}
