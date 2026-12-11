package app

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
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
	// find similar by layout says it in its own words (similar.layout.notRead)
	"layout_not_read": "../../frontend/src/api/similar.ts",
}

// Every reason this package refuses with has its sentence in en.ts.
func TestEveryReasonRefusedWithHasUIText(t *testing.T) {
	t.Parallel()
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

// refusalReasons are the api.Reason* constants this package and those
// below it refuse with: the reason of a fail or of apierr's New, or one
// handed to an err* constructor.
func refusalReasons(t *testing.T) []string {
	t.Helper()
	seen := map[string]bool{}
	for _, f := range parseFiles(t, ownSources(t)) {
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

// refuses says whether a call makes a refusal: fail, an err* or Err*
// function (the base's are exported), a function of apierr, or New
// inside apierr.
func refuses(call *ast.CallExpr) bool {
	if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
		pkg, ok := sel.X.(*ast.Ident)
		return ok && pkg.Name == "apierr"
	}
	id, ok := call.Fun.(*ast.Ident)
	return ok && (id.Name == "fail" || id.Name == "New" || strings.HasPrefix(id.Name, "err") || strings.HasPrefix(id.Name, "Err"))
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
	return parseFiles(t, goSources(t, dir))
}

func parseFiles(t *testing.T, paths []string) []*ast.File {
	t.Helper()
	fset := token.NewFileSet()
	out := make([]*ast.File, 0, len(paths))
	for _, p := range paths {
		f, err := parser.ParseFile(fset, p, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, f)
	}
	return out
}

// goSources are the Go files of a folder, its tests left out.
func goSources(t *testing.T, dir string) []string {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	return slices.DeleteFunc(paths, func(p string) bool { return strings.HasSuffix(p, "_test.go") })
}

// ownSources are the Go files of this package and of every package below
// it (ADR 0069), tests left out: what a test that reads internal/app's
// own code reads. It fails when it sees fewer files than the packages
// have, or none below this folder, so such a test cannot silently read
// less.
func ownSources(t *testing.T) []string {
	t.Helper()
	var out []string
	below := 0
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return err
		}
		found := goSources(t, path)
		if path != "." {
			below += len(found)
		}
		out = append(out, found...)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(out) < ownSourcesAtLeast || below == 0 {
		t.Fatalf("%d Go files read, %d of them below internal/app: the scan no longer sees the packages", len(out), below)
	}
	return out
}

// ownSourcesAtLeast is a count internal/app and the packages below it
// had Go files over, tests aside, when ADR 0069 began (230).
const ownSourcesAtLeast = 200
