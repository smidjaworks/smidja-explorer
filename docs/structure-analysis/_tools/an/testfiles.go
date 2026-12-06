package main

import (
	"fmt"
	"sort"
	"strings"
)

// testFiles: per test file of a group, the groups that keep it from moving
// (other than below, apptest and base's test helpers).
func testFiles(es []edge, target string) {
	tg := map[string]string{}
	for _, l := range lines("testgroups.tsv") {
		tg[l[0]] = l[1]
	}
	block := map[string]map[string]bool{}
	for _, e := range es {
		if tg[e.user] != target {
			continue
		}
		if block[e.user] == nil {
			block[e.user] = map[string]bool{}
		}
		var dg string
		if strings.HasSuffix(e.decl, "_test.go") {
			g := tg[e.decl]
			if g == target || apptest[e.key] || strings.HasPrefix(e.key, "events.") || category(g) == "below" {
				continue
			}
			dg = "T:" + g
		} else {
			dg = groupOfDecl(e)
			if dg == target || category(dg) == "below" {
				continue
			}
		}
		block[e.user][dg] = true
	}
	var fs []string
	for f := range block {
		fs = append(fs, f)
	}
	sort.Strings(fs)
	free, held := 0, 0
	for _, f := range fs {
		var gs []string
		for g := range block[f] {
			gs = append(gs, g)
		}
		sort.Strings(gs)
		if len(gs) == 0 {
			free++
		} else {
			held++
		}
		fmt.Printf("  %s: %s\n", f, strings.Join(gs, " "))
	}
	fmt.Printf("  => %d move cleanly, %d reach across\n", free, held)
}
