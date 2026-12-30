package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/scanoss/crypto-benchmark/internal/agentscore"
	"github.com/scanoss/crypto-benchmark/internal/corpus"
)

func TestBlankReviewAndComparison(t *testing.T) {
	m := corpus.Manifest{Entries: []corpus.Entry{{ID: "repo", Source: corpus.Remote{URL: "https://github.com/example/project", SHA: strings.Repeat("a", 40)}}}}
	rows := []agentscore.AgreementRow{
		{Sample: agentscore.SampleGroundTruth, Entry: "do-not-export"},
		{Sample: agentscore.SampleSecond, Entry: "repo", Question: "q", File: "path/one #1.py", Start: 10, End: 12, Algorithm: "one", Judge: "supported_indirect", Reason: "hidden explanation", Second: "unsupported", Human: "unsupported"},
		{Sample: agentscore.SampleSecond, Entry: "repo", Question: "q", File: "two.py", Start: 5, End: 5, Algorithm: "two", Judge: "unsupported"},
	}
	sample, err := blindSample("run", m, rows)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := writeBlank(&out, sample); err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"hidden explanation", "supported", "do-not-export"} {
		if strings.Contains(out.String(), secret) {
			t.Fatalf("leaked %q", secret)
		}
	}
	if !strings.Contains(out.String(), "/path/one%20%231.py#L10-L12") {
		t.Fatal(out.String())
	}
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	if len(lines) != 3 {
		t.Fatal(out.String())
	}
	// Both choices are supported. Only one should agree. Existing values
	// in the optional human and second columns must have no effect.
	filled := lines[0] + "\n" + lines[2] + "supported\n" + lines[1] + "supported\n"
	got, err := compare(strings.NewReader(filled), sample)
	if err != nil || got.N != 2 || got.Agree != 1 {
		t.Fatalf("%+v %v", got, err)
	}
	for _, bad := range []string{
		out.String(), filled + "extra\n", strings.Replace(filled, "supported", "unrecognized", 1),
		strings.Replace(filled, "two.py", "changed.py", 1),
		strings.Replace(filled, lines[2], lines[1], 1),
		lines[0] + "\n" + lines[1] + "supported\n",
	} {
		if _, err := compare(strings.NewReader(bad), sample); err == nil {
			t.Errorf("accepted changed or incomplete sample %q", bad)
		}
	}
}
