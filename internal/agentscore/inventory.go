package agentscore

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/scanoss/crypto-benchmark/internal/prediction"
)

// inventoryFinding is the part of an inventory finding the report reads. The
// decode is lenient: the inventory format is another package's.
type inventoryFinding struct {
	File      string `json:"file"`
	StartLine int    `json:"start_line"`
	EndLine   int    `json:"end_line"`
	Origin    string `json:"origin"`
	Component string `json:"component"`
}

type Inventory struct{ Findings []inventoryFinding }

// LoadInventory reads dir/<entry>.json. It returns nil when there is none.
func LoadInventory(dir, entry string) *Inventory {
	if dir == "" {
		return nil
	}
	data, err := os.ReadFile(filepath.Join(dir, entry+".json"))
	if err != nil {
		return nil
	}
	var raw struct {
		Findings []inventoryFinding `json:"findings"`
	}
	if json.Unmarshal(data, &raw) != nil {
		return nil
	}
	return &Inventory{raw.Findings}
}

// Holds reports whether the inventory has a finding in the item's file whose
// lines overlap the item's lines or anchors.
func (inv *Inventory) Holds(track string, it Item) bool {
	info := newItemInfo(it)
	for _, f := range inv.Findings {
		if !fileMatches(track, info.file, info.pkg, prediction.NormalizePath(f.File), f.Component) {
			continue
		}
		for _, r := range info.ranges {
			if f.StartLine <= r.End && r.Start <= f.EndLine {
				return true
			}
		}
	}
	return false
}

// ScansFile is the scan-time table next to the inventory files.
const ScansFile = "scans.tsv"

// LoadScans reads scans.tsv (entry, seconds, findings): the seconds of the
// crypto-finder scan that built each entry's inventory. A missing file has
// no entries.
func LoadScans(path string) (map[string]float64, error) {
	rows, err := readTSV(path, []string{"entry", "seconds", "findings"})
	if err != nil || rows == nil {
		return nil, err
	}
	out := map[string]float64{}
	for _, r := range rows {
		if v, err := strconv.ParseFloat(strings.TrimSpace(r[1]), 64); err == nil {
			out[r[0]] = v
		}
	}
	return out, nil
}
