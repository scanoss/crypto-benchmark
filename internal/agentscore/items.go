package agentscore

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// ArmCount counts, over the runs of one arm, the runs that found an item.
type ArmCount struct{ Runs, Found, Near int }

// ItemRow is one expected item of a key, with what every arm did with it.
type ItemRow struct {
	Track, Entry, Question string
	Item                   Item
	// InInventory is nil when the entry has no inventory file.
	InInventory *bool
	ByArm       map[string]ArmCount
}

// BuildItems lists the expected items of every (track, entry, question) the
// results cover, with per-arm counts. inventoryDir may be empty.
func BuildItems(env *Env, results []RunResult, inventoryDir string) ([]ItemRow, error) {
	type cell struct{ track, entry, question string }
	seen := map[cell]bool{}
	runs := map[cell][]RunResult{}
	for _, res := range results {
		k := res.Run.Key()
		c := cell{k.Track, k.Entry, k.Question}
		seen[c] = true
		runs[c] = append(runs[c], res)
	}
	cells := make([]cell, 0, len(seen))
	for c := range seen {
		cells = append(cells, c)
	}
	slices.SortFunc(cells, func(a, b cell) int {
		return cmpAll(strings.Compare(a.track, b.track), strings.Compare(a.entry, b.entry), strings.Compare(a.question, b.question))
	})
	var out []ItemRow
	invs := map[string]*Inventory{}
	for _, c := range cells {
		key, err := env.Key(c.track, c.entry, c.question)
		if err != nil {
			return nil, err
		}
		inv, loaded := invs[c.entry]
		if !loaded {
			inv = LoadInventory(inventoryDir, c.entry)
			invs[c.entry] = inv
		}
		for _, it := range key.Items {
			if it.Class != Expected {
				continue
			}
			row := ItemRow{Track: c.track, Entry: c.entry, Question: c.question, Item: it, ByArm: map[string]ArmCount{}}
			if inv != nil {
				held := inv.Holds(c.track, it)
				row.InInventory = &held
			}
			for _, res := range runs[c] {
				ac := row.ByArm[res.Run.Key().Arm]
				ac.Runs++
				if slices.Contains(res.Score.Found, it.Asset.ID) {
					ac.Found++
				}
				if slices.Contains(res.Score.Near, it.Asset.ID) {
					ac.Near++
				}
				row.ByArm[res.Run.Key().Arm] = ac
			}
			out = append(out, row)
		}
	}
	return out, nil
}

// WriteItems writes items.tsv: one row per expected item, then per arm the
// runs that found it (found) and that found it in the near view (near), as
// k/n.
func WriteItems(path string, rows []ItemRow, arms []string) error {
	header := []string{"track", "entry", "question", "asset", "file", "start", "end", "algorithm", "label", "in_inventory"}
	for _, a := range arms {
		header = append(header, a+"_found", a+"_near")
	}
	var out [][]string
	for _, r := range rows {
		a := r.Item.Asset
		inv := "n/a"
		if r.InInventory != nil {
			inv = fmt.Sprint(*r.InInventory)
		}
		line := []string{r.Track, r.Entry, r.Question, a.ID, a.File, strconv.Itoa(a.Lines.Start), strconv.Itoa(a.Lines.End), a.Algorithm, r.Item.Label, inv}
		for _, arm := range arms {
			ac := r.ByArm[arm]
			if ac.Runs == 0 {
				line = append(line, "n/a", "n/a")
				continue
			}
			line = append(line, fmt.Sprintf("%d/%d", ac.Found, ac.Runs), fmt.Sprintf("%d/%d", ac.Near, ac.Runs))
		}
		out = append(out, line)
	}
	return writeTSV(path, header, out)
}
