package scripts

import (
	"bytes"
	"compress/gzip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckAgentResults(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 unavailable")
	}
	const answer = "PRIVATE: response"
	const result = "{\"type\":\"result\",\"result\":\"PRIVATE: response\"}\n"
	for _, tc := range []struct {
		name, stream, saved, want string
		ok                        bool
	}{
		{"final result", "{\"type\":\"system\"}\n" + result, answer, "1 checked", true},
		{"notification", result + "{\"type\":\"result\",\"result\":\"PRIVATE: done\"}\n", "PRIVATE: done", "2 result events", false},
		{"missing result", "{\"type\":\"system\"}\n", "", "0 result events", false},
		{"changed answer", result, answer + "\n", "answer differs", false},
		{"invalid event", "PRIVATE\n", answer, "unreadable", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			run := filepath.Join(dir, "runs", "repo", "app", "question", "A", "1")
			if err := os.MkdirAll(run, 0o700); err != nil {
				t.Fatal(err)
			}
			var buf bytes.Buffer
			zw := gzip.NewWriter(&buf)
			if _, err := zw.Write([]byte(tc.stream)); err != nil {
				t.Fatal(err)
			}
			if err := zw.Close(); err != nil {
				t.Fatal(err)
			}
			files := map[string][]byte{"run.json": []byte("{}"), "answer.md": []byte(tc.saved), "transcript.jsonl.gz": buf.Bytes()}
			for name, contents := range files {
				if err := os.WriteFile(filepath.Join(run, name), contents, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			out, err := exec.Command("python3", "check-agent-results.py", dir).CombinedOutput()
			if (err == nil) != tc.ok || !strings.Contains(string(out), tc.want) || strings.Contains(string(out), "PRIVATE") {
				t.Fatalf("audit: %s (%v)", out, err)
			}
			for name, contents := range files {
				if b, err := os.ReadFile(filepath.Join(run, name)); err != nil || !bytes.Equal(b, contents) {
					t.Fatalf("%s changed by audit", name)
				}
			}
		})
	}
}
