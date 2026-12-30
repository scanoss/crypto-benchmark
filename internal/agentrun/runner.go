package agentrun

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/scanoss/crypto-benchmark/internal/corpus"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

const (
	DefaultTimeout   = 30 * time.Minute
	DefaultBudgetUSD = 10.0
)

type Config struct {
	Root         string // the benchmark repository
	Out          string // the run set directory
	Driver       Driver
	Model        string
	Effort       string
	CorpusDir    string // <CorpusDir>/<entry> is a repo entry's checkout
	DepsDir      string // <DepsDir>/<entry> is a deps entry's built directory
	InventoryDir string // <InventoryDir>/<entry>.json
	CbenchBin    string
	Timeout      time.Duration
	MaxBudgetUSD float64
	PathDirs     []string   // extra directories on the agent's PATH
	ShellSandbox bool       // confine the agent's shell (needs a host that allows it)
	Container    *Container // nil: the agent runs on the host
	// StopAtUsage ends the run set, after the run that reports it, once a
	// usage window of the provider reaches the given share (0 to 1).
	StopAtUsage map[string]float64
	Parallel    int
	Filter      Filter
	Pricing     suitee.Pricing
	Protocol    suitee.Protocol
	Manifest    corpus.Manifest
	Stdout      io.Writer
}

// RateLimitedError stops a run set: the provider refused further requests.
type RateLimitedError struct{ ResetsAt time.Time }

func (e *RateLimitedError) Error() string {
	if e.ResetsAt.IsZero() {
		return "rate limited by the model provider (no reset time reported); rerun later to continue"
	}
	return fmt.Sprintf("rate limited by the model provider until %s; rerun then to continue", e.ResetsAt.Format(time.RFC3339))
}

// A program name is a word of its own: ".ssh/id" is not a call of ssh.
var networkCommand = regexp.MustCompile(`(?:^|[\s|;&($/` + "`" + `])(curl|wget|nc|ncat|ssh|scp|ftp|telnet)(?:\s|$)|\bgit\s+(clone|fetch|pull|ls-remote)\b|\bpip3?\s+(install|download)\b|\bnpm\s+(install|view)\b|\bgo\s+(get|install)\b|\bcargo\s+(install|search)\b|/dev/tcp/|https?://`)

var harmlessRoots = []string{"/dev/null", "/tmp", "/usr", "/bin", "/etc"}

func within(path, dir string) bool {
	path, dir = filepath.Clean(path), filepath.Clean(dir)
	return path == dir || strings.HasPrefix(path, dir+string(filepath.Separator))
}

func outside(path string, workdirs []string) bool {
	if !filepath.IsAbs(path) && len(workdirs) > 0 {
		path = filepath.Join(workdirs[0], path)
	}
	for _, d := range append(workdirs, harmlessRoots...) {
		if within(path, d) {
			return false
		}
	}
	return true
}

// Contamination counts the shell commands that call a network program and the
// tool calls that name a path outside the workdirs (the first is the working
// directory, the rest its aliases).
func Contamination(calls []Call, workdirs []string) (network, outsidePaths int) {
	for _, c := range calls {
		if networkCommand.MatchString(c.Command) {
			network++
		}
		for _, p := range c.Paths {
			if outside(p, workdirs) {
				outsidePaths++
				break
			}
		}
	}
	return network, outsidePaths
}

// workdirOf is where a run's agent starts, or "" for an arm without code.
func (c Config) workdirOf(k suitee.RunKey, arm suitee.Arm) string {
	if !arm.Code {
		return ""
	}
	if k.Track != suitee.TrackRepo {
		return filepath.Join(c.DepsDir, k.Entry)
	}
	return filepath.Join(c.CorpusDir, k.Entry)
}

func (c Config) inventoryOf(k suitee.RunKey, arm suitee.Arm) string {
	if !arm.Inventory {
		return ""
	}
	return filepath.Join(c.InventoryDir, k.Entry+".json")
}

// Resolve builds the spec of one run. The workdir of an arm without code is
// left empty: Run makes a fresh directory for it.
func (c Config) Resolve(k suitee.RunKey) (Spec, error) {
	arm, ok := c.Protocol.Arm(k.Arm)
	track, tok := c.Protocol.Track(k.Track)
	q, qok := c.Protocol.Question(k.Question)
	lang := c.Protocol.Programs[k.Entry].Language
	eok := lang != ""
	if !eok {
		var entry corpus.Entry
		entry, eok = c.Manifest.Lookup(k.Entry)
		lang = entry.Language
	}
	if !ok || !tok || !qok || !eok {
		return Spec{}, fmt.Errorf("%s: unknown arm, track, question or manifest entry", k.Dir())
	}
	return Spec{
		Model: c.Model, Effort: c.Effort,
		SystemPrompt: c.Protocol.SystemPromptFor(track, lang), UserPrompt: c.Protocol.PromptFor(q, k.Entry),
		Workdir: c.workdirOf(k, arm), Code: arm.Code,
		InventoryFile: c.inventoryOf(k, arm), CbenchBin: c.CbenchBin, MaxBudgetUSD: c.MaxBudgetUSD,
		PathDirs: c.PathDirs, ShellSandbox: c.ShellSandbox,
	}, nil
}

// refuseInside fails when dir is inside root: the ground truth lives there.
func refuseInside(what, dir, root string) error {
	real := func(p string) string {
		abs, err := filepath.Abs(p)
		if err != nil {
			return p
		}
		if r, err := filepath.EvalSymlinks(abs); err == nil {
			return r
		}
		return abs
	}
	if within(real(dir), real(root)) {
		return fmt.Errorf("%s %s is inside the repository %s, where the ground truth is reachable; use a directory outside it", what, dir, root)
	}
	return nil
}

func (c *Config) defaults() {
	if c.Timeout == 0 {
		c.Timeout = DefaultTimeout
	}
	if c.MaxBudgetUSD == 0 {
		c.MaxBudgetUSD = DefaultBudgetUSD
	}
	if c.Parallel < 1 {
		c.Parallel = 1
	}
	if c.Stdout == nil {
		c.Stdout = io.Discard
	}
}

// UsageCapError stops a run set that reached a cap of Config.StopAtUsage. The
// run that reported the usage is complete and kept.
type UsageCapError struct {
	Window      string
	Utilization float64
	ResetsAt    time.Time
}

func (e *UsageCapError) Error() string {
	msg := fmt.Sprintf("usage window %s is at %.0f%%, at or above the cap", e.Window, e.Utilization*100)
	if !e.ResetsAt.IsZero() {
		msg += "; it resets at " + e.ResetsAt.Format(time.RFC3339)
	}
	return msg + "; rerun later to continue"
}

// usageCap returns the first capped window, by name, that usage has reached.
func usageCap(caps map[string]float64, usage map[string]Window) error {
	names := make([]string, 0, len(caps))
	for n := range caps {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if w, ok := usage[n]; ok && w.Utilization >= caps[n] {
			return &UsageCapError{Window: n, Utilization: w.Utilization, ResetsAt: w.ResetsAt}
		}
	}
	return nil
}

// Preflight checks, before anything runs, what every run of plan needs.
func (c Config) Preflight(plan Plan) error {
	var problems []string
	need := map[string]bool{}
	for _, k := range plan {
		arm, _ := c.Protocol.Arm(k.Arm)
		if _, err := c.Resolve(k); err != nil {
			return err
		}
		if arm.Code {
			dir := c.workdirOf(k, arm)
			if (k.Track != suitee.TrackRepo && c.DepsDir == "") || (k.Track == suitee.TrackRepo && c.CorpusDir == "") {
				problems = append(problems, "no --"+map[string]string{suitee.TrackDeps: "deps", suitee.TrackReal: "deps", suitee.TrackRepo: "corpus"}[k.Track]+" directory for "+k.Track+" runs")
			} else if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
				need[dir] = true
			}
		}
		if arm.Inventory {
			if c.InventoryDir == "" {
				problems = append(problems, "no --inventory directory")
			} else if _, err := os.Stat(c.inventoryOf(k, arm)); err != nil {
				need[c.inventoryOf(k, arm)] = true
			}
		}
	}
	for p := range need {
		problems = append(problems, "missing "+p)
	}
	sort.Strings(problems)
	if len(problems) > 0 {
		if len(problems) > 8 {
			problems = append(problems[:8], fmt.Sprintf("... and %d more", len(problems)-8))
		}
		return errors.New(strings.Join(problems, "\n"))
	}
	return nil
}

type state struct {
	mu      sync.Mutex
	next    int
	stopped bool
	err     error
	out     io.Writer
}

func (s *state) take(n int) (int, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped || s.next >= n {
		return 0, false
	}
	s.next++
	return s.next - 1, true
}

func (s *state) stop(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopped = true
	if s.err == nil {
		s.err = err
	}
}

func (s *state) printf(format string, args ...any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fmt.Fprintf(s.out, format, args...)
}

// Run executes the plan. Runs whose run.json exists are skipped, so a rerun
// continues where an earlier one stopped.
func Run(ctx context.Context, cfg Config) error {
	cfg.defaults()
	root, err := filepath.Abs(cfg.Root)
	if err != nil {
		return err
	}
	cfg.Root = root
	if cfg.Out, err = filepath.Abs(cfg.Out); err != nil {
		return err
	}
	// The agent and its tool server start in the run's work directory, so
	// a relative directory would not resolve there.
	for _, dir := range []*string{&cfg.CorpusDir, &cfg.DepsDir, &cfg.InventoryDir} {
		if *dir == "" {
			continue
		}
		if *dir, err = filepath.Abs(*dir); err != nil {
			return err
		}
	}
	for _, d := range []struct{ what, dir string }{{"corpus directory", cfg.CorpusDir}, {"deps directory", cfg.DepsDir}} {
		if d.dir == "" {
			continue
		}
		if err := refuseInside(d.what, d.dir, root); err != nil {
			return err
		}
	}
	if _, err := cfg.Pricing.Cost(cfg.Model, suitee.Tokens{}); err != nil {
		return err
	}
	plan, err := BuildPlan(cfg.Protocol, cfg.Filter)
	if err != nil {
		return err
	}
	var pending Plan
	for _, k := range plan {
		if _, err := os.Stat(filepath.Join(cfg.Out, k.Dir(), suitee.RecordFile)); err != nil {
			pending = append(pending, k)
		}
	}
	fmt.Fprintf(cfg.Stdout, "%d runs planned, %d done, %d to run\n", len(plan), len(plan)-len(pending), len(pending))
	if len(pending) == 0 {
		return nil
	}
	if err := cfg.Preflight(pending); err != nil {
		return err
	}
	ask := cfg.Driver.Version
	if cfg.Container != nil {
		if err := cfg.Container.Start(ctx); err != nil {
			return err
		}
		defer cfg.Container.Stop()
		ask = cfg.Container.Version
	}
	version, err := ask(ctx)
	if err != nil {
		return err
	}

	st := &state{out: cfg.Stdout}
	var wg sync.WaitGroup
	for w := 0; w < cfg.Parallel; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				i, ok := st.take(len(pending))
				if !ok || ctx.Err() != nil {
					return
				}
				if err := runOne(ctx, cfg, version, pending[i], st); err != nil {
					st.stop(err)
				}
			}
		}()
	}
	wg.Wait()
	if st.err != nil {
		return st.err
	}
	return ctx.Err()
}

func runOne(ctx context.Context, cfg Config, version string, k suitee.RunKey, st *state) error {
	arm, _ := cfg.Protocol.Arm(k.Arm)
	spec, err := cfg.Resolve(k)
	if err != nil {
		return err
	}
	if !arm.Code {
		// Outside the repository, so nothing of it is reachable by a relative path.
		tmp, err := os.MkdirTemp("", "cbench-agent-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(tmp)
		if err := refuseInside("temporary directory", tmp, cfg.Root); err != nil {
			return err
		}
		spec.Workdir = tmp
	}
	argv, env := cfg.Driver.Command(spec)
	var box, token string
	if cfg.Container != nil {
		if token, err = cfg.Container.Token(ctx); err != nil {
			return err
		}
		box = cfg.Container.nextName()
		argv, env = cfg.Container.Command(cfg.Driver, spec, box, token)
	}

	runCtx, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()
	cmd := exec.CommandContext(runCtx, argv[0], argv[1:]...)
	cmd.Dir, cmd.Env = spec.Workdir, env
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if box != "" { // killing the client leaves its container running
			_, _ = docker(context.Background(), "kill", box)
		}
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) // the MCP server too
	}
	cmd.WaitDelay = 5 * time.Second
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	started := time.Now()
	runErr := cmd.Run()
	seconds := time.Since(started).Seconds()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	timedOut := runCtx.Err() == context.DeadlineExceeded
	if runErr != nil && !timedOut && stdout.Len() == 0 {
		var ee *exec.ExitError
		if !errors.As(runErr, &ee) {
			return fmt.Errorf("%s: %w", k.Dir(), runErr)
		}
	}

	outcome, err := cfg.Driver.Parse(bytes.NewReader(stdout.Bytes()))
	if err != nil {
		return fmt.Errorf("%s: %w", k.Dir(), err)
	}
	if outcome.RateLimited {
		return &RateLimitedError{ResetsAt: outcome.ResetsAt}
	}
	if outcome.AuthFailed {
		return fmt.Errorf("%s: the provider refused the login, so the run is not recorded", k.Dir())
	}
	if cfg.Container != nil && !outcome.Started {
		return fmt.Errorf("%s: the agent did not start in its container: %s", k.Dir(), firstLine(stderr.String()))
	}
	if arm.Inventory && outcome.Started && !outcome.InventoryUp {
		return fmt.Errorf("%s: the inventory tool did not start, so the run is not recorded", k.Dir())
	}

	rec := suitee.Record{
		SchemaVersion: suitee.SchemaVersion, RunKey: k,
		Agent: cfg.Driver.Name(), AgentVersion: version, Model: cfg.Model, Effort: cfg.Effort,
		StartedAt: started.UTC(), Seconds: seconds, APISeconds: outcome.APISeconds, Turns: outcome.Turns,
		Tokens: outcome.Models, CostReported: outcome.CostUSD, PricingDate: cfg.Pricing.Retrieved,
		ToolCalls: outcome.ToolCalls(), Denials: outcome.Denials, ShellSandbox: cfg.ShellSandbox && arm.Code,
	}
	for m, t := range outcome.Models {
		c, err := cfg.Pricing.Cost(m, t)
		if err != nil {
			return fmt.Errorf("%s: %w", k.Dir(), err)
		}
		rec.CostUSD += c
	}
	if cfg.Container != nil {
		rec.Container = cfg.Container.imageID
	}
	workdirs := []string{spec.Workdir}
	if cfg.Container != nil {
		workdirs = []string{boxProject}
	}
	if real, err := filepath.EvalSymlinks(spec.Workdir); err == nil && cfg.Container == nil {
		workdirs = append(workdirs, real)
	}
	rec.NetworkCalls, rec.OutsideCalls = Contamination(outcome.Calls, workdirs)
	switch {
	case timedOut:
		rec.Status = suitee.StatusTimeout
		rec.Note = "killed at the time limit"
	case !outcome.HasResult:
		rec.Status = suitee.StatusError
		rec.Note = "no result event: " + firstLine(stderr.String()+"\n"+stdout.String())
	case outcome.IsError:
		rec.Status = suitee.StatusError
		rec.Note = outcome.Subtype
	default:
		rec.Status = suitee.StatusOK
	}
	if !outcome.HasResult {
		rec.Note += "; tokens and cost are unknown"
	}
	if spec.InventoryFile != "" {
		if rec.Inventory, err = inventoryRef(spec.InventoryFile); err != nil {
			return fmt.Errorf("%s: %w", k.Dir(), err)
		}
	}
	if arm.Code && k.Track == suitee.TrackRepo {
		porcelain, err := exec.Command("git", "-C", spec.Workdir, "status", "--porcelain").Output()
		if err != nil {
			rec.Note = strings.TrimPrefix(rec.Note+"; git status failed: "+err.Error(), "; ")
		}
		rec.WorkdirDirty = len(bytes.TrimSpace(porcelain)) > 0
	}

	invDir := ""
	if spec.InventoryFile != "" {
		invDir = filepath.Dir(spec.InventoryFile)
	}
	san := NewSanitizer(
		[2]string{token, "<token>"}, [2]string{boxProject, "<workdir>"},
		[2]string{spec.Workdir, "<workdir>"}, [2]string{invDir, "<inventory>"},
		[2]string{spec.CbenchBin, "<cbench>"}, [2]string{cfg.Out, "<root>"}, [2]string{cfg.Root, "<root>"},
		[2]string{homeDir(), "<home>"}, [2]string{userName(), "<user>"})
	if err := writeRun(filepath.Join(cfg.Out, k.Dir()), cfg.Driver, san, argv, env, stdout.Bytes(), outcome.Answer, rec); err != nil {
		return fmt.Errorf("%s: %w", k.Dir(), err)
	}
	st.printf("%s %s %.0fs $%.4f %s\n", k.Dir(), rec.Status, rec.Seconds, rec.CostUSD, formatCalls(rec.ToolCalls))
	return usageCap(cfg.StopAtUsage, outcome.Usage)
}

func envNames(env []string) []string {
	names := make([]string, len(env))
	for i, kv := range env {
		names[i], _, _ = strings.Cut(kv, "=")
	}
	return names
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	line, _, _ := strings.Cut(s, "\n")
	if len(line) > 200 {
		line = line[:200]
	}
	return line
}

func formatCalls(m map[string]int) string {
	if len(m) == 0 {
		return "tools=none"
	}
	names := make([]string, 0, len(m))
	for n := range m {
		names = append(names, n)
	}
	sort.Strings(names)
	parts := make([]string, len(names))
	for i, n := range names {
		parts[i] = fmt.Sprintf("%s=%d", n, m[n])
	}
	return "tools=" + strings.Join(parts, ",")
}

// writeRun puts a run's files in a temporary sibling directory and renames it
// into place, run.json last, so a directory with run.json is always complete.
func writeRun(dir string, d Driver, san Sanitizer, argv, env []string, stdout []byte, answer string, rec suitee.Record) error {
	tmp := filepath.Join(filepath.Dir(dir), "."+filepath.Base(dir)+".tmp")
	for _, p := range []string{tmp, dir} {
		if err := os.RemoveAll(p); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(tmp, 0o755); err != nil {
		return err
	}
	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	for _, line := range bytes.Split(bytes.TrimRight(stdout, "\n"), []byte("\n")) {
		if len(line) == 0 {
			continue
		}
		zw.Write(san.Bytes(d.Sanitize(line)))
		zw.Write([]byte("\n"))
	}
	if err := zw.Close(); err != nil {
		return err
	}
	recJSON, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	files := []struct {
		name string
		data []byte
	}{
		{suitee.CommandFile, []byte(san.String(ShellQuote(argv)) + "\n# env: " + strings.Join(envNames(env), " ") + "\n# shell_sandbox: " + fmt.Sprint(rec.ShellSandbox) + "\n")},
		{suitee.TranscriptFile, gz.Bytes()},
		{suitee.AnswerFile, san.Bytes([]byte(answer))},
		{suitee.RecordFile, append(san.Bytes(recJSON), '\n')},
	}
	for _, f := range files {
		if err := os.WriteFile(filepath.Join(tmp, f.name), f.data, 0o644); err != nil {
			return err
		}
	}
	return os.Rename(tmp, dir)
}

func inventoryRef(path string) (*suitee.InventoryRef, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f struct {
		Tool struct {
			Name            string `json:"name"`
			Version         string `json:"version"`
			RulesetVersion  string `json:"ruleset_version"`
			RulesetChecksum string `json:"ruleset_checksum"`
		} `json:"tool"`
	}
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	sum := sha256.Sum256(data)
	return &suitee.InventoryRef{Tool: f.Tool.Name, ToolVersion: f.Tool.Version,
		RulesetVersion: f.Tool.RulesetVersion, RulesetChecksum: f.Tool.RulesetChecksum, SHA256: hex.EncodeToString(sum[:])}, nil
}
