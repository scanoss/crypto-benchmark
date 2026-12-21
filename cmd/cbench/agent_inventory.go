package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/scanoss/crypto-benchmark/internal/inventory"
)

// runAgentInventory turns a crypto-finder interim report and call graph into
// the normalized inventory file an agent arm reads.
func runAgentInventory(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("cbench agent-inventory", flag.ContinueOnError)
	fs.SetOutput(stderr)
	entry := fs.String("entry", "", "manifest entry id the scan ran on")
	input := fs.String("input", "", "crypto-finder interim report (scan --output)")
	callgraph := fs.String("callgraph", "", "crypto-finder call graph export (scan --export-callgraph); without it every finding's reachability is unknown")
	out := fs.String("out", "", "inventory file to write")
	if fs.Parse(args) != nil {
		return 2
	}
	if *entry == "" || *input == "" || *out == "" {
		fmt.Fprintln(stderr, "agent-inventory: --entry, --input and --out are required")
		return 2
	}
	interim, err := os.ReadFile(*input)
	if err != nil {
		return exitOn(err, stderr)
	}
	var graph []byte
	if *callgraph != "" {
		if graph, err = os.ReadFile(*callgraph); err != nil {
			return exitOn(err, stderr)
		}
	}
	f, err := inventory.Build(*entry, interim, graph)
	if err != nil {
		return exitOn(err, stderr)
	}
	data, err := inventory.Marshal(f)
	if err != nil {
		return exitOn(err, stderr)
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		return exitOn(err, stderr)
	}
	return exitOn(os.WriteFile(*out, data, 0o644), stderr)
}

func runAgentMCP(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("cbench agent-mcp", flag.ContinueOnError)
	fs.SetOutput(stderr)
	path := fs.String("inventory", "", "inventory file written by cbench agent-inventory")
	if fs.Parse(args) != nil {
		return 2
	}
	if *path == "" {
		fmt.Fprintln(stderr, "agent-mcp: --inventory is required")
		return 2
	}
	data, err := os.ReadFile(*path)
	if err != nil {
		return exitOn(err, stderr)
	}
	f, err := inventory.Parse(data)
	if err != nil {
		return exitOn(err, stderr)
	}
	return exitOn(inventory.Serve(f, stdin, stdout), stderr)
}
