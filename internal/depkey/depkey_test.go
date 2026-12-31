package depkey

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestBuildLabels(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"app/go.mod": "module app\n\ngo 1.21\n\nrequire lib v1.0.0\n\nreplace lib => ../lib\n",
		"app/main.go": `package main

import (
	"crypto/md5"
	"lib"
)

type hasher interface{ Sum([]byte) []byte }

func main() {
	md5.Sum(nil) // the application's own: not a dependency
	lib.Static()
	var h hasher = lib.Dynamic{}
	h.Sum(nil)
	run := lib.Funcs["x"]
	run()
}
`,
		"lib/go.mod": "module lib\n\ngo 1.21\n",
		"lib/lib.go": `package lib

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
)

var atInit = md5.Sum([]byte("x"))

var Funcs = map[string]func(){}

func Static() { helper() }

func helper() {
	sha1.Sum(nil)
	sha256.Sum256(nil) // not asked about
}

type Dynamic struct{}

func (Dynamic) Sum(b []byte) []byte {
	return sha1.New().Sum(b)
}

func Dead() {
	sha1.New()
}

type Unused struct{}

func (Unused) Sum(b []byte) []byte {
	return md5.New().Sum(b)
}
`,
	})
	key, err := Build(filepath.Join(dir, "app"), ".", "GOFLAGS=-mod=mod", "GOWORK=off", "GOPROXY=off")
	if err != nil {
		t.Fatal(err)
	}
	sites := key.Sites
	if len(key.Calls) != 6 || len(key.Packages) != 1 { // the sites and the SHA-256
		t.Errorf("calls %v, packages %v", key.Calls, key.Packages)
	}
	got := map[string]Site{}
	for _, s := range sites {
		got[s.Function] = s
	}
	for fn, want := range map[string]string{
		"lib.init":          Reachable,
		"lib.helper":        Reachable,
		"(lib.Dynamic).Sum": Undetermined, // through an interface
		"(lib.Unused).Sum":  Unreachable,  // never instantiated
		"lib.Dead":          Unreachable,
	} {
		if got[fn].Label != want {
			t.Errorf("%s: %q, want %q", fn, got[fn].Label, want)
		}
	}
	if len(sites) != 5 {
		t.Errorf("%d sites, want 5: %+v", len(sites), sites)
	}
	if p := got["(lib.Dynamic).Sum"].Path; len(p) == 0 || p[len(p)-1] != "(lib.Dynamic).Sum" {
		t.Errorf("an undetermined site needs a chain for its annotators, got %v", p)
	}
	h := got["lib.helper"]
	if h.File != "lib.go" || h.Lines != [2]int{16, 16} || h.Algorithm != "SHA-1" || len(h.Path) != 3 {
		t.Errorf("helper: %+v", h)
	}
}

func TestBuildRefusesBrokenProgram(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{"go.mod": "module app\n\ngo 1.21\n", "main.go": "package main\n\nfunc main() { missing() }\n"})
	if _, err := Build(dir, ".", "GOWORK=off"); err == nil {
		t.Error("a program that does not type-check has no key")
	}
}

func TestBuildWithLiteralsDistinguishesConstructionAndInvocation(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"app/go.mod": "module app\n\ngo 1.21\n\nrequire lib v1.0.0\n\nreplace lib => ../lib\n",
		"app/main.go": `package main
import "lib"
func main() { lib.Use() }
`,
		"lib/go.mod": "module lib\n\ngo 1.21\n",
		"lib/lib.go": `package lib
import "crypto/md5"

var direct = md5.Sum(nil)
var idle = func(int) { md5.New() }
var installed = map[string]func(){"k": func() { md5.Sum(nil) }}
func Use() {
	installed["k"]()
	func() {
		md5.Sum(nil)
		_ = func() { md5.New() }
	}()
}
`,
	})
	app := filepath.Join(dir, "app")
	env := []string{"GOFLAGS=-mod=mod", "GOWORK=off", "GOPROXY=off"}
	frozen, err := Build(app, ".", env...)
	if err != nil {
		t.Fatal(err)
	}
	key, err := BuildWithLiterals(app, ".", env...)
	if err != nil {
		t.Fatal(err)
	}
	if len(frozen.Sites) != 5 || len(key.Sites) != 5 || len(key.Calls) != 5 {
		t.Fatalf("site counts %d %d, calls %d", len(frozen.Sites), len(key.Sites), len(key.Calls))
	}
	// Taking a function value can keep the callback in RTA's conservative
	// set. Only the immediately invoked literal has a static call chain.
	for i, label := range []string{Reachable, Undetermined, Undetermined, Reachable, Unreachable} {
		got, old := key.Sites[i], frozen.Sites[i]
		if old.Label != Reachable || old.Lines != got.Lines || got.Label != label || (got.Function == old.Function) != (i == 0) {
			t.Errorf("before %+v, with literals %+v, want %s", old, got, label)
		}
	}
}
