package scripts

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestHybridProgress(t *testing.T) {
	if _, err := exec.LookPath("jq"); err != nil {
		t.Skip("jq unavailable")
	}
	for _, tc := range []struct {
		name, events, status string
		wantTotals           bool
	}{
		{"answer sources", `{"event":"scan_progress","schema_version":"1","phase":"dependencies","status":"completed","duration_ms":900,"details":{"ecosystems":["go"],"deps_scanned":7,"deps_skipped":1,"deps_answered_online":5,"deps_answered_offline":2,"deps_answered_offline_list":[{"purl":"PRIVATE"}],"reachability_info_message":"PRIVATE","ecosystems_skipped":[{"ecosystem":"javascript","reason":"resolution_failed","error_code":"dependency_resolution_failed","message":"PRIVATE"}]}}`, "completed", true},
		{"inconsistent", `{"event":"scan_progress","schema_version":"1","phase":"dependencies","status":"completed","details":{"deps_scanned":8,"deps_skipped":1,"deps_answered_online":5,"deps_answered_offline":2}}`, "inconsistent", false},
		{"no telemetry", `{"event":"scan_progress","schema_version":"1","phase":"dependencies","status":"completed","details":{"deps_scanned":7,"deps_skipped":1}}`, "unavailable", false},
		{"failure", `{"event":"scan_progress","schema_version":"1","phase":"dependencies","status":"failed","details":{"error":"PRIVATE"}}`, "failed", false},
		{"no event", "", "unavailable", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command("jq", "-Rn", "-f", "hybrid-stats.jq")
			cmd.Stdin = strings.NewReader("diagnostic PRIVATE\n" + tc.events + "\n" + `{"event":"scan_progress","schema_version":"1","phase":"scan","status":"completed"}` + "\n")
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("%v: %s", err, out)
			}
			var row map[string]any
			if err := json.Unmarshal(out, &row); err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(out), "PRIVATE") || row["status"] != tc.status {
				t.Fatal(string(out))
			}
			if tc.wantTotals {
				if row["api"] != 5.0 || row["local"] != 2.0 || row["unanswered"] != 1.0 || row["total"] != 8.0 || row["phase_ms"] != 900.0 || !strings.Contains(string(out), "javascript") || !strings.Contains(string(out), "dependency_resolution_failed") {
					t.Fatal(string(out))
				}
			} else if row["api"] != nil || row["local"] != nil || row["total"] != nil {
				t.Fatal("unobserved answers counted")
			}
		})
	}
}

func TestRealScansRejectExistingOfflineDirectory(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash unavailable")
	}
	dir := t.TempDir()
	cf := filepath.Join(dir, "crypto-finder")
	if err := os.WriteFile(cf, []byte(fakeCF), 0o755); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "inventory")
	if err := os.Mkdir(out, 0o700); err != nil {
		t.Fatal(err)
	}
	f := filepath.Join(out, "old.json")
	if err := os.WriteFile(f, []byte("existing"), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", "scan-suite-e-real.sh", cf, dir, dir, out)
	cmd.Env = append(os.Environ(), "FAKE_VERSION=1.11.1", "CBENCH_MIN_AVAILABLE_MIB=0", "FAKE_MARKER="+filepath.Join(dir, "unexpected"))
	log, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(log), "fresh directory for hybrid") {
		t.Fatalf("expected rejection before preparing or scanning: %s", log)
	}
	files, err := os.ReadDir(out)
	if err != nil || len(files) != 1 || files[0].Name() != "old.json" {
		t.Fatalf("old inventory changed: %v %v", files, err)
	}
}
