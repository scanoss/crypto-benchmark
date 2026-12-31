package agentrun

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/scanoss/crypto-benchmark/internal/agentscore"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

// ClaudeCode drives `claude -p`. Flags, as found by testing claude 2.1.352:
//   - --safe-mode would switch off the inventory server given with
//     --mcp-config too (init event: mcp_servers is empty), so the run starts
//     from --setting-sources "" (no user, project or local settings, hence no
//     hooks, CLAUDE.md or user plugins), --disable-slash-commands (no skills)
//     and --strict-mcp-config (only the --mcp-config server).
//   - --allowedTools takes one space-separated value, and being variadic it
//     would swallow the prompt, which therefore follows `--`.
type ClaudeCode struct{}

func (ClaudeCode) Name() string { return "claude-code" }

func (ClaudeCode) Version(ctx context.Context) (string, error) {
	out, err := exec.CommandContext(ctx, "claude", "--version").Output()
	if err != nil {
		return "", fmt.Errorf("claude --version: %w", err)
	}
	f := strings.Fields(string(out))
	if len(f) == 0 {
		return "", fmt.Errorf("claude --version printed nothing")
	}
	return f[0], nil
}

const inventoryServer = "inventory"

var codeTools = []string{"Bash", "Read", "Grep", "Glob"}

var inventoryTools = []string{"mcp__inventory__inventory_summary", "mcp__inventory__inventory_search", "mcp__inventory__inventory_get"}

func (ClaudeCode) Command(s Spec) ([]string, []string) {
	argv := []string{"claude", "-p",
		"--strict-mcp-config", "--setting-sources", "", "--disable-slash-commands",
		"--no-session-persistence", "--output-format", "stream-json", "--verbose",
		"--model", s.Model}
	if s.Effort != "" {
		argv = append(argv, "--effort", s.Effort)
	}
	argv = append(argv, "--system-prompt", s.SystemPrompt,
		"--permission-mode", "dontAsk",
		"--max-budget-usd", strconv.FormatFloat(s.MaxBudgetUSD, 'f', -1, 64))
	var allowed []string
	if s.Code {
		argv = append(argv, "--tools", strings.Join(codeTools, ","))
		allowed = append(allowed, codeTools...)
	} else {
		argv = append(argv, "--tools", "")
	}
	if s.InventoryFile != "" {
		cfg, _ := json.Marshal(map[string]any{"mcpServers": map[string]any{inventoryServer: map[string]any{
			"command": s.CbenchBin,
			"args":    []string{"agent-mcp", "--inventory", s.InventoryFile},
		}}})
		argv = append(argv, "--mcp-config", string(cfg))
		allowed = append(allowed, inventoryTools...)
	}
	if s.Code && !s.Contained {
		argv = append(argv, "--settings", settingsJSON(s))
	}
	if len(allowed) > 0 {
		argv = append(argv, "--allowedTools", strings.Join(allowed, " "))
	}
	argv = append(argv, "--", s.UserPrompt)

	return argv, ClaudeCode{}.env(s)
}

// settingsJSON is passed inline so that command.txt shows it. Read, Grep and
// Glob then refuse paths outside the working directory; the shell is
// confined only with ShellSandbox, otherwise the counters of Contamination
// are the check.
func settingsJSON(s Spec) string {
	m := map[string]any{"permissions": map[string]any{"blockReadsOutsideWorkingDirectories": true}}
	if s.ShellSandbox {
		m["sandbox"] = map[string]any{
			"enabled": true, "failIfUnavailable": true, "allowUnsandboxedCommands": false,
			"network": map[string]any{"allowedDomains": []string{}, "strictAllowlist": true},
		}
	}
	b, _ := json.Marshal(m)
	return string(b)
}

// env is the whole environment of the agent process: nothing is inherited,
// so a variable of the parent (a SCANOSS key, a CLAUDE session) cannot reach
// the agent or the shell it starts. Only the names go in the run's record.
func (ClaudeCode) env(s Spec) []string {
	dirs := slices.Clone(s.PathDirs)
	if bin, err := exec.LookPath("claude"); err == nil {
		dirs = append(dirs, filepath.Dir(bin))
	}
	dirs = append(dirs, "/usr/local/bin", "/usr/bin", "/bin")
	env := []string{"PATH=" + strings.Join(dirs, ":"), "LANG=C.UTF-8", "TERM=" + orDefault(os.Getenv("TERM"), "dumb"),
		"CLAUDE_CODE_DISABLE_NESTED_SESSION_ID=1", "CLAUDE_CODE_DISABLE_AUTO_MEMORY=1"}
	for _, name := range []string{"HOME", "USER", "TMPDIR", "ANTHROPIC_API_KEY", "CLAUDE_CODE_OAUTH_TOKEN"} {
		if v, ok := os.LookupEnv(name); ok {
			env = append(env, name+"="+v)
		}
	}
	return env
}

func orDefault(s, d string) string {
	if s == "" {
		return d
	}
	return s
}

type ccEvent struct {
	Type      string            `json:"type"`
	Subtype   string            `json:"subtype"`
	IsError   bool              `json:"is_error"`
	Result    string            `json:"result"`
	NumTurns  int               `json:"num_turns"`
	APIMillis float64           `json:"duration_api_ms"`
	Cost      float64           `json:"total_cost_usd"`
	Denials   []json.RawMessage `json:"permission_denials"`
	Usage     map[string]struct {
		Input   int `json:"inputTokens"`
		Output  int `json:"outputTokens"`
		Read    int `json:"cacheReadInputTokens"`
		Write5m int `json:"cacheCreationEphemeral5mInputTokens"`
		Write1h int `json:"cacheCreationEphemeral1hInputTokens"`
		Write   int `json:"cacheCreationInputTokens"`
	} `json:"modelUsage"`
	Message struct {
		Content []struct {
			Type  string          `json:"type"`
			ID    string          `json:"id"`
			Name  string          `json:"name"`
			Input json.RawMessage `json:"input"`
		} `json:"content"`
	} `json:"message"`
	Servers []struct {
		Name   string `json:"name"`
		Status string `json:"status"`
	} `json:"mcp_servers"`
	RateLimit struct {
		Status   string  `json:"status"`
		ResetsAt float64 `json:"resetsAt"`
		Windows  map[string]struct {
			Utilization float64 `json:"utilization"`
			ResetsAt    float64 `json:"resetsAt"`
		} `json:"unifiedWindows"`
	} `json:"rate_limit_info"`
}

var (
	rateLimitText = regexp.MustCompile(`(?i)(usage|rate)[ _-]limit|limit reached|hit your limit`)
	authText      = regexp.MustCompile(`(?i)authentication_error|OAuth token|invalid api key|/login`)
	// An absolute path starts a word or follows a quote, '=', '(' or ':'; a
	// URL's "//host" does not match because a path's first byte is not '/'.
	absPath = regexp.MustCompile(`(?:^|[\s"'=(:])(/[A-Za-z0-9_.+@%~-][^\s"'|;&)<>` + "`" + `]*)`)
	// A word that starts with ".." climbs out of the working directory.
	climbPath = regexp.MustCompile(`(?:^|[\s"'=(:])(\.\.(?:/[^\s"'|;&)<>` + "`" + `]*)?)(?:[\s"'|;&)<>]|$)`)
)

func (ClaudeCode) Parse(r io.Reader) (Outcome, error) {
	out := Outcome{Models: map[string]suitee.Tokens{}, Usage: map[string]Window{}}
	seen := map[string]bool{}
	background := false
	br := bufio.NewReaderSize(r, 1<<20)
	for {
		line, err := br.ReadBytes('\n')
		if len(bytes.TrimSpace(line)) > 0 {
			var ev ccEvent
			if json.Unmarshal(line, &ev) == nil {
				switch {
				case ev.Type == "system" && ev.Subtype == "task_notification":
					background = true
				case ev.Type == "result":
					if background && keepAuditAnswer(out, ev) {
						ev.Result = out.Answer
					}
					background = false
				}
				out.add(ev, seen)
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return out, err
		}
	}
	if out.HasResult && out.IsError && rateLimitText.MatchString(out.Answer) {
		out.RateLimited = true
	}
	out.AuthFailed = out.HasResult && out.IsError && authText.MatchString(out.Answer)
	return out, nil
}

// A background job can start a second exchange after the audit. Retain the
// answer only for a notification with no replacement claims. Always take
// cumulative usage from the final event.
func keepAuditAnswer(out Outcome, next ccEvent) bool {
	if !out.HasResult || out.IsError || next.IsError || out.Subtype != "success" || next.Subtype != "success" {
		return false
	}
	_, original := agentscore.ParseAnswer(out.Answer)
	_, revised := agentscore.ParseAnswer(next.Result)
	return original && !revised
}

func (o *Outcome) add(ev ccEvent, seen map[string]bool) {
	switch ev.Type {
	case "system":
		if ev.Subtype == "init" {
			o.Started = true
			for _, srv := range ev.Servers {
				if srv.Name == inventoryServer && srv.Status == "connected" {
					o.InventoryUp = true
				}
			}
		}
	case "assistant":
		for _, b := range ev.Message.Content {
			if b.Type != "tool_use" || (b.ID != "" && seen[b.ID]) {
				continue
			}
			seen[b.ID] = true
			o.Calls = append(o.Calls, toolCall(b.Name, b.Input))
		}
	case "rate_limit_event":
		for name, w := range ev.RateLimit.Windows {
			if w.Utilization >= o.Usage[name].Utilization {
				o.Usage[name] = Window{Utilization: w.Utilization, ResetsAt: epoch(w.ResetsAt)}
			}
		}
		if ev.RateLimit.Status == "rejected" {
			o.RateLimited = true
			if o.ResetsAt.IsZero() {
				o.ResetsAt = epoch(ev.RateLimit.ResetsAt)
			}
		}
	case "result":
		o.HasResult = true
		o.IsError = ev.IsError
		o.Answer = ev.Result
		o.Subtype = ev.Subtype
		o.Turns = ev.NumTurns
		o.APISeconds = ev.APIMillis / 1000
		o.CostUSD = ev.Cost
		o.Denials = len(ev.Denials)
		for m, u := range ev.Usage {
			t := suitee.Tokens{Input: u.Input, Output: u.Output, CacheWrite5m: u.Write5m, CacheWrite1h: u.Write1h, CacheRead: u.Read}
			if t.CacheWrite5m+t.CacheWrite1h == 0 {
				t.CacheWrite5m = u.Write // no TTL split reported
			}
			o.Models[m] = t
		}
	}
}

// epoch reads a Unix time in seconds or milliseconds; zero stays the zero time.
func epoch(t float64) time.Time {
	if t <= 0 {
		return time.Time{}
	}
	if t > 1e12 {
		t /= 1000
	}
	return time.Unix(int64(t), 0).UTC()
}

func toolCall(name string, input json.RawMessage) Call {
	c := Call{Tool: name}
	var in map[string]any
	if json.Unmarshal(input, &in) != nil {
		return c
	}
	str := func(k string) string { s, _ := in[k].(string); return s }
	switch name {
	case "Bash":
		c.Command = str("command")
		for _, re := range []*regexp.Regexp{absPath, climbPath} {
			for _, m := range re.FindAllStringSubmatch(c.Command, -1) {
				c.Paths = append(c.Paths, m[1])
			}
		}
	case "Read", "Grep", "Glob":
		// file_path and path may be relative; the runner resolves them. A
		// glob is a path only when it is absolute or climbs out.
		for _, k := range []string{"file_path", "path"} {
			if s := str(k); s != "" {
				c.Paths = append(c.Paths, s)
			}
		}
		for _, k := range []string{"glob", "pattern"} {
			if s := str(k); (k == "glob" || name == "Glob") && (strings.HasPrefix(s, "/") || strings.HasPrefix(s, "../")) {
				c.Paths = append(c.Paths, s)
			}
		}
	}
	return c
}

var initKeys = map[string]bool{
	"type": true, "subtype": true, "model": true, "tools": true, "mcp_servers": true, "cwd": true,
	"permissionMode": true, "claude_code_version": true, "session_id": true,
}

// Sanitize reduces the init event to the keys that say what the run could
// use; the rest lists the user's plugins, skills and sockets.
func (ClaudeCode) Sanitize(line []byte) []byte {
	if !bytes.Contains(line, []byte(`"init"`)) {
		return line
	}
	var m map[string]json.RawMessage
	if json.Unmarshal(line, &m) != nil || string(m["type"]) != `"system"` || string(m["subtype"]) != `"init"` {
		return line
	}
	for k := range m {
		if !initKeys[k] {
			delete(m, k)
		}
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if enc.Encode(m) != nil {
		return line
	}
	return bytes.TrimRight(buf.Bytes(), "\n")
}
