package app

import (
	"context"
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/app/feature/lookalikes"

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
	t.Parallel()
	d := newDupLib(t)
	ctx := tctx
	must(t, d.lib.SetNote(int64(d.id["refused.png"]), "the one with notes"))
	counter := &filesCounter{Library: d.core.Lib}
	d.core.Lib = counter
	skip, err := d.core.Duplicates.Copies(ctx)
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

// Board 64, round C: the copies of one picture in a look-alike group are
// stored with it, so its count is in files, and when the group is opened
// the copy Duplicates suggests keeping names the others under its tile.
func TestTheCopiesOfAPictureAreKeptUnderTheCopyShown(t *testing.T) {
	t.Parallel()
	l := newLookalikeLib(t)
	ctx := tctx
	root := apptest.IDsIn(t, l.Lib, l.Root)
	inside, outside := root[0], root[8] // the second is larger: Duplicates keeps it
	same := c.ProbeInfo{Width: 2, Height: 2, MD5: "0123456789abcdef0123456789abcdef", Format: "png", PHash: nearA}
	must(t, l.core.Lib.SetProbe(ctx, inside, same))
	same.MD5 = "fedcba9876543210fedcba9876543210" // near copies: the sizes differ
	must(t, l.core.Lib.SetProbe(ctx, outside, same))
	got, err := l.core.Vectors.GetVectors(ctx, "m", []c.FileID{inside})
	must(t, err)
	l.Put(t, outside, got[inside][0].Vec) // a copy looks the same to the model

	must(t, l.core.Lookalikes.Refresh(ctx))
	svc := lookalikes.NewLookalikeService(l.core.Lookalikes)
	page := groupsOf(t, svc)
	if page.Total != 3 || page.Files != 13 {
		t.Fatalf("groups %d, files %d; want 3 groups of 13 files, both copies counted", page.Total, page.Files)
	}
	var group api.LookalikeGroup
	for _, g := range page.Groups {
		if g.Size == 5 {
			group = g
		}
	}
	members, err := svc.LookalikeGroupFiles(group.ID)
	must(t, err)
	marks := map[c.FileID]api.LookalikeMember{}
	for _, m := range members {
		marks[c.FileID(m.File.ID)] = m
	}
	skip, err := l.core.Duplicates.Copies(ctx)
	must(t, err)
	if !skip(inside) || !slices.Contains(memberIDs(members), inside) {
		t.Errorf("the copy left out of the points is not stored with the group: %v", memberIDs(members))
	}
	if m := marks[outside]; !slices.Equal(m.Copies, []int64{int64(inside)}) || m.CopyOf != 0 {
		t.Errorf("the copy shown: copies %v, copy of %d; want the other copy under it", m.Copies, m.CopyOf)
	}
	if m := marks[inside]; m.CopyOf != int64(outside) || len(m.Copies) != 0 {
		t.Errorf("the copy under it: copy of %d, copies %v", m.CopyOf, m.Copies)
	}
	if m := marks[root[1]]; m.CopyOf != 0 || len(m.Copies) != 0 || m.Copies == nil {
		t.Errorf("a file with no copy: %+v", m)
	}
}
