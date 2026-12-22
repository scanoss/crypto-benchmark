package scripts

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func writeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func readLabels(t *testing.T, file string) map[string]string {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var sites []struct{ Function, Algorithm, Label string }
	if err := json.Unmarshal(data, &sites); err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, s := range sites {
		got[s.Function] = s.Algorithm + " " + s.Label
	}
	return got
}

func wantLabels(t *testing.T, got, want map[string]string) {
	t.Helper()
	for fn, w := range want {
		if got[fn] != w {
			t.Errorf("%s: %q, want %q", fn, got[fn], w)
		}
	}
	if len(got) != len(want) {
		t.Errorf("%d sites, want %d: %v", len(got), len(want), got)
	}
}

func TestPythonKey(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("no python3")
	}
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"app/main.py": `import lib
from lib import helper, Handler
def main():
    helper(b"")
    for h in lib.handlers():
        h.handle_it(b"")
`,
		"deps/lib@1.0/lib/__init__.py": `import hashlib
from hashlib import md5
from cryptography.hazmat.primitives.asymmetric import rsa
def helper(b): return md5(b)
def handlers(): return [Handler()]
class Handler:
    def handle_it(self, b): return hashlib.new("sha1", b)
    def never(self): return rsa.generate_private_key(65537, 2048)
def other(b): return hashlib.sha256(b)
SEED = hashlib.sha1(b"seed")
`,
		"deps/lib@1.0/lib/plugins/__init__.py":     "from importlib import import_module\ndef load(n): return import_module('lib.plugins.' + n)\n",
		"deps/lib@1.0/lib/plugins/one.py":          "import hashlib\nhashlib.md5()\n",
		"deps/lib@1.0/lib/tests/test_lib.py":       "import hashlib\nhashlib.md5()\n",
		"deps/cryptography@1/cryptography/fake.py": "import hashlib\nhashlib.md5()\n",
	})
	out := filepath.Join(dir, "key.json")
	cmd := exec.Command("python3", "depkey/depkey.py", "--app", filepath.Join(dir, "app"), "--deps", filepath.Join(dir, "deps"),
		"--entry", "main:main", "--out", out)
	cmd.Env = append(os.Environ(), "PYTHONDONTWRITEBYTECODE=1")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	wantLabels(t, readLabels(t, out), map[string]string{
		"lib.helper":               "MD5 reachable",
		"lib.<module>":             "SHA-1 reachable",
		"lib.Handler.handle_it":    "SHA-1 undetermined", // the receiver's type is not known
		"lib.Handler.never":        "RSA unreachable",
		"lib.plugins.one.<module>": "MD5 unreachable", // nothing imports lib.plugins
	})
}

// TestJavaKey needs a JDK and ASM_DIR, a directory with the ASM jars.
func TestJavaKey(t *testing.T) {
	asm := os.Getenv("ASM_DIR")
	if asm == "" {
		t.Skip("ASM_DIR is not set")
	}
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"src/app/Main.java": `package app;
public class Main { public static void main(String[] a) throws Exception { lib.Lib.direct(); for (lib.Hasher h : new lib.Hasher[] {new lib.A(), new lib.B()}) h.hash(); } }`,
		"lib/lib/Lib.java": `package lib;
import java.security.*;
public class Lib {
  public static void direct() throws Exception { MessageDigest.getInstance("MD5"); MessageDigest.getInstance("SHA-256"); }
  public static void never() throws Exception { KeyFactory.getInstance("RSA"); }
}`,
		"lib/lib/Hasher.java": "package lib;\npublic interface Hasher { void hash() throws Exception; }",
		"lib/lib/A.java":      "package lib;\npublic class A implements Hasher { public void hash() throws Exception { java.security.MessageDigest.getInstance(\"SHA-1\"); } }",
		"lib/lib/B.java":      "package lib;\npublic class B implements Hasher { public void hash() {} }",
		"lib/lib/C.java":      "package lib;\npublic class C implements Hasher { public void hash() throws Exception { java.security.Signature.getInstance(\"SHA256withECDSA\"); } }",
	})
	run := func(name string, args ...string) {
		t.Helper()
		if b, err := exec.Command(name, args...).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v: %s", name, err, b)
		}
	}
	at := func(p string) string { return filepath.Join(dir, p) }
	run("javac", "-g", "-d", at("libc"), at("lib/lib/Lib.java"), at("lib/lib/Hasher.java"), at("lib/lib/A.java"), at("lib/lib/B.java"), at("lib/lib/C.java"))
	run("javac", "-g", "-cp", at("libc"), "-d", at("appc"), at("src/app/Main.java"))
	writeTree(t, dir, map[string]string{"deps.tsv": "g:lib\t1\t" + at("libc") + "\t" + at("lib") + "\n"})
	run("java", "-cp", asm+"/*", "depkey/DepKey.java", "app.Main", at("appc"), at("deps.tsv"), at("key.json"))
	wantLabels(t, readLabels(t, at("key.json")), map[string]string{
		"lib.Lib.direct": "MD5 reachable",
		"lib.Lib.never":  "RSA unreachable",
		"lib.A.hash":     "SHA-1 undetermined",
		"lib.C.hash":     "SHA256withECDSA unreachable", // never created
	})
}
