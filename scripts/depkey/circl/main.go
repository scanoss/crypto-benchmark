// Command circl checks a specific gap in the Go precision index. It does
// not read an inventory, an agent answer, or the labels of any call.
package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/types/typeutil"
)

func provider(info *types.Info, call *ast.CallExpr) string {
	fn, ok := typeutil.Callee(info, call).(*types.Func)
	if !ok || !fn.Exported() || fn.Pkg() == nil || fn.Pkg().Scope().Lookup(fn.Name()) != fn {
		return ""
	}
	const prefix = "github.com/cloudflare/circl/"
	switch fn.Pkg().Path() {
	case prefix + "dh/x25519", prefix + "dh/x448", prefix + "sign/ed25519", prefix + "sign/ed448":
		return fn.Pkg().Path() + "." + fn.Name()
	}
	return ""
}

func calls(dir, packagesFile string) ([]string, error) {
	// Match dep-key's build settings and require the complete frozen package set.
	cfg := &packages.Config{Dir: dir, Mode: packages.LoadAllSyntax | packages.NeedModule,
		Env: append(os.Environ(), "GOOS=linux", "GOARCH=amd64", "CGO_ENABLED=0", "GOWORK=off", "GOFLAGS=-mod=mod -p=1")}
	pkgs, err := packages.Load(cfg, ".")
	if err != nil {
		return nil, err
	}
	if len(pkgs) != 1 || pkgs[0].Name != "main" || packages.PrintErrors(pkgs) != 0 {
		return nil, fmt.Errorf("could not load one Go program in %s", dir)
	}
	var built, rows []string
	packages.Visit(pkgs, nil, func(p *packages.Package) {
		m := p.Module
		if m == nil || m.Main || err != nil {
			return
		}
		built = append(built, m.Path+"@"+m.Version+strings.TrimPrefix(p.PkgPath, m.Path))
		for _, file := range p.Syntax {
			for n := range ast.Preorder(file) {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					continue
				}
				name := provider(p.TypesInfo, call)
				if name == "" {
					continue
				}
				start, end := p.Fset.Position(call.Pos()), p.Fset.Position(call.End())
				rel, e := filepath.Rel(m.Dir, start.Filename)
				if e != nil || !filepath.IsLocal(rel) || end.Filename != start.Filename {
					err = fmt.Errorf("cannot locate a call to %s in %s", name, m.Path)
					return
				}
				rows = append(rows, fmt.Sprintf("%s\t%s\t%s\t%d\t%d\t%s", m.Path, m.Version, filepath.ToSlash(rel), start.Line, end.Line, name))
			}
		}
	})
	if err != nil {
		return nil, err
	}
	slices.Sort(built)
	want, err := os.ReadFile(packagesFile)
	if err != nil {
		return nil, err
	}
	if !bytes.Equal([]byte(strings.Join(built, "\n")+"\n"), want) {
		return nil, fmt.Errorf("package set differs from %s", packagesFile)
	}
	slices.Sort(rows)
	return rows, nil
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: circl APP_COPY FROZEN_PACKAGES")
		os.Exit(2)
	}
	rows, err := calls(os.Args[1], os.Args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for _, row := range rows {
		fmt.Println(row)
	}
}
