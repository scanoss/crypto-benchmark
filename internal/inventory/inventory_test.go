package inventory

import (
	"bytes"
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const interimJSON = `{
  "version": "1.9",
  "tool": {"name": "crypto-finder", "version": "0.54.0"},
  "rules": {"source": "remote", "name": "SecretRulesetName", "version": "v9.9.9",
            "checksum_sha256": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
  "findings": [
    {"file_path": "lib/z.go", "cryptographic_assets": [
      {"start_line": 11, "end_line": 11, "match": "  hmac.New(sha1.New, k)  ",
       "rules": [{"id": "R1", "message": "SecretRuleMessage HMAC"}],
       "metadata": {"assetType": "Algorithm", "algorithmFamily": "HMAC", "algorithmName": "HMAC-SHA1", "algorithmPrimitive": "MAC",
                    "hashAlgorithm": "SHA-1", "api": "hmac.New", "library": "crypto/hmac", "cryptoFunction": "tag"},
       "finding_id": "f3", "occurrence_key": "k3", "source": "dependency",
       "dependency_info": {"purl": "pkg:golang/example.com/libc@v1.0.0"}, "pqc": {"status": "not_applicable"}}]},
    {"file_path": "main.go", "cryptographic_assets": [
      {"start_line": 20, "end_line": 22, "match": "rsa.GenerateKey(rand.Reader, 2048)",
       "rules": [{"id": "R2", "message": "SecretRuleMessage RSA"}],
       "metadata": {"assetType": "algorithm", "algorithmName": "RSA", "algorithmPrimitive": "pke", "algorithmParameterSetIdentifier": "2048", "operation": "keygen"},
       "finding_id": "f2", "occurrence_key": "k2", "pqc": {"status": "vulnerable"}},
      {"start_line": 5, "end_line": 5, "match": "sha256.Sum256(b)",
       "metadata": {"assetType": "algorithm", "algorithmFamily": "SHA-2", "algorithmName": "SHA-256", "algorithmPrimitive": "hash"},
       "finding_id": "f1", "occurrence_key": "k1", "source": "direct", "pqc": {"status": "safe"}}]}
  ]
}`

const callgraphJSON = `{
  "schema_version": "6.18",
  "finding_graphs": [
    {"finding_id": "f1", "occurrence_key": "k1", "reachability": "unreachable"},
    {"finding_id": "f2", "occurrence_key": "k2", "reachability": "reachable",
     "call_chains": [[{"root_kind": "main"},
       {"entry_call": {"function_name": "app.run"}},
       {"entry_call": {"function_name": "app.gen"}, "crypto_call": {"function_name": "crypto/rsa.GenerateKey"}}]]},
    {"finding_id": "f3", "occurrence_key": "k3", "reachability": "reachable",
     "dependency": {"path": [{"purl": "pkg:golang/example.com/liba@v1.0.0"}, {"purl": "pkg:golang/example.com/libc@v1.0.0"}]},
     "call_chains": [[{"root_kind": "main", "crypto_call": {"function_name": "crypto/hmac.New"}}]]}
  ]
}`

func build(t *testing.T) File {
	t.Helper()
	f, err := Build("e1", []byte(interimJSON), []byte(callgraphJSON))
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestBuild(t *testing.T) {
	f := build(t)
	if f.Tool.RulesetVersion != "v9.9.9" || f.Tool.RulesetChecksum != "sha256:"+strings.Repeat("a", 64) {
		t.Errorf("tool = %+v", f.Tool)
	}
	var got []string
	for _, fd := range f.Findings {
		got = append(got, fd.Origin+" "+fd.File+" "+fd.Algorithm)
	}
	// project first, then by file and line; ids follow that order
	want := []string{"project main.go SHA-256", "project main.go RSA", "dependency lib/z.go HMAC-SHA1"}
	if !slices.Equal(got, want) {
		t.Fatalf("order = %q, want %q", got, want)
	}
	for i, fd := range f.Findings {
		if fd.ID != i+1 {
			t.Errorf("finding %d has id %d", i, fd.ID)
		}
	}
	sha, rsa, hmac := f.Findings[0], f.Findings[1], f.Findings[2]
	if sha.Reachability != "unreachable" || sha.PQCStatus != "safe" || sha.Family != "SHA-2" || sha.Primitive != "hash" {
		t.Errorf("sha = %+v", sha)
	}
	if rsa.Reachability != "reachable" || rsa.EndLine != 22 || rsa.ParameterSet != "2048" || rsa.Operation != "keygen" || rsa.PQCStatus != "vulnerable" {
		t.Errorf("rsa = %+v", rsa)
	}
	if want := []string{"app.run", "app.gen", "crypto/rsa.GenerateKey"}; !slices.Equal(rsa.CallChain, want) || rsa.EntryKind != "main" {
		t.Errorf("rsa chain = %v kind %q", rsa.CallChain, rsa.EntryKind)
	}
	if hmac.Component != "pkg:golang/example.com/libc@v1.0.0" || len(hmac.DependencyPath) != 2 ||
		hmac.DependencyPath[0] != "pkg:golang/example.com/liba@v1.0.0" || hmac.Hash != "SHA-1" ||
		hmac.AssetType != "algorithm" || hmac.Primitive != "mac" || hmac.Match != "hmac.New(sha1.New, k)" || hmac.Operation != "tag" {
		t.Errorf("hmac = %+v", hmac)
	}
}

func TestRouteStartsInTheApplication(t *testing.T) {
	const graph = `{"functions": [
	    {"function_name": "app.main", "file_path": "main.go", "start_line": 3},
	    {"function_name": "liba.Init", "file_path": "a.go", "start_line": 7, "dependency_info": {"purl": "pkg:golang/example.com/liba@v1.0.0"}},
	    {"function_name": "libc.Tag", "file_path": "lib/z.go", "start_line": 9, "dependency_info": {"purl": "pkg:golang/example.com/libc@v1.0.0"}}],
	  "finding_graphs": [{"finding_id": "f3", "occurrence_key": "k3", "reachability": "reachable", "call_chain_indexes": [[INDEXES]],
	    "call_chains": [[{"conditions": [{"kind": "after_exit", "expression": "!on", "negated": true, "line": 3}]},
	      {"conditions": [], "entry_call": {"function_name": "liba.Init", "line": 4}}, {"crypto_call": {"function_name": "crypto/hmac.New"}}]]}]}`
	f, err := BuildWithRoutes("e1", []byte(interimJSON), []byte(strings.Replace(graph, "INDEXES", "0, 1, 2", 1)))
	if err != nil {
		t.Fatal(err)
	}
	hmac := f.Findings[2]
	want := []Step{
		{Function: "app.main", File: "main.go", Line: 3, Conditions: []Condition{{Kind: "after_exit", Expression: "!on", Negated: true, Line: 3}}},
		{Function: "liba.Init", File: "a.go", Line: 7, Component: "pkg:golang/example.com/liba@v1.0.0", CalledAt: 4, Conditions: []Condition{}},
		{Function: "libc.Tag", File: "lib/z.go", Line: 9, Component: "pkg:golang/example.com/libc@v1.0.0"},
	}
	if !reflect.DeepEqual(hmac.Route, want) || hmac.CallChain != nil {
		t.Errorf("route = %+v, chain = %v", hmac.Route, hmac.CallChain)
	}
	for _, bad := range []string{"0, 1", "0, 1, 3", "-1, 1, 2"} {
		if _, err := BuildWithRoutes("e1", []byte(interimJSON), []byte(strings.Replace(graph, "INDEXES", bad, 1))); err == nil {
			t.Errorf("indexes %s: no error", bad)
		}
	}
}

func TestBuildWithoutCallGraphIsUnknown(t *testing.T) {
	f, err := Build("e1", []byte(interimJSON), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, fd := range f.Findings {
		if fd.Reachability != "unknown" || len(fd.CallChain) != 0 {
			t.Errorf("finding %d: %+v", fd.ID, fd)
		}
	}
}

func TestBuildCapsMatchAndChain(t *testing.T) {
	var steps []string
	for i := range 20 {
		steps = append(steps, `{"entry_call":{"function_name":"f`+string(rune('a'+i))+`"}}`)
	}
	interim := `{"tool":{"name":"crypto-finder"},"findings":[{"file_path":"a.go","cryptographic_assets":[{"start_line":1,"end_line":1,"match":"` +
		strings.Repeat("é", 400) + `","metadata":{"assetType":"algorithm"},"finding_id":"x","occurrence_key":"y"}]}]}`
	cg := `{"finding_graphs":[{"finding_id":"x","occurrence_key":"y","reachability":"reachable","call_chains":[[` + strings.Join(steps, ",") + `]]}]}`
	f, err := Build("e", []byte(interim), []byte(cg))
	if err != nil {
		t.Fatal(err)
	}
	fd := f.Findings[0]
	if len(fd.Match) > 300 || !strings.HasPrefix(fd.Match, "é") || strings.ContainsRune(fd.Match, '\uFFFD') {
		t.Errorf("match length %d", len(fd.Match))
	}
	if len(fd.CallChain) != 12 || fd.CallChain[0] != "fa" {
		t.Errorf("chain = %v", fd.CallChain)
	}
}

func TestInventoryHoldsNoRuleContent(t *testing.T) {
	data, err := Marshal(build(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"R1", "R2", "SecretRuleMessage", "SecretRulesetName", `"rules"`, `"message"`} {
		if bytes.Contains(data, []byte(secret)) {
			t.Errorf("inventory contains %q", secret)
		}
	}
}

func TestSelect(t *testing.T) {
	f := build(t)
	ids := func(q Query) []int {
		m, _ := f.Select(q)
		var out []int
		for _, fd := range m {
			out = append(out, fd.ID)
		}
		return out
	}
	// sha1 matches an HMAC whose hash is SHA-1, even though its name is HMAC-SHA1
	if got := ids(Query{Algorithm: "sha1"}); !slices.Equal(got, []int{3}) {
		t.Errorf("sha1: %v", got)
	}
	if got := ids(Query{Algorithm: "SHA_256"}); !slices.Equal(got, []int{1}) {
		t.Errorf("SHA_256: %v", got)
	}
	if got := ids(Query{Algorithm: "sha 2"}); !slices.Equal(got, []int{1}) {
		t.Errorf("family sha 2: %v", got)
	}
	if got := ids(Query{File: "main"}); !slices.Equal(got, []int{1, 2}) {
		t.Errorf("file: %v", got)
	}
	if got := ids(Query{File: "MAIN"}); len(got) != 0 {
		t.Errorf("file is case-sensitive: %v", got)
	}
	if got := ids(Query{Origin: "DEPENDENCY", Reachability: "Reachable", PQCStatus: "not_applicable", Primitive: "MAC", AssetType: "Algorithm"}); !slices.Equal(got, []int{3}) {
		t.Errorf("combined: %v", got)
	}
	if got := ids(Query{Origin: "project", PQCStatus: "vulnerable"}); !slices.Equal(got, []int{2}) {
		t.Errorf("pqc: %v", got)
	}
	m, total := f.Select(Query{Limit: 1, Offset: 1})
	if total != 3 || len(m) != 1 || m[0].ID != 2 {
		t.Errorf("paging: total %d, %v", total, m)
	}
	if m, total = f.Select(Query{Offset: 10}); total != 3 || m == nil || len(m) != 0 {
		t.Errorf("past the end: total %d, %v", total, m)
	}

	big := File{}
	for i := range 300 {
		big.Findings = append(big.Findings, Finding{ID: i + 1})
	}
	if m, total = big.Select(Query{}); len(m) != 50 || total != 300 {
		t.Errorf("default limit: %d of %d", len(m), total)
	}
	if m, _ = big.Select(Query{Limit: 1000}); len(m) != 200 {
		t.Errorf("capped limit: %d", len(m))
	}
}

func TestSummary(t *testing.T) {
	s := build(t).Summary()
	if s.Findings != 3 || s.Files != 2 || s.Origins["project"] != 2 || s.Origins["dependency"] != 1 ||
		s.Reachability["reachable"] != 2 || s.Reachability["unreachable"] != 1 || s.PQCStatus["vulnerable"] != 1 ||
		s.Primitives["hash"] != 1 || s.AssetTypes["algorithm"] != 3 || s.Components["pkg:golang/example.com/libc@v1.0.0"] != 1 ||
		s.Components["none"] != 2 || s.Algorithms["RSA"] != 1 {
		t.Errorf("summary = %+v", s)
	}
	// a file name shared by a project and a dependency counts twice
	f := File{Findings: []Finding{{File: "a.go", Origin: "project"}, {File: "a.go", Origin: "dependency", Component: "c"}}}
	if f.Summary().Files != 2 {
		t.Errorf("files = %d", f.Summary().Files)
	}
}

func TestMarshalParseRoundTrip(t *testing.T) {
	f := build(t)
	data, err := Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasSuffix(data, []byte("}\n")) || !bytes.Contains(data, []byte("\n  \"schema_version\": \"1\"")) {
		t.Errorf("not indented with a trailing newline: %q", data[:40])
	}
	back, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _ := Marshal(back)
	if !bytes.Equal(data, again) {
		t.Error("round trip changed the file")
	}
	bad := bytes.Replace(data, []byte(`"entry":`), []byte(`"extra": 1, "entry":`), 1)
	if _, err := Parse(bad); err == nil {
		t.Error("an unknown field was accepted")
	}
	if _, err := Parse(bytes.Replace(data, []byte(`"schema_version": "1"`), []byte(`"schema_version": "2"`), 1)); err == nil {
		t.Error("a wrong schema version was accepted")
	}
}

func TestServe(t *testing.T) {
	f := build(t)
	in := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"c","version":"1"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"inventory_summary","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"inventory_search","arguments":{"algorithm":"sha1","limit":5}}}`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"inventory_get","arguments":{"id":2}}}`,
		`{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"inventory_get","arguments":{"id":99}}}`,
		`{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"nope","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":8,"method":"tools/call","params":{"name":"inventory_search","arguments":{"bogus":1}}}`,
		`{"jsonrpc":"2.0","id":9,"method":"resources/list"}`,
		`{"jsonrpc":"2.0","method":"notifications/other"}`,
		`{"jsonrpc":"2.0","id":10,"method":"ping"}`,
	}, "\n") + "\n"
	var out bytes.Buffer
	if err := Serve(f, strings.NewReader(in), &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 10 { // 12 messages, 2 notifications
		t.Fatalf("%d replies:\n%s", len(lines), out.String())
	}
	type reply struct {
		ID     int `json:"id"`
		Result struct {
			ProtocolVersion string         `json:"protocolVersion"`
			Capabilities    map[string]any `json:"capabilities"`
			ServerInfo      map[string]any `json:"serverInfo"`
			Tools           []struct {
				Name        string         `json:"name"`
				Description string         `json:"description"`
				InputSchema map[string]any `json:"inputSchema"`
			} `json:"tools"`
			Content []struct{ Type, Text string } `json:"content"`
			IsError bool                          `json:"isError"`
		} `json:"result"`
		Error *struct {
			Code int `json:"code"`
		} `json:"error"`
	}
	r := map[int]reply{}
	for _, l := range lines {
		var x reply
		if err := json.Unmarshal([]byte(l), &x); err != nil {
			t.Fatalf("%v: %s", err, l)
		}
		r[x.ID] = x
	}
	if r[1].Result.ProtocolVersion != "2025-06-18" || r[1].Result.ServerInfo["name"] != "inventory" || r[1].Result.Capabilities["tools"] == nil {
		t.Errorf("initialize: %+v", r[1])
	}
	var names []string
	for _, tl := range r[2].Result.Tools {
		names = append(names, tl.Name)
		if tl.InputSchema["type"] != "object" || tl.Description == "" {
			t.Errorf("tool %s: %+v", tl.Name, tl)
		}
	}
	if !slices.Equal(names, []string{"inventory_summary", "inventory_search", "inventory_get"}) {
		t.Errorf("tools = %v", names)
	}
	text := func(id int) string { return r[id].Result.Content[0].Text }
	var sum struct {
		Tool    string
		Version string
		Summary Summary
	}
	if err := json.Unmarshal([]byte(text(3)), &sum); err != nil || sum.Tool != "crypto-finder" || sum.Version != "0.54.0" || sum.Summary.Findings != 3 {
		t.Errorf("summary: %v %s", err, text(3))
	}
	var search struct {
		Total, Offset int
		Findings      []Finding
	}
	if err := json.Unmarshal([]byte(text(4)), &search); err != nil || search.Total != 1 || len(search.Findings) != 1 || search.Findings[0].ID != 3 {
		t.Errorf("search: %v %s", err, text(4))
	}
	var one Finding
	if err := json.Unmarshal([]byte(text(5)), &one); err != nil || one.ID != 2 || len(one.CallChain) != 3 || r[5].Result.IsError {
		t.Errorf("get: %v %s", err, text(5))
	}
	for _, id := range []int{6, 7, 8} {
		if !r[id].Result.IsError || r[id].Error != nil {
			t.Errorf("reply %d should be a tool error: %+v", id, r[id])
		}
	}
	if r[9].Error == nil || r[9].Error.Code != -32601 {
		t.Errorf("unknown method: %+v", r[9])
	}
	if r[10].Error != nil || r[10].Result.Content != nil {
		t.Errorf("ping: %+v", r[10])
	}
}
