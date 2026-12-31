package main

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/scanoss/crypto-benchmark/internal/agentrun"
	"github.com/scanoss/crypto-benchmark/internal/agentscore"
	"github.com/scanoss/crypto-benchmark/internal/check"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

func TestCheckRealSet(t *testing.T) {
	rep := &check.Report{}
	p := suitee.LoadFile(suitee.RealProtocolPath(filepath.Join("..", "..")), rep)
	plan, err := agentrun.BuildPlan(p, agentrun.Filter{})
	if err != nil || rep.HasErrors() || len(plan) != 135 {
		t.Fatalf("plan: %v, %d", err, len(plan))
	}
	rs := agentscore.RunSet{}
	for _, k := range plan {
		r := suitee.Record{RunKey: k, AgentVersion: "1", Model: "m"}
		if a, _ := p.Arm(k.Arm); a.Inventory {
			r.Inventory = &suitee.InventoryRef{ToolVersion: "1", RulesetVersion: "r"}
		}
		rs.Runs = append(rs.Runs, agentscore.Run{Record: r})
	}
	if err := checkRealSet(p, rs); err != nil {
		t.Fatal(err)
	}
	rs.Runs[0].Record.Model = "other"
	if err := checkRealSet(p, rs); err == nil {
		t.Fatal("mixed models passed")
	}
	rs.Runs[0] = rs.Runs[1]
	if err := checkRealSet(p, rs); err == nil {
		t.Fatal("duplicate key passed")
	}
	rs.Runs = rs.Runs[1:]
	if err := checkRealSet(p, rs); err == nil {
		t.Fatal("incomplete set passed")
	}
}

func TestRealScoreOptions(t *testing.T) {
	for _, args := range [][]string{
		{"--component-check"}, {"--component-check", "--inventory", "unused", "--diagnose"},
		{"--component-check", "--inventory", "unused", "--unlocated"},
		{"--component-check", "--inventory-entry", "e", "--inventory", "unused"},
		{"--component-check", "--supplement-check", "--follow-up", "control", "--inventory", "unused"},
		{"--diagnose"}, {"--unlocated"}, {"--unlocated", "--diagnose", "--inventory", "unused"},
		{"--follow-up", "control"}, {"--follow-up", "unknown", "--inventory", "unused"},
		{"--supplement-check"}, {"--supplement-check", "--follow-up", "coverage", "--inventory", "unused"},
		{"--supplement-check", "--follow-up", "go-control", "--inventory", "unused", "--unlocated"},
		{"--supplement-check", "--follow-up", "control", "--inventory", "unused", "--diagnose"},
	} {
		var err bytes.Buffer
		if status := runRealScore(args, io.Discard, &err); status != 2 || !strings.Contains(err.String(), args[0]) && !strings.Contains(err.String(), "--inventory") {
			t.Errorf("%v returned %d and %s", args, status, err.String())
		}
	}
}

func TestFollowUpPlans(t *testing.T) {
	rep := &check.Report{}
	p := suitee.LoadFile(suitee.RealProtocolPath(filepath.Join("..", "..")), rep)
	for name, n := range map[string]int{"control": 54, "coverage": 27, "go-control": 12, "go-coverage": 6, "java-control": 6, "java-coverage": 3} {
		q := followUpProtocol(p, name)
		plan, err := agentrun.BuildPlan(q, agentrun.Filter{})
		if rep.HasErrors() || err != nil || len(plan) != n {
			t.Fatalf("%s: %v, %d", name, err, len(plan))
		}
		var rs agentscore.RunSet
		for _, k := range plan {
			if strings.HasPrefix(name, "go-") && k.Entry != "go-r-memos" && k.Entry != "go-r-rclone" {
				t.Fatalf("unexpected recovery entry %s", k.Entry)
			}
			if strings.HasPrefix(name, "java-") && k.Entry != "java-r-conductor" {
				t.Fatalf("unexpected Java entry %s", k.Entry)
			}
			if k.Repetition > 3 || (k.Arm != "C" && !(strings.HasSuffix(name, "control") && k.Arm == "A")) {
				t.Fatal(k)
			}
			r := suitee.Record{RunKey: k}
			if k.Arm == "C" {
				r.Inventory = &suitee.InventoryRef{ToolVersion: "1"}
			}
			rs.Runs = append(rs.Runs, agentscore.Run{Record: r})
		}
		if err := checkRealSet(q, rs); err != nil {
			t.Fatal(err)
		}
		if len(p.Programs) != 9 || len(p.Tracks[0].Entries) != 9 {
			t.Fatal("filter modified original protocol")
		}
		if err := checkRealSet(p, rs); err == nil {
			t.Fatal("follow-up accepted as the original cohort")
		}
		rs.Runs[0].Record.Repetition = 4
		if err := checkRealSet(q, rs); err == nil {
			t.Fatal("wrong repetition accepted")
		}
	}
}

func TestFollowUpTranscript(t *testing.T) {
	dir := t.TempDir()
	k := suitee.RunKey{Track: "real", Entry: "app", Arm: "C", Repetition: 1, Question: "test"}
	path := filepath.Join(dir, k.Dir())
	if err := os.MkdirAll(path, 0700); err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	gz := gzip.NewWriter(&b)
	for _, event := range []string{
		`{"type":"system","subtype":"init","mcp_servers":[{"name":"inventory","status":"connected"}]}`,
		`{"type":"result","subtype":"success","result":"{\"claims\":[]}","total_cost_usd":1}`,
		`{"type":"system","subtype":"task_notification"}`,
		`{"type":"result","subtype":"success","result":"done","total_cost_usd":2}`,
	} {
		if _, err := io.WriteString(gz, event+"\n"); err != nil {
			t.Fatal(err)
		}
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, suitee.TranscriptFile), b.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	run := agentscore.Run{Record: suitee.Record{RunKey: k, CostReported: 2}, Answer: `{"claims":[]}`}
	if err := checkFollowUpTranscript(dir, run); err != nil {
		t.Fatal(err)
	}
	run.Record.APISeconds = 1
	if err := checkFollowUpTranscript(dir, run); err == nil {
		t.Fatal("accepted incorrect API time")
	}
	run.Record.APISeconds = 0
	run.Record.CostReported = 1
	if err := checkFollowUpTranscript(dir, run); err == nil {
		t.Fatal("accepted old usage")
	}
	run.Record.CostReported = 2
	run.Answer = "done"
	if err := checkFollowUpTranscript(dir, run); err == nil {
		t.Fatal("accepted notification as answer")
	}
}
