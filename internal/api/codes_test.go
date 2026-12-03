package api

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"strings"
	"testing"
)

// An error without a reason is said by its code: error.<code> in en.ts
// (errorText in frontend/src/i18n/index.ts). A code without one would show
// Go's English sentence (ADR 0030).
func TestEveryCodeHasUIText(t *testing.T) {
	b, err := os.ReadFile("../../frontend/src/i18n/en.ts")
	if err != nil {
		t.Fatal(err)
	}
	en := string(b)
	codes := codeValues(t)
	if len(codes) == 0 {
		t.Fatal("no API* code constants found in doc.go")
	}
	for name, code := range codes {
		if !strings.Contains(en, strconv.Quote("error."+code)+":") {
			t.Errorf("%s: en.ts has no %q", name, "error."+code)
		}
	}
}

// codeValues are the string constants of doc.go named API*: the codes.
func codeValues(t *testing.T) map[string]string {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "doc.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	ast.Inspect(f, func(n ast.Node) bool {
		spec, ok := n.(*ast.ValueSpec)
		if !ok {
			return true
		}
		for i, id := range spec.Names {
			if !strings.HasPrefix(id.Name, "API") || i >= len(spec.Values) {
				continue
			}
			if lit, ok := spec.Values[i].(*ast.BasicLit); ok && lit.Kind == token.STRING {
				out[id.Name], _ = strconv.Unquote(lit.Value)
			}
		}
		return true
	})
	return out
}
