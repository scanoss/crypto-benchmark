package agentscore

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/scanoss/crypto-benchmark/internal/check"
)

// LabelsSchemaVersion is the schema of groundtruth/E/<entry>.yaml.
const LabelsSchemaVersion = "1"

// Label is one annotated verdict on an asset of the entry's pool ground truth.
type Label struct {
	Asset    string
	Question string
	Label    string
	Notes    string
}

// Labels is one groundtruth/E/<entry>.yaml.
type Labels struct {
	Entry string
	List  []Label
}

// Get returns the first label of an asset for a question.
func (l Labels) Get(question, asset string) (string, bool) {
	for _, x := range l.List {
		if x.Question == question && x.Asset == asset {
			return x.Label, true
		}
	}
	return "", false
}

type rawLabels struct {
	SchemaVersion string     `yaml:"schema_version"`
	Entry         string     `yaml:"entry"`
	Labels        []rawLabel `yaml:"labels"`
}

type rawLabel struct {
	Asset    string `yaml:"asset"`
	Question string `yaml:"question"`
	Label    string `yaml:"label"`
	Notes    string `yaml:"notes"`
}

func LabelsPath(root, entry string) string {
	return filepath.Join(root, "groundtruth", "E", entry+".yaml")
}

// ParseLabels decodes one label file, recording what the file itself gets
// wrong (schema, shape, closed values, duplicates) in r. Whether a label names
// a real asset is Check's concern.
func ParseLabels(file string, data []byte, r *check.Report) (Labels, bool) {
	var raw rawLabels
	if err := check.DecodeStrict(data, &raw); err != nil {
		r.Errorf(file, "", "%v", err)
		return Labels{}, false
	}
	if raw.SchemaVersion != LabelsSchemaVersion {
		r.Errorf(file, "schema_version", "got %q, want %q", raw.SchemaVersion, LabelsSchemaVersion)
	}
	if stem := filepath.Base(file); stem != raw.Entry+".yaml" {
		r.Errorf(file, "entry", "%q does not match the file name %q", raw.Entry, stem)
	}
	out := Labels{Entry: raw.Entry}
	seen := map[[2]string]bool{}
	for i, rl := range raw.Labels {
		where := fmt.Sprintf("labels[%d]", i)
		allowed, ok := labelValues[rl.Question]
		switch {
		case rl.Asset == "":
			r.Errorf(file, where+".asset", "required")
		case !ok:
			r.Errorf(file, where+".question", "%q takes no labels; use md5-sha1 or pk-audit", rl.Question)
		case !slices.Contains(allowed, rl.Label):
			r.Errorf(file, where+".label", "%q is not one of %v for %s", rl.Label, allowed, rl.Question)
		}
		id := [2]string{rl.Question, rl.Asset}
		if seen[id] {
			r.Errorf(file, where, "duplicate label for asset %s and question %s", rl.Asset, rl.Question)
		}
		seen[id] = true
		out.List = append(out.List, Label{rl.Asset, rl.Question, rl.Label, rl.Notes})
	}
	return out, true
}

// LoadLabels reads the label file of an entry. found is false, with no
// problem recorded, when the file does not exist.
func LoadLabels(root, entry string, r *check.Report) (l Labels, found bool) {
	file := LabelsPath(root, entry)
	data, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		return Labels{}, false
	}
	if err != nil {
		r.Errorf(file, "", "%v", err)
		return Labels{}, false
	}
	l, ok := ParseLabels(file, data, r)
	return l, ok
}
