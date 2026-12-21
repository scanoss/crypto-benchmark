package suitee

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/scanoss/crypto-benchmark/internal/check"
)

type rawPricing struct {
	SchemaVersion string        `yaml:"schema_version"`
	Retrieved     string        `yaml:"retrieved"`
	Source        string        `yaml:"source"`
	Models        []rawPriceRow `yaml:"models"`
}

type rawPriceRow struct {
	ID              string   `yaml:"id"`
	MaxPromptTokens int      `yaml:"max_prompt_tokens"`
	Input           *float64 `yaml:"input"`
	Output          *float64 `yaml:"output"`
	CacheWrite5m    *float64 `yaml:"cache_write_5m"`
	CacheWrite1h    *float64 `yaml:"cache_write_1h"`
	CacheRead       *float64 `yaml:"cache_read"`
}

// PriceRow is the USD price per million tokens of one model, for prompts of
// at most MaxPromptTokens tokens (no limit when 0).
type PriceRow struct {
	Model                                                string
	MaxPromptTokens                                      int
	Input, Output, CacheWrite5m, CacheWrite1h, CacheRead float64
}

type Pricing struct {
	Retrieved string // date the table was read, recorded in every run
	Rows      []PriceRow
}

func PricingPath(root string) string { return filepath.Join(root, "corpus", "suite-e-pricing.yaml") }

func LoadPricing(root string, r *check.Report) Pricing {
	file := PricingPath(root)
	data, err := os.ReadFile(file)
	if err != nil {
		r.Errorf(file, "", "%v", err)
		return Pricing{}
	}
	return ParsePricing(file, data, r)
}

func ParsePricing(file string, data []byte, r *check.Report) Pricing {
	var raw rawPricing
	if err := check.DecodeStrict(data, &raw); err != nil {
		r.Errorf(file, "", "%v", err)
		return Pricing{}
	}
	if raw.SchemaVersion != SchemaVersion {
		r.Errorf(file, "schema_version", "got %q, want %q", raw.SchemaVersion, SchemaVersion)
	}
	if raw.Retrieved == "" {
		r.Errorf(file, "retrieved", "is empty")
	}
	if len(raw.Models) == 0 {
		r.Errorf(file, "models", "is empty")
	}
	p := Pricing{Retrieved: raw.Retrieved}
	open := map[string]bool{} // models whose last row has no prompt limit
	for i, m := range raw.Models {
		where := fmt.Sprintf("models[%d]", i)
		if m.ID == "" {
			r.Errorf(file, where+".id", "is empty")
		}
		if open[m.ID] {
			r.Errorf(file, where, "a row of %q without max_prompt_tokens comes before it, so it never applies", m.ID)
		}
		if m.MaxPromptTokens < 0 {
			r.Errorf(file, where+".max_prompt_tokens", "is negative")
		}
		if m.MaxPromptTokens == 0 {
			open[m.ID] = true
		}
		row := PriceRow{Model: m.ID, MaxPromptTokens: m.MaxPromptTokens}
		for _, f := range []struct {
			name string
			in   *float64
			out  *float64
		}{
			{"input", m.Input, &row.Input},
			{"output", m.Output, &row.Output},
			{"cache_write_5m", m.CacheWrite5m, &row.CacheWrite5m},
			{"cache_write_1h", m.CacheWrite1h, &row.CacheWrite1h},
			{"cache_read", m.CacheRead, &row.CacheRead},
		} {
			switch {
			case f.in == nil:
				r.Errorf(file, where+"."+f.name, "is missing")
			case *f.in < 0:
				r.Errorf(file, where+"."+f.name, "is negative")
			default:
				*f.out = *f.in
			}
		}
		p.Rows = append(p.Rows, row)
	}
	return p
}

// Cost is the USD price of t on model. The first row of the model whose
// prompt limit holds t's prompt applies; a model without a row is an error,
// never a guess.
func (p Pricing) Cost(model string, t Tokens) (float64, error) {
	prompt := t.Input + t.CacheWrite5m + t.CacheWrite1h + t.CacheRead
	known := false
	for _, row := range p.Rows {
		if row.Model != model {
			continue
		}
		known = true
		if row.MaxPromptTokens != 0 && prompt > row.MaxPromptTokens {
			continue
		}
		return (float64(t.Input)*row.Input + float64(t.Output)*row.Output +
			float64(t.CacheWrite5m)*row.CacheWrite5m + float64(t.CacheWrite1h)*row.CacheWrite1h +
			float64(t.CacheRead)*row.CacheRead) / 1e6, nil
	}
	if known {
		return 0, fmt.Errorf("pricing: no row of %q holds a prompt of %d tokens", model, prompt)
	}
	return 0, fmt.Errorf("pricing: no price for model %q (table of %s)", model, p.Retrieved)
}
