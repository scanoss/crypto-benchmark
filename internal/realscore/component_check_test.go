package realscore

import (
	"bytes"
	"strings"
	"testing"

	"github.com/scanoss/crypto-benchmark/internal/agentscore"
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
	if !strings.HasSuffix(out.String(), "e\tC\t1\t2\t1,2\t2\t-1\t-1\t-1\t-1\t-1\t-1\n") {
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
