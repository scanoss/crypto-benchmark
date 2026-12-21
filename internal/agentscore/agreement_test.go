package agentscore

import (
	"path/filepath"
	"testing"

	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

func manyMatched(n int) []RunResult {
	var out []RunResult
	for i := 1; i <= n; i++ {
		c := suitee.Claim{File: "a.go", Start: i, End: i, Algorithm: "RSA"}
		out = append(out, scoredResult("e", "pqc-ready", "A", 1, Matched, c))
		out = append(out, scoredResult("e", "pqc-ready", "B", 1, SupportedNear, c)) // the same claim in another arm
	}
	return out
}

func TestGroundTruthSampleIsDeterministicDistinctAndCapped(t *testing.T) {
	results := manyMatched(80)
	a := GroundTruthClaims("set-1", results, SampleSize)
	b := GroundTruthClaims("set-1", results, SampleSize)
	if len(a) != SampleSize {
		t.Fatalf("sample %d", len(a))
	}
	for k := range a {
		if _, ok := b[k]; !ok {
			t.Fatal("the same run set id must draw the same sample")
		}
	}
	c := GroundTruthClaims("set-2", results, SampleSize)
	same := 0
	for k := range a {
		if _, ok := c[k]; ok {
			same++
		}
	}
	if same == SampleSize {
		t.Error("another run set id must draw another sample")
	}
	if few := GroundTruthClaims("set-1", manyMatched(7), SampleSize); len(few) != 7 {
		t.Errorf("fewer claims than the cap: %d", len(few))
	}
	for _, g := range a {
		if !g.Sample {
			t.Error("sample claims are flagged")
		}
	}
}

func TestSecondSampleIsStratified(t *testing.T) {
	var table Table
	for i := 1; i <= 60; i++ {
		v := VerdictSupported
		if i%3 == 0 {
			v = VerdictIndirect
		}
		table.Set(Row{"e", "q", "a.go", i, i, "RSA", v, ""})
	}
	for i := 100; i < 110; i++ {
		table.Set(Row{"e", "q", "a.go", i, i, "RSA", VerdictUnsupported, ""})
	}
	rows := SecondSample("set", table, 25)
	var sup, unsup int
	for _, r := range rows {
		if r.Sample != SampleSecond || r.Reference != "" || r.Second != "" || r.Human != "" || r.Judge == "" {
			t.Fatalf("row %+v", r)
		}
		if binary(r.Judge) == VerdictSupported {
			sup++
		} else {
			unsup++
		}
	}
	if sup != 25 || unsup != 10 {
		t.Errorf("supported %d unsupported %d, want 25 and all 10", sup, unsup)
	}
}

func TestAgreementCountsFilledColumns(t *testing.T) {
	rows := []AgreementRow{
		{Sample: SampleGroundTruth, Reference: VerdictSupported, Judge: VerdictSupported},
		{Sample: SampleGroundTruth, Reference: VerdictSupported, Judge: VerdictIndirect},
		{Sample: SampleGroundTruth, Reference: VerdictSupported, Judge: VerdictUnsupported},
		{Sample: SampleSecond, Judge: VerdictSupported, Second: VerdictSupported},
		{Sample: SampleSecond, Judge: VerdictUnsupported, Second: VerdictSupported, Human: VerdictUnsupported},
		{Sample: SampleSecond, Judge: VerdictSupported},
	}
	stats := Agreement(rows)
	if len(stats) != 2 || stats[0].Sample != SampleGroundTruth {
		t.Fatalf("%+v", stats)
	}
	if g := stats[0]; g.Reference != (Pairing{3, 2}) || g.Second.N != 0 {
		t.Errorf("ground truth %+v", g)
	}
	if s := stats[1]; s.Rows != 3 || s.Second != (Pairing{2, 1}) || s.Human != (Pairing{1, 1}) || s.Reference.N != 0 {
		t.Errorf("second %+v", s)
	}
}

func TestAgreementFileKeepsHumanCells(t *testing.T) {
	path := filepath.Join(t.TempDir(), AgreementFile)
	rows := []AgreementRow{
		{Sample: SampleSecond, Entry: "e", Question: "q", File: "a.go", Start: 1, End: 1, Algorithm: "RSA", Judge: VerdictSupported, Second: VerdictUnsupported, Human: VerdictSupported, Reason: "multi\nline"},
		{Sample: SampleGroundTruth, Entry: "e", Question: "q", File: "a.go", Start: 2, End: 2, Algorithm: "RSA", Reference: VerdictSupported, Judge: VerdictSupported},
	}
	if err := WriteAgreement(path, rows); err != nil {
		t.Fatal(err)
	}
	back, err := ReadAgreement(path)
	if err != nil || len(back) != 2 {
		t.Fatalf("%v %v", err, back)
	}
	if back[0].Sample != SampleGroundTruth || back[1].Second != VerdictUnsupported || back[1].Human != VerdictSupported || back[1].Reason != "multi line" {
		t.Errorf("%+v", back)
	}
}
