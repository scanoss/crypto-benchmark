package agentscore

import (
	"regexp"
	"strings"

	"github.com/scanoss/crypto-benchmark/internal/algo"
	"github.com/scanoss/crypto-benchmark/internal/groundtruth"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

// Family names. A claim's algorithm and an asset's agree when they share a
// family the question is about.
const (
	FamRSA     = "RSA"
	FamEC      = "EC"
	FamCurve   = "CURVE25519"
	FamDH      = "DH"
	FamDSA     = "DSA"
	FamElGamal = "ELGAMAL"
	FamSM2     = "SM2"
	FamMLKEM   = "ML-KEM"
	FamMLDSA   = "ML-DSA"
	FamSLHDSA  = "SLH-DSA"
	FamMD5     = "MD5"
	FamSHA1    = "SHA-1"
)

type FamilySet map[string]bool

// publicKeyFamilies are the families the public-key questions are about.
var publicKeyFamilies = FamilySet{
	FamRSA: true, FamEC: true, FamCurve: true, FamDH: true, FamDSA: true,
	FamElGamal: true, FamSM2: true, FamMLKEM: true, FamMLDSA: true, FamSLHDSA: true,
}

// questionFamilies are the families each question is about; nil means any.
var questionFamilies = map[string]FamilySet{
	suitee.PQCReady: publicKeyFamilies,
	suitee.PKAudit:  publicKeyFamilies,
	suitee.MD5SHA1:  {FamMD5: true, FamSHA1: true},
	suitee.DepReach: nil,
}

// tokenFamilies maps a whole lowercase token to its family.
var tokenFamilies = map[string]string{
	"ec": FamEC, "ecdsa": FamEC, "ecdh": FamEC, "ecdhe": FamEC, "ecies": FamEC,
	"es256": FamEC, "es384": FamEC, "es512": FamEC, "es256k": FamEC,
	"rs256": FamRSA, "rs384": FamRSA, "rs512": FamRSA, "ps256": FamRSA, "ps384": FamRSA, "ps512": FamRSA,
	"dh": FamDH, "dhe": FamDH, "ffdh": FamDH,
	"dsa": FamDSA, "sm2": FamSM2, "elgamal": FamElGamal,
}

// tokenPrefixes maps a lowercase token prefix to its family.
var tokenPrefixes = []struct{ prefix, family string }{
	{"rsa", FamRSA},
	{"secp", FamEC}, {"sect", FamEC}, {"nistp", FamEC}, {"prime256", FamEC}, {"brainpool", FamEC},
}

// substrings of the lowercase name with separators removed. They are only
// distinctive names, so a substring cannot hit another family ("dsa" is not
// among them: ECDSA contains it).
var substringFamilies = []struct{ sub, family string }{
	{"ed25519", FamCurve}, {"ed448", FamCurve}, {"x25519", FamCurve}, {"x448", FamCurve},
	{"curve25519", FamCurve}, {"curve448", FamCurve}, {"eddsa", FamCurve},
	{"elgamal", FamElGamal}, {"diffiehellman", FamDH},
	{"mlkem", FamMLKEM}, {"mldsa", FamMLDSA}, {"slhdsa", FamSLHDSA},
}

var (
	separators = regexp.MustCompile(`[^a-z0-9]+`)
	curveName  = regexp.MustCompile(`(^|[^a-z0-9])p-?(224|256|384|521)($|[^a-z0-9])`)
	sha1Name   = regexp.MustCompile(`sha[-_ ]?1($|[^0-9])`)
	md5Name    = regexp.MustCompile(`md[-_ ]?5($|[^0-9])`)
	withAnd    = regexp.MustCompile(`with|and`)
	// postQuantumName glues ML-DSA, ML-KEM and SLH-DSA so that their DSA is
	// not read as a token of the DSA family.
	postQuantumName = regexp.MustCompile(`(ml|slh)[-_ ]?(dsa|kem)`)
)

// Families returns the families an algorithm name names. A compound name has
// every family it names (HMAC-SHA1 is HMAC and SHA-1, SHA256withRSA is RSA
// and SHA-256). A name that names none of the special families is its own
// family: the algo.Canonicalize base name with parameters dropped.
func Families(name string) FamilySet {
	set := FamilySet{}
	lower := strings.ToLower(strings.TrimSpace(name))
	if lower == "" {
		return set
	}
	lower = postQuantumName.ReplaceAllString(lower, "$1$2")
	compact := separators.ReplaceAllString(lower, "")
	for _, tok := range separators.Split(lower, -1) {
		for _, part := range splitJCA(tok) {
			if f, ok := tokenFamilies[part]; ok {
				set[f] = true
			}
			if part == "ecdh" || part == "ecdhe" {
				set[FamCurve] = true // ECDH names the scheme, whatever the curve
			}
			for _, p := range tokenPrefixes {
				if strings.HasPrefix(part, p.prefix) {
					set[p.family] = true
				}
			}
		}
	}
	for _, s := range substringFamilies {
		if strings.Contains(compact, s.sub) {
			set[s.family] = true
		}
	}
	if curveName.MatchString(lower) {
		set[FamEC] = true
	}
	if sha1Name.MatchString(lower) {
		set[FamSHA1] = true
	}
	if md5Name.MatchString(lower) {
		set[FamMD5] = true
	}
	if base := algo.Canonicalize(name, groundtruth.Parameters{}).Algorithm; base != "" {
		set[base] = true
	}
	return set
}

// splitJCA splits a token at the "with" and "and" of Java signature names
// (SHA256withRSAandMGF1); the whole token stays in the result.
func splitJCA(tok string) []string {
	out := []string{tok}
	for _, p := range withAnd.Split(tok, -1) {
		if p != "" && p != tok {
			out = append(out, p)
		}
	}
	return out
}

// assetFamilies are the families of an asset: those of its algorithm and of
// its hash parameter.
func assetFamilies(a groundtruth.Asset) FamilySet {
	set := Families(a.Algorithm)
	for f := range Families(a.Parameters.Hash) {
		set[f] = true
	}
	return set
}

// Agree reports whether a claim's algorithm and an asset's share a family
// the question is about. An asset with no algorithm agrees with every claim.
func Agree(question string, claim, asset FamilySet) bool {
	if len(asset) == 0 {
		return true
	}
	about := questionFamilies[question]
	for f := range claim {
		if asset[f] && (about == nil || about[f]) {
			return true
		}
	}
	return false
}
