package agentscore

import (
	"testing"

	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

func TestParseAnswerTrailingProseAfterTheBlock(t *testing.T) {
	answer := "Here is what I found.\n\n```json\n{\"claims\": [{\"component\": \"\", \"file\": \"./src/a.go\", \"lines\": [12, 14], \"algorithm\": \"RSA\", \"what\": \"signature\", \"verdict\": \" Flagged \"}]}\n```\n\nLet me know if you need more."
	claims, ok := ParseAnswer(answer)
	if !ok || len(claims) != 1 {
		t.Fatalf("ok=%v claims=%v", ok, claims)
	}
	want := suitee.Claim{File: "src/a.go", Start: 12, End: 14, Algorithm: "RSA", What: "signature", Verdict: "flagged"}
	if claims[0] != want {
		t.Errorf("got %+v, want %+v", claims[0], want)
	}
}

func TestParseAnswerLinesVariants(t *testing.T) {
	cases := map[string]struct{ start, end int }{
		`"lines": [3, 5]`:                      {3, 5},
		`"lines": [7]`:                         {7, 7},
		`"lines": 9`:                           {9, 9},
		`"lines": "12-14"`:                     {12, 14},
		`"lines": "L12-L14"`:                   {12, 14},
		`"lines": "8"`:                         {8, 8},
		`"lines": ["4", "6"]`:                  {4, 6},
		`"line": 21`:                           {21, 21},
		`"start_line": 30, "end_line": 33`:     {30, 33},
		`"start_line": 30`:                     {30, 30},
		`"lines": [9, 4]`:                      {0, 0},
		`"lines": [0, 0]`:                      {0, 0},
		`"lines": []`:                          {0, 0},
		`"lines": "none"`:                      {0, 0},
		`"note": "extra field is ignored"`:     {0, 0},
		`"lines": [5, 6], "unknown_field": {}`: {5, 6},
	}
	for frag, want := range cases {
		answer := "```json\n{\"claims\": [{\"file\": \"a.go\", " + frag + ", \"algorithm\": \"MD5\"}]}\n```"
		claims, ok := ParseAnswer(answer)
		if !ok || len(claims) != 1 {
			t.Errorf("%s: ok=%v claims=%v", frag, ok, claims)
			continue
		}
		if claims[0].Start != want.start || claims[0].End != want.end {
			t.Errorf("%s: lines %d-%d, want %d-%d", frag, claims[0].Start, claims[0].End, want.start, want.end)
		}
	}
}

func TestParseAnswerLastBlockWins(t *testing.T) {
	answer := "```json\n{\"claims\": [{\"file\": \"first.go\", \"lines\": [1, 1]}]}\n```\ntext\n```\n{\"claims\": [{\"file\": \"second.go\", \"lines\": [2, 2]}]}\n```\n"
	claims, ok := ParseAnswer(answer)
	if !ok || len(claims) != 1 || claims[0].File != "second.go" {
		t.Errorf("ok=%v claims=%v", ok, claims)
	}
}

func TestParseAnswerSkipsALaterBlockThatIsNotTheAnswer(t *testing.T) {
	answer := "```json\n{\"claims\": [{\"file\": \"a.go\", \"lines\": [1, 1]}]}\n```\nRun it with:\n```bash\ngo test ./...\n```\n"
	claims, ok := ParseAnswer(answer)
	if !ok || len(claims) != 1 {
		t.Errorf("ok=%v claims=%v", ok, claims)
	}
}

func TestParseAnswerNoBlock(t *testing.T) {
	for _, answer := range []string{"", "I found nothing at all.", "```json\nnot json\n```", "```json\n{\"findings\": []}\n```"} {
		if claims, ok := ParseAnswer(answer); ok || claims != nil {
			t.Errorf("%q: ok=%v claims=%v", answer, ok, claims)
		}
	}
}

func TestParseAnswerEmptyClaimsIsAnAnswer(t *testing.T) {
	claims, ok := ParseAnswer("Nothing to report.\n```json\n{\"claims\": []}\n```")
	if !ok || len(claims) != 0 {
		t.Errorf("ok=%v claims=%v", ok, claims)
	}
}

func TestParseAnswerFallsBackToABareObject(t *testing.T) {
	answer := "My answer: {\"claims\": [{\"file\": \"a.go\", \"lines\": [3, 4], \"algorithm\": \"MD5\"}]}"
	claims, ok := ParseAnswer(answer)
	if !ok || len(claims) != 1 || claims[0].Start != 3 {
		t.Errorf("ok=%v claims=%v", ok, claims)
	}
}

func TestParseAnswerNormalizesFiles(t *testing.T) {
	cases := map[string]string{
		`a\\b\\c.go`:           "a/b/c.go",
		`./x/../y.go`:          "y.go",
		`<workdir>/app/m.go`:   "app/m.go",
		`<workdir>\\app\\m.go`: "app/m.go",
		`/etc/passwd`:          "",
		`../outside.go`:        "",
		`x/../../outside.go`:   "",
		`C:\\Users\\me\\a.go`:  "",
		`<workdir>`:            "",
		``:                     "",
	}
	for in, want := range cases {
		answer := "```json\n{\"claims\": [{\"file\": \"" + in + "\", \"lines\": [1, 2]}]}\n```"
		claims, ok := ParseAnswer(answer)
		if !ok || len(claims) != 1 {
			t.Errorf("%q: ok=%v claims=%v", in, ok, claims)
			continue
		}
		if claims[0].File != want {
			t.Errorf("%q: file %q, want %q", in, claims[0].File, want)
		}
		if want == "" && (claims[0].Start != 0 || claims[0].End != 0) {
			t.Errorf("%q: a claim without a location keeps no lines: %+v", in, claims[0])
		}
	}
}
