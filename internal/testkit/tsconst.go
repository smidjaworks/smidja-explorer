package testkit

import (
	"go/constant"
	"go/token"
	"go/types"
	"regexp"
	"testing"
)

// TSConst is the whole number the source of a TypeScript file of the UI gives the
// exported constant name ("export const MAX_ARGS = 64 << 10;"): what a
// test compares with Go's own limit, so the two cannot drift apart.
func TSConst(t testing.TB, source, name string) int64 {
	t.Helper()
	m := regexp.MustCompile(`(?m)^export const ` + regexp.QuoteMeta(name) + ` = ([^;]+);`).FindStringSubmatch(source)
	if m == nil {
		t.Fatalf("no exported constant %s", name)
	}
	v, err := types.Eval(token.NewFileSet(), nil, token.NoPos, m[1])
	if err != nil {
		t.Fatalf("%s = %s: %v", name, m[1], err)
	}
	n, exact := constant.Int64Val(constant.ToInt(v.Value))
	if !exact {
		t.Fatalf("%s = %s is no whole number", name, m[1])
	}
	return n
}
