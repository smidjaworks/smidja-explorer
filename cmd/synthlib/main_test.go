package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestPlanIsTheSameForTheSameSeed(t *testing.T) {
	a, b := Plan(2000, 7), Plan(2000, 7)
	if len(a) != 2000 {
		t.Fatalf("planned %d files", len(a))
	}
	seen := map[string]bool{}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("file %d differs: %+v and %+v", i, a[i], b[i])
		}
		if seen[a[i].Path] {
			t.Fatalf("two files at %s", a[i].Path)
		}
		seen[a[i].Path] = true
	}
	if c := Plan(2000, 8); c[0] == a[0] && c[1] == a[1] {
		t.Error("another seed planned the same files")
	}
}

func TestSomeFoldersHoldMany(t *testing.T) {
	per := map[string]int{}
	for _, f := range Plan(150_000, 1) {
		per[filepath.Dir(f.Path)]++
	}
	most := 0
	for _, n := range per {
		most = max(most, n)
	}
	if len(per) < 200 || most < 2000 {
		t.Errorf("%d folders, the largest with %d files", len(per), most)
	}
}

func TestWriteIsResumableAndRepeatable(t *testing.T) {
	dir := t.TempDir()
	if err := run(context.Background(), []string{"-out", dir, "-n", "40", "-seed", "3"}); err != nil {
		t.Fatal(err)
	}
	files := Plan(40, 3)
	first, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(files[5].Path)))
	if err != nil {
		t.Fatal(err)
	}
	again, err := files[5].Bytes()
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(again) {
		t.Error("the same file drew other bytes")
	}
	st, err := write(context.Background(), dir, files, 2)
	if err != nil || st.skipped.Load() != 40 || st.written.Load() != 0 {
		t.Errorf("a second run wrote %d, skipped %d: %v", st.written.Load(), st.skipped.Load(), err)
	}
}
