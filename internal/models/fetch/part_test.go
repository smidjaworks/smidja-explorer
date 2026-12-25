package fetch

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"
)

func TestAPartIsOpenedAgainWhereItStopped(t *testing.T) {
	path := filepath.Join(t.TempDir(), "model.onnx")
	p, size, err := openPart(path)
	if err != nil || size != 0 {
		t.Fatalf("a new part: %d bytes, %v", size, err)
	}
	if _, err := io.WriteString(p.File(), "abc"); err != nil {
		t.Fatal(err)
	}
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
	p, size, err = openPart(path)
	if err != nil || size != 3 {
		t.Fatalf("the part again: %d bytes, %v", size, err)
	}
	if _, err := io.WriteString(p.File(), "def"); err != nil {
		t.Fatal(err)
	}
	if err := p.Finish(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "abcdef" {
		t.Errorf("the whole file: %q, %v", got, err)
	}
	if _, _, err := openPart(path); !errors.Is(err, errPartExists) {
		t.Errorf("a part of a whole file: %v", err)
	}
}

func TestAnAbandonedPartIsGone(t *testing.T) {
	path := filepath.Join(t.TempDir(), "model.onnx")
	p, _, err := openPart(path)
	if err != nil {
		t.Fatal(err)
	}
	p.Abandon()
	if _, err := os.Stat(path + ".part"); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the part is still there: %v", err)
	}
}

// errHeld is a rename refused as another program holds the file.
var errHeld = errors.New("the file is held")

// held fails the first n renames of the part and counts them all.
func held(p *PartFile, n int) *int {
	tries := 0
	p.rename = func(from, to string) error {
		if tries++; tries <= n {
			return errHeld
		}
		return os.Rename(from, to)
	}
	return &tries
}

// A whole and checked download that cannot be given its name keeps its
// part, and the next try only names it, asking the server for nothing.
func TestADownloadThatCannotBeNamedKeepsItsPart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "model.onnx")
	if err := os.WriteFile(PartName(path), []byte("abcdef"), 0o644); err != nil {
		t.Fatal(err)
	}
	f := File{Name: "model.onnx", URL: "http://no-server.test/", Size: 6, SHA256: sha([]byte("abcdef"))}
	d := &Fetcher{Sent: func(_, _, _ string, _ Outcome) { t.Error("the server was asked") }}
	synctest.Test(t, func(t *testing.T) {
		p, err := d.FetchPart(t.Context(), f, path)
		if err != nil {
			t.Fatal(err)
		}
		tries := held(p, renameTries)
		if err := p.Finish(t.Context()); !errors.Is(err, errHeld) || *tries != renameTries {
			t.Errorf("held: %v after %d tries", err, *tries)
		}
	})
	if PartSize(path) != 6 {
		t.Fatalf("the part has %d bytes", PartSize(path))
	}
	if err := d.Fetch(context.Background(), f, path); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "abcdef" {
		t.Errorf("the file: %q, %v", got, err)
	}
}

// A file held for a moment gets its name once it is let go; the wait ends
// with its context, and the part stays.
func TestTheNameIsTriedAgainUntilTheContextEnds(t *testing.T) {
	dir := t.TempDir()
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		p, _, err := openPart(filepath.Join(dir, "let go"))
		if err != nil {
			t.Fatal(err)
		}
		held(p, 2)
		if err := p.Finish(t.Context()); err != nil || time.Since(start) != 2*renamePause {
			t.Errorf("let go: %v after %v", err, time.Since(start))
		}
		p, _, err = openPart(filepath.Join(dir, "stopped"))
		if err != nil {
			t.Fatal(err)
		}
		tries := held(p, renameTries)
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if err := p.Finish(ctx); !errors.Is(err, context.Canceled) || *tries != 1 {
			t.Errorf("stopped: %v after %d tries", err, *tries)
		}
	})
	if _, err := os.Stat(PartName(filepath.Join(dir, "stopped"))); err != nil {
		t.Errorf("the part: %v", err)
	}
}
