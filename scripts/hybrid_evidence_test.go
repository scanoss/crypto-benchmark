package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestHybridEvidence(t *testing.T) {
	for _, cmd := range []string{"bash", "sha256sum", "find"} {
		if _, err := exec.LookPath(cmd); err != nil {
			t.Skip(cmd + " unavailable")
		}
	}
	dir := t.TempDir()
	run := func(script string) (string, error) {
		cmd := exec.Command("bash", "-euc", "set -o pipefail; source ./hybrid-evidence.sh; cd \"$1\"; "+script, "test", dir)
		b, err := cmd.CombinedOutput()
		return string(b), err
	}
	out, err := run(`
mkdir -p raw/{one,two,three,mined} public
echo one > public/one.json
echo two > public/two.json
echo three > public/three.json
echo unrelated > public/other.json
hybrid_cache_start raw one
mkdir -p raw/mined/pkg/{v1,v2}
touch raw/mined/pkg/graph.json.gz raw/mined/pkg/{v1,v2}/findings.json.gz
hybrid_cache_end raw one
hybrid_cache_start raw two
hybrid_cache_end raw two
# Simulate a scan that ended before the last snapshot could be saved.
hybrid_cache_start raw three
hybrid_evidence raw public one two three
cp public/cache.tsv first.tsv
mkdir -p raw/mined/new/entry
touch raw/mined/new/entry/findings.json.gz
hybrid_evidence raw public one two three
cmp public/cache.tsv first.tsv
cd public
sha256sum -c inventories.sha256`)
	if err != nil || strings.Contains(out, "other") || strings.Count(out, ": OK") != 3 {
		t.Fatalf("inventory digests: %v %s", err, out)
	}
	data, err := os.ReadFile(filepath.Join(dir, "public", "cache.tsv"))
	if err != nil || string(data) != "entry\tcache_entries_before\tcache_entries_after\tgrowth\n"+
		"one\t0\t2\t2\ntwo\t2\t2\t0\nthree\t2\tunknown\tunknown\n" {
		t.Fatalf("cache snapshots: %v %q", err, data)
	}
	out, err = run(`echo changed >public/one.json; cd public; sha256sum -c inventories.sha256`)
	if err == nil || !strings.Contains(out, "one.json: FAILED") {
		t.Fatalf("missed inventory change: %v %s", err, out)
	}
}
