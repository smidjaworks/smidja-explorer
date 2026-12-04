package platform

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/platform/filestest"
)

// The real implementation in a temporary folder, the recycle bin left alone
// (trash_windows_test.go tries it on its own files).
func TestFilesOnDiskPassTheSuite(t *testing.T) {
	filestest.Run(t, func(t *testing.T) filestest.Subject {
		return filestest.Subject{Files: NewFiles(), Dir: t.TempDir(), Link: linkForTest}
	})
}

func TestFakeFilesPassTheSuite(t *testing.T) {
	filestest.Run(t, func(t *testing.T) filestest.Subject {
		f := NewFakeFiles()
		root := filepath.Join(t.TempDir(), "fake") // only its name: nothing is written there
		f.AddRoot(root)
		return filestest.Subject{
			Files: f, Dir: root, Bin: true,
			Link: func(_ *testing.T, link, target string) { f.AddLink(link, target) },
		}
	})
}

// quitAfter is a context that ends after its first n looks at Err.
type quitAfter struct {
	context.Context
	n int
}

func (q *quitAfter) Err() error {
	if q.n <= 0 {
		return context.Canceled
	}
	q.n--
	return nil
}

// A quit while a large folder is read stops the listing between chunks.
func TestListStopsBetweenChunksWhenCancelled(t *testing.T) {
	dir := t.TempDir()
	for i := range 3 * listChunk {
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("f%04d", i)), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := NewFiles().List(&quitAfter{Context: context.Background(), n: 1}, dir)
	if !errors.Is(err, context.Canceled) || entries != nil {
		t.Errorf("list: %d entries, %v; want none and context.Canceled", len(entries), err)
	}
	all, err := NewFiles().List(context.Background(), dir)
	if err != nil || len(all) != 3*listChunk {
		t.Errorf("list: %d entries, %v; want %d", len(all), err, 3*listChunk)
	}
}
