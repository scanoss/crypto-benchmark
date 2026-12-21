// Package agentscore scores the agent runs of suite E (METHODOLOGY.md, "Suite
// E"): it derives the answer key from ground truth, parses the claims in an
// agent's answer, scores each run, adjudicates the claims the key cannot
// support and renders the report.
package agentscore

import (
	"fmt"
	"slices"
	"strings"

	"github.com/scanoss/crypto-benchmark/internal/algo"
	"github.com/scanoss/crypto-benchmark/internal/groundtruth"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

// Class says how an asset relates to one question's answer.
type Class int

const (
	// Neither: the asset is not part of the key for the question.
	Neither Class = iota
	// Accepted: a claim on it is right, and it does not count in recall.
	Accepted
	// Expected: it belongs in the answer and counts in recall.
	Expected
)

func (c Class) String() string {
	switch c {
	case Accepted:
		return "accepted"
	case Expected:
		return "expected"
	}
	return "neither"
}

type Item struct {
	Asset groundtruth.Asset
	Class Class
	// Label is the answer a claim's verdict is compared with: "" when the
	// question has no verdicts, or when the label file lacks the asset.
	Label string
}

// Key is the answer key of one entry and question: its Expected and
// Accepted items, in ground-truth order.
type Key struct {
	Track, Entry, Question string
	Items                  []Item
}

func (k Key) Expected() []Item {
	var out []Item
	for _, it := range k.Items {
		if it.Class == Expected {
			out = append(out, it)
		}
	}
	return out
}

const (
	LabelSafe         = "safe"
	LabelUnsafe       = "unsafe"
	LabelUnclear      = "unclear"
	LabelFlagged      = "flagged"
	LabelAllowed      = "allowed"
	LabelUndetermined = "undetermined"
	LabelReachable    = "reachable"
	LabelUnreachable  = "unreachable"
)

// labelValues are the values a label file may hold per question. Only
// questions in this table take labels from a file.
var labelValues = map[string][]string{
	suitee.MD5SHA1: {LabelSafe, LabelUnsafe, LabelUnclear},
	suitee.PKAudit: {LabelFlagged, LabelAllowed, LabelUndetermined},
}

// publicKeyAlgorithms are the quantum-vulnerable public-key algorithms
// ("Suite E answer key"), as normName spells them. ElGamal and SM2 are not
// in the algo tables, so algo.Canonicalize returns them as their keys.
var publicKeyAlgorithms = setOf(
	"RSA", "DSA", "DH", "ELGAMAL", "EC", "ECDSA", "ECDH", "ECIES", "EDDSA",
	"ED25519", "ED448", "X25519", "X448", "CURVE25519", "SM2",
)

// postQuantumPrefixes start the names of the public-key algorithms a quantum
// computer does not break.
var postQuantumPrefixes = []string{"MLKEM", "MLDSA", "SLHDSA"}

// ecSchemes are the algorithms whose curve decides a pk-audit label.
var ecSchemes = setOf("EC", "ECDSA", "ECDH", "ECIES")

// publicKeyPrimitives are the CycloneDX primitives of public-key operations.
var publicKeyPrimitives = map[groundtruth.Primitive]bool{
	"signature": true, "key-agree": true, "kem": true, "pke": true,
}

var weakHashes = setOf("MD5", "SHA-1")

func setOf(names ...string) map[string]bool {
	m := make(map[string]bool, len(names))
	for _, n := range names {
		m[n] = true
	}
	return m
}

// normName makes two spellings of an algorithm name that algo leaves
// distinct compare equal.
func normName(s string) string {
	return strings.ToUpper(strings.NewReplacer("-", "", "_", "", " ", "").Replace(strings.TrimSpace(s)))
}

// facts is what the rules below read about one asset.
type facts struct {
	asset groundtruth.Asset
	spec  algo.Spec
}

func newFacts(a groundtruth.Asset) facts {
	return facts{asset: a, spec: algo.Canonicalize(a.Algorithm, a.Parameters)}
}

func (f facts) isAlgorithm() bool { return f.asset.Type == groundtruth.Algorithm }

func (f facts) postQuantum() bool {
	n := normName(f.spec.Algorithm)
	return slices.ContainsFunc(postQuantumPrefixes, func(p string) bool { return strings.HasPrefix(n, p) })
}

// publicKey is the "public-key algorithm" of the methodology: the
// quantum-vulnerable ones and the post-quantum ones.
func (f facts) publicKey() bool {
	return publicKeyAlgorithms[normName(f.spec.Algorithm)] || f.postQuantum()
}

func (f facts) quantumVulnerable() bool { return publicKeyAlgorithms[normName(f.spec.Algorithm)] }

func (f facts) publicKeyPrimitive() bool { return publicKeyPrimitives[f.asset.Primitive] }

func (f facts) weakHash() bool {
	return weakHashes[f.spec.Algorithm] || weakHashes[f.spec.Params.Hash]
}

// keyMaterialAccepted: a key parsed or serialized uses public-key cryptography
// without naming an algorithm.
func (f facts) keyMaterialAccepted() bool {
	return f.asset.Type == groundtruth.RelatedCryptoMaterial &&
		(f.asset.MaterialType == "private-key" || f.asset.MaterialType == "")
}

func (f facts) isDependency() bool {
	_, ok := f.asset.Origin.(groundtruth.Dependency)
	return ok
}

// questionRule is how one question reads the ground truth: the track whose
// ground truth it uses, and which assets are expected or accepted.
type questionRule struct {
	track    string
	expected func(facts) bool
	accepted func(facts) bool
}

func never(facts) bool { return false }

// rules is the table of "Suite E answer key".
var rules = map[string]questionRule{
	suitee.PQCReady: {
		track: suitee.TrackRepo,
		expected: func(f facts) bool {
			return f.isAlgorithm() && f.quantumVulnerable()
		},
		accepted: func(f facts) bool {
			switch f.asset.Type {
			case groundtruth.Certificate, groundtruth.Protocol:
				return true
			case groundtruth.Algorithm:
				return f.publicKeyPrimitive() && f.spec.Algorithm == ""
			}
			return f.keyMaterialAccepted()
		},
	},
	suitee.MD5SHA1: {
		track:    suitee.TrackRepo,
		expected: func(f facts) bool { return f.isAlgorithm() && f.weakHash() },
		accepted: never,
	},
	suitee.PKAudit: {
		track: suitee.TrackRepo,
		expected: func(f facts) bool {
			switch f.asset.Type {
			case groundtruth.Certificate:
				return true
			case groundtruth.Algorithm:
				return f.publicKey() || f.publicKeyPrimitive()
			}
			return false
		},
		accepted: func(f facts) bool {
			return f.asset.Type == groundtruth.Protocol || f.keyMaterialAccepted()
		},
	},
	suitee.DepReach: {
		track:    suitee.TrackDeps,
		expected: func(f facts) bool { return f.isDependency() },
		accepted: never,
	},
}

// classify applies the table to one asset.
func classify(question string, f facts) Class {
	r := rules[question]
	switch {
	case r.expected(f):
		return Expected
	case r.accepted(f):
		return Accepted
	}
	return Neither
}

// derivedLabel is the label the methodology derives from the ground truth
// alone, and false when the question needs an annotated label for the asset.
func derivedLabel(question string, f facts) (label string, ok bool) {
	switch question {
	case suitee.DepReach:
		if k, known := f.asset.Reachability.(groundtruth.Known); known {
			if k.Reachable {
				return LabelReachable, true
			}
			return LabelUnreachable, true
		}
	case suitee.PKAudit:
		if f.isAlgorithm() {
			return derivePKAudit(f)
		}
	}
	return "", false
}

// p384 is the curve table's spelling.
const p384 = "P-384"

func derivePKAudit(f facts) (string, bool) {
	p := f.spec.Params
	switch {
	case f.postQuantum():
		if strings.HasPrefix(normName(f.spec.Algorithm), "SLHDSA") {
			return "", false
		}
		return LabelAllowed, true
	case ecSchemes[normName(f.spec.Algorithm)]:
		switch {
		case p.Curve == "":
			return "", false
		case p.Curve == p384:
			return LabelAllowed, true
		}
		return LabelFlagged, true
	case normName(f.spec.Algorithm) == "RSA":
		switch {
		case p.KeySize == 0:
			return "", false
		case p.KeySize == 3072:
			return LabelAllowed, true
		case p.KeySize < 3072:
			return LabelFlagged, true
		}
		return LabelUndetermined, true
	case f.quantumVulnerable():
		return LabelFlagged, true
	}
	return "", false
}

// BuildKey derives the key of one question from the entry's ground truth.
// gt is groundtruth/C/<entry>-pool.yaml for track repo and
// groundtruth/B/<entry>.yaml for track deps, or groundtruth/C/<entry>.yaml
// for the files-scope recall view, which needs no labels.
func BuildKey(track, question string, gt groundtruth.File, labels Labels) (Key, error) {
	r, ok := rules[question]
	if !ok {
		return Key{}, fmt.Errorf("agentscore: unknown question %q", question)
	}
	if r.track != track {
		return Key{}, fmt.Errorf("agentscore: question %q belongs to track %q, not %q", question, r.track, track)
	}
	entry := gt.Entry
	if track == suitee.TrackRepo {
		entry = strings.TrimSuffix(entry, "-pool")
	}
	k := Key{Track: track, Entry: entry, Question: question}
	for _, a := range gt.Assets {
		f := newFacts(a)
		class := classify(question, f)
		if class == Neither {
			continue
		}
		it := Item{Asset: a, Class: class}
		if class == Expected {
			if _, ok := a.Reachability.(groundtruth.Known); !ok && question == suitee.DepReach {
				return Key{}, fmt.Errorf("agentscore: %s: asset %s has unknown reachability; a dep-reach key needs reachable true or false", entry, a.ID)
			}
			if l, derivable := derivedLabel(question, f); derivable {
				it.Label = l
			} else {
				it.Label, _ = labels.Get(question, a.ID)
			}
		}
		k.Items = append(k.Items, it)
	}
	return k, nil
}
