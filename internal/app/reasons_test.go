package app

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// The UI says a refusal in its own words, by error.<reason> in en.ts
// (errorText in frontend/src/i18n/index.ts); a reason without one shows
// Go's English (ADR 0030). These reasons are said by a mapping of their
// own instead, in the file named, which must name the reason.
var reasonsSaidApart = map[string]string{
	"export_newer": "../../frontend/src/exchange.ts", // the import's own refusals
	"not_export":   "../../frontend/src/exchange.ts",
}

// Every reason this package refuses with has its sentence in en.ts.
func TestEveryReasonRefusedWithHasUIText(t *testing.T) {
	values := reasonValues(t)
	en := readText(t, "../../frontend/src/i18n/en.ts")
	for _, name := range refusalReasons(t) {
		reason, ok := values[name]
		if !ok {
			t.Errorf("api.%s: no string constant in internal/api", name)
			continue
		}
		if file, apart := reasonsSaidApart[reason]; apart {
			if !strings.Contains(readText(t, file), strconv.Quote(reason)) {
				t.Errorf("%s: said apart in %s, which does not name it", reason, file)
			}
			continue
		}
		if !strings.Contains(en, strconv.Quote("error."+reason)+":") {
			t.Errorf("api.%s: en.ts has no %q", name, "error."+reason)
		}
	}
}

func readText(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// reasonValues are the string constants of internal/api named Reason*.
func reasonValues(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, f := range parseDir(t, "../api") {
		ast.Inspect(f, func(n ast.Node) bool {
			spec, ok := n.(*ast.ValueSpec)
			if !ok {
				return true
			}
			for i, id := range spec.Names {
				if !strings.HasPrefix(id.Name, "Reason") || i >= len(spec.Values) {
					continue
				}
				if lit, ok := spec.Values[i].(*ast.BasicLit); ok && lit.Kind == token.STRING {
					out[id.Name], _ = strconv.Unquote(lit.Value)
				}
			}
			return true
		})
	}
	return out
}

// refusalReasons are the api.Reason* constants this package refuses with:
// the reason of a fail, or one handed to an err* constructor.
func refusalReasons(t *testing.T) []string {
	t.Helper()
	seen := map[string]bool{}
	for _, f := range parseDir(t, ".") {
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || !refuses(call) {
				return true
			}
			for _, arg := range call.Args {
				if name, ok := apiReason(arg); ok {
					seen[name] = true
				}
			}
			return true
		})
	}
	out := make([]string, 0, len(seen))
	for name := range seen {
		out = append(out, name)
	}
	sort.Strings(out)
	if len(out) < 20 {
		t.Fatalf("only %d reasons found: the scan no longer sees the refusals", len(out))
	}
	return out
}

// refuses says whether a call makes a refusal: fail, or an err* function.
func refuses(call *ast.CallExpr) bool {
	id, ok := call.Fun.(*ast.Ident)
	return ok && (id.Name == "fail" || strings.HasPrefix(id.Name, "err"))
}

// apiReason is the name of an api.Reason* selector.
func apiReason(e ast.Expr) (string, bool) {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok || pkg.Name != "api" || !strings.HasPrefix(sel.Sel.Name, "Reason") {
		return "", false
	}
	return sel.Sel.Name, true
}

// parseDir parses the Go files of a folder, its tests left out.
func parseDir(t *testing.T, dir string) []*ast.File {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	var out []*ast.File
	for _, p := range paths {
		if strings.HasSuffix(p, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, p, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, f)
	}
	return out
}
