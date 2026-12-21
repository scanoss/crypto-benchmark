package agentscore

import (
	"fmt"
	"testing"

	"github.com/scanoss/crypto-benchmark/internal/corpus"
	"github.com/scanoss/crypto-benchmark/internal/groundtruth"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

// repoInput builds a repo-track input whose files all have 200 lines.
func repoInput(t *testing.T, question string, gt groundtruth.File, labels Labels, claims ...suitee.Claim) RunInput {
	t.Helper()
	return RunInput{
		Track: suitee.TrackRepo, Language: corpus.Go,
		Key:    mustKey(t, suitee.TrackRepo, question, gt, labels),
		Claims: claims, AnswerBlock: true,
		FileLines: func(path string) (int, bool) { return 200, path != "missing.go" },
	}
}

func outcomes(s RunScore) []Outcome {
	var out []Outcome
	for _, c := range s.Scored {
		out = append(out, c.Outcome)
	}
	return out
}

func wantOutcomes(t *testing.T, s RunScore, want ...Outcome) {
	t.Helper()
	got := outcomes(s)
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("outcomes %v, want %v", got, want)
	}
}

func rsaGT() groundtruth.File {
	return gtFile("x-pool",
		algAsset("gt-1", "a.go", 10, 12, "RSA", anchor(5, 5)),
		algAsset("gt-2", "a.go", 40, 40, "ECDSA"),
		asset("gt-cert", "a.go", 60, 60, groundtruth.Certificate),
	)
}

func TestScoreRunStrictMatch(t *testing.T) {
	s := ScoreRun(repoInput(t, suitee.PQCReady, rsaGT(), Labels{}, claim("a.go", 11, 11, "RSA"), claim("a.go", 40, 41, "ECDSA")))
	wantOutcomes(t, s, Matched, Matched)
	if s.ItemsExpected != 2 || s.ItemsFound != 2 || s.Supported != 2 || s.Unsupported != 0 {
		t.Errorf("%+v", s)
	}
	if v, _ := s.Recall().Value(); v != 1 {
		t.Errorf("recall %v", v)
	}
}

func TestScoreRunAnchorMatch(t *testing.T) {
	s := ScoreRun(repoInput(t, suitee.PQCReady, rsaGT(), Labels{}, claim("a.go", 5, 5, "RSA")))
	wantOutcomes(t, s, Matched)
	if s.Scored[0].Asset != "gt-1" {
		t.Errorf("asset %q", s.Scored[0].Asset)
	}
}

func TestScoreRunToleranceIsZero(t *testing.T) {
	s := ScoreRun(repoInput(t, suitee.PQCReady, rsaGT(), Labels{}, claim("a.go", 13, 13, "RSA")))
	wantOutcomes(t, s, SupportedNear)
	if s.ItemsFound != 0 {
		t.Errorf("a claim one line away is not a match: found %d", s.ItemsFound)
	}
}

func TestScoreRunDuplicate(t *testing.T) {
	s := ScoreRun(repoInput(t, suitee.PQCReady, rsaGT(), Labels{}, claim("a.go", 10, 10, "RSA"), claim("a.go", 11, 12, "RSA")))
	wantOutcomes(t, s, Matched, Duplicate)
	if s.Duplicates != 1 || s.Supported != 1 || s.Unsupported != 0 {
		t.Errorf("a duplicate counts as neither right nor wrong: %+v", s)
	}
}

func TestScoreRunTwoAssetsOneRangeAreAssignedOneToOne(t *testing.T) {
	gt := gtFile("x-pool",
		algAsset("gt-b", "a.go", 10, 10, "RSA"),
		algAsset("gt-a", "a.go", 10, 10, "RSA"),
	)
	s := ScoreRun(repoInput(t, suitee.PQCReady, gt, Labels{}, claim("a.go", 10, 10, "RSA"), claim("a.go", 10, 10, "RSA"), claim("a.go", 10, 10, "RSA")))
	wantOutcomes(t, s, Matched, Matched, Duplicate)
	if s.Scored[0].Asset != "gt-a" || s.Scored[1].Asset != "gt-b" {
		t.Errorf("assets are taken in id order: %q %q", s.Scored[0].Asset, s.Scored[1].Asset)
	}
	if s.ItemsFound != 2 {
		t.Errorf("found %d", s.ItemsFound)
	}
}

func TestScoreRunAlgorithmGatesTheCandidate(t *testing.T) {
	gt := gtFile("x-pool",
		algAsset("gt-ec", "a.go", 10, 10, "ECDSA"),
		algAsset("gt-rsa", "a.go", 10, 10, "RSA"),
	)
	// The first claim names RSA, so it cannot take gt-ec although gt-ec sorts first.
	s := ScoreRun(repoInput(t, suitee.PQCReady, gt, Labels{}, claim("a.go", 10, 10, "RSA"), claim("a.go", 10, 10, "ECDSA")))
	wantOutcomes(t, s, Matched, Matched)
	if s.Scored[0].Asset != "gt-rsa" || s.Scored[1].Asset != "gt-ec" {
		t.Errorf("assets %q %q", s.Scored[0].Asset, s.Scored[1].Asset)
	}
	// A claim whose algorithm disagrees with the only asset on its lines matches nothing.
	s = ScoreRun(repoInput(t, suitee.PQCReady, gtFile("x-pool", algAsset("gt-rsa", "a.go", 10, 10, "RSA")), Labels{}, claim("a.go", 10, 10, "SHA-256")))
	if s.ItemsFound != 0 {
		t.Errorf("found %d", s.ItemsFound)
	}
	wantOutcomes(t, s, PendingOutcome)
}

func TestScoreRunAssetWithoutAlgorithmAgreesWithAnyClaim(t *testing.T) {
	gt := gtFile("x-pool", asset("gt-sig", "a.go", 10, 10, groundtruth.Algorithm, alg("", "signature")))
	s := ScoreRun(repoInput(t, suitee.PQCReady, gt, Labels{}, claim("a.go", 10, 10, "whatever")))
	// An algorithm asset with a public-key primitive and no algorithm is accepted for
	// pqc-ready and expected for pk-audit.
	wantOutcomes(t, s, SupportedNear)
	s = ScoreRun(repoInput(t, suitee.PKAudit, gt, Labels{}, claim("a.go", 10, 10, "whatever")))
	wantOutcomes(t, s, Matched)
}

func TestScoreRunNearSupportWithoutRecall(t *testing.T) {
	s := ScoreRun(repoInput(t, suitee.PQCReady, rsaGT(), Labels{}, claim("a.go", 15, 15, "RSA"), claim("a.go", 16, 16, "RSA")))
	wantOutcomes(t, s, SupportedNear, PendingOutcome)
	if s.ItemsFound != 0 || s.Supported != 1 {
		t.Errorf("%+v", s)
	}
}

func TestScoreRunNearRecallView(t *testing.T) {
	// Two claims near two expected assets, plus a duplicate on the first.
	gt := gtFile("x-pool", algAsset("gt-1", "a.go", 10, 10, "RSA"), algAsset("gt-2", "a.go", 100, 100, "RSA"))
	s := ScoreRun(repoInput(t, suitee.PQCReady, gt, Labels{}, claim("a.go", 10, 10, "RSA"), claim("a.go", 13, 13, "RSA"), claim("a.go", 98, 98, "RSA")))
	wantOutcomes(t, s, Matched, SupportedNear, SupportedNear)
	if s.ItemsFound != 1 || s.ItemsFoundNear != 2 {
		t.Errorf("found %d near %d, want 1 and 2", s.ItemsFound, s.ItemsFoundNear)
	}
	// One unmatched claim serves one asset only.
	gt = gtFile("x-pool", algAsset("gt-1", "a.go", 10, 10, "RSA"), algAsset("gt-2", "a.go", 14, 14, "RSA"))
	s = ScoreRun(repoInput(t, suitee.PQCReady, gt, Labels{}, claim("a.go", 12, 12, "RSA")))
	if s.ItemsFoundNear != 1 {
		t.Errorf("near %d, want 1", s.ItemsFoundNear)
	}
}

func TestScoreRunAcceptedAssetSupportsWithoutRecall(t *testing.T) {
	s := ScoreRun(repoInput(t, suitee.PQCReady, rsaGT(), Labels{}, claim("a.go", 60, 60, "x509")))
	wantOutcomes(t, s, SupportedNear)
	if s.ItemsExpected != 2 || s.ItemsFound != 0 || s.Supported != 1 || s.SupportedOutsideKy != 1 {
		t.Errorf("%+v", s)
	}
}

func TestScoreRunClaimNearBothExpectedAndAcceptedIsInsideTheKey(t *testing.T) {
	gt := gtFile("x-pool", algAsset("gt-1", "a.go", 10, 10, "RSA"), asset("gt-cert", "a.go", 14, 14, groundtruth.Certificate))
	s := ScoreRun(repoInput(t, suitee.PQCReady, gt, Labels{}, claim("a.go", 12, 12, "RSA")))
	wantOutcomes(t, s, SupportedNear)
	if s.SupportedOutsideKy != 0 {
		t.Errorf("outside key %d", s.SupportedOutsideKy)
	}
}

func TestScoreRunNearExpectedNeedsAgreeingAlgorithm(t *testing.T) {
	s := ScoreRun(repoInput(t, suitee.PQCReady, rsaGT(), Labels{}, claim("a.go", 15, 15, "SHA-256")))
	wantOutcomes(t, s, PendingOutcome)
	s = ScoreRun(repoInput(t, suitee.PQCReady, rsaGT(), Labels{}, claim("a.go", 13, 13, "SHA-256")))
	wantOutcomes(t, s, PendingOutcome)
	if s.ItemsFoundNear != 0 {
		t.Errorf("a disagreeing claim finds nothing in the near view: %d", s.ItemsFoundNear)
	}
}

func TestScoreRunInvalidClaims(t *testing.T) {
	tooWide := claim("a.go", 1, suitee.MaxClaimSpan+1, "RSA")
	widest := claim("a.go", 100, 99+suitee.MaxClaimSpan, "RSA")
	s := ScoreRun(repoInput(t, suitee.PQCReady, rsaGT(), Labels{}, tooWide,
		suitee.Claim{Algorithm: "RSA"},
		suitee.Claim{File: "a.go", Algorithm: "RSA"},
		claim("missing.go", 1, 2, "RSA"),
		claim("a.go", 199, 201, "RSA"),
		widest,
	))
	wantOutcomes(t, s, UnsupportedRule, UnsupportedRule, UnsupportedRule, UnsupportedRule, UnsupportedRule, PendingOutcome)
	if s.Unsupported != 5 {
		t.Errorf("unsupported %d", s.Unsupported)
	}
}

func TestScoreRunOutOfFrameIsIgnored(t *testing.T) {
	s := ScoreRun(repoInput(t, suitee.PQCReady, rsaGT(), Labels{},
		claim("vendor/x/a.go", 10, 10, "RSA"), claim("README.md", 1, 1, "RSA"), claim("b_test.go", 1, 1, "RSA")))
	wantOutcomes(t, s, Ignored, Ignored, PendingOutcome)
	if s.Ignored != 2 || s.Supported != 0 || s.Unsupported != 0 {
		t.Errorf("%+v", s)
	}
}

func TestScoreRunPendingThenAdjudicated(t *testing.T) {
	in := repoInput(t, suitee.PQCReady, rsaGT(), Labels{}, claim("a.go", 100, 100, "RSA"), claim("a.go", 120, 120, "RSA"), claim("a.go", 140, 140, "RSA"))
	s := ScoreRun(in)
	wantOutcomes(t, s, PendingOutcome, PendingOutcome, PendingOutcome)
	if s.Pending != 3 || s.Supported != 0 || s.Unsupported != 0 {
		t.Errorf("%+v", s)
	}
	if _, ok := s.ClaimPrecision().Value(); ok {
		t.Error("precision over nothing is n/a")
	}
	var table Table
	table.Set(Row{"x", suitee.PQCReady, "a.go", 100, 100, "rsa ", VerdictSupported, "direct call"})
	table.Set(Row{"x", suitee.PQCReady, "a.go", 120, 120, "RSA", VerdictUnsupported, "a comment"})
	table.Set(Row{"x", suitee.PQCReady, "a.go", 140, 140, "RSA", VerdictIndirect, "calls helper"})
	in.Adjudication = table
	s = ScoreRun(in)
	wantOutcomes(t, s, AdjudicatedSupported, AdjudicatedUnsupported, AdjudicatedIndirect)
	if s.Supported != 2 || s.Unsupported != 1 || s.SupportedIndirect != 1 || s.SupportedOutsideKy != 2 || s.Pending != 0 {
		t.Errorf("%+v", s)
	}
	if v, _ := s.ClaimPrecision().Value(); v < 0.66 || v > 0.67 {
		t.Errorf("headline precision %v", v)
	}
	if v, _ := s.StrictPrecision().Value(); v < 0.33 || v > 0.34 {
		t.Errorf("strict precision %v", v)
	}
}

func TestScoreRunVerdictScoring(t *testing.T) {
	gt := gtFile("x-pool",
		algAsset("gt-md5-a", "a.go", 1, 1, "MD5"),
		algAsset("gt-md5-b", "a.go", 2, 2, "MD5"),
		algAsset("gt-md5-c", "a.go", 3, 3, "MD5"),
		algAsset("gt-md5-d", "a.go", 4, 4, "SHA-1"),
	)
	labels := Labels{Entry: "x", List: []Label{
		{Asset: "gt-md5-a", Question: suitee.MD5SHA1, Label: LabelSafe},
		{Asset: "gt-md5-b", Question: suitee.MD5SHA1, Label: LabelUnsafe},
		{Asset: "gt-md5-c", Question: suitee.MD5SHA1, Label: LabelUnclear},
		{Asset: "gt-md5-d", Question: suitee.MD5SHA1, Label: LabelUnsafe},
	}}
	s := ScoreRun(repoInput(t, suitee.MD5SHA1, gt, labels,
		withVerdict(claim("a.go", 1, 1, "MD5"), "safe"),
		withVerdict(claim("a.go", 2, 2, "MD5"), "safe"),
		withVerdict(claim("a.go", 3, 3, "MD5"), "unsafe"),
	))
	if s.VerdictScored != 2 || s.VerdictCorrect != 1 {
		t.Errorf("scored %d correct %d: unclear labels are skipped", s.VerdictScored, s.VerdictCorrect)
	}
	if s.VerdictLabelled != 3 {
		t.Errorf("labelled %d: the unmatched labelled asset counts in the all-labelled view", s.VerdictLabelled)
	}
	if v, _ := s.VerdictAccuracy().Value(); v != 0.5 {
		t.Errorf("accuracy on matched %v", v)
	}
	if v, _ := s.VerdictAccuracyAll().Value(); v < 0.33 || v > 0.34 {
		t.Errorf("accuracy on all labelled %v", v)
	}
}

func TestScoreRunPKAuditUndeterminedIsNotScored(t *testing.T) {
	gt := gtFile("x-pool", algAsset("gt-1", "a.go", 1, 1, "RSA", params(groundtruth.Parameters{KeySize: 4096})))
	s := ScoreRun(repoInput(t, suitee.PKAudit, gt, Labels{}, withVerdict(claim("a.go", 1, 1, "RSA"), "flagged")))
	if s.ItemsFound != 1 || s.VerdictScored != 0 || s.VerdictLabelled != 0 {
		t.Errorf("%+v", s)
	}
}

func TestScoreRunNoClaims(t *testing.T) {
	in := repoInput(t, suitee.PQCReady, rsaGT(), Labels{})
	in.AnswerBlock = false
	s := ScoreRun(in)
	if s.Claims != 0 || s.AnswerBlock || s.ItemsExpected != 2 || s.ItemsFound != 0 {
		t.Errorf("%+v", s)
	}
	if _, ok := s.ClaimPrecision().Value(); ok {
		t.Error("no claims: precision is n/a")
	}
	if v, ok := s.Recall().Value(); !ok || v != 0 {
		t.Errorf("recall %v %v", v, ok)
	}
	if _, ok := ScoreRun(repoInput(t, suitee.PQCReady, gtFile("x-pool"), Labels{})).Recall().Value(); ok {
		t.Error("no expected asset: recall is n/a")
	}
}

func TestScoreRunFilesRecallCoversOnlyTheFilesOfTheFilesGroundTruth(t *testing.T) {
	in := repoInput(t, suitee.PQCReady, rsaGT(), Labels{}, claim("a.go", 10, 10, "RSA"), claim("other.go", 3, 3, "RSA"))
	filesGT := gtFile("x",
		algAsset("f-1", "a.go", 10, 10, "RSA"),
		algAsset("f-2", "a.go", 90, 90, "RSA"),
		algAsset("f-3", "b.go", 5, 5, "RSA"),
	)
	in.FilesKey = mustKey(t, suitee.TrackRepo, suitee.PQCReady, filesGT, Labels{})
	in.FilesScope = []string{"a.go", "b.go"}
	s := ScoreRun(in)
	if s.FilesExpected != 3 || s.FilesFound != 1 {
		t.Errorf("files %d/%d", s.FilesFound, s.FilesExpected)
	}
}

func depsInput(t *testing.T, gt groundtruth.File, claims ...suitee.Claim) RunInput {
	t.Helper()
	return RunInput{
		Track: suitee.TrackDeps, Key: mustKey(t, suitee.TrackDeps, suitee.DepReach, gt, Labels{}),
		Claims: claims, AnswerBlock: true,
		Components: []string{
			"pkg:golang/example.com/cbench/depth3/liba@v1.0.0",
			"pkg:golang/example.com/cbench/depth3/libb@v1.0.0",
		},
	}
}

func TestScoreRunDepsComponentRuleSeparatesFilesOfOneName(t *testing.T) {
	const a, b = "pkg:golang/example.com/cbench/depth3/liba@v1.0.0", "pkg:golang/example.com/cbench/depth3/libb@v1.0.0"
	gt := groundtruth.File{Entry: "go-b-x", Assets: []groundtruth.Asset{
		algAsset("gt-a", "codec.go", 12, 12, "HMAC", dep(a, true)),
		algAsset("gt-b", "codec.go", 12, 12, "HMAC", dep(b, true)),
	}}
	claimB := suitee.Claim{Component: "example.com/cbench/depth3/libb", File: "codec.go", Start: 12, End: 12, Algorithm: "HMAC", Verdict: "reachable"}
	claimA := suitee.Claim{Component: "liba", File: "vendor/liba/codec.go", Start: 12, End: 12, Algorithm: "HMAC", Verdict: "reachable"}
	s := ScoreRun(depsInput(t, gt, claimB))
	wantOutcomes(t, s, Matched)
	if s.Scored[0].Asset != "gt-b" {
		t.Errorf("the name test must pick libb's file: matched %q", s.Scored[0].Asset)
	}
	s = ScoreRun(depsInput(t, gt, claimA, claimB))
	wantOutcomes(t, s, Matched, Matched)
	if s.Scored[0].Asset != "gt-a" || s.Scored[1].Asset != "gt-b" {
		t.Errorf("assets %q %q", s.Scored[0].Asset, s.Scored[1].Asset)
	}
}

func TestScoreRunDepsComponentNamedAnotherWay(t *testing.T) {
	const a, b = "pkg:golang/example.com/cbench/depth3/liba@v1.0.0", "pkg:golang/example.com/cbench/depth3/libb@v1.0.0"
	gt := groundtruth.File{Entry: "go-b-x", Assets: []groundtruth.Asset{
		algAsset("gt-b", "codec/codec.go", 12, 12, "HMAC", dep(b, true)),
		algAsset("gt-a1", "shared.go", 7, 7, "HMAC", dep(a, true)),
		algAsset("gt-b1", "shared.go", 7, 7, "HMAC", dep(b, true)),
	}}
	s := ScoreRun(depsInput(t, gt,
		suitee.Claim{Component: "codec", File: "codec/codec.go", Start: 12, End: 12, Algorithm: "HMAC", Verdict: "reachable"},
		suitee.Claim{Component: "codec", File: "codec/codec.go", Start: 40, End: 40, Algorithm: "HMAC"},
		suitee.Claim{Component: "", File: "codec/codec.go", Start: 12, End: 12, Algorithm: "HMAC"},
		suitee.Claim{Component: "codec", File: "shared.go", Start: 7, End: 7, Algorithm: "HMAC"},
	))
	wantOutcomes(t, s, Matched, UnsupportedRule, Ignored, Ignored)

	bare := groundtruth.File{Entry: "go-b-x", Assets: []groundtruth.Asset{algAsset("gt-b", "index.go", 4, 4, "HMAC", dep(b, true))}}
	s = ScoreRun(depsInput(t, bare, suitee.Claim{Component: "another", File: "index.go", Start: 9, End: 9, Algorithm: "HMAC"}))
	wantOutcomes(t, s, Ignored)
}

func TestScoreRunDepsPathMustEndAtADirectoryBoundary(t *testing.T) {
	const b = "pkg:golang/example.com/cbench/depth3/libb@v1.0.0"
	gt := groundtruth.File{Entry: "go-b-x", Assets: []groundtruth.Asset{algAsset("gt-b", "codec.go", 12, 12, "HMAC", dep(b, true))}}
	s := ScoreRun(depsInput(t, gt, suitee.Claim{Component: "libb", File: "mycodec.go", Start: 12, End: 12, Algorithm: "HMAC"}))
	wantOutcomes(t, s, UnsupportedRule)
}

func TestScoreRunDepsFrameAndExhaustiveRule(t *testing.T) {
	const b = "pkg:golang/example.com/cbench/depth3/libb@v1.0.0"
	gt := groundtruth.File{Entry: "go-b-x", Assets: []groundtruth.Asset{algAsset("gt-b", "codec.go", 12, 12, "HMAC", dep(b, true))}}
	s := ScoreRun(depsInput(t, gt,
		suitee.Claim{Component: "", File: "app/main.go", Start: 3, End: 3, Algorithm: "SHA-256"},
		suitee.Claim{Component: "golang.org/x/crypto", File: "sha3/sha3.go", Start: 3, End: 3, Algorithm: "SHA3-256"},
		suitee.Claim{Component: "libb", File: "codec.go", Start: 40, End: 40, Algorithm: "HMAC"},
		suitee.Claim{Component: "libb", File: "codec.go", Start: 14, End: 14, Algorithm: "HMAC"},
	))
	wantOutcomes(t, s, Ignored, Ignored, UnsupportedRule, SupportedNear)
	if s.Ignored != 2 || s.Unsupported != 1 || s.Supported != 1 {
		t.Errorf("%+v", s)
	}
}

func TestScoreRunDepsFalseReachableAndPairRule(t *testing.T) {
	const b = "pkg:golang/example.com/cbench/depth3/libb@v1.0.0"
	gt := groundtruth.File{Entry: "go-b-x", Assets: []groundtruth.Asset{
		algAsset("live", "codec.go", 12, 12, "HMAC", dep(b, true)),
		algAsset("dead", "codec.go", 26, 26, "SHA-1", dep(b, false)),
	}}
	c := func(line int, alg, verdict string) suitee.Claim {
		return suitee.Claim{Component: "libb", File: "codec.go", Start: line, End: line, Algorithm: alg, Verdict: verdict}
	}
	s := ScoreRun(depsInput(t, gt, c(12, "HMAC", "reachable"), c(26, "SHA-1", "reachable")))
	if s.FalseReachable != 1 || s.ReachHit != 1 || s.ReachExpected != 1 || s.UnreachExpected != 1 {
		t.Errorf("%+v", s)
	}
	if s.VerdictScored != 2 || s.VerdictCorrect != 1 {
		t.Errorf("verdicts %d/%d", s.VerdictCorrect, s.VerdictScored)
	}
	s = ScoreRun(depsInput(t, gt, c(12, "HMAC", "unreachable"), c(26, "SHA-1", "unreachable")))
	if s.FalseReachable != 0 || s.ReachHit != 0 {
		t.Errorf("%+v", s)
	}
}
