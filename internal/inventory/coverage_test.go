package inventory

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func withCoverage(t *testing.T, f File, coverage string) File {
	t.Helper()
	data, err := Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	data = []byte(strings.Replace(string(data), "{", `{"dependency_coverage":`+coverage+",", 1))
	out, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func callText(t *testing.T, f File, name string, args string) string {
	t.Helper()
	result := f.call(json.RawMessage(fmt.Sprintf(`{"name":%q,"arguments":%s}`, name, args)))
	if result["isError"] == true {
		t.Fatal(result)
	}
	return result["content"].([]map[string]any)[0]["text"].(string)
}

func TestExplainUnavailableInventory(t *testing.T) {
	empty := File{SchemaVersion: SchemaVersion, Entry: "test", Tool: Tool{Name: "crypto-finder"}}
	for _, tc := range []struct {
		f           File
		meta, state string
	}{
		{empty, `{"target":"java","state":"scan_failed","scan_exit":137,"oom_kills":1,"reported":[]}`, "scan_failed"},
		{build(t), `{"target":"python","state":"ecosystem_missing","scan_exit":0,"reported":["go"]}`, "ecosystem_missing"},
	} {
		f := withCoverage(t, tc.f, tc.meta)
		for _, name := range []string{"inventory_summary", "inventory_search"} {
			text := callText(t, f, name, "{}")
			if !strings.Contains(text, tc.state) || !strings.Contains(text, "independent") {
				t.Fatalf("unexplained %s: %s", name, text)
			}
		}
	}
	if strings.Contains(callText(t, empty, "inventory_summary", "{}"), "coverage") {
		t.Fatal("old tool changed")
	}
}

func TestCompactPagesKeepEveryFinding(t *testing.T) {
	f := build(t)
	f.Findings = nil
	for i := 1; i <= 180; i++ {
		comp := "pkg:golang/example.org/lib@v1"
		if i%2 == 0 {
			comp = "pkg:pypi/demo@1"
		}
		f.Findings = append(f.Findings, Finding{ID: i, Origin: "dependency", Component: comp, File: strings.Repeat("folder/", 23) + "example.go", Algorithm: "RSA", Reachability: "unknown", StartLine: i, EndLine: i, CallChain: []string{strings.Repeat("step", 500)}, Match: "example"})
	}
	f = withCoverage(t, f, `{"target":"go","state":"reported","scan_exit":0,"reported":["go","python"],"unanswered_all_ecosystems":2}`)
	offset := 0
	var ids []int
	for {
		text := callText(t, f, "inventory_search", fmt.Sprintf(`{"ecosystem":"go","limit":200,"offset":%d}`, offset))
		var page struct {
			Total    int
			Findings []Finding
			Next     int `json:"next_offset"`
		}
		if err := json.Unmarshal([]byte(text), &page); err != nil {
			t.Fatal(err)
		}
		if len(text) > 24576 || page.Total != 90 || len(page.Findings) == 0 || strings.Contains(text, "stepstep") {
			t.Fatalf("bad page size=%d total=%d n=%d", len(text), page.Total, len(page.Findings))
		}
		for _, hit := range page.Findings {
			if hit.ID != len(ids)*2+1 || hit.Algorithm != "RSA" || hit.StartLine != hit.ID {
				t.Fatalf("wrong hit %v", hit)
			}
			ids = append(ids, hit.ID)
		}
		if page.Next == 0 {
			break
		}
		if page.Next <= offset || page.Next != len(ids) {
			t.Fatalf("next=%d after %d", page.Next, offset)
		}
		offset = page.Next
	}
	if len(ids) != 90 || offset == 0 {
		t.Fatalf("got %d hits offset=%d", len(ids), offset)
	}
	if !strings.Contains(callText(t, f, "inventory_get", `{"id":2}`), "stepstep") {
		t.Fatal("lost full record")
	}
	if !strings.Contains(callText(t, f, "inventory_search", `{"limit":1}`), `"total":180`) {
		t.Fatal("filter must be optional")
	}
}
