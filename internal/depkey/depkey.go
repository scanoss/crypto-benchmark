// Package depkey builds the answer key of suite E's real-dependencies track
// (METHODOLOGY.md, "Suite E real dependencies"): the calls into Go's crypto
// packages made by the dependencies of a program, and whether the program can
// reach each one. It uses the Go type checker and golang.org/x/tools only, and
// no tool under test.
package depkey

import (
	"fmt"
	"go/ast"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"golang.org/x/tools/go/callgraph"
	"golang.org/x/tools/go/callgraph/rta"
	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/ssa/ssautil"
	"golang.org/x/tools/go/types/typeutil"
)

// Algorithms maps a package to the algorithm a call into it uses. These are
// the packages the track's question is about.
var Algorithms = map[string]string{
	"crypto/rsa": "RSA", "crypto/dsa": "DSA", "crypto/ecdsa": "ECDSA", "crypto/ecdh": "ECDH", "crypto/ed25519": "Ed25519",
	"crypto/elliptic": "EC", "crypto/md5": "MD5", "crypto/sha1": "SHA-1",
	"golang.org/x/crypto/curve25519": "X25519", "golang.org/x/crypto/ed25519": "Ed25519",
}

const (
	Reachable    = "reachable"    // a chain of static calls leads from main or an initializer to it
	Unreachable  = "unreachable"  // rapid type analysis, the basis of Go's deadcode tool, does not reach it
	Undetermined = "undetermined" // reached only through a dynamic call, which may not happen
)

type Site struct {
	Module    string   `json:"module"`
	Version   string   `json:"version"`
	File      string   `json:"file"` // relative to the module's root
	Lines     [2]int   `json:"lines"`
	Function  string   `json:"function"`
	Callee    string   `json:"callee"`
	Algorithm string   `json:"algorithm"`
	Label     string   `json:"label"`
	Path      []string `json:"path,omitempty"` // a call chain to the function: static calls only when reachable, a possible one when undetermined
}

// Call is a call into any package under crypto/ or golang.org/x/crypto/.
type Call struct {
	Module, Version, File string
	Lines                 [2]int
}

// Key is what the scorer needs to know about one program.
type Key struct {
	Sites    []Site
	Calls    []Call
	Packages []string // <module>@<version>/<directory>, every package outside the program's own module
}

// Build analyses the program of package pattern in dir, for the platform env
// names (GOOS, GOARCH, CGO_ENABLED).
func Build(dir, pattern string, env ...string) (Key, error) {
	return build(dir, pattern, false, env...)
}

// BuildWithLiterals attributes each call to the innermost function that
// contains it. Build keeps the original declaration-level labels for replay.
func BuildWithLiterals(dir, pattern string, env ...string) (Key, error) {
	return build(dir, pattern, true, env...)
}

func build(dir, pattern string, literals bool, env ...string) (Key, error) {
	cfg := &packages.Config{Mode: packages.LoadAllSyntax | packages.NeedModule, Dir: dir, Env: append(os.Environ(), env...)}
	pkgs, err := packages.Load(cfg, pattern)
	if err != nil {
		return Key{}, err
	}
	if len(pkgs) != 1 || pkgs[0].Name != "main" {
		return Key{}, fmt.Errorf("%s in %s is not one main package", pattern, dir)
	}
	var problems []error
	packages.Visit(pkgs, nil, func(p *packages.Package) {
		for _, e := range p.Errors {
			problems = append(problems, e)
		}
	})
	if len(problems) > 0 {
		return Key{}, fmt.Errorf("%d load errors, first: %w", len(problems), problems[0])
	}

	prog, ssaPkgs := ssautil.AllPackages(pkgs, ssa.InstantiateGenerics)
	prog.Build()
	roots := []*ssa.Function{ssaPkgs[0].Func("init"), ssaPkgs[0].Func("main")}
	r := reach{prog: prog, static: map[string][]string{}, any: map[string][]string{}}
	r.walkStatic(roots)
	found := rta.Analyze(roots, true)
	r.walkAny(found.CallGraph, roots)
	for f := range found.Reachable {
		if p := r.pos(f); r.any[p] == nil {
			r.any[p] = []string{} // through reflection: no call to show
		}
	}

	var sites []Site
	key := Key{}
	packages.Visit(pkgs, nil, func(p *packages.Package) {
		if p.Module == nil || p.Module.Main {
			return
		}
		root := p.Module.Path + "@" + p.Module.Version
		key.Packages = append(key.Packages, root+strings.TrimPrefix(p.PkgPath, p.Module.Path))
		own := p.Module.Path == "golang.org/x/crypto"
		for _, file := range p.Syntax {
			for _, decl := range file.Decls {
				ast.PreorderStack(decl, nil, func(n ast.Node, parents []ast.Node) bool {
					if call, ok := n.(*ast.CallExpr); ok {
						if c, ok := r.cryptoCall(p, call); ok {
							key.Calls = append(key.Calls, c)
						}
						if own {
							return true
						}
						if s, ok := r.site(p, parents, call, literals); ok {
							sites = append(sites, s)
						}
					}
					return true
				})
			}
		}
	})
	sort.Slice(sites, func(i, j int) bool {
		a, b := sites[i], sites[j]
		return slices.Compare([]string{a.Module, a.File, fmt.Sprintf("%09d", a.Lines[0]), a.Callee},
			[]string{b.Module, b.File, fmt.Sprintf("%09d", b.Lines[0]), b.Callee}) < 0
	})
	key.Sites = sites
	sort.Strings(key.Packages)
	return key, nil
}

func (r reach) cryptoCall(p *packages.Package, call *ast.CallExpr) (Call, bool) {
	callee := typeutil.Callee(p.TypesInfo, call)
	if callee == nil || callee.Pkg() == nil {
		return Call{}, false
	}
	path := callee.Pkg().Path()
	if !strings.HasPrefix(path, "crypto/") && !strings.HasPrefix(path, "golang.org/x/crypto/") {
		return Call{}, false
	}
	from, to := r.prog.Fset.Position(call.Pos()), r.prog.Fset.Position(call.End())
	file, err := filepath.Rel(p.Module.Dir, from.Filename)
	if err != nil || strings.HasPrefix(file, "..") {
		return Call{}, false
	}
	return Call{p.Module.Path, p.Module.Version, filepath.ToSlash(file), [2]int{from.Line, to.Line}}, true
}

// reach holds what each analysis reaches. A function is known by the position
// of its declaration, which its generic instances and wrappers share.
type reach struct {
	prog   *ssa.Program
	static map[string][]string // to the chain of functions from a root
	any    map[string][]string // the same, over the calls RTA adds
}

func (r reach) pos(f *ssa.Function) string { return r.prog.Fset.Position(f.Pos()).String() }

func (r reach) walkStatic(roots []*ssa.Function) {
	type step struct {
		f     *ssa.Function
		chain []string
	}
	seen := map[*ssa.Function]bool{}
	var queue []step
	for _, f := range roots {
		queue = append(queue, step{f, []string{f.String()}})
		seen[f] = true
	}
	for len(queue) > 0 {
		s := queue[0]
		queue = queue[1:]
		if p := r.pos(s.f); r.static[p] == nil {
			r.static[p] = s.chain
		}
		for _, b := range s.f.Blocks {
			for _, in := range b.Instrs {
				call, ok := in.(ssa.CallInstruction)
				if !ok {
					continue
				}
				if g := call.Common().StaticCallee(); g != nil && !seen[g] {
					seen[g] = true
					queue = append(queue, step{g, append(slices.Clone(s.chain), g.String())})
				}
			}
		}
	}
}

func (r reach) walkAny(g *callgraph.Graph, roots []*ssa.Function) {
	type step struct {
		n     *callgraph.Node
		chain []string
	}
	seen := map[*callgraph.Node]bool{}
	var queue []step
	for _, f := range roots {
		if n := g.Nodes[f]; n != nil {
			queue = append(queue, step{n, []string{f.String()}})
			seen[n] = true
		}
	}
	for len(queue) > 0 {
		s := queue[0]
		queue = queue[1:]
		if p := r.pos(s.n.Func); r.any[p] == nil {
			r.any[p] = s.chain
		}
		for _, e := range s.n.Out {
			if !seen[e.Callee] {
				seen[e.Callee] = true
				queue = append(queue, step{e.Callee, append(slices.Clone(s.chain), e.Callee.Func.String())})
			}
		}
	}
}

func (r reach) site(p *packages.Package, parents []ast.Node, call *ast.CallExpr, literals bool) (Site, bool) {
	callee, _ := typeutil.Callee(p.TypesInfo, call).(*types.Func)
	if callee == nil || callee.Pkg() == nil || Algorithms[callee.Pkg().Path()] == "" {
		return Site{}, false
	}
	from, to := r.prog.Fset.Position(call.Pos()), r.prog.Fset.Position(call.End())
	file, err := filepath.Rel(p.Module.Dir, from.Filename)
	if err != nil || strings.HasPrefix(file, "..") {
		return Site{}, false // generated by cgo, outside the module
	}
	s := Site{Module: p.Module.Path, Version: p.Module.Version, File: filepath.ToSlash(file), Lines: [2]int{from.Line, to.Line},
		Function: p.PkgPath + ".init", Callee: callee.FullName(), Algorithm: Algorithms[callee.Pkg().Path()], Label: Reachable}
	// A package initializer can store a callback without invoking it.
	// SSA identifies a literal by its func keyword and a named function
	// by its declaration name. Both can occur inside the same declaration.
	owner := parents[0]
	if literals {
		for _, node := range slices.Backward(parents) {
			if lit, ok := node.(*ast.FuncLit); ok {
				owner = lit
				break
			}
		}
	}
	var at string
	switch fn := owner.(type) {
	case *ast.FuncDecl:
		def := p.TypesInfo.Defs[fn.Name].(*types.Func)
		s.Function = def.FullName()
		at = r.prog.Fset.Position(fn.Name.Pos()).String()
	case *ast.FuncLit:
		pos := r.prog.Fset.Position(fn.Type.Func)
		s.Function = fmt.Sprintf("%s.func@%s:%d:%d", p.PkgPath, s.File, pos.Line, pos.Column)
		at = pos.String()
	default:
		return s, true // a top-level initializer
	}
	switch {
	case r.static[at] != nil:
		s.Path = r.static[at]
	case r.any[at] != nil:
		s.Label, s.Path = Undetermined, r.any[at]
	default:
		s.Label = Unreachable
	}
	return s, true
}
