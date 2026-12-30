// Package suitee holds the suite E protocol (METHODOLOGY.md, "Suite E"):
// corpus/suite-e.yaml, the answer key derived from ground truth, the claims
// an agent's answer carries and the record of one agent run. The packages
// that run agents (internal/agentrun) and score them (internal/agentscore)
// share these types and nothing else.
package suitee

import (
	"time"

	"github.com/scanoss/crypto-benchmark/internal/corpus"
)

const SchemaVersion = "1"

const (
	// MaxClaimSpan is the widest line range a claim may have.
	MaxClaimSpan = 20
	// NearLines is how far from an asset a claim still counts as supported,
	// and as found in the near-recall view.
	NearLines = 3
)

const (
	TrackRepo = "repo" // suite C repositories; key from groundtruth/C/<entry>-pool.yaml
	TrackDeps = "deps" // suite B pairs; key from groundtruth/B/<entry>.yaml
	TrackReal = "real" // public applications; key from groundtruth/E/real/<entry>.json, scored by internal/realscore
)

const (
	PQCReady = "pqc-ready"
	MD5SHA1  = "md5-sha1"
	PKAudit  = "pk-audit"
	DepReach = "dep-reach"
)

// Question is one fixed prompt. Verdicts is empty when a claim carries none.
type Question struct {
	ID       string
	Prompt   string
	Verdicts []string
}

// Arm says what the agent can reach. Nothing else differs between arms.
type Arm struct {
	ID        string
	Name      string
	Code      bool // the checkout, a shell and file tools
	Inventory bool // the inventory tool
}

// Track is a set of entries that share a scope and a list of questions.
type Track struct {
	ID        string
	Scope     string // template with {{language}} and {{extensions}}
	Questions []string
	Entries   []string
}

// Program is an entry that is not in the manifest: the public application of
// an entry of the real track.
type Program struct {
	Language   corpus.Language `yaml:"language"`
	Repository string          `yaml:"repository"`
	Commit     string          `yaml:"commit"`
	Main       string          `yaml:"main"` // replaces {{main}} in the question
}

// Protocol is corpus/suite-e.yaml or corpus/suite-e-real.yaml.
type Protocol struct {
	Repetitions  int
	SystemPrompt string // template with {{scope}}
	Questions    []Question
	Arms         []Arm
	Tracks       []Track
	Programs     map[string]Program // by entry; empty in suite-e.yaml
}

// RunKey names one agent run. Its directory under a run set is
// runs/<track>/<entry>/<question>/<arm>/<repetition>.
type RunKey struct {
	Track      string `json:"track"`
	Entry      string `json:"entry"`
	Question   string `json:"question"`
	Arm        string `json:"arm"`
	Repetition int    `json:"repetition"` // 1-based
}

const (
	RecordFile     = "run.json"            // Record, written last: a run directory without it is incomplete
	CommandFile    = "command.txt"         // the exact command, one shell-quoted line, paths as placeholders
	AnswerFile     = "answer.md"           // the agent's final message, verbatim
	TranscriptFile = "transcript.jsonl.gz" // every event the agent emitted, paths as placeholders
)

const (
	StatusOK      = "ok"
	StatusTimeout = "timeout"
	StatusError   = "error"
)

type Tokens struct {
	Input        int `json:"input"`
	Output       int `json:"output"`
	CacheWrite5m int `json:"cache_write_5m"`
	CacheWrite1h int `json:"cache_write_1h"`
	CacheRead    int `json:"cache_read"`
}

// InventoryRef identifies the inventory an arm with Inventory served.
type InventoryRef struct {
	Tool            string `json:"tool"`
	ToolVersion     string `json:"tool_version"`
	RulesetVersion  string `json:"ruleset_version"`
	RulesetChecksum string `json:"ruleset_checksum"`
	SHA256          string `json:"sha256"` // of the inventory file served
}

// Record is run.json: what agent-run measured for one run. agent-score adds
// the scores and writes one line per run to runs.jsonl.
type Record struct {
	SchemaVersion string `json:"schema_version"`
	RunKey
	Agent        string            `json:"agent"`         // driver name, e.g. claude-code
	AgentVersion string            `json:"agent_version"` // as the agent reports it
	Model        string            `json:"model"`         // as requested
	Effort       string            `json:"effort,omitempty"`
	Status       string            `json:"status"`
	StartedAt    time.Time         `json:"started_at"`
	Seconds      float64           `json:"seconds"`     // wall clock of the agent process
	APISeconds   float64           `json:"api_seconds"` // as the agent reports it; 0 when it does not
	Turns        int               `json:"turns"`
	Tokens       map[string]Tokens `json:"tokens"` // by resolved model id
	CostUSD      float64           `json:"cost_usd"`
	CostReported float64           `json:"cost_usd_reported"` // the agent's own estimate
	PricingDate  string            `json:"pricing_date"`
	ToolCalls    map[string]int    `json:"tool_calls"` // by tool name
	Denials      int               `json:"permission_denials"`
	NetworkCalls int               `json:"network_commands"`        // shell commands that call a network program
	OutsideCalls int               `json:"outside_path_calls"`      // tool calls that name an absolute path outside the run's root
	Container    string            `json:"container,omitempty"`     // image id of the container the agent ran in
	ShellSandbox bool              `json:"shell_sandbox,omitempty"` // the agent's shell ran in its sandbox
	WorkdirDirty bool              `json:"workdir_dirty"`           // the run changed the checkout
	Inventory    *InventoryRef     `json:"inventory,omitempty"`
	Note         string            `json:"note,omitempty"`
}

// Claim is one item of an answer's final JSON block.
type Claim struct {
	Component string
	File      string
	Start     int // 0 when the claim has no usable lines
	End       int
	Algorithm string
	What      string
	Verdict   string
}
