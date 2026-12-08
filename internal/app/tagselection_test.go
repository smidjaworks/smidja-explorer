package app

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"reflib/internal/api"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// TestFiveHundredFilesTaggedInOneSelection is the "done when" of phase 1c:
// 500 files tagged by hand in one selection are found again by that tag,
// and keep it after their folder is renamed in the app; no other file
// gains it. The library is the SQLite file the app opens.
func TestFiveHundredFilesTaggedInOneSelection(t *testing.T) {
	t.Parallel()
	r := newOpsRig(t)
	ctx := tctx
	for i := range 500 {
		write(t, r.path(fmt.Sprintf("A/set/pic-%03d.png", i)))
	}
	for i := range 50 {
		write(t, r.path(fmt.Sprintf("A/other/pic-%03d.png", i)))
	}
	if _, err := r.core.Scan.ScanTree(ctx, r.path("A"), nil); err != nil {
		t.Fatal(err)
	}
	set := r.dir(t, "A/set")
	res, err := r.lib.Query(ctx, api.Filter{Dirs: []int64{set}})
	if err != nil || len(res.IDs) != 500 {
		t.Fatalf("the selection: %d files, %v", len(res.IDs), err)
	}
	selection := slices.Sorted(slices.Values(res.IDs))
	tags := NewTagService(r.core)

	var tag api.Tag
	timed(t, "tagging 500 files", func() { tag, err = tags.AddNew(selection, "pose study") })
	if err != nil || tag.Count != 500 {
		t.Fatalf("the new tag: %+v, %v", tag, err)
	}
	tagged := func(when string) {
		t.Helper()
		got, err := r.lib.Query(ctx, api.Filter{AllTags: []int64{tag.ID}})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(slices.Sorted(slices.Values(got.IDs)), selection) {
			t.Errorf("%s the tag finds %d files, want the 500 tagged", when, len(got.IDs))
		}
	}
	timed(t, "finding them by the tag", func() { tagged("after tagging") })

	var node api.DirNode
	timed(t, "renaming their folder", func() { node, err = r.ops.RenameDir(set, "Poses") })
	if err != nil || node.Path != r.path("A/Poses") {
		t.Fatalf("the rename: %+v, %v", node, err)
	}
	tagged("after the folder was renamed")
	if got, err := r.lib.Query(ctx, api.Filter{Dirs: []int64{node.ID}, AllTags: []int64{tag.ID}}); err != nil || len(got.IDs) != 500 {
		t.Errorf("in the renamed folder the tag finds %d files, %v", len(got.IDs), err)
	}
	paths, err := r.core.Paths(ctx, conv.Typed[c.FileID](selection), nil)
	if err != nil || len(paths) != 500 {
		t.Fatalf("the paths of the tagged files: %d, %v", len(paths), err)
	}
	for _, p := range paths {
		if !strings.HasPrefix(p, r.path("A/Poses")+string(filepath.Separator)) || !exists(p) {
			t.Fatalf("a tagged file is at %s", p)
		}
	}
	rescanFindsNothing(t, r.core, r.root, "the rename of the tagged folder")
	tagged("after a rescan")
}
