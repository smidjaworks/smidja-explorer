package anyos

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// plainMarks reads what every system keeps.
type plainMarks struct{}

func (plainMarks) Created(info fs.FileInfo) time.Time { return info.ModTime() }
func (plainMarks) Hidden(fs.FileInfo) bool            { return false }
func (plainMarks) ReadOnly(fs.FileInfo) bool          { return false }
func (plainMarks) MarkHidden(string) error            { return ErrNotImplemented }

var onDisk = Disk{Marks: plainMarks{}}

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

// A quit while a large folder is read stops the listing between chunks: one
// entry more than a chunk is folder enough.
func TestListStopsBetweenChunksWhenCancelled(t *testing.T) {
	dir := t.TempDir()
	for i := range listChunk + 1 {
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("f%04d", i)), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := onDisk.List(&quitAfter{Context: context.Background(), n: 1}, dir)
	if !errors.Is(err, context.Canceled) || entries != nil {
		t.Errorf("list: %d entries, %v; want none and context.Canceled", len(entries), err)
	}
	all, err := onDisk.List(context.Background(), dir)
	if err != nil || len(all) != listChunk+1 {
		t.Errorf("list: %d entries, %v; want %d", len(all), err, listChunk+1)
	}
}

func TestDescendantsFollowTheTreeOnce(t *testing.T) {
	children := map[int][]int{1: {2, 3}, 2: {4}, 4: {1}, 9: {10}}
	got := Descendants(1, children)
	if len(got) != 3 || got[0] != 2 || got[1] != 3 || got[2] != 4 {
		t.Errorf("Descendants of 1: %v, want [2 3 4]", got)
	}
}
