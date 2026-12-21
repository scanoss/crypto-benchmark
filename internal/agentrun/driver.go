// Package agentrun runs one coding agent per suite E run (METHODOLOGY.md,
// "Suite E runs") and records what the run cost. An agent is a Driver: how to
// start it, and how to read the transcript it leaves. A second agent is one
// more entry in Drivers.
package agentrun

import (
	"context"
	"io"
	"time"

	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

type Spec struct {
	Model         string
	Effort        string // empty: the agent's default
	SystemPrompt  string
	UserPrompt    string
	Workdir       string
	Code          bool   // shell and file tools
	InventoryFile string // empty when the arm has no inventory tool
	CbenchBin     string // absolute path of the cbench binary that serves InventoryFile
	MaxBudgetUSD  float64
	PathDirs      []string // extra directories on the agent's PATH
	ShellSandbox  bool     // run the shell in the agent's sandbox, with no network
	Contained     bool     // the agent runs in a container, which confines it
}

type Call struct {
	Tool    string
	Command string   // the shell command of a shell call
	Paths   []string // absolute paths the call's input names
}

// Outcome is what a transcript says about its run.
type Outcome struct {
	Answer      string
	Subtype     string // the agent's own end-of-run reason
	Models      map[string]suitee.Tokens
	Turns       int
	APISeconds  float64
	CostUSD     float64 // the agent's own estimate
	Calls       []Call
	Denials     int
	HasResult   bool // the transcript ends in a result
	IsError     bool
	RateLimited bool
	AuthFailed  bool      // the provider refused the login: not a result
	ResetsAt    time.Time // when a rate limit lifts, if the transcript says
	// Usage is the highest share (0 to 1) of each usage window of the
	// provider that the transcript reports, and when that window resets.
	Usage map[string]Window
	// Started says the transcript holds the agent's start-up report, and
	// InventoryUp that the report lists the inventory tool as started.
	Started, InventoryUp bool
}

type Window struct {
	Utilization float64
	ResetsAt    time.Time
}

func (o Outcome) ToolCalls() map[string]int {
	n := map[string]int{}
	for _, c := range o.Calls {
		n[c.Tool]++
	}
	return n
}

type Driver interface {
	Name() string
	Version(ctx context.Context) (string, error)
	// Command returns the process to run and its complete environment.
	Command(spec Spec) (argv []string, env []string)
	Parse(transcript io.Reader) (Outcome, error)
	// Sanitize drops what a transcript line leaks about the machine beyond
	// paths, which the runner replaces itself.
	Sanitize(line []byte) []byte
}

var Drivers = map[string]Driver{
	"claude-code": ClaudeCode{},
}
