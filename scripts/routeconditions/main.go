// Command routeconditions lists the `if` conditions around the calls of the
// Go routes in routes.jsonl. A call has a condition when its line lies in the
// body or the else of an if statement of the calling function. An early
// return before the call, a switch case and a condition the caller's caller
// checks are not listed, so an absent condition proves nothing.
//
//	routeconditions WORK ROUTES.jsonl > conditions.tsv
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type step struct {
	Function, File, Component string
	CalledAt                  int `json:"called_at"`
}

type record struct {
	Cohort, Entry, Depth string
	ID                   int
	Route                []step
}

var ownPrefix = regexp.MustCompile(`^\S*@v[^/]*/`)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: routeconditions WORK ROUTES.jsonl")
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, "routeconditions:", err)
		os.Exit(1)
	}
}

func run(work, routes string) error {
	in, err := os.Open(routes)
	if err != nil {
		return err
	}
	defer in.Close()
	out := bufio.NewWriter(os.Stdout)
	fmt.Fprintln(out, "cohort\tentry\tdepth\tid\tstep\tcaller\tfile\tline\tcallee\tkind\tcondition")
	files := map[string][]guard{}
	lines := bufio.NewScanner(in)
	lines.Buffer(nil, 1<<20)
	for lines.Scan() {
		var r record
		if err := json.Unmarshal(lines.Bytes(), &r); err != nil {
			return err
		}
		if !strings.HasPrefix(r.Entry, "go-") {
			continue
		}
		for i := 1; i < len(r.Route); i++ {
			from, to := r.Route[i-1], r.Route[i]
			if to.CalledAt == 0 || !strings.HasSuffix(from.File, ".go") {
				continue
			}
			path := filepath.Join(work, "real", r.Entry, "app", from.File)
			if from.Component != "" {
				pin := strings.TrimPrefix(from.Component, "pkg:golang/")
				path = filepath.Join(work, "real", r.Entry, "deps", pin, ownPrefix.ReplaceAllString(from.File, ""))
			}
			if _, done := files[path]; !done {
				files[path] = guards(path)
			}
			for _, g := range files[path] {
				if g.from <= to.CalledAt && to.CalledAt <= g.to {
					fmt.Fprintln(out, strings.Join([]string{r.Cohort, r.Entry, r.Depth, fmt.Sprint(r.ID), fmt.Sprint(i),
						from.Function, from.File, fmt.Sprint(to.CalledAt), to.Function, g.kind, g.text}, "\t"))
				}
			}
		}
	}
	if err := lines.Err(); err != nil {
		return err
	}
	return out.Flush()
}

type guard struct {
	from, to   int
	kind, text string
}

func guards(path string) []guard {
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, path, nil, 0)
	if err != nil {
		return nil
	}
	var out []guard
	ast.Inspect(file, func(n ast.Node) bool {
		s, ok := n.(*ast.IfStmt)
		if !ok {
			return true
		}
		var b bytes.Buffer
		_ = printer.Fprint(&b, set, s.Cond)
		text := strings.Join(strings.Fields(b.String()), " ")
		line := func(p token.Pos) int { return set.Position(p).Line }
		out = append(out, guard{line(s.Body.Lbrace) + 1, line(s.Body.Rbrace) - 1, kind(s.Cond), text})
		if s.Else != nil {
			out = append(out, guard{line(s.Else.Pos()) + 1, line(s.Else.End()) - 1, kind(s.Cond), "!(" + text + ")"})
		}
		return true
	})
	return out
}

// kind separates a check of one boolean field, which a configuration can fix,
// from an error check and from everything else.
func kind(e ast.Expr) string {
	for {
		switch x := e.(type) {
		case *ast.ParenExpr:
			e = x.X
		case *ast.UnaryExpr:
			if x.Op != token.NOT {
				return "other"
			}
			e = x.X
		case *ast.SelectorExpr:
			return "field"
		case *ast.BinaryExpr:
			if id, ok := x.X.(*ast.Ident); ok && id.Name == "err" {
				return "error"
			}
			return "other"
		default:
			return "other"
		}
	}
}
