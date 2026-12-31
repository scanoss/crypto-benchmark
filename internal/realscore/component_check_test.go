package realscore

import (
	"bytes"
	"strings"
	"testing"

	"github.com/scanoss/crypto-benchmark/internal/agentscore"
	"github.com/scanoss/crypto-benchmark/internal/corpus"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

func TestComponentCheckDoesNotCreditAnotherModule(t *testing.T) {
	e := goEntry(t)
	const answer = `{"claims":[
 {"component":"x.org/absent","file":"b.go","line":10,"algorithm":"SHA-1","verdict":"reachable"},
 {"component":"x.org/absent","file":"unused/u.go","line":1,"algorithm":"SHA-1"},
 {"component":"x.org/absent","file":"missing.go","line":10,"algorithm":"SHA-1"},
 {"file":"b.go","line":20,"algorithm":"SHA-1","verdict":"unreachable"},
 {"component":"x.org/absent","file":"x.org/a/sub@v2/c.go","line":5,"algorithm":"RSA","verdict":"reachable"},
 {"component":"x.org/a","file":"app/main.go","line":2}
 ]}`
	rs := agentscore.RunSet{Runs: []agentscore.Run{{Record: suitee.Record{RunKey: suitee.RunKey{Entry: "e", Arm: "C", Repetition: 1}}, Answer: answer}}}
	var out bytes.Buffer
	if err := WriteComponentCheck(&out, map[string]*Entry{"e": e}, rs); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(out.String(), "e\tC\t1\t2\t1,2\t2\t-1\t-1\t-1\t-1\t-1\t-1\t0\t-\t0\t0\t0\t0\t0\t0\t0\n") {
		t.Fatal(out.String())
	}
	claims, ok := agentscore.ParseAnswer(answer)
	if !ok {
		t.Fatal("answer parse")
	}
	s := e.Score(claims)
	if s.Unlocated != 1 || s.Ignored != 2 || s.Supported != 3 {
		t.Fatalf("changed frozen match: %+v", s)
	}
}

func TestComponentCheckKeepsComponentsAndUniquePaths(t *testing.T) {
	e := goEntry(t)
	cases := []suitee.Claim{
		claim("", "b.go", 10, "SHA-1", reachable),
		claim("x.org/a", "b.go", 10, "SHA-1", reachable),
		claim("x.org/a/sub", "a/sub@v2/c.go", 5, "RSA", reachable),
		claim("x.org/unknown", "b.go", 10, "SHA-1", reachable),
		claim("x.org/unknown", "nowhere.go", 4, "SHA-1", reachable),
	}
	r := e.reviewSources(cases)
	if len(r.Unlocated) != 1 || r.Unlocated[0] != 5 || len(r.Conflicts) != 1 || r.Conflicts[0] != 4 {
		t.Fatalf("review: %+v", r)
	}
}

func TestVersionCheckNeedsAnExplicitPinAndOneArchive(t *testing.T) {
	s := newSourceIndex(corpus.Java)
	s.archives = map[string]string{"org.example/lib": "org.example/lib@1.2", "org.example/ambiguous": ""}
	for _, name := range []string{"pkg:maven/org.example/lib@1.1", "org.example/lib@1.1", "org.example:lib:1.10", "org.example:lib@1.1?type=jar"} {
		if !s.differentVersion(name, "org.example:lib") {
			t.Errorf("missed conflict for %q", name)
		}
	}
	for _, name := range []string{"", "org.example:lib", "lib@1", "org.example:lib:1.2", "org.example/lib@1.2", "org.example/lib@", "other/lib@1.1", "org.example/lib@1.1/sub"} {
		if s.differentVersion(name, "org.example:lib") {
			t.Errorf("spurious conflict for %q", name)
		}
	}
	if s.differentVersion("org.example:ambiguous:2", "org.example:ambiguous") {
		t.Error("chose an ambiguous version")
	}
}

func TestVersionCheckReassignsClaimsAndKeepsTheOriginal(t *testing.T) {
	e := goEntry(t)
	claims := []suitee.Claim{
		claim("pkg:golang/x.org/a@v0", "b.go", 10, "SHA-1", reachable),
		claim("x.org/a@v1", "b.go", 10, "SHA-1", unreachable),
		claim("x.org/a@v3", "b.go", 20, "SHA-1", unreachable),
		claim("x.org/a@v3", "missing.go", 1, "SHA-1", reachable),
	}
	r := e.reviewSources(claims)
	if len(r.Conflicts) != 0 || len(r.Unlocated) != 1 || r.Unlocated[0] != 4 {
		t.Fatalf("unexpected component results: %+v", r)
	}
	deltas := e.appendCheck(nil, claims, e.Score(claims), r.Versions)
	if got := strings.Join(deltas, " "); got != "2 1,3 2 0 -2 -1 -2 -1 -2" {
		t.Fatal(got)
	}
	if got := e.Score(claims); got.Supported != 3 || !got.Hits[0].ExactRight || !got.Hits[1].ExactRight {
		t.Fatalf("changed original: %+v", got)
	}
}
