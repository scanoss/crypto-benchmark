package scripts

import (
	"encoding/json"
	"os/exec"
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
