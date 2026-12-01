package app

import (
	"context"
	"testing"

	c "reflib/internal/contracts"
)

// filesCounter counts the reads of file rows.
type filesCounter struct {
	c.Library
	reads int
}

func (f *filesCounter) Files(ctx context.Context, ids []c.FileID) ([]c.File, error) {
	f.reads++
	return f.Library.Files(ctx, ids)
}

// A duplicates group counts as its kept copy in the look-alikes: the other
// copies are left out, read in one go for every group, not a read a group.
func TestLookalikesLeaveOutTheCopiesNotKept(t *testing.T) {
	d := newDupLib(t)
	ctx := context.Background()
	must(t, d.lib.SetNote(int64(d.id["refused.png"]), "the one with notes"))
	counter := &filesCounter{Library: d.core.Lib}
	d.core.Lib = counter
	skip, err := d.core.duplicateCopies(ctx)
	must(t, err)
	if counter.reads != 1 {
		t.Errorf("the files of 2 groups were read in %d reads, want 1", counter.reads)
	}
	for name, left := range map[string]bool{
		"keep.png": true, "copy.png": true, "changed.png": true, "refused.png": false,
		"near-a.jpg": true, "near-b.jpg": false, "alone.png": false,
	} {
		if skip(d.id[name]) != left {
			t.Errorf("%s left out: %v, want %v", name, skip(d.id[name]), left)
		}
	}
}
