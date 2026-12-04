package filestest

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"path/filepath"
	"testing"

	c "reflib/internal/contracts"
)

// ReplaceOwn writes over a file of the app's own only while it is as the
// app wrote it (ADR 0061 §5.4): a file of other content, or none, is never
// replaced or made, and no part is left.

// sum is the hex MD5 of text.
func sum(text string) string {
	s := md5.Sum([]byte(text))
	return hex.EncodeToString(s[:])
}

// replace writes text over path through ReplaceOwn, with the MD5 of was.
func replace(t *testing.T, s Subject, path, was, text string) error {
	t.Helper()
	n, err := s.Files.ReplaceOwn(ctx, path, sum(was))
	if err != nil {
		return err
	}
	if _, err := io.WriteString(n, text); err != nil {
		n.Abandon()
		t.Fatalf("write %s: %v", path, err)
	}
	return n.Commit()
}

func testReplaceOwnWritesOverTheFileAsWritten(t *testing.T, s Subject) {
	path := filepath.Join(s.Dir, "a.png.reflib.json")
	put(t, s, path, "first")
	if err := replace(t, s, path, "first", "second, longer"); err != nil {
		t.Fatalf("replace: %v", err)
	}
	if got := read(t, s, path); got != "second, longer" {
		t.Errorf("read back %q", got)
	}
	want(t, "the folder after a replace", names(t, s, s.Dir), []string{"a.png.reflib.json"})
}

func testReplaceOwnRefusesAFileChangedSince(t *testing.T, s Subject) {
	path := filepath.Join(s.Dir, "a.png.reflib.json")
	put(t, s, path, "someone else's")
	wantErr(t, "replace a changed file", replace(t, s, path, "first", "second"), c.ErrChangedSince)
	if got := read(t, s, path); got != "someone else's" {
		t.Errorf("the changed file was replaced: %q", got)
	}
	want(t, "the folder after a refused replace", names(t, s, s.Dir), []string{"a.png.reflib.json"})
}

func testReplaceOwnMakesNoFile(t *testing.T, s Subject) {
	path := filepath.Join(s.Dir, "a.png.reflib.json")
	err := replace(t, s, path, "first", "second")
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("replace where nothing is: %v", err)
	}
	if got := names(t, s, s.Dir); len(got) != 0 {
		t.Errorf("the folder after a replace of nothing: %q", got)
	}
}
