package main

import (
	"testing"

	"github.com/scanoss/crypto-benchmark/internal/corpus"
	"github.com/scanoss/crypto-benchmark/internal/prediction"
	"github.com/scanoss/crypto-benchmark/internal/score"
)

func TestCurrentSeries(t *testing.T) {
	entries := []corpus.Entry{
		{ID: "one", Suite: corpus.SuiteA, Language: corpus.Go},
		{ID: "two", Suite: corpus.SuiteA, Language: corpus.Rust},
		{ID: "other", Suite: corpus.SuiteB, Language: corpus.Go},
	}
	file := func(id string) prediction.File {
		return prediction.File{Entry: id, Tool: prediction.Tool{Name: "crypto-finder", Version: currentVersion,
			Config: map[string]string{"ruleset_version": currentRules, "ruleset_checksum": currentChecksum}}}
	}
	series := score.Inputs{Manifest: corpus.Manifest{Entries: entries}, Preds: map[string]prediction.File{"one": file("one"), "two": file("two")}}
	byLang, err := splitCurrent(series)
	if err != nil || len(byLang) != 2 || len(byLang["go"]) != 1 || byLang["go"]["one"].Entry != "one" || byLang["rust"]["two"].Entry != "two" {
		t.Fatalf("unexpected language split %#v, %v", byLang, err)
	}
	for name, modify := range map[string]func(map[string]prediction.File){
		"missing":        func(p map[string]prediction.File) { delete(p, "one") },
		"other suite":    func(p map[string]prediction.File) { p["other"] = file("other") },
		"wrong version":  func(p map[string]prediction.File) { x := p["two"]; x.Tool.Version = "1.0.0"; p["two"] = x },
		"wrong checksum": func(p map[string]prediction.File) { p["two"].Tool.Config["ruleset_checksum"] = "other" },
		"wrong rules":    func(p map[string]prediction.File) { p["one"].Tool.Config["ruleset_version"] = "v1.0.0" },
	} {
		t.Run(name, func(t *testing.T) {
			in := series
			in.Preds = map[string]prediction.File{"one": file("one"), "two": file("two")}
			modify(in.Preds)
			if _, err := splitCurrent(in); err == nil {
				t.Fatal("mixed or incomplete series accepted")
			}
		})
	}
}
