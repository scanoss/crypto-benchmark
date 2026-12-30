package realscore

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/scanoss/crypto-benchmark/internal/agentscore"
	"github.com/scanoss/crypto-benchmark/internal/corpus"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func labels(site, label string) string {
	return `{"labels":[{"site":"` + site + `","label":"` + label + `"},{"site":"x.org/a@v1/b.go:30:crypto/md5.New","label":"cannot tell"}]}`
}

func goEntry(t *testing.T) *Entry {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "k/e.json"), `[
	 {"module":"x.org/a","version":"v1","file":"b.go","lines":[10,10],"callee":"crypto/sha1.New","algorithm":"SHA-1","label":"reachable"},
	 {"module":"x.org/a","version":"v1","file":"b.go","lines":[20,20],"callee":"crypto/sha1.New","algorithm":"SHA-1","label":"unreachable"},
	 {"module":"x.org/a","version":"v1","file":"b.go","lines":[30,30],"callee":"crypto/md5.New","algorithm":"MD5","label":"undetermined"},
	 {"module":"x.org/a/sub","version":"v2","file":"c.go","lines":[5,6],"callee":"crypto/rsa.SignPSS","algorithm":"RSA","label":"undetermined"}]`)
	write(t, filepath.Join(dir, "k/annotation/e.annotator-1.json"), labels("x.org/a/sub@v2/c.go:5:crypto/rsa.SignPSS", "reachable"))
	write(t, filepath.Join(dir, "k/annotation/e.annotator-2.json"), labels("x.org/a/sub@v2/c.go:5:crypto/rsa.SignPSS", "reachable"))
	write(t, filepath.Join(dir, "k/e.calls.tsv"), "x.org/a\tv1\tb.go\t10\t10\nx.org/a\tv1\tb.go\t20\t20\nx.org/a/sub\tv2\tc.go\t5\t6\n")
	write(t, filepath.Join(dir, "k/e.packages.txt"), "x.org/a@v1\nx.org/a/sub@v2\n")
	write(t, filepath.Join(dir, "deps/x.org/a@v1/b.go"), "")
	write(t, filepath.Join(dir, "deps/x.org/a@v1/unused/u.go"), "")
	write(t, filepath.Join(dir, "deps/x.org/a/sub@v2/c.go"), "")
	e, err := LoadEntry(filepath.Join(dir, "k"), "e", corpus.Go, filepath.Join(dir, "deps"))
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func claim(component, file string, line int, alg, verdict string) suitee.Claim {
	return suitee.Claim{Component: component, File: file, Start: line, End: line, Algorithm: alg, Verdict: verdict}
}

func TestLabelsNeedBothAnnotators(t *testing.T) {
	e := goEntry(t)
	if len(e.Items) != 3 || len(e.open) != 1 {
		t.Fatalf("items %+v, open %+v", e.Items, e.open)
	}
	if it := e.Items[2]; it.Label != reachable || !it.Annotated {
		t.Errorf("the agreed site: %+v", it)
	}
}

func TestLocate(t *testing.T) {
	e := goEntry(t)
	for _, c := range []suitee.Claim{
		claim("x.org/a/sub", "c.go", 5, "", ""),
		claim("pkg:golang/x.org/a/sub@v2", "c.go", 5, "", ""),
		claim("", "deps/x.org/a/sub@v2/c.go", 5, "", ""),
		claim("x.org/a/sub@v2", "deps/x.org/a/sub@v2/c.go", 5, "", ""),
		claim("x.org/a/sub", "x.org/a/sub/c.go", 5, "", ""),
		claim("x.org/a", "sub/c.go", 5, "", ""),
		claim("", "c.go", 5, "", ""),
	} {
		p, ok := e.locate(c)
		if c.Component == "x.org/a" { // no such file in that module
			if ok {
				t.Errorf("%+v located at %+v", c, p)
			}
			continue
		}
		if !ok || p != (place{"x.org/a/sub", "c.go"}) {
			t.Errorf("%+v located at %+v, %v", c, p, ok)
		}
	}
}

func TestScore(t *testing.T) {
	e := goEntry(t)
	s := e.Score([]suitee.Claim{
		claim("x.org/a", "b.go", 11, "SHA-1", "reachable"),     // named, wrong line
		claim("x.org/a", "b.go", 20, "SHA1", "reachable"),      // exact, wrong verdict
		claim("x.org/a", "b.go", 30, "MD5", "reachable"),       // on the open site: no item
		claim("x.org/a", "unused/u.go", 3, "RSA", "reachable"), // not in the build
		claim("x.org/a", "missing.go", 3, "RSA", "reachable"),
		claim("", "app/main.go", 3, "RSA", "reachable"),
	})
	want := []Hit{{Named: true, NamedRight: true}, {Named: true, Exact: true}, {}}
	for i := range want {
		if s.Hits[i] != want[i] {
			t.Errorf("item %d: %+v, want %+v", i, s.Hits[i], want[i])
		}
	}
	if s.Claims != 4 || s.Supported != 1 || s.InCryptoFile != 3 || s.Unlocated != 1 || s.Ignored != 2 {
		t.Errorf("%+v", s)
	}
}

func TestOneClaimOneItem(t *testing.T) {
	e := goEntry(t)
	s := e.Score([]suitee.Claim{claim("x.org/a", "b.go", 1, "SHA-1", "unreachable")})
	if s.Hits[0].Named || !s.Hits[1].NamedRight {
		t.Errorf("one claim names one item, the one its verdict fits: %+v", s.Hits)
	}
}

func TestJavaAndPythonNames(t *testing.T) {
	dir := t.TempDir()
	for _, id := range []string{"j", "p"} {
		write(t, filepath.Join(dir, "k", id+".json"), "[]")
		write(t, filepath.Join(dir, "k", id+".calls.tsv"), "")
		for _, n := range []string{"1", "2"} {
			write(t, filepath.Join(dir, "k/annotation", id+".annotator-"+n+".json"), `{"labels":[]}`)
		}
	}
	write(t, filepath.Join(dir, "j/org.x/lib-core@1/org/x/A.java"), "")
	write(t, filepath.Join(dir, "p/Foo_Bar@2/foobar/a.py"), "")
	j, err := LoadEntry(filepath.Join(dir, "k"), "j", corpus.Java, filepath.Join(dir, "j"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []string{"org.x:lib-core", "pkg:maven/org.x/lib-core@1", "lib-core", "org.x:lib-core:1", "org.x/lib-core@1", ""} {
		if p, ok := j.locate(claim(c, "org/x/A.java", 1, "", "")); !ok || p.module != "org.x:lib-core" {
			t.Errorf("%q: %+v %v", c, p, ok)
		}
	}
	p, err := LoadEntry(filepath.Join(dir, "k"), "p", corpus.Python, filepath.Join(dir, "p"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []string{"foo-bar", "pkg:pypi/foo-bar@2", "Foo_Bar", "foobar"} {
		if got, ok := p.locate(claim(c, "foobar/a.py", 1, "", "")); !ok || got.module != "Foo_Bar" {
			t.Errorf("%q: %+v %v", c, got, ok)
		}
	}
}

func TestRenderKeepsBothRecalls(t *testing.T) {
	e := goEntry(t)
	run := agentscore.Run{Record: suitee.Record{RunKey: suitee.RunKey{Track: "real", Entry: "e", Arm: "A", Repetition: 1}, Status: suitee.StatusOK},
		Answer: `{"claims":[{"component":"x.org/a","file":"b.go","lines":[11,11],"algorithm":"SHA-1","verdict":"reachable"}]}`}
	res, err := ScoreRuns(agentscore.RunSet{Runs: []agentscore.Run{run}}, map[string]*Entry{"e": e})
	if err != nil {
		t.Fatal(err)
	}
	if c := res[0].counts(all); c != (counts{3, 1, 1, 0, 0}) {
		t.Errorf("%+v", c)
	}
	if c := res[0].counts(func(i Item) bool { return !i.Annotated }); c.expected != 2 {
		t.Errorf("computed alone: %+v", c)
	}
}

func TestGoModuleArchiveRelativePath(t *testing.T) {
	e := goEntry(t)
	for _, tc := range []struct {
		component, file string
		want            bool
	}{
		{"pkg:golang/x.org/a/sub@v2", "a/sub@v2/c.go", true},
		{"pkg:golang/x.org/A/sub@v2", "A/sub@v2/c.go", true},
		{"pkg:golang/x.org/A/sub@v2", "A/sub@V2/c.go", false},
		{"pkg:golang/x.org/A/sub@v2", "A/sub@v2/C.go", false},
		{"x.org/a/sub", "deps/a/sub@v2/c.go", true},
		{"x.org/a/sub", "sub@v2/c.go", false},
		{"x.org/a/sub", "a/sub@v3/c.go", false},
		{"x.org/a/sub@v3", "a/sub@v2/c.go", false},
		{"pkg:cargo/x.org/a/sub@v2", "a/sub@v2/c.go", false},
		{"x.org/a", "a/sub@v2/c.go", false},
		{"", "a/sub@v2/c.go", false},
		{"x.org/a/sub", "a/sub@v2/elsewhere/c.go", false},
		{"x.org/a/sub", "a/sub@v2/x/../c.go", false},
	} {
		got, ok := e.locate(claim(tc.component, tc.file, 5, "RSA", reachable))
		if ok != tc.want || (ok && got != (place{"x.org/a/sub", "c.go"})) {
			t.Errorf("%q %q: %+v %t", tc.component, tc.file, got, ok)
		}
	}
}

func TestGoModuleArchiveRejectsAmbiguousVersion(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "x.org/a@v1/b.go"), "")
	write(t, filepath.Join(dir, "x.org/a@v2/b.go"), "")
	e := &Entry{Language: corpus.Go, modules: map[string]string{}, files: map[string][]string{}}
	if err := e.indexFiles(dir); err != nil {
		t.Fatal(err)
	}
	if got, ok := e.locate(claim("x.org/a", "a@v1/b.go", 10, "SHA-1", reachable)); ok {
		t.Errorf("ambiguous archive matched %+v", got)
	}
}

func TestGoModuleArchiveIgnoresCaseOnlyInUniqueModuleName(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "x.org/Team/Example@v1/b.go"), "")
	e := &Entry{Language: corpus.Go, modules: map[string]string{}, files: map[string][]string{}}
	if err := e.indexFiles(dir); err != nil {
		t.Fatal(err)
	}
	c := claim("pkg:golang/x.org/team/example@v1", "team/example@v1/b.go", 10, "SHA-1", reachable)
	if got, ok := e.locate(c); !ok || got != (place{"x.org/Team/Example", "b.go"}) {
		t.Fatalf("unique normalized module lost: %+v", got)
	}
	write(t, filepath.Join(dir, "x.org/team/example@v1/b.go"), "")
	e = &Entry{Language: corpus.Go, modules: map[string]string{}, files: map[string][]string{}}
	if err := e.indexFiles(dir); err != nil {
		t.Fatal(err)
	}
	if got, ok := e.locate(c); ok {
		t.Fatalf("case collision matched %+v", got)
	}
}
