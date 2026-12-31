package realscore

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/scanoss/crypto-benchmark/internal/inventory"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

// InventoryBreakdown groups the same labelled sites by what an inventory
// query could return. Only the diagnostic sees these projected claims.
func InventoryBreakdown(dir string, entries map[string]*Entry, results []Result) (string, error) {
	type tally struct{ right, total int }
	type group struct {
		name  string
		sites int
		arm   map[string]*tally
	}
	groups := []group{{name: "No exact match"}, {name: "Exact, wrong or unknown verdict"}, {name: "Exact, correct verdict"}}
	var arms []string
	for _, id := range []string{"A", "B", "C"} {
		for _, r := range results {
			if r.Record.Arm == id {
				arms = append(arms, id)
				break
			}
		}
	}
	for i := range groups {
		groups[i].arm = map[string]*tally{}
		for _, arm := range arms {
			groups[i].arm[arm] = &tally{}
		}
	}
	for id, entry := range entries {
		claims, err := inventoryClaims(dir, id)
		if err != nil {
			return "", err
		}
		for i, hit := range entry.Score(claims).Hits {
			g := &groups[0]
			if hit.ExactRight {
				g = &groups[2]
			} else if hit.Exact {
				g = &groups[1]
			}
			g.sites++
			for _, r := range results {
				if r.Record.Entry != id {
					continue
				}
				t := g.arm[r.Record.Arm]
				if t == nil || i >= len(r.Score.Hits) {
					return "", fmt.Errorf("unexpected arm or incomplete hits for %s", id)
				}
				t.total++
				if r.Score.Hits[i].ExactRight {
					t.right++
				}
			}
		}
	}
	var b strings.Builder
	b.WriteString("\n## Exact answers by inventory coverage\n\n" +
		"Each cell counts answers with the exact site and correct verdict over all opportunities in that group. Sites are counted once, opportunities once per repetition. Arm A never saw the inventory. This breakdown does not tell us which findings an agent read.\n\n" +
		"| Inventory evidence | Sites | " + strings.Join(arms, " | ") + " |\n|---|---:|" + strings.Repeat("---:|", len(arms)) + "\n")
	for _, g := range groups {
		fmt.Fprintf(&b, "| %s | %d |", g.name, g.sites)
		for _, arm := range arms {
			t := g.arm[arm]
			fmt.Fprintf(&b, " %s |", ratio(t.right, t.total))
		}
		b.WriteByte('\n')
	}
	return b.String(), nil
}

func readInventory(dir, id string) (inventory.File, error) {
	data, err := os.ReadFile(filepath.Join(dir, id+".json"))
	if err != nil {
		return inventory.File{}, err
	}
	inv, err := inventory.Parse(data)
	if err != nil {
		return inventory.File{}, fmt.Errorf("inventory for %s: %w", id, err)
	}
	if inv.Entry != id {
		return inventory.File{}, fmt.Errorf("inventory for %s belongs to %s", id, inv.Entry)
	}
	return inv, nil
}

// CheckCoverage verifies the tool variant in the file whose digest was
// recorded in the run. Both C and C+ have inventory access.
func CheckCoverage(dir, id string, want bool) error {
	inv, err := readInventory(dir, id)
	if err != nil {
		return err
	}
	if (inv.Coverage != nil) != want {
		return fmt.Errorf("inventory for %s: unexpected coverage metadata for this cohort", id)
	}
	if want && !strings.HasPrefix(id, inv.Coverage.Target+"-r-") {
		return fmt.Errorf("inventory for %s: target ecosystem does not match", id)
	}
	return nil
}

func inventoryClaims(dir, id string) ([]suitee.Claim, error) {
	inv, err := readInventory(dir, id)
	if err != nil {
		return nil, err
	}
	claims, _ := dependencyClaims(inv)
	return claims, nil
}

// IDs stay relative to the complete inventory, including project findings.
func dependencyClaims(inv inventory.File) ([]suitee.Claim, []int) {
	var ids []int
	var claims []suitee.Claim
	for _, f := range inv.Findings {
		if f.Origin != inventory.OriginDependency {
			continue
		}
		algorithm := f.Algorithm
		if algorithm == "" {
			algorithm = f.Family
		}
		ids = append(ids, f.ID)
		claims = append(claims, suitee.Claim{Component: f.Component, File: f.File, Start: f.StartLine, End: f.EndLine, Algorithm: algorithm, Verdict: f.Reachability})
	}
	return claims, ids
}
