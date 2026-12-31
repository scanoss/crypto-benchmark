// Package realscore scores the runs of suite E's real-dependencies track
// (METHODOLOGY.md, "Suite E real dependencies").
package realscore

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/scanoss/crypto-benchmark/internal/agentscore"
	"github.com/scanoss/crypto-benchmark/internal/corpus"
)

const (
	reachable    = "reachable"
	unreachable  = "unreachable"
	undetermined = "undetermined"
)

// Item is one expected use: a site with a label.
type Item struct {
	Module, Version, File string
	Lines                 [2]int
	Callee, Algorithm     string
	Label                 string
	Annotated             bool // the label is the annotators', not computed
	families              agentscore.FamilySet
}

type span struct{ from, to int }

// Entry is the key of one application.
type Entry struct {
	ID string
	sourceIndex
	Items    []Item // labelled sites only
	open     []Item // undetermined sites: a claim on one is neither right nor wrong
	calls    map[string][]span
	packages map[string]bool // Go: the package directories of the build, by module/directory
}

// sourceIndex is built solely from the prepared source tree. Candidate
// selection has no access to labels, build membership or the call index.
type sourceIndex struct {
	// Set only on a copy during the unresolved-component audit.
	rejectUnresolvedNames bool
	Language              corpus.Language
	deps                  string
	modules               map[string]string
	archives              map[string]string   // unique module@version directory, empty if ambiguous
	files                 map[string][]string // file to the modules that hold it
}

func newSourceIndex(lang corpus.Language) sourceIndex {
	return sourceIndex{Language: lang}
}

type site struct {
	Module, Version, File, Callee, Algorithm, Label string
	Lines                                           [2]int
}

func readJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// Agreed returns the labels both annotators of an entry gave, by site.
func Agreed(dir, id string) (map[string]string, error) {
	var got [2]map[string]string
	for i := range got {
		var f struct {
			Labels []struct{ Site, Label string }
		}
		if err := readJSON(filepath.Join(dir, "annotation", fmt.Sprintf("%s.annotator-%d.json", id, i+1)), &f); err != nil {
			return nil, err
		}
		got[i] = map[string]string{}
		for _, l := range f.Labels {
			got[i][l.Site] = l.Label
		}
	}
	out := map[string]string{}
	for s, l := range got[0] {
		if l == got[1][s] && (l == reachable || l == unreachable) {
			out[s] = l
		}
	}
	return out, nil
}

// LoadEntry reads the key of id from dir (groundtruth/E/real) and the files
// of its dependencies from deps.
func LoadEntry(dir, id string, lang corpus.Language, deps string) (*Entry, error) {
	var sites []site
	if err := readJSON(filepath.Join(dir, id+".json"), &sites); err != nil {
		return nil, err
	}
	agreed, err := Agreed(dir, id)
	if err != nil {
		return nil, err
	}
	e := &Entry{ID: id, sourceIndex: newSourceIndex(lang), calls: map[string][]span{}}
	for _, s := range sites {
		it := Item{Module: s.Module, Version: s.Version, File: s.File, Lines: s.Lines, Callee: s.Callee, Algorithm: s.Algorithm,
			Label: s.Label, families: agentscore.Families(s.Algorithm)}
		if s.Label == undetermined {
			it.Label = agreed[fmt.Sprintf("%s@%s/%s:%d:%s", s.Module, s.Version, s.File, s.Lines[0], s.Callee)]
			it.Annotated = true
		}
		if it.Label == "" {
			e.open = append(e.open, it)
		} else {
			e.Items = append(e.Items, it)
		}
	}
	if err := e.loadCalls(filepath.Join(dir, id+".calls.tsv")); err != nil {
		return nil, err
	}
	if data, err := os.ReadFile(filepath.Join(dir, id+".packages.txt")); err == nil {
		e.packages = map[string]bool{}
		for _, l := range strings.Fields(string(data)) {
			e.packages[dropVersion.ReplaceAllString(l, "$1")] = true
		}
	}
	return e, e.indexFiles(deps)
}

var dropVersion = regexp.MustCompile(`@[^/]*(/|$)`)

func (e *Entry) loadCalls(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma, r.FieldsPerRecord, r.LazyQuotes = '\t', -1, true
	rows, err := r.ReadAll()
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	for _, row := range rows {
		from, err := strconv.Atoi(row[3])
		to := from
		if err == nil && len(row) > 4 {
			to, err = strconv.Atoi(row[4])
		}
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		k := row[0] + "\n" + row[2]
		e.calls[k] = append(e.calls[k], span{from, to})
	}
	return nil
}

// indexFiles walks deps/<module>@<version>/.
func (e *sourceIndex) indexFiles(deps string) error {
	e.deps = deps
	e.modules = make(map[string]string)
	e.files = make(map[string][]string)
	e.archives = make(map[string]string)
	return filepath.WalkDir(deps, func(path string, d fs.DirEntry, err error) error {
		if err != nil || path == deps || !d.IsDir() || !strings.Contains(d.Name(), "@") {
			return err
		}
		rel, _ := filepath.Rel(deps, path)
		dir := filepath.ToSlash(rel)
		name := dir[:strings.LastIndex(dir, "@")]
		module := name
		if e.Language == corpus.Java {
			i := strings.LastIndex(name, "/")
			if i < 1 {
				return fmt.Errorf("realscore: expected group/artifact in %q", dir)
			}
			module = name[:i] + ":" + name[i+1:]
		}
		key := e.normal(module)
		if _, found := e.archives[key]; found {
			e.archives[key] = ""
		} else {
			e.archives[key] = dir
		}
		e.modules[e.normal(name)] = module
		err = filepath.WalkDir(path, func(p string, f fs.DirEntry, err error) error {
			if err == nil && !f.IsDir() {
				r, _ := filepath.Rel(path, p)
				r = filepath.ToSlash(r)
				e.files[r] = append(e.files[r], module)
			}
			return err
		})
		if err != nil {
			return err
		}
		return filepath.SkipDir
	})
}

var pythonSeparators = regexp.MustCompile(`[-_.]+`)

// normal is a module's name as claims are compared: with slashes, lower case,
// and for Python with one separator.
func (e *sourceIndex) normal(name string) string {
	name = strings.ToLower(strings.ReplaceAll(name, ":", "/"))
	if e.Language == corpus.Python {
		name = pythonSeparators.ReplaceAllString(name, "-")
	}
	return name
}
