// Command suite-e-review exports the balanced claim sample without the labels
// or their original ordering. A completed copy gives independent agreement
// without writing to the original run set.
//
//	go run ./scripts/suite-e-review -run RUN > review.tsv
//	go run ./scripts/suite-e-review -run RUN -review completed.tsv
package main

import (
	"crypto/sha256"
	"encoding/csv"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/scanoss/crypto-benchmark/internal/agentscore"
	"github.com/scanoss/crypto-benchmark/internal/check"
	"github.com/scanoss/crypto-benchmark/internal/corpus"
)

var header = []string{"entry", "question", "file", "start", "end", "algorithm", "source", "verdict"}

type claim struct {
	fields []string
	rank   string
	row    agentscore.AgreementRow
}

func blindSample(id string, m corpus.Manifest, rows []agentscore.AgreementRow) ([]claim, error) {
	var sample []claim
	for _, r := range rows {
		if r.Sample != agentscore.SampleSecond {
			continue
		}
		e, _ := m.Lookup(r.Entry)
		repo, ok := e.Source.(corpus.Remote)
		if !ok || !filepath.IsLocal(r.File) || r.Start < 1 || r.End < r.Start {
			return nil, fmt.Errorf("invalid source %s %s", r.Entry, r.File)
		}
		path := (&url.URL{Path: r.File}).EscapedPath()
		link := fmt.Sprintf("%s/blob/%s/%s#L%d-L%d", strings.TrimSuffix(repo.URL, ".git"), repo.SHA, path, r.Start, r.End)
		f := []string{r.Entry, r.Question, r.File, strconv.Itoa(r.Start), strconv.Itoa(r.End), r.Algorithm}
		rank := sha256.Sum256([]byte(id + "\x00" + strings.Join(f, "\x00")))
		sample = append(sample, claim{append(f, link), string(rank[:]), r})
	}
	if len(sample) == 0 {
		return nil, fmt.Errorf("no second review sample in %s", id)
	}
	slices.SortFunc(sample, func(x, y claim) int { return strings.Compare(x.rank, y.rank) })
	return sample, nil
}

func writeBlank(w io.Writer, sample []claim) error {
	out := csv.NewWriter(w)
	out.Comma = '\t'
	records := [][]string{header}
	for _, c := range sample {
		records = append(records, append(c.fields, ""))
	}
	return out.WriteAll(records)
}

func compare(in io.Reader, sample []claim) (agentscore.Pairing, error) {
	var none agentscore.Pairing
	r := csv.NewReader(in)
	r.Comma = '\t'
	records, err := r.ReadAll()
	if err != nil {
		return none, err
	}
	if len(records) != len(sample)+1 || !slices.Equal(records[0], header) {
		return none, fmt.Errorf("expected the original header and all %d claims", len(sample))
	}
	pending := map[string]agentscore.AgreementRow{}
	for _, c := range sample {
		pending[strings.Join(c.fields, "\x00")] = c.row
	}
	var judged []agentscore.AgreementRow
	for i, f := range records[1:] {
		key := strings.Join(f[:len(header)-1], "\x00")
		row, ok := pending[key]
		if !ok {
			return none, fmt.Errorf("changed or repeated claim on line %d", i+2)
		}
		delete(pending, key)
		row.Human = f[len(header)-1]
		switch row.Human {
		case agentscore.VerdictSupported, agentscore.VerdictIndirect, agentscore.VerdictUnsupported:
		default:
			return none, fmt.Errorf("missing or unknown verdict on line %d", i+2)
		}
		judged = append(judged, row)
	}
	result := agentscore.Agreement(judged)[0].Human
	if result.N != len(sample) {
		return none, fmt.Errorf("incomplete original adjudication")
	}
	return result, nil
}

func run() error {
	dir := flag.String("run", "", "original suite E run set")
	review := flag.String("review", "", "completed TSV to compare with the adjudicator")
	flag.Parse()
	if *dir == "" {
		return fmt.Errorf("-run is required")
	}
	rep := &check.Report{}
	m := corpus.Load(".", "", rep)
	if rep.HasErrors() {
		return fmt.Errorf("run from the repository root with a validated manifest")
	}
	rows, err := agentscore.ReadAgreement(filepath.Join(*dir, agentscore.AgreementFile))
	if err != nil {
		return err
	}
	sample, err := blindSample(filepath.Base(filepath.Clean(*dir)), m, rows)
	if err != nil {
		return err
	}
	if *review == "" {
		return writeBlank(os.Stdout, sample)
	}
	f, err := os.Open(*review)
	if err != nil {
		return err
	}
	defer f.Close()
	got, err := compare(f, sample)
	if err != nil {
		return err
	}
	fmt.Printf("Agreement on the balanced sample: %d/%d (%.1f%%)\n", got.Agree, got.N, 100*float64(got.Agree)/float64(got.N))
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "suite-e-review:", err)
		os.Exit(1)
	}
}
