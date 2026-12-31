package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGuards(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.go")
	const src = `package a
func f() {
	if !(cfg.Off) {
		call()
	} else {
		other()
	}
	if err != nil {
		fail()
	}
	free()
}`
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	want := []guard{
		{4, 4, "field", "!(cfg.Off)"},
		{6, 6, "field", "!(!(cfg.Off))"},
		{9, 9, "error", "err != nil"},
	}
	got := guards(path)
	if len(got) != len(want) {
		t.Fatalf("guards = %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("guard %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}
