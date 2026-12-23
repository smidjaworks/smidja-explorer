package main

import (
	"archive/tar"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"reflib/internal/testkit"
)

func write(t *testing.T, path, text string) {
	t.Helper()
	testkit.Must(t, os.MkdirAll(filepath.Dir(path), 0o755))
	testkit.Must(t, os.WriteFile(path, []byte(text), 0o600))
}

func TestTheMarkedTestsAreFoundByTheirCall(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	testkit.Must(t, os.Mkdir(filepath.Join(root, "cmd"), 0o755))
	write(t, filepath.Join(root, "internal", "a", "a_test.go"), `package a
func TestOne(t *testing.T) { testkit.Windows(t) }
func TestTwo(t *testing.T) { t.Parallel() }
func TestThree(t *testing.T) { t.Run("x", func(t *testing.T) { testkit.Windows(t) }) }
`)
	write(t, filepath.Join(root, "internal", "b", "b_test.go"), "package b\nfunc TestOne(t *testing.T) { testkit.Windows(t) }\n")
	marked, err := markedTests(root)
	testkit.Must(t, err)
	if len(marked) != 2 || !slices.Equal(marked["./internal/a"], []string{"TestOne", "TestThree"}) {
		t.Errorf("marked: %v", marked)
	}
	if got := namesPattern(marked); got != "^(TestOne|TestThree)$" {
		t.Errorf("the pattern: %s", got)
	}
}

// A helper's call would mark tests nobody could name, and they would run nowhere.
func TestAMarkInAHelperIsRefused(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "a_test.go")
	write(t, path, "package a\nfunc rig(t *testing.T) { testkit.Windows(t) }\n")
	if names, err := markedIn(path); err == nil || !strings.Contains(err.Error(), "outside a test") {
		t.Errorf("a call in a helper: %v, %v", names, err)
	}
}

// The tree goes with the times of its files, which go test's kept results are told by, and in whole records, or
// tar would wait for the rest.
func TestTheTreeIsSentWithItsTimesInWholeRecords(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", root).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	write(t, filepath.Join(root, ".gitignore"), "ignored.txt\n")
	write(t, filepath.Join(root, "ignored.txt"), "no")
	write(t, filepath.Join(root, "sub", "new.txt"), "yes")
	when := time.Date(2026, 3, 4, 5, 6, 7, 123456700, time.UTC)
	testkit.Must(t, os.Chtimes(filepath.Join(root, "sub", "new.txt"), when, when))
	var out bytes.Buffer
	testkit.Must(t, writeTree(testkit.Ctx, &out, root))
	if out.Len()%tarRecord != 0 {
		t.Errorf("%d bytes are not whole records", out.Len())
	}
	times := map[string]time.Time{}
	for r := tar.NewReader(&out); ; {
		h, err := r.Next()
		if err != nil {
			break
		}
		times[h.Name] = h.ModTime
	}
	if len(times) != 2 || !times["sub/new.txt"].Equal(when) {
		t.Errorf("sent %v, want .gitignore and sub/new.txt of %v", times, when)
	}
}

func TestTheImageIsNamedAfterWhatItIsMadeOf(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	for _, f := range imageFiles {
		write(t, filepath.Join(root, filepath.FromSlash(f.from)), "one\r\n")
	}
	_, first, err := recipeOf(root)
	testkit.Must(t, err)
	write(t, filepath.Join(root, "go.sum"), "one\n")
	if _, same, _ := recipeOf(root); same != first {
		t.Errorf("another line ending makes another image: %s, %s", first, same)
	}
	write(t, filepath.Join(root, "go.sum"), "two\n")
	if _, other, _ := recipeOf(root); other == first {
		t.Error("another go.sum kept the image")
	}
}
