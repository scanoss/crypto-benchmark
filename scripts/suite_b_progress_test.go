package scripts

import (
	"os/exec"
	"strings"
	"testing"
)

func TestSuiteBSkippedPaths(t *testing.T) {
	if _, err := exec.LookPath("jq"); err != nil {
		t.Skip("jq unavailable")
	}
	const start = `{"event":"scan_progress","schema_version":"1","phase":"dependencies",`
	for _, tc := range []struct{ name, log, want string }{
		{"no request", start + `"status":"completed","details":{"deps_scanned":0,"deps_skipped":1,"deps_skipped_list":[{"reason":"unpinned","specifier":"path PRIVATE"}]}}`, "completed\t0\t1\t1\t1"},
		{"other skips", start + `"status":"completed","details":{"deps_scanned":2,"deps_skipped":2,"deps_skipped_list":[{"reason":"unpinned","specifier":"*"},{"reason":"no_data"}]}}`, "completed\t2\t2\t1\t0"},
		{"truncated list", start + `"status":"completed","details":{"deps_scanned":2,"deps_skipped":3,"deps_skipped_list":[]}}`, "completed\t2\t3\tn/a\tn/a"},
		{"failed", start + `"status":"failed"}`, "failed\tn/a\tn/a\tn/a\tn/a"},
		{"incomplete", start + `"status":"started"}`, "unavailable\tn/a\tn/a\tn/a\tn/a"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command("jq", "-Rnr", "-f", "suite-b-progress.jq")
			cmd.Stdin = strings.NewReader("PRIVATE\n" + tc.log + "\n")
			b, err := cmd.CombinedOutput()
			if err != nil || string(b) != tc.want+"\n" {
				t.Fatalf("%v: %q, want %q", err, b, tc.want)
			}
		})
	}
}
