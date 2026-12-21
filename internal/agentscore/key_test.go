package agentscore

import (
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/scanoss/crypto-benchmark/internal/check"
	"github.com/scanoss/crypto-benchmark/internal/groundtruth"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

func poolFixture() groundtruth.File {
	return gtFile("x-pool",
		algAsset("rsa-oaep", "a.go", 1, 1, "RSA-OAEP"),
		algAsset("rsa-3072", "a.go", 2, 2, "RSA", params(groundtruth.Parameters{KeySize: 3072})),
		algAsset("rsa-2048", "a.go", 3, 3, "RSA", params(groundtruth.Parameters{KeySize: 2048})),
		algAsset("rsa-4096", "a.go", 4, 4, "RSA", params(groundtruth.Parameters{KeySize: 4096})),
		algAsset("rsa-nosize", "a.go", 5, 5, "RSA"),
		algAsset("ec-384", "a.go", 6, 6, "ECDSA", params(groundtruth.Parameters{Curve: "secp384r1"})),
		algAsset("ec-256", "a.go", 7, 7, "ECDSA", params(groundtruth.Parameters{Curve: "P-256"})),
		algAsset("ec-nocurve", "a.go", 8, 8, "ECDH"),
		algAsset("ed", "a.go", 9, 9, "Ed25519"),
		algAsset("mlkem", "a.go", 10, 10, "ML-KEM-768"),
		algAsset("mldsa", "a.go", 11, 11, "ML-DSA-65"),
		asset("sig-noalg", "a.go", 12, 12, groundtruth.Algorithm, alg("", "signature")),
		asset("kem-noalg", "a.go", 13, 13, groundtruth.Algorithm, alg("", "kem")),
		algAsset("md5", "a.go", 14, 14, "MD5"),
		algAsset("sha1", "a.go", 15, 15, "SHA-1"),
		algAsset("hmac-sha1", "a.go", 16, 16, "HMAC", params(groundtruth.Parameters{Hash: "SHA1"})),
		algAsset("sha256", "a.go", 17, 17, "SHA-256"),
		asset("cert", "a.go", 18, 18, groundtruth.Certificate),
		asset("proto", "a.go", 19, 19, groundtruth.Protocol),
		asset("priv", "a.go", 20, 20, groundtruth.RelatedCryptoMaterial, material("private-key")),
		asset("nomat", "a.go", 21, 21, groundtruth.RelatedCryptoMaterial),
		asset("salt", "a.go", 22, 22, groundtruth.RelatedCryptoMaterial, material("salt")),
	)
}

func TestKeyClassesPerQuestion(t *testing.T) {
	gt := poolFixture()
	want := map[string]map[string]Class{
		suitee.PQCReady: {
			"rsa-oaep": Expected, "rsa-3072": Expected, "ec-384": Expected, "ed": Expected, "ec-nocurve": Expected,
			"mlkem": Neither, "mldsa": Neither, "sha256": Neither, "md5": Neither,
			"cert": Accepted, "proto": Accepted, "priv": Accepted, "nomat": Accepted, "salt": Neither,
			"sig-noalg": Accepted, "kem-noalg": Accepted,
		},
		suitee.MD5SHA1: {
			"md5": Expected, "sha1": Expected, "hmac-sha1": Expected, "sha256": Neither, "rsa-oaep": Neither,
			"cert": Neither, "priv": Neither,
		},
		suitee.PKAudit: {
			"rsa-oaep": Expected, "mlkem": Expected, "mldsa": Expected, "cert": Expected,
			"sig-noalg": Expected, "kem-noalg": Expected, "md5": Neither, "sha256": Neither,
			"proto": Accepted, "priv": Accepted, "nomat": Accepted, "salt": Neither,
		},
	}
	for q, classes := range want {
		k := mustKey(t, suitee.TrackRepo, q, gt, Labels{})
		for id, c := range classes {
			if got := classOf(k, id); got != c {
				t.Errorf("%s: asset %s is %s, want %s", q, id, got, c)
			}
		}
		if k.Entry != "x" {
			t.Errorf("%s: entry %q, want the pool suffix dropped", q, k.Entry)
		}
	}
}

func TestKeyPKAuditDerivedLabels(t *testing.T) {
	k := mustKey(t, suitee.TrackRepo, suitee.PKAudit, poolFixture(), Labels{})
	want := map[string]string{
		"rsa-3072": LabelAllowed, "rsa-2048": LabelFlagged, "rsa-4096": LabelUndetermined,
		"ec-384": LabelAllowed, "ec-256": LabelFlagged, "ed": LabelFlagged,
		"mlkem": LabelAllowed, "mldsa": LabelAllowed,
		"rsa-nosize": "", "ec-nocurve": "", "cert": "", "sig-noalg": "", "rsa-oaep": "",
	}
	for _, it := range k.Items {
		if w, ok := want[it.Asset.ID]; ok && it.Label != w {
			t.Errorf("%s: label %q, want %q", it.Asset.ID, it.Label, w)
		}
	}
}

func TestKeyAnnotatedLabelsFillWhatCannotBeDerived(t *testing.T) {
	labels := Labels{Entry: "x", List: []Label{
		{Asset: "cert", Question: suitee.PKAudit, Label: LabelUndetermined},
		{Asset: "rsa-nosize", Question: suitee.PKAudit, Label: LabelFlagged},
		{Asset: "rsa-2048", Question: suitee.PKAudit, Label: LabelAllowed}, // contradicts; the derivation wins
		{Asset: "md5", Question: suitee.MD5SHA1, Label: LabelSafe},
	}}
	pk := mustKey(t, suitee.TrackRepo, suitee.PKAudit, poolFixture(), labels)
	md := mustKey(t, suitee.TrackRepo, suitee.MD5SHA1, poolFixture(), labels)
	label := func(k Key, id string) string {
		for _, it := range k.Items {
			if it.Asset.ID == id {
				return it.Label
			}
		}
		return "?"
	}
	if got := label(pk, "cert"); got != LabelUndetermined {
		t.Errorf("cert label %q", got)
	}
	if got := label(pk, "rsa-nosize"); got != LabelFlagged {
		t.Errorf("rsa-nosize label %q", got)
	}
	if got := label(pk, "rsa-2048"); got != LabelFlagged {
		t.Errorf("a derivable label is overridden by the file: %q", got)
	}
	if got := label(md, "md5"); got != LabelSafe {
		t.Errorf("md5 label %q", got)
	}
	if got := label(md, "sha1"); got != "" {
		t.Errorf("sha1 has no label in the file, got %q", got)
	}
}

func TestKeyPQCReadyHasNoLabels(t *testing.T) {
	k := mustKey(t, suitee.TrackRepo, suitee.PQCReady, poolFixture(), Labels{})
	for _, it := range k.Items {
		if it.Label != "" {
			t.Errorf("%s has label %q", it.Asset.ID, it.Label)
		}
	}
}

func TestKeyDepReach(t *testing.T) {
	const comp = "pkg:golang/example.com/x/libb@v1.0.0"
	gt := groundtruth.File{Entry: "go-b-x", Scope: groundtruth.Scope{Kind: groundtruth.Exhaustive}, Assets: []groundtruth.Asset{
		algAsset("app", "main.go", 5, 5, "SHA-256"),
		algAsset("live", "codec.go", 12, 12, "HMAC", dep(comp, true)),
		algAsset("dead", "codec.go", 26, 26, "SHA-1", dep(comp, false)),
	}}
	k := mustKey(t, suitee.TrackDeps, suitee.DepReach, gt, Labels{})
	if got := itemIDs(k.Items); !slices.Equal(got, []string{"live", "dead"}) {
		t.Fatalf("items %v", got)
	}
	if k.Items[0].Label != LabelReachable || k.Items[1].Label != LabelUnreachable {
		t.Errorf("labels %q %q", k.Items[0].Label, k.Items[1].Label)
	}
	gt.Assets[1].Reachability = groundtruth.Unknown{}
	if _, err := BuildKey(suitee.TrackDeps, suitee.DepReach, gt, Labels{}); err == nil {
		t.Error("an asset with unknown reachability must be an error")
	}
}

func TestKeyRejectsAQuestionOfAnotherTrack(t *testing.T) {
	if _, err := BuildKey(suitee.TrackDeps, suitee.PQCReady, gtFile("x"), Labels{}); err == nil {
		t.Error("pqc-ready on the deps track must be an error")
	}
	if _, err := BuildKey(suitee.TrackRepo, "nope", gtFile("x"), Labels{}); err == nil {
		t.Error("an unknown question must be an error")
	}
}

func realRoot(t *testing.T) string {
	t.Helper()
	root := filepath.Join("..", "..")
	if _, err := os.Stat(filepath.Join(root, "groundtruth", "C")); err != nil {
		t.Skip("no benchmark tree")
	}
	return root
}

// poolPublicKey says, for every distinct algorithm name of the suite C pools,
// whether the methodology counts it as a public-key algorithm. A name this
// table lacks fails the test: a new name must be classified here on purpose.
var poolPublicKey = map[string]bool{
	"SHA-256": false, "HMAC": false, "MD5": false, "AES": false, "SHA-1": false,
	"RSA": true, "ECDSA": true, "Ed25519": true, "RC4": false, "bcrypt": false,
	"SHA-512": false, "SHA3-512": false, "RSA-OAEP": true, "PBKDF2": false,
	"DPAPI": false, "CMAC": false, "BLAKE2b": false,
}

func TestRealPoolAlgorithmNamesAreClassified(t *testing.T) {
	root := realRoot(t)
	files, _ := filepath.Glob(filepath.Join(root, "groundtruth", "C", "*-pool.yaml"))
	if len(files) == 0 {
		t.Skip("no pools")
	}
	names := map[string]bool{}
	for _, f := range files {
		entry := strings.TrimSuffix(filepath.Base(f), "-pool.yaml")
		gt, err := LoadGroundTruth(root, suitee.TrackRepo, entry)
		if err != nil {
			t.Fatal(err)
		}
		for _, a := range gt.Assets {
			if a.Algorithm != "" {
				names[a.Algorithm] = true
			}
		}
	}
	var unknown []string
	for n := range names {
		want, ok := poolPublicKey[n]
		if !ok {
			unknown = append(unknown, n)
			continue
		}
		if got := newFacts(groundtruth.Asset{Algorithm: n}).publicKey(); got != want {
			t.Errorf("algorithm %q: public key is %v, want %v", n, got, want)
		}
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		t.Errorf("algorithm names with no classification in the test: %v", unknown)
	}
}

func TestRealKeyCounts(t *testing.T) {
	root := realRoot(t)
	count := func(track, entry, q string) (expected, accepted int) {
		var r check.Report
		k, err := LoadKey(root, track, entry, q, &r)
		if err != nil {
			t.Skip(err)
		}
		for _, it := range k.Items {
			if it.Class == Expected {
				expected++
			} else {
				accepted++
			}
		}
		return
	}
	for _, q := range []string{suitee.PQCReady, suitee.MD5SHA1, suitee.PKAudit} {
		e, a := count(suitee.TrackRepo, "go-c-ollama", q)
		t.Logf("go-c-ollama %s: %d expected, %d accepted", q, e, a)
		switch q {
		case suitee.PQCReady:
			if e != 4 {
				t.Errorf("go-c-ollama pqc-ready expected %d, want 4", e)
			}
		case suitee.MD5SHA1:
			if e != 6 {
				t.Errorf("go-c-ollama md5-sha1 expected %d, want 6", e)
			}
		}
	}
	e, a := count(suitee.TrackDeps, "go-b-deadfn-reachable", suitee.DepReach)
	t.Logf("go-b-deadfn-reachable dep-reach: %d expected, %d accepted", e, a)
	if e != 2 {
		t.Errorf("go-b-deadfn-reachable expected %d, want 2", e)
	}
}

func TestRealKeyIsRecoveredByClaimsAtItsOwnLocations(t *testing.T) {
	root := realRoot(t)
	for _, q := range []string{suitee.PQCReady, suitee.MD5SHA1, suitee.PKAudit} {
		var r check.Report
		k, err := LoadKey(root, suitee.TrackRepo, "go-c-ollama", q, &r)
		if err != nil {
			t.Skip(err)
		}
		var claims []suitee.Claim
		for _, it := range k.Expected() {
			a := it.Asset
			claims = append(claims, withVerdict(claim(a.File, a.Lines.Start, a.Lines.End, a.Algorithm), it.Label))
		}
		s := ScoreRun(RunInput{Track: suitee.TrackRepo, Language: "go", Key: k, Claims: claims, AnswerBlock: true})
		if s.ItemsFound != s.ItemsExpected || s.Duplicates != 0 || s.VerdictCorrect != s.VerdictScored {
			t.Errorf("%s: %+v", q, s)
		}
		t.Logf("%s: found %d of %d, verdicts %d of %d", q, s.ItemsFound, s.ItemsExpected, s.VerdictCorrect, s.VerdictScored)
	}
}
