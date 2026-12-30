package main

import (
	"path/filepath"
	"testing"

	"github.com/scanoss/crypto-benchmark/internal/agentrun"
	"github.com/scanoss/crypto-benchmark/internal/agentscore"
	"github.com/scanoss/crypto-benchmark/internal/check"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

func TestPublishedAgentRuns(t *testing.T) {
	rep := &check.Report{}
	p := suitee.Load(filepath.Join("..", ".."), rep)
	if rep.HasErrors() {
		t.Fatal(rep)
	}
	for _, tc := range []struct {
		name, image string
		arms        []string
		want        int
	}{
		{"host", "", nil, 540},
		{"container", "image", []string{"A", "C"}, 360},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plan, err := agentrun.BuildPlan(p, agentrun.Filter{Arms: tc.arms})
			if err != nil || len(plan) != tc.want {
				t.Fatalf("plan: %v, %d runs", err, len(plan))
			}
			var rs agentscore.RunSet
			for _, k := range plan {
				r := suitee.Record{RunKey: k, Agent: "driver", AgentVersion: "1", Model: "m", PricingDate: "2026-12-21", Container: tc.image}
				if a, _ := p.Arm(k.Arm); a.Inventory {
					r.Inventory = &suitee.InventoryRef{Tool: "crypto-finder", ToolVersion: "1.11.1", RulesetVersion: "v2", RulesetChecksum: "hash", SHA256: k.Entry}
				}
				rs.Runs = append(rs.Runs, agentscore.Run{Record: r})
			}
			if err := checkAgentSet(p, rs); err != nil {
				t.Fatal(err)
			}
			for name, change := range map[string]func(*agentscore.RunSet){
				"missing":             func(r *agentscore.RunSet) { r.Runs = r.Runs[1:] },
				"partial":             func(r *agentscore.RunSet) { r.Incomplete++ },
				"duplicate":           func(r *agentscore.RunSet) { r.Runs[1] = r.Runs[0] },
				"model":               func(r *agentscore.RunSet) { r.Runs[0].Record.Model = "another" },
				"environment":         func(r *agentscore.RunSet) { r.Runs[0].Record.Container = "other" },
				"unplanned inventory": func(r *agentscore.RunSet) { r.Runs[0].Record.Inventory = r.Runs[1].Record.Inventory },
				"missing inventory":   func(r *agentscore.RunSet) { r.Runs[1].Record.Inventory = nil },
				"old rules": func(r *agentscore.RunSet) {
					ref := *r.Runs[1].Record.Inventory
					ref.RulesetVersion = "v1"
					r.Runs[1].Record.Inventory = &ref
				},
			} {
				t.Run(name, func(t *testing.T) {
					copySet := rs
					copySet.Runs = append([]agentscore.Run(nil), rs.Runs...)
					change(&copySet)
					if err := checkAgentSet(p, copySet); err == nil {
						t.Fatal("invalid run set accepted")
					}
				})
			}
		})
	}
}
