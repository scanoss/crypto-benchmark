package agentrun

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Paths inside the container. The agent sees nothing else of the host.
const (
	boxProject   = "/suite-e/project"
	boxCbench    = "/suite-e/cbench"
	boxInventory = "/suite-e/inventory.json"
	boxHome      = "/home/agent"
	proxyPort    = "3128"
	tokenEnv     = "CLAUDE_CODE_OAUTH_TOKEN"

	// AgentAPI is the one address the container's proxy lets through.
	AgentAPI = "api.anthropic.com:443"
)

// Container runs each agent in its own Docker container: the checkout is
// mounted read-only, and the only way out is a proxy that reaches AgentAPI.
// The container is the confinement, so the agent's shell is not restricted.
type Container struct {
	Image  string
	Cbench string // a static cbench binary: inventory server and proxy
	Token  func(context.Context) (string, error)

	imageID string
	name    string // of the internal network, and the prefix of the containers
	seq     int
	mu      sync.Mutex
}

func docker(ctx context.Context, args ...string) (string, error) {
	out, err := exec.CommandContext(ctx, "docker", args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("docker %s: %w: %s", args[0], err, firstLine(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

// Start creates the network and its proxy. Stop removes them.
func (c *Container) Start(ctx context.Context) error {
	var err error
	if c.imageID, err = docker(ctx, "image", "inspect", "--format", "{{.Id}}", c.Image); err != nil {
		return err
	}
	c.name = fmt.Sprintf("cbench-e-%d", os.Getpid())
	if _, err = docker(ctx, "network", "create", "--internal", c.name); err != nil {
		return err
	}
	proxy := c.name + "-proxy"
	if _, err = docker(ctx, "run", "-d", "--rm", "--name", proxy, "--read-only", "--cap-drop", "ALL",
		"--memory", "256m", "--memory-swap", "256m", "--cpus", "0.5",
		"--user", hostUser(), "-v", c.Cbench+":"+boxCbench+":ro", c.Image,
		boxCbench, "agent-proxy", "--listen", ":"+proxyPort, "--allow", AgentAPI); err == nil {
		_, err = docker(ctx, "network", "connect", "--alias", "proxy", c.name, proxy)
	}
	if err != nil {
		c.Stop()
	}
	return err
}

func (c *Container) Stop() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_, _ = docker(ctx, "rm", "-f", c.name+"-proxy")
	_, _ = docker(ctx, "network", "rm", c.name)
}

// Version asks the image's own agent, not the host's.
func (c *Container) Version(ctx context.Context) (string, error) {
	out, err := docker(ctx, "run", "--rm", "--network", "none", "--user", hostUser(), "-e", "HOME=/tmp", c.Image, "claude", "--version")
	if err != nil {
		return "", err
	}
	version, _, _ := strings.Cut(out, " ")
	return version, nil
}

func hostUser() string { return strconv.Itoa(os.Getuid()) + ":" + strconv.Itoa(os.Getgid()) }

func (c *Container) nextName() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.seq++
	return fmt.Sprintf("%s-%d", c.name, c.seq)
}

// inside is s as the agent sees it.
func inside(s Spec) Spec {
	s.Contained = true
	s.Workdir, s.CbenchBin = boxProject, boxCbench
	if s.InventoryFile != "" {
		s.InventoryFile = boxInventory
	}
	return s
}

// Command wraps the driver's command for s in docker run. The token is named
// in argv and carried only by the environment.
func (c *Container) Command(d Driver, s Spec, name, token string) (argv, env []string) {
	agent, _ := d.Command(inside(s))
	argv = []string{"docker", "run", "--rm", "--init", "--name", name,
		"--memory", "3g", "--memory-swap", "3g", "--cpus", "1",
		"--network", c.name, "--read-only", "--cap-drop", "ALL", "--security-opt", "no-new-privileges",
		"--user", hostUser(), "--tmpfs", "/tmp:mode=1777", "--tmpfs", boxHome + ":mode=1777"}
	if s.Code {
		argv = append(argv, "-v", s.Workdir+":"+boxProject+":ro")
	}
	if s.InventoryFile != "" {
		argv = append(argv, "-v", s.CbenchBin+":"+boxCbench+":ro", "-v", s.InventoryFile+":"+boxInventory+":ro")
	}
	for _, e := range []string{"HOME=" + boxHome, "LANG=C.UTF-8", "TERM=dumb", "HTTPS_PROXY=http://proxy:" + proxyPort,
		"CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1", "CLAUDE_CODE_DISABLE_AUTO_MEMORY=1", tokenEnv} {
		argv = append(argv, "-e", e)
	}
	argv = append(append(argv, "-w", boxProject, c.Image), agent...)
	for _, n := range []string{"PATH", "HOME", "DOCKER_HOST", "DOCKER_CONTEXT", "DOCKER_CONFIG"} {
		if v, ok := os.LookupEnv(n); ok {
			env = append(env, n+"="+v)
		}
	}
	return argv, append(env, tokenEnv+"="+token)
}

// tokenMargin is how long a token must still live when a run starts.
const tokenMargin = 3 * time.Minute

// HostToken returns the short-lived access token of this machine's Claude
// Code login. The refresh token never leaves the host: a refresh inside a
// container would end the host's session. Close to expiry, a one-word request
// of the host's own agent renews the login.
func HostToken() func(context.Context) (string, error) {
	var mu sync.Mutex
	return func(ctx context.Context) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		path := filepath.Join(homeDir(), ".claude", ".credentials.json")
		token, left, err := readToken(path)
		if err != nil || left > tokenMargin {
			return token, err
		}
		cmd := exec.CommandContext(ctx, "claude", "-p", "--model", "claude-haiku-5-5", "--setting-sources", "",
			"--strict-mcp-config", "--no-session-persistence", "--tools", "", "--", "Reply with ok.")
		cmd.Dir = os.TempDir()
		_ = cmd.Run() // the expiry read next decides
		if token, left, err = readToken(path); err == nil && left <= tokenMargin {
			err = errors.New("the Claude Code login of this machine is about to expire and did not renew; rerun later to continue")
		}
		return token, err
	}
}

func readToken(path string) (string, time.Duration, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", 0, err
	}
	var f struct {
		OAuth struct {
			Access  string  `json:"accessToken"`
			Expires float64 `json:"expiresAt"`
		} `json:"claudeAiOauth"`
	}
	if json.Unmarshal(data, &f) != nil || f.OAuth.Access == "" {
		return "", 0, errors.New("no Claude Code login on this machine")
	}
	return f.OAuth.Access, time.Until(epoch(f.OAuth.Expires)), nil
}
