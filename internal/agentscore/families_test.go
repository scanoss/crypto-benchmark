package agentscore

import (
	"slices"
	"testing"

	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

func TestFamilies(t *testing.T) {
	cases := []struct {
		name string
		has  []string
		not  []string
	}{
		{"RSA", []string{FamRSA}, []string{FamEC, FamDSA}},
		{"RSA-OAEP", []string{FamRSA}, nil},
		{"RSASSA-PSS", []string{FamRSA}, nil},
		{"rsa2048", []string{FamRSA}, nil},
		{"RS256", []string{FamRSA}, []string{FamEC}},
		{"PS384", []string{FamRSA}, nil},
		{"SHA256withRSA", []string{FamRSA}, []string{FamEC}},
		{"ECDSA", []string{FamEC}, []string{FamDSA}},
		{"ECDHE", []string{FamEC}, []string{FamDH, FamDSA}},
		{"ECDSA-P384", []string{FamEC}, []string{FamDSA}},
		{"ES256", []string{FamEC}, nil},
		{"P-256", []string{FamEC}, nil},
		{"secp256r1", []string{FamEC}, nil},
		{"prime256v1", []string{FamEC}, nil},
		{"RSA-OAEP-256", []string{FamRSA}, []string{FamEC}},
		{"Ed25519", []string{FamCurve}, []string{FamEC}},
		{"EdDSA", []string{FamCurve}, []string{FamDSA}},
		{"X448", []string{FamCurve}, nil},
		{"Curve25519", []string{FamCurve}, nil},
		{"DH", []string{FamDH}, []string{FamEC}},
		{"FFDH", []string{FamDH}, nil},
		{"Diffie-Hellman", []string{FamDH}, nil},
		{"DSA", []string{FamDSA}, nil},
		{"SHA1withDSA", []string{FamDSA, FamSHA1}, []string{FamRSA}},
		{"ElGamal", []string{FamElGamal}, nil},
		{"SM2", []string{FamSM2}, nil},
		{"ML-KEM-768", []string{FamMLKEM}, []string{FamDSA}},
		{"ML-DSA-65", []string{FamMLDSA}, []string{FamDSA}},
		{"SLH-DSA-SHA2-128s", []string{FamSLHDSA}, []string{FamDSA}},
		{"X25519MLKEM768", []string{FamMLKEM, FamCurve}, nil},
		{"MD5", []string{FamMD5}, []string{FamSHA1}},
		{"HmacMD5", []string{FamMD5}, nil},
		{"SHA1", []string{FamSHA1}, nil},
		{"SHA-1", []string{FamSHA1}, nil},
		{"HMAC-SHA1", []string{FamSHA1, "HMAC"}, nil},
		{"RSA-SHA1", []string{FamSHA1, FamRSA}, nil},
		{"SHA-256", []string{"SHA-256"}, []string{FamSHA1, FamMD5}},
		{"SHA-512/256", []string{"SHA-512/256"}, []string{FamSHA1}},
		{"AES-256-GCM", []string{"AES"}, []string{FamRSA}},
		{"bcrypt", []string{"bcrypt"}, nil},
	}
	for _, c := range cases {
		got := Families(c.name)
		for _, f := range c.has {
			if !got[f] {
				t.Errorf("Families(%q) = %v, want %s", c.name, got, f)
			}
		}
		for _, f := range c.not {
			if got[f] {
				t.Errorf("Families(%q) = %v, must not hold %s", c.name, got, f)
			}
		}
	}
	if len(Families("")) != 0 {
		t.Error("an empty name has no family")
	}
}

func TestAgreeByQuestion(t *testing.T) {
	cases := []struct {
		question, claim, asset string
		want                   bool
	}{
		{suitee.PQCReady, "RSA", "RSA-OAEP", true},
		{suitee.PQCReady, "RSA-2048", "RSA", true},
		{suitee.PQCReady, "ECDSA", "ECDH", true},
		{suitee.PQCReady, "ECDH", "X25519", true},
		{suitee.PQCReady, "X25519", "ECDH", true},
		{suitee.PQCReady, "ECDSA", "X25519", false},
		{suitee.PQCReady, "ECDSA", "RSA", false},
		{suitee.PQCReady, "DSA", "ECDSA", false},
		{suitee.PQCReady, "SHA-256", "RSA", false},
		{suitee.PQCReady, "unknown", "RSA", false},
		{suitee.PQCReady, "", "RSA", false},
		{suitee.PQCReady, "Ed25519", "EdDSA", true},
		{suitee.MD5SHA1, "SHA-1", "SHA-1", true},
		{suitee.MD5SHA1, "HMAC-SHA1", "SHA-1", true},
		{suitee.MD5SHA1, "SHA1", "HMAC", false},
		{suitee.MD5SHA1, "MD5", "SHA-1", false},
		{suitee.MD5SHA1, "SHA-256", "SHA-256", false}, // not a family the question is about
		{suitee.DepReach, "SHA-256", "SHA-256", true},
		{suitee.DepReach, "HMAC", "SHA-256", false},
		{suitee.DepReach, "HMAC-SHA256", "HMAC", true},
	}
	for _, c := range cases {
		if got := Agree(c.question, Families(c.claim), Families(c.asset)); got != c.want {
			t.Errorf("%s: claim %q vs asset %q: %v, want %v", c.question, c.claim, c.asset, got, c.want)
		}
	}
	if !Agree(suitee.PKAudit, Families("whatever"), FamilySet{}) {
		t.Error("an asset with no algorithm agrees with every claim")
	}
}

func TestAssetFamiliesIncludeTheHashParameter(t *testing.T) {
	a := algAsset("x", "f.go", 1, 1, "HMAC", params(paramsHash("SHA1")))
	fam := assetFamilies(a)
	if !fam[FamSHA1] || !fam["HMAC"] {
		t.Errorf("families %v", slices.Sorted(keysOf(fam)))
	}
}
