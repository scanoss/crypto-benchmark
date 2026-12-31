package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAgentAdditionsWithoutBenchmarkFiles(t *testing.T) {
	const answer = `{"claims":[{"component":"x.org/dep","file":"a.go","line":1}]}`
	dir := writeTree(t, map[string]string{
		"deps/x.org/dep@v1/a.go": "sha1.Sum(a)\nsha1.Sum(b)\n",
		"answer.md":              answer,
		"inv.json": `{"entry":"demo","schema_version":"1","findings":[
   {"component":"pkg:golang/x.org/dep@v1","origin":"dependency","file":"a.go","start_line":1,"end_line":1,"algorithm":"SHA-1","asset_type":"algorithm","reachability":"reachable","match":"sha1.Sum(a)"},
   {"component":"pkg:golang/x.org/dep@v1","origin":"dependency","file":"dep@v1/a.go","start_line":2,"end_line":2,"algorithm":"SHA-1","asset_type":"algorithm","reachability":"unreachable","match":"sha1.Sum(b)"}
  ]}`,
		"bad.md":      "search stopped",
		"pin.md":      `{"claims":[{"component":"pkg:golang/x.org/dep@v2","file":"a.go","line":1}]}`,
		"mismatch.md": `{"claims":[{"component":"x.org/unrelated","file":"a.go","line":1},{"component":"x.org/unrelated","file":"z.go","line":1}]}`,
		"bad.json":    "{}",
		"empty.json":  `{"entry":"demo","schema_version":"1","findings":[]}`,
	})
	path := func(name string) string { return filepath.Join(dir, name) }
	for _, tc := range []struct {
		language, deps, inv, input string
		status                     int
		want                       string
	}{
		{"go", "deps", "inv.json", "answer.md", 0, `{"entry":"demo","proposals":[{"inventory_ordinal":2,"component":"pkg:golang/x.org/dep@v1","file":"a.go","start_line":2,"end_line":2,"algorithm":"SHA-1","inventory_verdict":"unreachable"}]}`},
		{"go", "deps", "empty.json", "answer.md", 0, `{"entry":"demo","proposals":[]}`},
		{"go", "deps", "empty.json", "pin.md", 0, `{"entry":"demo","proposals":[],"version_conflicts":[1]}`},
		{"go", "deps", "empty.json", "mismatch.md", 0, `{"entry":"demo","proposals":[],"unlocated_claims":[2],"component_conflicts":[1]}`},
		{"go", "deps", "inv.json", "bad.md", 1, "claims"},
		{"go", "missing", "inv.json", "answer.md", 1, "missing"},
		{"go", "deps", "bad.json", "answer.md", 1, "schema_version"},
		{"rust", "deps", "inv.json", "answer.md", 2, "--language"},
	} {
		var stdout, stderr bytes.Buffer
		got := run([]string{"agent-additions", "--language", tc.language, "--deps", path(tc.deps), "--inventory", path(tc.inv), "--answer", path(tc.input)}, &stdout, &stderr)
		if got != tc.status || (got == 0 && (strings.TrimSpace(stdout.String()) != tc.want || stderr.Len() > 0)) || (got != 0 && (stdout.Len() > 0 || !strings.Contains(stderr.String(), tc.want))) {
			t.Fatalf("%v: exit %d, stdout %q, stderr %q", tc, got, stdout.String(), stderr.String())
		}
	}
	if b, err := os.ReadFile(path("answer.md")); err != nil || string(b) != answer {
		t.Fatalf("answer was modified: %s (%v)", b, err)
	}
}
