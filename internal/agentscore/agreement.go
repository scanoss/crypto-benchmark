package agentscore

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strconv"
	"strings"
)

// AgreementFile is the sample file in the run set directory.
const AgreementFile = "judge-agreement.tsv"

const (
	SampleGroundTruth = "ground-truth"
	SampleSecond      = "second"
)

// SampleSize is the size of the ground-truth sample; the second sample takes
// half that from each stratum.
const SampleSize = 50

var agreementHeader = []string{"sample", "entry", "question", "file", "start", "end", "algorithm", "reference", "judge", "second", "human", "reason"}

// AgreementRow is one line of judge-agreement.tsv.
type AgreementRow struct {
	Sample, Entry, Question, File string
	Start, End                    int
	Algorithm                     string
	Reference, Judge              string
	Second, Human                 string
	Reason                        string
}

func (r AgreementRow) key() claimKey {
	return Row{Entry: r.Entry, Question: r.Question, File: r.File, Start: r.Start, End: r.End, Algorithm: r.Algorithm}.key()
}

// ReadAgreement reads the sample file; a missing file has no rows.
func ReadAgreement(path string) ([]AgreementRow, error) {
	rows, err := readTSV(path, agreementHeader)
	if err != nil {
		return nil, err
	}
	var out []AgreementRow
	for _, f := range rows {
		start, _ := strconv.Atoi(f[4])
		end, _ := strconv.Atoi(f[5])
		out = append(out, AgreementRow{f[0], f[1], f[2], f[3], start, end, f[6], f[7], f[8], f[9], f[10], f[11]})
	}
	return out, nil
}

// WriteAgreement writes the rows sorted by sample, then claim key.
func WriteAgreement(path string, rows []AgreementRow) error {
	rows = slices.Clone(rows)
	slices.SortStableFunc(rows, func(a, b AgreementRow) int {
		return cmpAll(strings.Compare(a.Sample, b.Sample), cmpKey(a.key(), b.key()))
	})
	var out [][]string
	for _, r := range rows {
		out = append(out, []string{r.Sample, r.Entry, r.Question, r.File, strconv.Itoa(r.Start), strconv.Itoa(r.End), r.Algorithm, r.Reference, r.Judge, r.Second, r.Human, oneLine(r.Reason)})
	}
	return writeTSV(path, agreementHeader, out)
}

// sampleRank orders claim keys by ascending SHA-256 of "<run set id>:<key>".
func sampleRank(runSetID string, k claimKey) string {
	h := sha256.Sum256([]byte(runSetID + ":" + k.String()))
	return hex.EncodeToString(h[:])
}

func pickByHash[T any](runSetID string, items map[claimKey]T, n int) []claimKey {
	keys := make([]claimKey, 0, len(items))
	for k := range items {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b claimKey) int {
		return strings.Compare(sampleRank(runSetID, a), sampleRank(runSetID, b))
	})
	return keys[:min(n, len(keys))]
}

// GroundTruthClaims picks up to n distinct claims the ground truth supports
// (matched, or near an asset of the key), by ascending hash.
func GroundTruthClaims(runSetID string, results []RunResult, n int) map[claimKey]GroupClaim {
	all := map[claimKey]GroupClaim{}
	for _, res := range results {
		for _, sc := range res.Score.Scored {
			if sc.Outcome != Matched && sc.Outcome != SupportedNear {
				continue
			}
			k := keyOf(res.Run.Record.Entry, res.Run.Record.Question, sc.Claim)
			if _, dup := all[k]; !dup {
				all[k] = GroupClaim{Start: sc.Claim.Start, End: sc.Claim.End, Algorithm: sc.Claim.Algorithm, What: sc.Claim.What, Sample: true}
			}
		}
	}
	picked := map[claimKey]GroupClaim{}
	for _, k := range pickByHash(runSetID, all, n) {
		picked[k] = all[k]
	}
	return picked
}

// SecondSample picks the adjudicated claims a second reviewer re-judges:
// perStratum claims adjudicated supported (either kind) and as many
// adjudicated unsupported, or all of a stratum with fewer. Rows come back
// with the judge's verdict filled.
func SecondSample(runSetID string, t Table, perStratum int) []AgreementRow {
	supported, unsupported := map[claimKey]Row{}, map[claimKey]Row{}
	for _, r := range t.Rows() {
		if r.Supported() {
			supported[r.key()] = r
		} else {
			unsupported[r.key()] = r
		}
	}
	var out []AgreementRow
	for _, stratum := range []map[claimKey]Row{supported, unsupported} {
		for _, k := range pickByHash(runSetID, stratum, perStratum) {
			r := stratum[k]
			out = append(out, AgreementRow{Sample: SampleSecond, Entry: r.Entry, Question: r.Question, File: r.File,
				Start: r.Start, End: r.End, Algorithm: r.Algorithm, Judge: r.Verdict, Reason: r.Reason})
		}
	}
	return out
}

// binary folds the two supported verdicts into one.
func binary(v string) string {
	if v == VerdictIndirect {
		return VerdictSupported
	}
	return v
}

// Pairing counts the rows where two columns are both filled and agree.
type Pairing struct{ N, Agree int }

// AgreementStat is the agreement of the adjudicator in one sample.
type AgreementStat struct {
	Sample                   string
	Rows                     int
	Reference, Second, Human Pairing
}

// Agreement counts, per sample, the rows where the judge's verdict equals the
// reference, the second reviewer's and the human's, where those are filled.
// The two supported verdicts count as one.
func Agreement(rows []AgreementRow) []AgreementStat {
	by := map[string]*AgreementStat{}
	var order []string
	for _, r := range rows {
		st := by[r.Sample]
		if st == nil {
			st = &AgreementStat{Sample: r.Sample}
			by[r.Sample] = st
			order = append(order, r.Sample)
		}
		st.Rows++
		add := func(p *Pairing, other string) {
			if r.Judge == "" || other == "" {
				return
			}
			p.N++
			if binary(r.Judge) == binary(other) {
				p.Agree++
			}
		}
		add(&st.Reference, r.Reference)
		add(&st.Second, r.Second)
		add(&st.Human, r.Human)
	}
	slices.Sort(order)
	out := make([]AgreementStat, 0, len(order))
	for _, s := range order {
		out = append(out, *by[s])
	}
	return out
}
