package main

import (
	"fmt"
	"sort"
	"strings"
)

var apptest = map[string]bool{"tctx": true, "must": true, "eventually": true, "events": true, "reason": true, "newCore": true, "aRun": true}

// testReport: what the tests of a group use outside it.
func testReport(es []edge, target string) {
	tg := map[string]string{}
	for _, l := range lines("testgroups.tsv") {
		tg[l[0]] = l[1]
	}
	out := map[string]map[string][]string{}
	files := map[string]bool{}
	for _, e := range es {
		if tg[e.user] != target {
			continue
		}
		files[e.user] = true
		var dg string
		if strings.HasSuffix(e.decl, "_test.go") {
			if tg[e.decl] == target {
				continue
			}
			if apptest[e.key] || strings.HasPrefix(e.key, "events.") {
				dg = "apptest"
			} else {
				dg = "testhelper:" + tg[e.decl] + "(" + e.decl + ")"
			}
		} else {
			dg = groupOfDecl(e)
			if dg == target || category(dg) == "below" {
				continue
			}
		}
		add(out, dg, e.key, e.user)
	}
	var fs []string
	for f := range files {
		fs = append(fs, f)
	}
	sort.Strings(fs)
	fmt.Printf("### tests of %s: %s\n", target, strings.Join(fs, " "))
	dump(out, false)
}
