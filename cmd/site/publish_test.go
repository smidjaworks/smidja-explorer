package main

import (
	"os"
	"path/filepath"
	"testing"
)

func mustGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := git(dir, nil, args...)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// The tree goes to the remote's gh-pages byte for byte, the next over it, the same again not at all, and the
// checkout stays as it was.
func TestPushTree(t *testing.T) {
	remote, repo, out := t.TempDir(), t.TempDir(), t.TempDir()
	mustGit(t, remote, "init", "--quiet", "--bare")
	mustGit(t, repo, "init", "--quiet")
	for _, kv := range [][2]string{{"user.name", "test"}, {"user.email", "test@example.com"}, {"core.autocrlf", "true"}, {"core.hooksPath", t.TempDir()}} {
		mustGit(t, repo, "config", kv[0], kv[1])
	}
	mustGit(t, repo, "commit", "--quiet", "--allow-empty", "-m", "source")

	push := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(out, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		last, err := lastPublish(repo, remote)
		if err != nil {
			t.Fatal(err)
		}
		if err := keepDomain(repo, out, last); err != nil {
			t.Fatal(err)
		}
		tree, err := writeTree(repo, out, filepath.Join(t.TempDir(), "index"))
		if err != nil {
			t.Fatal(err)
		}
		if err := pushTree(repo, remote, tree, last); err != nil {
			t.Fatal(err)
		}
	}
	count := func() string { return mustGit(t, remote, "rev-list", "--count", pagesBranch) }

	push("index.html", "one\r\n")
	push("index.html", "one\r\n")
	push("CNAME", "example.org\n")
	if err := os.Remove(filepath.Join(out, "CNAME")); err != nil {
		t.Fatal(err)
	}
	if n := count(); n != "2" {
		t.Errorf("the same site twice, then a domain: %s commits, want 2", n)
	}
	if err := os.Remove(filepath.Join(out, "index.html")); err != nil {
		t.Fatal(err)
	}
	push("other.html", "two\r\n")
	if n := count(); n != "3" {
		t.Errorf("a changed site: %s commits, want 3", n)
	}
	if got := mustGit(t, remote, "ls-tree", "--name-only", pagesBranch); got != "CNAME\nother.html" {
		t.Errorf("published %q, want the domain kept and other.html", got)
	}
	if got := mustGit(t, remote, "cat-file", "-s", pagesBranch+":other.html"); got != "5" {
		t.Errorf("other.html is %s bytes, want 5: its line ending was changed", got)
	}
	if got := mustGit(t, repo, "status", "--porcelain"); got != "" {
		t.Errorf("the checkout changed: %s", got)
	}
}
