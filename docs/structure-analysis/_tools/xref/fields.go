package main

import (
	"fmt"
	"go/types"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

// fieldReport lists every field of the named struct with its type and its users by cluster.
func fieldReport(pkg *packages.Package, typeName string, rules []clusterRule) {
	obj := pkg.Types.Scope().Lookup(typeName)
	st := obj.Type().Underlying().(*types.Struct)
	users := map[*types.Var]map[string]map[string]int{}
	tusers := map[*types.Var]map[string]map[string]int{}
	idx := map[*types.Var]int{}
	for i := 0; i < st.NumFields(); i++ {
		idx[st.Field(i)] = i
		users[st.Field(i)] = map[string]map[string]int{}
		tusers[st.Field(i)] = map[string]map[string]int{}
	}
	for id, o := range pkg.TypesInfo.Uses {
		v, ok := o.(*types.Var)
		if !ok {
			continue
		}
		if _, ok := idx[v]; !ok {
			continue
		}
		f := filepath.Base(pkg.Fset.Position(id.Pos()).Filename)
		m := users[v]
		if strings.HasSuffix(f, "_test.go") {
			m = tusers[v]
		}
		cl := clusterOf(rules, f)
		if m[cl] == nil {
			m[cl] = map[string]int{}
		}
		m[cl][f]++
	}
	// implicit uses via promoted selections (embedded) are rare on Core; ignore.
	vars := make([]*types.Var, 0, len(idx))
	for v := range idx {
		vars = append(vars, v)
	}
	sort.Slice(vars, func(i, j int) bool { return idx[vars[i]] < idx[vars[j]] })
	q := func(p *types.Package) string { if p == pkg.Types { return "" }; return p.Name() }
	for _, v := range vars {
		fmt.Printf("%-18s %-28s prod %d: %s\n", v.Name(), types.TypeString(v.Type(), q), len(users[v]), fmtCl(users[v]))
		fmt.Printf("%-18s %-28s test %d: %s\n", "", "", len(tusers[v]), fmtCl(tusers[v]))
	}
}
