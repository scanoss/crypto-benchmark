package agentscore

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/scanoss/crypto-benchmark/internal/check"
	"github.com/scanoss/crypto-benchmark/internal/corpus"
	"github.com/scanoss/crypto-benchmark/internal/groundtruth"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

// trackSuite is the manifest suite each track's entries belong to.
var trackSuite = map[string]corpus.Suite{
	suitee.TrackRepo: corpus.SuiteC,
	suitee.TrackDeps: corpus.SuiteB,
}

// GroundTruthPath is the ground truth the key of an entry is built from.
func GroundTruthPath(root, track, entry string) string {
	if track == suitee.TrackRepo {
		return filepath.Join(root, "groundtruth", "C", entry+"-pool.yaml")
	}
	return filepath.Join(root, "groundtruth", "B", entry+".yaml")
}

// LoadGroundTruth parses the ground truth of an entry. Problems inside the
// file are the business of validate's own pass over every ground-truth file,
// so they are dropped here.
func LoadGroundTruth(root, track, entry string) (groundtruth.File, error) {
	file := GroundTruthPath(root, track, entry)
	data, err := os.ReadFile(file)
	if err != nil {
		return groundtruth.File{}, err
	}
	var scratch check.Report
	gt, ok := groundtruth.Parse(file, data, &scratch)
	if !ok {
		return groundtruth.File{}, fmt.Errorf("%s: cannot be decoded: %v", file, scratch.Problems)
	}
	return gt, nil
}

// LoadFilesGroundTruth parses groundtruth/C/<entry>.yaml, the files-scope
// ground truth, which no tool's output helped build.
func LoadFilesGroundTruth(root, entry string) (groundtruth.File, error) {
	file := filepath.Join(root, "groundtruth", "C", entry+".yaml")
	data, err := os.ReadFile(file)
	if err != nil {
		return groundtruth.File{}, err
	}
	var scratch check.Report
	gt, ok := groundtruth.Parse(file, data, &scratch)
	if !ok || gt.Scope.Kind != groundtruth.Files {
		return groundtruth.File{}, fmt.Errorf("%s: not a files-scope ground truth", file)
	}
	return gt, nil
}

// LoadKey builds the key of one entry and question from the files under root.
func LoadKey(root, track, entry, question string, r *check.Report) (Key, error) {
	gt, err := LoadGroundTruth(root, track, entry)
	if err != nil {
		return Key{}, err
	}
	labels, _ := LoadLabels(root, entry, r)
	return BuildKey(track, question, gt, labels)
}

// Check validates what suite E needs from the ground truth: every track
// entry exists in the manifest in the right suite and has the ground truth
// its key is built from, and the label files hold exactly the labels the
// derivation rule cannot supply.
func Check(root string, p suitee.Protocol, m corpus.Manifest, r *check.Report) {
	protocolFile := suitee.ProtocolPath(root)
	inTrack := map[string]bool{}
	for _, t := range p.Tracks {
		for _, id := range t.Entries {
			where := fmt.Sprintf("tracks[%s].entries[%s]", t.ID, id)
			inTrack[id] = true
			e, ok := m.Lookup(id)
			switch {
			case !ok:
				r.Errorf(protocolFile, where, "%q is not a manifest entry", id)
				continue
			case e.Suite != trackSuite[t.ID]:
				r.Errorf(protocolFile, where, "%q is in suite %s; track %s takes suite %s entries", id, e.Suite, t.ID, trackSuite[t.ID])
				continue
			}
			checkEntry(root, t, id, protocolFile, where, r)
		}
	}
	checkStrayLabelFiles(root, inTrack, r)
}

// entryNeeds is what the key of one entry and question needs a label for.
type entryNeeds struct {
	expected  map[string]bool   // asset ids that are expected
	derived   map[string]string // asset id -> derived label
	missing   []string          // expected asset ids a label file must label
	labelable bool
}

func needsOf(question string, gt groundtruth.File) entryNeeds {
	n := entryNeeds{expected: map[string]bool{}, derived: map[string]string{}}
	_, n.labelable = labelValues[question]
	for _, a := range gt.Assets {
		f := newFacts(a)
		if classify(question, f) != Expected {
			continue
		}
		n.expected[a.ID] = true
		if l, ok := derivedLabel(question, f); ok {
			n.derived[a.ID] = l
		} else if n.labelable {
			n.missing = append(n.missing, a.ID)
		}
	}
	return n
}

func checkEntry(root string, t suitee.Track, id, protocolFile, where string, r *check.Report) {
	gtFile := GroundTruthPath(root, t.ID, id)
	gt, err := LoadGroundTruth(root, t.ID, id)
	if err != nil {
		r.Errorf(protocolFile, where, "ground truth %s: %v", gtFile, err)
		return
	}
	labelFile := LabelsPath(root, id)
	labels, found := LoadLabels(root, id, r)

	needs := map[string]entryNeeds{}
	for _, q := range t.Questions {
		needs[q] = needsOf(q, gt)
		if t.ID == suitee.TrackDeps {
			for _, a := range gt.Assets {
				if _, ok := a.Reachability.(groundtruth.Known); !ok && needs[q].expected[a.ID] {
					r.Errorf(gtFile, a.ID, "dep-reach needs reachable true or false; asset has unknown reachability")
				}
			}
		}
	}
	needFile := false
	for _, q := range t.Questions {
		if len(needs[q].missing) > 0 {
			needFile = true
		}
	}
	if needFile && !found {
		var parts []string
		for _, q := range t.Questions {
			if n := len(needs[q].missing); n > 0 {
				parts = append(parts, fmt.Sprintf("%d for %s", n, q))
			}
		}
		r.Errorf(labelFile, "", "missing: %s needs labels (%s)", id, strings.Join(parts, ", "))
		return
	}
	if !found {
		return
	}

	assets := map[string]bool{}
	for _, a := range gt.Assets {
		assets[a.ID] = true
	}
	labeled := map[string]map[string]bool{}
	for i, l := range labels.List {
		at := fmt.Sprintf("labels[%d]", i)
		n, taken := needs[l.Question]
		switch {
		case !slices.Contains(t.Questions, l.Question):
			if _, known := labelValues[l.Question]; known {
				r.Errorf(labelFile, at+".question", "%s is not a question of track %s", l.Question, t.ID)
			}
			continue
		case !assets[l.Asset]:
			r.Errorf(labelFile, at+".asset", "%q is not an asset of %s", l.Asset, filepath.Base(gtFile))
			continue
		case !taken || !n.expected[l.Asset]:
			r.Errorf(labelFile, at+".asset", "%s is not an expected asset for %s", l.Asset, l.Question)
			continue
		}
		if labeled[l.Question] == nil {
			labeled[l.Question] = map[string]bool{}
		}
		labeled[l.Question][l.Asset] = true
		if d, ok := n.derived[l.Asset]; ok && d != l.Label {
			r.Errorf(labelFile, at+".label", "%s for %s contradicts the derived label %q", l.Label, l.Asset, d)
		}
	}
	for _, q := range t.Questions {
		for _, a := range needs[q].missing {
			if !labeled[q][a] {
				r.Errorf(labelFile, "labels", "no %s label for expected asset %s", q, a)
			}
		}
	}
}

// checkStrayLabelFiles reports a label file of an entry that is in no track.
func checkStrayLabelFiles(root string, inTrack map[string]bool, r *check.Report) {
	dir := filepath.Join(root, "groundtruth", "E")
	err := filepath.WalkDir(dir, func(file string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(file) != ".yaml" {
			return err
		}
		if id := strings.TrimSuffix(filepath.Base(file), ".yaml"); !inTrack[id] {
			r.Errorf(file, "", "%q is not an entry of a suite E track", id)
		}
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		r.Errorf(dir, "", "%v", err)
	}
}
