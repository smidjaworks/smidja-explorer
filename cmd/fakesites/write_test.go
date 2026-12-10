package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"reflib/internal/sources"
)

const base = "http://host.docker.internal:8790"

func TestPlanIsTheSameForTheSameSeed(t *testing.T) {
	a, b := Plan(40, 7, base), Plan(40, 7, base)
	if !reflect.DeepEqual(a, b) {
		t.Fatal("the same seed planned another folder")
	}
	if reflect.DeepEqual(a.Files, Plan(40, 8, base).Files) {
		t.Error("another seed planned the same folder")
	}
}

func TestPlanMeetsEveryKindAndCount(t *testing.T) {
	e := Plan(40, 1, base)
	kinds, counts := map[string]bool{}, map[int]bool{}
	for _, p := range e.Files {
		counts[len(p.Addresses)] = true
		for _, a := range p.Addresses {
			kinds[a.Kind] = true
		}
	}
	if len(kinds) != len(Kinds) || !counts[0] || !counts[1] || !counts[2] {
		t.Errorf("kinds %v, address counts %v", kinds, counts)
	}
}

// TestExpectedIsConsistent reads the written folder back: every address in
// its sidecar as internal/sources reads it, each verdict its kind's, the
// tag where an address is dead, the totals the sum.
func TestExpectedIsConsistent(t *testing.T) {
	dir := t.TempDir()
	if err := run(context.Background(), []string{"write", "-out", dir, "-n", "40", "-seed", "3", "-base", base + "/"}); err != nil {
		t.Fatal(err)
	}
	e := readExpected(t, dir)
	if e.Seed != 3 || e.Base != base || e.Tag != DeadTag || len(e.Files) != 40 {
		t.Fatalf("expected.json says seed %d, base %q, tag %q, %d files", e.Seed, e.Base, e.Tag, len(e.Files))
	}
	verdicts := map[string]string{}
	for _, k := range Kinds {
		verdicts[k.Name] = k.Verdict
	}
	for _, p := range e.Files {
		checkPicture(t, dir, p, verdicts)
	}
	if got := totals(e.Files); got != e.Totals {
		t.Errorf("totals %+v, the files add up to %+v", e.Totals, got)
	}
}

func checkPicture(t *testing.T, dir string, p Picture, verdicts map[string]string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(dir, p.Name)); err != nil {
		t.Error(err)
	}
	dead := false
	for _, a := range p.Addresses {
		if a.Verdict != verdicts[a.Kind] || !strings.HasPrefix(a.URL, base+"/"+a.Kind+"/") {
			t.Errorf("%s: %+v", p.Name, a)
		}
		text, err := os.ReadFile(filepath.Join(dir, a.Sidecar))
		if err != nil {
			t.Fatal(err)
		}
		format := strings.TrimPrefix(filepath.Ext(a.Sidecar), ".")
		if got := sources.Parse(format, string(text)).PostURL; got != a.URL {
			t.Errorf("%s: the sidecar gives %q, want %q", a.Sidecar, got, a.URL)
		}
		dead = dead || a.Verdict == Dead
	}
	if p.DeadLink != dead {
		t.Errorf("%s: deadLink %v with addresses %+v", p.Name, p.DeadLink, p.Addresses)
	}
}

func TestWriteIsRepeatable(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	for _, dir := range []string{a, b} {
		if err := Write(dir, Plan(12, 5, base)); err != nil {
			t.Fatal(err)
		}
	}
	names, err := os.ReadDir(a)
	if err != nil {
		t.Fatal(err)
	}
	pictures := map[string]bool{}
	for _, n := range names {
		x, _ := os.ReadFile(filepath.Join(a, n.Name()))
		y, _ := os.ReadFile(filepath.Join(b, n.Name()))
		if string(x) != string(y) {
			t.Errorf("%s differs between two runs", n.Name())
		}
		if strings.HasSuffix(n.Name(), ".png") {
			if pictures[string(x)] {
				t.Errorf("%s has the bytes of another picture", n.Name())
			}
			pictures[string(x)] = true
		}
	}
}

func readExpected(t *testing.T, dir string) Expected {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, "expected.json"))
	if err != nil {
		t.Fatal(err)
	}
	var e Expected
	if err := json.Unmarshal(raw, &e); err != nil {
		t.Fatal(err)
	}
	return e
}
