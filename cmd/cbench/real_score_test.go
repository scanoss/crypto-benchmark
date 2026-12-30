package main

import (
	"path/filepath"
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
