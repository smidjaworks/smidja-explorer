package main

import (
	"bufio"
	"fmt"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

type clusterRule struct {
	re   *regexp.Regexp
	name string
}

func readClusters(path string) []clusterRule {
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	var out []clusterRule
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		l := strings.TrimSpace(sc.Text())
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		parts := strings.Fields(l)
		out = append(out, clusterRule{regexp.MustCompile(parts[0]), parts[1]})
	}
	return out
}

func clusterOf(rules []clusterRule, file string) string {
	base := strings.TrimSuffix(file, "_test.go")
	if base != file {
		base += ".go"
	}
	for _, r := range rules {
		if r.re.MatchString(base) {
			return r.name
		}
	}
	return "?"
}

func declName(d *decl) string {
	if d.recv != "" {
		return d.recv + "." + d.name
	}
	return d.name
}

// helperReport: for each decl matched by hs, its users by cluster and its dependencies.
func helperReport(pkg *packages.Package, decls []*decl, find func(token.Pos) *decl, hs spec, rules []clusterRule) {
	fset := pkg.Fset
	info := pkg.TypesInfo
	isHelper := map[*decl]bool{}
	var hl []*decl
	for _, d := range decls {
		if hs.isMoved(d) {
			isHelper[d] = true
			hl = append(hl, d)
		}
	}
	type acc struct {
		prod map[string]map[string]int // cluster -> file -> n
		test map[string]map[string]int
		deps map[string]string // name -> file
	}
	accs := map[*decl]*acc{}
	for _, d := range hl {
		accs[d] = &acc{map[string]map[string]int{}, map[string]map[string]int{}, map[string]string{}}
	}
	add := func(m map[string]map[string]int, cl, f string) {
		if m[cl] == nil {
			m[cl] = map[string]int{}
		}
		m[cl][f]++
	}
	for id, o := range info.Uses {
		if o == nil || o.Pkg() != pkg.Types {
			continue
		}
		switch x := o.(type) {
		case *types.Func:
			o = x.Origin()
		case *types.Var:
			o = x.Origin()
		}
		od := find(o.Pos())
		ud := find(id.Pos())
		if od == nil || ud == nil || od == ud {
			continue
		}
		uf := filepath.Base(fset.Position(id.Pos()).Filename)
		if isHelper[od] && !isHelper[ud] || isHelper[od] && isHelper[ud] {
			a := accs[od]
			cl := clusterOf(rules, uf)
			if strings.HasSuffix(uf, "_test.go") {
				add(a.test, cl, uf)
			} else {
				add(a.prod, cl, uf)
			}
		}
		if isHelper[ud] {
			if o.Parent() != nil && o.Parent() != pkg.Types.Scope() && kindOf(o) != "field" && kindOf(o) != "method" {
				continue
			}
			name := qual(o)
			if kindOf(o) == "field" {
				name = od.name + "." + o.Name()
			}
			accs[ud].deps[name] = od.file
		}
	}
	for _, d := range hl {
		a := accs[d]
		fmt.Printf("### %s [%s] %d lines\n", declName(d), d.file, d.lines)
		fmt.Printf("  prod clusters (%d): %s\n", len(a.prod), fmtCl(a.prod))
		fmt.Printf("  test clusters (%d): %s\n", len(a.test), fmtCl(a.test))
		dk := make([]string, 0, len(a.deps))
		for k := range a.deps {
			dk = append(dk, k)
		}
		sort.Strings(dk)
		parts := []string{}
		for _, k := range dk {
			parts = append(parts, fmt.Sprintf("%s{%s:%s}", k, a.deps[k], clusterOf(rules, a.deps[k])))
		}
		fmt.Printf("  deps: %s\n", strings.Join(parts, " "))
	}
}

func fmtCl(m map[string]map[string]int) string {
	cls := make([]string, 0, len(m))
	for k := range m {
		cls = append(cls, k)
	}
	sort.Strings(cls)
	out := []string{}
	for _, c := range cls {
		fs := make([]string, 0, len(m[c]))
		n := 0
		for f, k := range m[c] {
			fs = append(fs, f)
			n += k
		}
		sort.Strings(fs)
		out = append(out, fmt.Sprintf("%s=%d(%s)", c, n, strings.Join(fs, ",")))
	}
	return strings.Join(out, " ")
}
