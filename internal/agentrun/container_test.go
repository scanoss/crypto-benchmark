package agentrun

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestContainerCommand(t *testing.T) {
	c := &Container{Image: "img", name: "net"}
	code := Spec{Model: "m", Workdir: "/host/corpus/x", Code: true, CbenchBin: "/host/cbench"}
	argv, env := c.Command(ClaudeCode{}, code, "box", "s3cret-token")
	line := strings.Join(argv, " ")
	if !strings.Contains(line, "--memory 3g --memory-swap 3g --cpus 1") {
		t.Errorf("missing container resource limits: %s", line)
	}
	if strings.Contains(line, "s3cret-token") {
		t.Error("the token is in argv, which is published")
	}
	if !slices.Contains(env, "CLAUDE_CODE_OAUTH_TOKEN=s3cret-token") {
		t.Error("the token does not reach the client's environment")
	}
	if !strings.Contains(line, "-v /host/corpus/x:/suite-e/project:ro") {
		t.Errorf("checkout is not mounted read-only: %s", line)
	}
	// Without an inventory arm the agent must not be able to see that one exists.
	for _, banned := range []string{"blockReadsOutside", "cbench:", "inventory.json"} {
		if strings.Contains(line, banned) {
			t.Errorf("arm A argv has %q: %s", banned, line)
		}
	}

	inv := Spec{Model: "m", Workdir: "/tmp/empty", InventoryFile: "/host/inv/x.json", CbenchBin: "/host/cbench"}
	argv, _ = c.Command(ClaudeCode{}, inv, "box", "t")
	line = strings.Join(argv, " ")
	if strings.Contains(line, ":/suite-e/project") {
		t.Errorf("arm B mounts code: %s", line)
	}
	if !strings.Contains(line, "-v /host/inv/x.json:/suite-e/inventory.json:ro") || !strings.Contains(line, `"--inventory","/suite-e/inventory.json"`) {
		t.Errorf("inventory is not mounted where its server reads it: %s", line)
	}
	if _, after, _ := strings.Cut(line, " img "); strings.Contains(after, "/host/") {
		t.Errorf("a host path reaches the agent: %s", after)
	}
}

func TestReadToken(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.json")
	if err := os.WriteFile(path, []byte(`{"claudeAiOauth":{"accessToken":"a","refreshToken":"r","expiresAt":4102444800000}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if tok, left, err := readToken(path); err != nil || tok != "a" || left < time.Hour {
		t.Errorf("got %q %v %v", tok, left, err)
	}
	if err := os.WriteFile(path, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := readToken(path); err == nil {
		t.Error("no login must be an error")
	}
}

func TestParseAuthFailure(t *testing.T) {
	o, _ := ClaudeCode{}.Parse(strings.NewReader(`{"type":"result","is_error":true,"result":"Failed to authenticate. API Error: 401 {\"type\":\"authentication_error\"}"}` + "\n"))
	if !o.AuthFailed {
		t.Error("a refused login must not be recorded as a run")
	}
	o, _ = ClaudeCode{}.Parse(strings.NewReader(`{"type":"result","is_error":false,"result":"the code stores an OAuth token"}` + "\n"))
	if o.AuthFailed {
		t.Error("an answer about OAuth tokens is not a refused login")
	}
}
