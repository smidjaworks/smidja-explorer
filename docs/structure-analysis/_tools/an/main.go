// Command an reads edges.tsv, groups.tsv, overrides.tsv and prints, for a
// group, what it uses of other groups and what other groups use of it.
package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
)

type edge struct{ user, decl, key, kind, ukey string }

var fileGroup = map[string]string{}

type ov struct{ file, key, group string }

var ovs []ov

func groupOfDecl(e edge) string {
	for _, o := range ovs {
		if o.file != e.decl {
			continue
		}
		if strings.HasSuffix(o.key, ".") && strings.HasPrefix(e.key, o.key) || o.key == e.key {
			return o.group
		}
	}
	if g, ok := fileGroup[e.decl]; ok {
		return g
	}
	if strings.HasSuffix(e.decl, "_test.go") {
		return "test"
	}
	return "?" + e.decl
}

func groupOfUser(e edge) string {
	f := e.user
	if e.ukey == "NewCore" || strings.HasPrefix(e.ukey, "Core.Use") || (f == "core.go" && e.ukey == "Core") {
		return "assembly"
	}
	for _, o := range ovs {
		if o.file == f && (o.key == e.ukey || strings.HasSuffix(o.key, ".") && strings.HasPrefix(e.ukey, o.key)) {
			return o.group
		}
	}
	if g, ok := fileGroup[f]; ok {
		return g
	}
	if strings.HasSuffix(f, "_test.go") {
		return "test"
	}
	return "?" + f
}

func lines(p string) [][]string {
	b, err := os.ReadFile(p)
	if err != nil {
		panic(err)
	}
	var out [][]string
	sc := bufio.NewScanner(strings.NewReader(string(b)))
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		if t := sc.Text(); t != "" && !strings.HasPrefix(t, "#") {
			out = append(out, strings.Split(t, "\t"))
		}
	}
	return out
}

func category(g string) string {
	switch {
	case g == "leaf" || g == "job" || g == "scans" || g == "counts" || g == "base":
		return "below"
	case strings.HasPrefix(g, "F"):
		return "feature"
	default:
		return "stays"
	}
}

func main() {
	edgesFile, target := os.Args[1], os.Args[2]
	for _, l := range lines("groups.tsv") {
		fileGroup[l[0]] = l[1]
	}
	for _, l := range lines("overrides.tsv") {
		ovs = append(ovs, ov{l[0], l[1], l[2]})
	}
	var es []edge
	for _, l := range lines(edgesFile) {
		if l[2] == "Core" {
			continue
		}
		es = append(es, edge{l[0], l[1], l[2], l[3], l[5]})
	}
	if target == "matrix" {
		matrix(es)
		return
	}
	if strings.HasPrefix(target, "testfiles:") {
		testFiles(es, strings.TrimPrefix(target, "testfiles:"))
		return
	}
	if strings.HasPrefix(target, "tests:") {
		testReport(es, strings.TrimPrefix(target, "tests:"))
		return
	}
	if target == "corefields" {
		coreFields(es)
		return
	}
	report(es, target)
}

func report(es []edge, target string) {
	out := map[string]map[string][]string{} // group -> key -> users
	in := map[string]map[string][]string{}
	for _, e := range es {
		ug, dg := groupOfUser(e), groupOfDecl(e)
		if ug == dg {
			continue
		}
		if ug == target {
			add(out, dg, e.key, e.user)
		} else if dg == target {
			add(in, ug, e.key, e.user)
		}
	}
	fmt.Printf("### %s\n\nOUT (names it uses of others):\n", target)
	dump(out, true)
	fmt.Printf("\nIN (names of it others use):\n")
	dump(in, false)
}

func add(m map[string]map[string][]string, g, k, u string) {
	if m[g] == nil {
		m[g] = map[string][]string{}
	}
	for _, x := range m[g][k] {
		if x == u {
			return
		}
	}
	m[g][k] = append(m[g][k], u)
}

func dump(m map[string]map[string][]string, coreFieldsApart bool) {
	var gs []string
	for g := range m {
		gs = append(gs, g)
	}
	sort.Slice(gs, func(i, j int) bool {
		ci, cj := category(gs[i]), category(gs[j])
		if ci != cj {
			return ci < cj
		}
		return gs[i] < gs[j]
	})
	for _, g := range gs {
		var ks []string
		for k := range m[g] {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		fmt.Printf("  [%s] %s (%d):", category(g), g, len(ks))
		if category(g) == "below" && len(ks) > 0 {
			// compact
			fmt.Printf(" %s\n", strings.Join(ks, ", "))
			continue
		}
		fmt.Println()
		for _, k := range ks {
			fmt.Printf("      %s  <- %s\n", k, strings.Join(m[g][k], ","))
		}
	}
}

// coreFields: for each Core field, the groups that use it.
func coreFields(es []edge) {
	m := map[string]map[string]bool{}
	for _, e := range es {
		if !strings.HasPrefix(e.key, "Core.") || e.kind != "field" {
			continue
		}
		ug := groupOfUser(e)
		if m[e.key] == nil {
			m[e.key] = map[string]bool{}
		}
		m[e.key][ug] = true
	}
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	for _, k := range ks {
		var gs []string
		for g := range m[k] {
			gs = append(gs, g)
		}
		sort.Strings(gs)
		fmt.Printf("%s\t%d\t%s\n", k, len(gs), strings.Join(gs, " "))
	}
}

// matrix: feature -> feature (and stays) counts of distinct names.
func matrix(es []edge) {
	m := map[string]map[string]map[string]bool{}
	for _, e := range es {
		ug, dg := groupOfUser(e), groupOfDecl(e)
		if ug == dg || category(dg) == "below" || ug == "test" {
			continue
		}
		if m[ug] == nil {
			m[ug] = map[string]map[string]bool{}
		}
		if m[ug][dg] == nil {
			m[ug][dg] = map[string]bool{}
		}
		m[ug][dg][e.key] = true
	}
	var us []string
	for u := range m {
		us = append(us, u)
	}
	sort.Strings(us)
	for _, u := range us {
		var parts []string
		var ds []string
		for d := range m[u] {
			ds = append(ds, d)
		}
		sort.Strings(ds)
		for _, d := range ds {
			parts = append(parts, fmt.Sprintf("%s:%d", d, len(m[u][d])))
		}
		fmt.Printf("%s -> %s\n", u, strings.Join(parts, " "))
	}
}
