package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"slices"
	"testing"
)

func TestOnlyDirectExportedFunctions(t *testing.T) {
	const src = `package signatures
type PublicKey []byte
func Sign() {}
func helper() {}
type S struct{}
func (S) Sign(){}
func use(){
    Sign()
    helper()
    _=PublicKey(nil)
    f:=Sign
    f()
    S{}.Sign()
    S.Sign(S{})
}`
	for _, pkg := range []string{"github.com/cloudflare/circl/sign/ed25519", "example.org/other/sign/ed25519"} {
		set := token.NewFileSet()
		file, err := parser.ParseFile(set, "calls.go", src, 0)
		if err != nil {
			t.Fatal(err)
		}
		cfg := &types.Config{}
		info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
		if _, err := cfg.Check(pkg, set, []*ast.File{file}, info); err != nil {
			t.Fatal(err)
		}
		var got, want []string
		if pkg == "github.com/cloudflare/circl/sign/ed25519" {
			want = []string{pkg + ".Sign"}
		}
		for n := range ast.Preorder(file) {
			if call, ok := n.(*ast.CallExpr); ok {
				if name := provider(info, call); name != "" {
					got = append(got, name)
				}
			}
		}
		if !slices.Equal(got, want) {
			t.Fatalf("%s: %v, want %v", pkg, got, want)
		}
	}
}
