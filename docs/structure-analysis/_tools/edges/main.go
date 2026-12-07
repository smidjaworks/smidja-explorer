// Command edges dumps, for package reflib/internal/app, every use in one
// file of a name declared in another file of the same package:
// userFile \t declFile \t key \t kind \t exported
package main

import (
	"fmt"
	"go/ast"
	"go/types"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

func main() {
	dir, tests := os.Args[1], len(os.Args) > 2 && os.Args[2] == "tests"
	cfg := &packages.Config{Mode: packages.LoadAllSyntax, Dir: dir, Tests: tests}
	pkgs, err := packages.Load(cfg, "reflib/internal/app")
	if err != nil {
		panic(err)
	}
	for _, p := range pkgs {
		if tests && !strings.Contains(p.ID, ".test]") {
			continue
		}
		if p.Name != "app" {
			continue
		}
		for _, e := range p.Errors {
			fmt.Fprintln(os.Stderr, e)
		}
		dump(p)
	}
}

func dump(p *packages.Package) {
	owner := fieldOwners(p.Types)
	seen := map[string]bool{}
	var out []string
	for _, f := range p.Syntax {
		uf := filepath.Base(p.Fset.Position(f.Pos()).Filename)
		for _, d := range f.Decls {
			dk := declKey(d)
			ast.Inspect(d, func(n ast.Node) bool {
				id, ok := n.(*ast.Ident)
				if !ok {
					return true
				}
				obj := p.TypesInfo.Uses[id]
				if obj == nil || obj.Pkg() != p.Types {
					return true
				}
				key, kind := keyOf(obj, owner, p.Types)
				if key == "" {
					return true
				}
				df := filepath.Base(p.Fset.Position(obj.Pos()).Filename)
				if df == uf {
					return true
				}
				line := fmt.Sprintf("%s\t%s\t%s\t%s\t%v", uf, df, key, kind, obj.Exported()) + "	" + dk
				if !seen[line] {
					seen[line] = true
					out = append(out, line)
				}
				return true
			})
		}
	}
	sort.Strings(out)
	for _, l := range out {
		fmt.Println(l)
	}
}

func keyOf(obj types.Object, owner map[*types.Var]string, pkg *types.Package) (string, string) {
	switch o := obj.(type) {
	case *types.Func:
		sig := o.Type().(*types.Signature)
		if r := sig.Recv(); r != nil {
			return recvName(r.Type()) + "." + o.Name(), "method"
		}
		if o.Parent() == pkg.Scope() {
			return o.Name(), "func"
		}
	case *types.Var:
		if o.IsField() {
			if on, ok := owner[o]; ok {
				return on + "." + o.Name(), "field"
			}
			return "", ""
		}
		if o.Parent() == pkg.Scope() {
			return o.Name(), "var"
		}
	case *types.Const:
		if o.Parent() == pkg.Scope() {
			return o.Name(), "const"
		}
	case *types.TypeName:
		if o.Parent() == pkg.Scope() {
			return o.Name(), "type"
		}
	}
	return "", ""
}

func recvName(t types.Type) string {
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	switch n := t.(type) {
	case *types.Named:
		return n.Obj().Name()
	case *types.Alias:
		return n.Obj().Name()
	}
	return "?"
}

func fieldOwners(pkg *types.Package) map[*types.Var]string {
	m := map[*types.Var]string{}
	for _, name := range pkg.Scope().Names() {
		tn, ok := pkg.Scope().Lookup(name).(*types.TypeName)
		if !ok {
			continue
		}
		if st, ok := tn.Type().Underlying().(*types.Struct); ok {
			for i := 0; i < st.NumFields(); i++ {
				m[st.Field(i)] = name
			}
		}
	}
	return m
}
