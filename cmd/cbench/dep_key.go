package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/scanoss/crypto-benchmark/internal/depkey"
)

// runDepKey writes the crypto call sites in the dependencies of one Go
// program, with their reachability, and prints the count per label. The go
// command on the PATH must be at least as new as the program asks for: the
// loader takes the standard library's language version from it.
func runDepKey(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("cbench dep-key", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dir := fs.String("dir", "", "checkout of the program")
	main := fs.String("main", ".", "its main package")
	out := fs.String("out", "", "JSON file to write; empty prints the counts only")
	if fs.Parse(args) != nil {
		return 2
	}
	if *dir == "" {
		fmt.Fprintln(stderr, "dep-key: --dir is required")
		return 2
	}
	sites, err := depkey.Build(*dir, *main, "GOOS=linux", "GOARCH=amd64", "CGO_ENABLED=0", "GOWORK=off", "GOFLAGS=-mod=mod")
	if err != nil {
		return exitOn(err, stderr)
	}
	count, modules := map[string]int{}, map[string]bool{}
	for _, s := range sites {
		count[s.Label]++
		modules[s.Module] = true
	}
	fmt.Fprintf(stdout, "%s=%d %s=%d %s=%d modules=%d\n", depkey.Reachable, count[depkey.Reachable],
		depkey.Unreachable, count[depkey.Unreachable], depkey.Undetermined, count[depkey.Undetermined], len(modules))
	if *out == "" {
		return 0
	}
	data, err := json.MarshalIndent(sites, "", "  ")
	if err != nil {
		return exitOn(err, stderr)
	}
	return exitOn(os.WriteFile(*out, append(data, '\n'), 0o644), stderr)
}
