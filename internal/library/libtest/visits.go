package libtest

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// testOnlyAVisitKeepsAFolder: a folder EnsureDir creates counts as visited
// then; EnsureDir on a folder it knows, as every listing does, is no visit;
// VisitDir is.
func testOnlyAVisitKeepsAFolder(t *testing.T, l Store) {
	now := t0
	l.SetClock(func() time.Time { return now })
	_, err := l.EnsureDir(ctx, p("/walked"))
	testkit.Must(t, err)
	opened, err := l.EnsureDir(ctx, p("/opened"))
	testkit.Must(t, err)
	now = t0.Add(48 * time.Hour)
	_, err = l.EnsureDir(ctx, p("/walked")) // a listing passes it again
	testkit.Must(t, err)
	_, err = l.EnsureDir(ctx, p("/new"))
	testkit.Must(t, err)
	testkit.Must(t, l.VisitDir(ctx, opened.ID, false))
	if err := l.VisitDir(ctx, 9999, false); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("VisitDir of an unknown folder: %v, want ErrNoRow", err)
	}
	_, err = l.PruneVisited(ctx, t0.Add(24*time.Hour), nil)
	testkit.Must(t, err)
	if hasDir(t, l, "walked") {
		t.Errorf("a folder only listed again was kept")
	}
	if !hasDir(t, l, "opened") || !hasDir(t, l, "new") {
		t.Errorf("a folder opened, or just made, was pruned")
	}
}

// testVisitingBelow: a visit with below takes every folder below, hidden
// and excluded ones too; one without takes the folder alone.
func testVisitingBelow(t *testing.T, l Store) {
	now := t0
	l.SetClock(func() time.Time { return now })
	top, _ := l.EnsureDir(ctx, p("/was/lib"))
	hidden, _ := l.EnsureDir(ctx, p("/was/lib/hidden/deep"))
	_, _ = l.EnsureDir(ctx, p("/other/lib"))
	testkit.Must(t, l.SetDirHidden(ctx, hidden.ID, true))
	now = t0.Add(48 * time.Hour)
	testkit.Must(t, l.VisitDir(ctx, top.ID, true))
	_, err := l.PruneVisited(ctx, t0.Add(24*time.Hour), nil)
	testkit.Must(t, err)
	if !hasDir(t, l, "was", "lib", "hidden", "deep") {
		t.Errorf("a folder below the one visited with below was pruned")
	}
	if hasDir(t, l, "other") {
		t.Errorf("a folder not visited was kept")
	}
}

// testHasChildrenShownOnly: HasChildren names the folders with a subfolder
// on disk, hidden ones only when shown, in one call.
func testHasChildrenShownOnly(t *testing.T, l Store) {
	parent, _ := l.EnsureDir(ctx, p("/lib/parent"))
	kid, _ := l.EnsureDir(ctx, p("/lib/parent/kid"))
	gone, _ := l.EnsureDir(ctx, p("/lib/gone"))
	away, _ := l.EnsureDir(ctx, p("/lib/gone/away"))
	secret, _ := l.EnsureDir(ctx, p("/lib/secret"))
	inner, _ := l.EnsureDir(ctx, p("/lib/secret/inner"))
	testkit.Must(t, l.MarkDirsMissing(ctx, []c.DirID{away.ID}))
	testkit.Must(t, l.SetDirHidden(ctx, inner.ID, true))
	all := []c.DirID{parent.ID, kid.ID, gone.ID, secret.ID, 9999}

	got, err := l.HasChildren(ctx, all, false, c.NsfwAll)
	testkit.Must(t, err)
	if want := map[c.DirID]bool{parent.ID: true}; !maps.Equal(got, want) {
		t.Errorf("hidden left out: %v, want %v", got, want)
	}
	got, err = l.HasChildren(ctx, all, true, c.NsfwAll)
	testkit.Must(t, err)
	if want := map[c.DirID]bool{parent.ID: true, secret.ID: true}; !maps.Equal(got, want) {
		t.Errorf("hidden shown: %v, want %v", got, want)
	}
	if got, err := l.HasChildren(ctx, nil, true, c.NsfwAll); err != nil || len(got) != 0 {
		t.Errorf("no folders: %v, %v", got, err)
	}
}

// testPruneGoesInPartsAndStops: a prune of more folders than one part
// removes them all, deepest first so none is left behind; one whose context
// ended removes nothing and says so.
func testPruneGoesInPartsAndStops(t *testing.T, l Store) {
	now := t0
	l.SetClock(func() time.Time { return now })
	const n = 450
	for i := range n {
		testkit.Must(t, l.UpsertScan(ctx, p(fmt.Sprintf("/old/%d/deep", i)), []c.ScanEntry{entry("f.png", 1, t0)}))
	}
	now = t0.Add(48 * time.Hour)
	stopped, cancel := context.WithCancel(ctx)
	cancel()
	if removed, err := l.PruneVisited(stopped, t0.Add(24*time.Hour), nil); !errors.Is(err, context.Canceled) || len(removed) != 0 {
		t.Errorf("a prune that was stopped: %d removed, %v", len(removed), err)
	}
	removed, err := l.PruneVisited(ctx, t0.Add(24*time.Hour), nil)
	testkit.Must(t, err)
	if len(removed) != n {
		t.Errorf("%d files removed, want %d", len(removed), n)
	}
	if hasDir(t, l, "old") {
		t.Errorf("a pruned folder is still stored")
	}
	left, err := l.QueryIDs(ctx, c.Query{})
	testkit.Must(t, err)
	if len(left) != 0 {
		t.Errorf("%d files left", len(left))
	}
}

// testDirByPathChangesNothing: DirByPath finds a stored folder by its path
// as it is, missing mark and all, and makes no row for an unknown one.
func testDirByPathChangesNothing(t *testing.T, l Store) {
	gone, err := l.EnsureDir(ctx, p("/drive/gone"))
	testkit.Must(t, err)
	testkit.Must(t, l.MarkDirsMissing(ctx, []c.DirID{gone.ID}))
	got, err := l.DirByPath(ctx, p("/drive/gone"))
	testkit.Must(t, err)
	if got.ID != gone.ID || !got.Missing {
		t.Errorf("DirByPath: %+v, want folder %d still missing", got, gone.ID)
	}
	if _, err := l.DirByPath(ctx, p("/drive/never")); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("DirByPath of an unknown folder: %v, want ErrNoRow", err)
	}
	if hasDir(t, l, "drive", "never") {
		t.Errorf("DirByPath made a row")
	}
}

// testPruneKeepsAnAnswerAboutAFace: an answer of the owner's about a face
// cannot be made again, so the folder of a file that holds one stays.
func testPruneKeepsAnAnswerAboutAFace(t *testing.T, l Store) {
	now := t0
	l.SetClock(func() time.Time { return now })
	file := func(dir string) c.FileID { return scanOne(t, l, dir, "f.png", 1, "") }
	said, marked, hidden, apartA, apartB, plain := file("/said"), file("/marked"), file("/hidden"), file("/apart/a"), file("/apart/b"), file("/plain")
	who := person(t, l, "Ganyu")
	testkit.Must(t, l.SetTagFace(ctx, 0, c.TagFace{Tag: who, File: said, Box: faceLeft, Answer: c.FaceYes}))
	testkit.Must(t, l.SetFaceMark(ctx, 0, notFace(marked, faceLeft)))
	testkit.Must(t, l.SetFacesHidden(ctx, 0, []c.FaceSpot{spot(hidden, faceLeft)}))
	testkit.Must(t, l.SetFacesApart(ctx, 0, []c.FaceApart{{A: spot(apartA, faceLeft), B: spot(apartB, faceRight)}}))
	now = t0.Add(48 * time.Hour)
	removed, err := l.PruneVisited(ctx, t0.Add(24*time.Hour), nil)
	testkit.Must(t, err)
	testkit.Same(t, "removed", removed, []c.FileID{plain})
	left, err := l.ExistingFiles(ctx, []c.FileID{said, marked, hidden, apartA, apartB, plain})
	testkit.Must(t, err)
	testkit.Same(t, "left", left, []c.FileID{said, marked, hidden, apartA, apartB})
}

// testPruneKeepsAnOwnDescription: a description the owner wrote cannot be
// made again, so the folder of its file stays; a model's can.
func testPruneKeepsAnOwnDescription(t *testing.T, l Store) {
	now := t0
	l.SetClock(func() time.Time { return now })
	own := scanOne(t, l, "/own", "f.png", 1, "")
	models := scanOne(t, l, "/models", "f.png", 1, "")
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{
		ownRow(own, "My study for the cover.", t0), captionRow(models, capNow, "A red fox.", t0),
	}))
	now = t0.Add(48 * time.Hour)
	removed, err := l.PruneVisited(ctx, t0.Add(24*time.Hour), nil)
	testkit.Must(t, err)
	testkit.Same(t, "removed", removed, []c.FileID{models})
}
