package scripts

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

func TestRealCoverageKeepsAllOriginalFindings(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 unavailable")
	}
	source := "../results/agents/suite-e-real/inventory-v1.11.1-v2.0.18-hybrid"
	target := t.TempDir()
	build := func() error {
		return exec.Command("python3", "suite-e-real-coverage.py", source, target).Run()
	}
	if err := build(); err != nil {
		t.Fatal(err)
	}
	if err := build(); err != nil {
		t.Fatal("identical rerun failed", err)
	}
	entries, err := filepath.Glob(filepath.Join(source, "*.json"))
	if err != nil || len(entries) != 9 {
		t.Fatalf("%v: %d entries", err, len(entries))
	}
	read := func(path string) map[string]any {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var result map[string]any
		if err := json.Unmarshal(data, &result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	states := map[string]int{}
	for _, src := range entries {
		dst := filepath.Join(target, filepath.Base(src))
		before, after := read(src), read(dst)
		c := after["dependency_coverage"].(map[string]any)
		states[c["state"].(string)]++
		delete(after, "dependency_coverage")
		if !reflect.DeepEqual(before, after) {
			t.Fatalf("inventory changed for %s", src)
		}
	}
	if !reflect.DeepEqual(states, map[string]int{"scan_failed": 1, "ecosystem_missing": 2, "reported": 6}) {
		t.Fatal(states)
	}
	name := filepath.Join(target, filepath.Base(entries[0]))
	if err := os.WriteFile(name, []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := build(); err == nil {
		t.Fatal("overwrote a changed input on resume")
	}
	if b, err := os.ReadFile(name); err != nil || !bytes.Equal(b, []byte("changed")) {
		t.Fatal("resume changed the old run")
	}
}

func TestRealDiagnosticTables(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 unavailable")
	}
	const parent = "../results/agents/suite-e-real"
	const original = parent + "/2026-12-22-claude-sonnet-5-5-container"
	const follow = parent + "/2026-12-31-dependency-follow-up"
	const evidence = follow + "/evidence"
	run := func(path string, extra ...string) ([]byte, error) {
		args := []string{"summarize-suite-e-real.py", original, path}
		return exec.Command("python3", append(args, extra...)...).CombinedOutput()
	}
	got, err := run(evidence)
	if err != nil {
		t.Fatalf("diagnostic report: %v: %s", err, got)
	}
	for _, want := range []string{"808/1335 (60.5%)", "639/1335 (47.9%)", "| No | 805 | 376 | 0 | 230 | -146 |", "| C | 1 | 1 | 210 | 1704 | 45 | 268/268 | 33 |",
		"| C | 7 [0, 21] | 210 | 246 | 2010/2256 (89.1%) |",
		"| A | 804/809 | 5 | 2 | 15 | 6 | 197 |",
		"| C | 345/349 | 4 | 0 | 7 | 6 | 95 |",
		"| A | 45/45 | 45/45 | 1.651 |",
		"| C | 45/45 | 45/45 | 1.318 |",
		"| A | 826/1335 (61.9%) | 675/1335 (50.6%) | 18 |",
		"| C | 654/1335 (49.0%) | 495/1335 (37.1%) | 15 |",
		"| java-r-halo | 0 | 0 | 0 | 0 | 9 | 20 |",
		"| java-r-halo | 5/162 (3.1%) | 277/331 (83.7%) | 350/449 (78.0%) |",
		"| C − A | Exact | 1 | 0 | 8 | -10.6 | -16.1, -3.0, -8.6, -24.3, -11.2 |",
		"| C | 210 | 141 | 2 | 210 |",
		"| C | correct | 214/240 (89.2%) | 210/214 (98.1%) | 209/214 (97.7%) |",
		"| C | wrong | 32/35 (91.4%) | 32/32 (100.0%) | 3/32 (9.4%) |",
	} {
		if !bytes.Contains(got, []byte(want)) {
			t.Errorf("archived report does not include %q", want)
		}
	}
	full, err := run(evidence, "--follow-up", follow, "--go-recovery", follow+"/go-recovery", "--java-recovery", follow+"/java-recovery")
	if err != nil {
		t.Fatalf("full report: %v: %s", err, full)
	}
	wantTables, err := os.ReadFile(follow + "/tables.md")
	if err != nil || !bytes.Equal(full, wantTables) {
		t.Fatalf("published tables differ from the run and evidence records: %v", err)
	}

	// A plausible-looking table must not be produced from partial, duplicated
	// or mis-scored opportunities even when all runs have a final status.
	raw, err := os.ReadFile(evidence + "/original.tsv")
	if err != nil {
		t.Fatal(err)
	}
	lines := bytes.SplitN(raw, []byte("\n"), 3)
	bad := t.TempDir()
	unlocated, err := os.ReadFile(evidence + "/original-unlocated.tsv")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bad, "original-unlocated.tsv"), unlocated, 0600); err != nil {
		t.Fatal(err)
	}
	for _, data := range [][]byte{
		bytes.Join([][]byte{lines[0], lines[2]}, []byte("\n")),
		append(append([]byte(nil), raw...), lines[1]...),
		bytes.Replace(raw, []byte("\tno_file\t\t"), []byte("\tno_file\t1\t"), 1),
		bytes.Replace(raw, []byte("\ttrue\ttrue\n"), []byte("\tfalse\tfalse\n"), 1),
	} {
		if err := os.WriteFile(filepath.Join(bad, "original.tsv"), data, 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := run(bad); err == nil {
			t.Fatal("invalid diagnostic rows accepted")
		}
	}
}

func TestRealAdditionCounts(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 unavailable")
	}
	const script = `
import runpy, sys
from pathlib import Path
additions = runpy.run_path("summarize-suite-e-real.py")["additions"]
additions(Path(sys.argv[1]), [dict(entry="example", repetition=1, items_expected=4, items_exact=2, items_exact_right_verdict=1, claims_supported=2, claims=3)])
`
	const header = "entry\trepetition\texpected\toriginal_exact\toriginal_right\toriginal_supported\toriginal_claims\tmerged_exact\tmerged_right\tmerged_supported\tmerged_claims\tadded\tadded_ignored\tinventory_ordinals\n"
	const row = "example\t1\t4\t2\t1\t2\t3\t3\t2\t3\t4\t2\t1\t5,7\n"
	path := filepath.Join(t.TempDir(), "additions.tsv")
	for i, body := range []string{row, "", row + row,
		"example\t1\t4\t2\t1\t2\t3\t3\t2\t3\t4\t2\t1\t7,5\n",
		"example\t1\t4\t2\t1\t2\t3\t3\t2\t3\t4\t2\t0\t5,7\n",
		"example\t1\t4\t1\t1\t2\t3\t3\t2\t3\t4\t2\t1\t5,7\n",
	} {
		if err := os.WriteFile(path, []byte(header+body), 0600); err != nil {
			t.Fatal(err)
		}
		got, err := exec.Command("python3", "-c", script, path).CombinedOutput()
		if i == 0 && (err != nil || !bytes.Contains(got, []byte("After − A | +25.0 | +25.0 | +8.3")) || !bytes.Contains(got, []byte("1/1 (100.0%)"))) {
			t.Fatalf("addition audit: %v: %s", err, got)
		}
		if i > 0 && err == nil {
			t.Errorf("accepted invalid addition record %d", i)
		}
	}
}

func TestRealRecoveryInventories(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 unavailable")
	}
	const root = "../results/agents/suite-e-real/2026-12-31-dependency-follow-up"
	const conductor = root + "/scanner/conductor"
	for set, source := range map[string]string{
		"go-recovery":   root + "/scanner/patched",
		"java-recovery": conductor + "/final-tagged",
	} {
		dir := t.TempDir()
		if out, err := exec.Command("python3", "suite-e-real-coverage.py", source, dir).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v: %s", set, err, out)
		}
		got, err := os.ReadFile(filepath.Join(dir, "inventories.sha256"))
		if err != nil {
			t.Fatal(err)
		}
		expected, err := os.ReadFile(filepath.Join(root, set, "coverage-inventories.sha256"))
		if err != nil || !bytes.Equal(got, expected) {
			t.Fatalf("inventory manifest changed for %s: %v", set, err)
		}
	}
	// Each capped Java attempt retains its independent hash, including OOMs.
	// Rebuild every omitted copy and check that versions are the only difference.
	entries, err := os.ReadDir(conductor)
	if err != nil {
		t.Fatal(err)
	}
	var reference json.RawMessage
	var passed, failed int
	for _, d := range entries {
		if !d.IsDir() {
			continue
		}
		path := filepath.Join(conductor, d.Name())
		out, err := exec.Command("python3", root+"/scanner/restore.py", path, "java-r-conductor").Output()
		if err != nil {
			t.Fatalf("restore %s: %v", path, err)
		}
		var inv struct {
			Findings json.RawMessage `json:"findings"`
		}
		if err := json.Unmarshal(out, &inv); err != nil || len(inv.Findings) == 0 {
			t.Fatalf("invalid inventory for %s: %v", path, err)
		}
		if string(inv.Findings) == "[]" {
			failed++
			continue
		}
		passed++
		if reference == nil {
			reference = inv.Findings
		}
		if !bytes.Equal(reference, inv.Findings) {
			t.Fatalf("findings differ for %s", path)
		}
	}
	if passed != 4 || failed != 3 {
		t.Fatalf("expected four completed attempts and three empty, got %d and %d", passed, failed)
	}
	bad := t.TempDir()
	if err := os.WriteFile(filepath.Join(bad, "version"), []byte("crypto-finder version changed\n"), 0600); err != nil {
		t.Fatal(err)
	}
	hash, err := os.ReadFile(conductor + "/final-tagged/inventories.sha256")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bad, "inventories.sha256"), hash, 0600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("python3", root+"/scanner/restore.py", bad, "java-r-conductor").Output(); err == nil || len(out) != 0 {
		t.Fatal("emitted unverified inventory")
	}
}

func TestRealWarmGoInventories(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 unavailable")
	}
	const root = "../results/agents/suite-e-real/2026-12-31-dependency-follow-up/scanner"
	for _, trial := range []string{"repeat", "latest"} {
		dir := filepath.Join(root, "go-warm", trial)
		for _, id := range []string{"go-r-memos", "go-r-rclone"} {
			out, err := exec.Command("python3", root+"/restore.py", dir, id).Output()
			if err != nil {
				t.Fatalf("restore %s/%s: %v", trial, id, err)
			}
			var restored struct {
				Entry    string
				Findings json.RawMessage
			}
			if err := json.Unmarshal(out, &restored); err != nil || restored.Entry != id || len(restored.Findings) == 0 {
				t.Fatalf("invalid normalized output for %s/%s: %v", trial, id, err)
			}
		}
		if out, err := exec.Command("python3", root+"/restore.py", dir, "java-r-conductor").Output(); err == nil || len(out) != 0 {
			t.Fatalf("emitted unrecorded Java result for %s", trial)
		}
	}
}

func TestRealGradleScope(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 unavailable")
	}
	const script = "../results/agents/suite-e-real/2026-12-31-dependency-follow-up/scanner/gradle-scope/check.py"
	if out, err := exec.Command("python3", script).CombinedOutput(); err != nil {
		t.Fatalf("check Gradle pins and claim status: %v: %s", err, out)
	}
}

func TestRealTransitiveAudit(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 unavailable")
	}
	const dir = "results/agents/suite-e-real/2026-12-31-dependency-follow-up/"
	for _, script := range []string{"transitive/test_analyze.py", "transitive/java-python/test_audit.py", "routes/test_check.py"} {
		cmd := exec.Command("python3", "-B", dir+script)
		cmd.Dir = ".."
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("%s: %v: %s", script, err, out)
		}
	}
}
