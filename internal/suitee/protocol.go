package suitee

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/scanoss/crypto-benchmark/internal/check"
	"github.com/scanoss/crypto-benchmark/internal/corpus"
	"github.com/scanoss/crypto-benchmark/internal/frame"
)

type rawProtocol struct {
	SchemaVersion string             `yaml:"schema_version"`
	Repetitions   int                `yaml:"repetitions"`
	SystemPrompt  string             `yaml:"system_prompt"`
	Questions     []rawQuestion      `yaml:"questions"`
	Arms          []rawArm           `yaml:"arms"`
	Tracks        []rawTrack         `yaml:"tracks"`
	Programs      map[string]Program `yaml:"programs"`
}

type rawQuestion struct {
	ID       string   `yaml:"id"`
	Prompt   string   `yaml:"prompt"`
	Verdicts []string `yaml:"verdicts"`
}

type rawArm struct {
	ID        string `yaml:"id"`
	Name      string `yaml:"name"`
	Code      bool   `yaml:"code"`
	Inventory bool   `yaml:"inventory"`
}

type rawTrack struct {
	ID        string   `yaml:"id"`
	Scope     string   `yaml:"scope"`
	Questions []string `yaml:"questions"`
	Entries   []string `yaml:"entries"`
}

func ProtocolPath(root string) string { return filepath.Join(root, "corpus", "suite-e.yaml") }

func RealProtocolPath(root string) string { return filepath.Join(root, "corpus", "suite-e-real.yaml") }

// Load parses root's suite E protocol. Entries are not checked against the
// manifest here.
func Load(root string, r *check.Report) Protocol {
	return LoadFile(ProtocolPath(root), r)
}

func LoadFile(file string, r *check.Report) Protocol {
	data, err := os.ReadFile(file)
	if err != nil {
		r.Errorf(file, "", "%v", err)
		return Protocol{}
	}
	return Parse(file, data, r)
}

func Parse(file string, data []byte, r *check.Report) Protocol {
	var raw rawProtocol
	if err := check.DecodeStrict(data, &raw); err != nil {
		r.Errorf(file, "", "%v", err)
		return Protocol{}
	}
	if raw.SchemaVersion != SchemaVersion {
		r.Errorf(file, "schema_version", "got %q, want %q", raw.SchemaVersion, SchemaVersion)
	}
	if raw.Repetitions < 1 {
		r.Errorf(file, "repetitions", "got %d, want at least 1", raw.Repetitions)
	}
	if strings.TrimSpace(raw.SystemPrompt) == "" {
		r.Errorf(file, "system_prompt", "is empty")
	} else if !strings.Contains(raw.SystemPrompt, "{{scope}}") {
		r.Errorf(file, "system_prompt", "does not contain {{scope}}")
	}
	p := Protocol{Repetitions: raw.Repetitions, SystemPrompt: raw.SystemPrompt, Programs: raw.Programs}

	questions := map[string]bool{}
	for i, q := range raw.Questions {
		where := fmt.Sprintf("questions[%d]", i)
		if q.ID == "" {
			r.Errorf(file, where+".id", "is empty")
		} else if questions[q.ID] {
			r.Errorf(file, where+".id", "duplicate question id %q", q.ID)
		}
		questions[q.ID] = true
		if strings.TrimSpace(q.Prompt) == "" {
			r.Errorf(file, where+".prompt", "is empty")
		}
		p.Questions = append(p.Questions, Question{ID: q.ID, Prompt: q.Prompt, Verdicts: q.Verdicts})
	}
	arms := map[string]bool{}
	for i, a := range raw.Arms {
		where := fmt.Sprintf("arms[%d]", i)
		if a.ID == "" {
			r.Errorf(file, where+".id", "is empty")
		} else if arms[a.ID] {
			r.Errorf(file, where+".id", "duplicate arm id %q", a.ID)
		}
		arms[a.ID] = true
		if !a.Code && !a.Inventory {
			r.Errorf(file, where, "arm %q has neither code nor inventory", a.ID)
		}
		p.Arms = append(p.Arms, Arm{ID: a.ID, Name: a.Name, Code: a.Code, Inventory: a.Inventory})
	}
	tracks := map[string]bool{}
	for i, t := range raw.Tracks {
		where := fmt.Sprintf("tracks[%d]", i)
		if t.ID == "" {
			r.Errorf(file, where+".id", "is empty")
		} else if tracks[t.ID] {
			r.Errorf(file, where+".id", "duplicate track id %q", t.ID)
		}
		tracks[t.ID] = true
		for j, q := range t.Questions {
			if !questions[q] {
				r.Errorf(file, fmt.Sprintf("%s.questions[%d]", where, j), "unknown question %q", q)
			}
		}
		if t.ID == TrackReal {
			for _, e := range t.Entries {
				if g := raw.Programs[e]; languageNames[g.Language] == "" || g.Repository == "" || len(g.Commit) != 40 || g.Main == "" {
					r.Errorf(file, "programs."+e, "needs a language, a repository, a full commit and a main")
				}
			}
		}
		p.Tracks = append(p.Tracks, Track{ID: t.ID, Scope: t.Scope, Questions: t.Questions, Entries: t.Entries})
	}
	return p
}

func (p Protocol) Question(id string) (Question, bool) {
	for _, q := range p.Questions {
		if q.ID == id {
			return q, true
		}
	}
	return Question{}, false
}

func (p Protocol) Arm(id string) (Arm, bool) {
	for _, a := range p.Arms {
		if a.ID == id {
			return a, true
		}
	}
	return Arm{}, false
}

func (p Protocol) Track(id string) (Track, bool) {
	for _, t := range p.Tracks {
		if t.ID == id {
			return t, true
		}
	}
	return Track{}, false
}

var languageNames = map[corpus.Language]string{
	corpus.Java:       "Java",
	corpus.Python:     "Python",
	corpus.Go:         "Go",
	corpus.Rust:       "Rust",
	corpus.JavaScript: "JavaScript and TypeScript",
}

func (p Protocol) SystemPromptFor(t Track, lang corpus.Language) string {
	scope := strings.NewReplacer(
		"{{language}}", languageNames[lang],
		"{{extensions}}", strings.Join(frame.Extensions[lang], ", "),
	).Replace(t.Scope)
	return strings.ReplaceAll(p.SystemPrompt, "{{scope}}", scope)
}

// PromptFor is the question as an agent gets it about an entry.
func (p Protocol) PromptFor(q Question, entry string) string {
	return strings.ReplaceAll(q.Prompt, "{{main}}", p.Programs[entry].Main)
}

func (k RunKey) Dir() string {
	return filepath.ToSlash(filepath.Join("runs", k.Track, k.Entry, k.Question, k.Arm, strconv.Itoa(k.Repetition)))
}
