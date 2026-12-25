package libtest

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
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

// answerCases are the answers of the owner's that keep a folder: each is
// given for the files of two folders and keeps both.
var answerCases = map[string]func(*testing.T, Store, c.FileID, c.FileID){
	"a confirmed sequence": func(t *testing.T, l Store, a, b c.FileID) {
		_, err := l.MakeSequence(ctx, 0, c.Sequence{Name: "Knight", Steps: steps(a, b)})
		testkit.Must(t, err)
	},
	"not a sequence": func(t *testing.T, l Store, a, b c.FileID) {
		testkit.Must(t, l.AddSequenceNots(ctx, 0, []c.DuplicatePair{c.PairOf(a, b)}))
	},
	"a labelled pair": func(t *testing.T, l Store, a, b c.FileID) {
		testkit.Must(t, l.RecordSequenceLabels(ctx, 0, []c.SequenceLabel{{A: a, B: b, Same: true, Source: c.LabelConfirm, At: t0}}))
	},
	"a duplicate answer": func(t *testing.T, l Store, a, b c.FileID) {
		testkit.Must(t, l.AnswerDuplicates(ctx, 0, []c.FileID{a, b}, c.AnswerNotSame))
	},
	"a look-alike dismissed": func(t *testing.T, l Store, a, b c.FileID) {
		testkit.Must(t, l.DismissLookalikes(ctx, 0, a, []c.FileID{b}))
	},
	"a labelled batch": func(t *testing.T, l Store, a, b c.FileID) {
		id, err := l.CreateBatch(ctx, c.Batch{StartedAt: t0}, []c.FileID{a, b})
		testkit.Must(t, err)
		testkit.Must(t, l.LabelBatch(ctx, 0, id, "Armour"))
	},
	"a group by hand": func(t *testing.T, l Store, a, b c.FileID) {
		for _, f := range []c.FileID{a, b} {
			testkit.Must(t, l.GroupFiles(ctx, 0, f, []c.FileID{f, besideOf(t, l, f)}))
		}
	},
	"a group taken apart": func(t *testing.T, l Store, a, b c.FileID) {
		for _, f := range []c.FileID{a, b} {
			foundWithBeside(t, l, f)
			testkit.Must(t, l.Ungroup(ctx, 0, []c.FileID{besideOf(t, l, f)}))
		}
	},
	"a folder's model rule": func(t *testing.T, l Store, a, b c.FileID) {
		for _, f := range []c.FileID{a, b} {
			testkit.Must(t, l.SetRoleRule(ctx, 0, dirOf(t, l, f), c.RoleTaggerImagePhoto, c.RoleNever))
		}
	},
}

// testPruneKeepsTheOwnersOtherAnswers: what the owner answered about
// sequences, groups, duplicates, look-alikes, batches and a folder's models
// cannot be made again, so the folders stay.
func testPruneKeepsTheOwnersOtherAnswers(t *testing.T, l Store) {
	names := slices.Sorted(maps.Keys(answerCases))
	want, plain := map[string][]c.FileID{}, c.FileID(0)
	asIfLongAgo(l, func() {
		for i, name := range names {
			a, b := twoIn(t, l, fmt.Sprintf("/kept/%d/a", i)), twoIn(t, l, fmt.Sprintf("/kept/%d/b", i))
			answerCases[name](t, l, a, b)
			want[name] = []c.FileID{a, b}
		}
		plain = twoIn(t, l, "/plain")
	})
	removed, err := l.PruneVisited(ctx, t0.Add(24*time.Hour), nil)
	testkit.Must(t, err)
	if len(removed) != 2 || !slices.Contains(removed, plain) {
		t.Errorf("removed %v; want the two files of the folder with no answer", removed)
	}
	for _, name := range names {
		left, err := l.ExistingFiles(ctx, want[name])
		testkit.Must(t, err)
		testkit.Same(t, name, left, want[name])
	}
}

// testPruneDropsWhatWasOnlySuggested: a sequence or a group that was only
// found, a step only offered for a confirmed sequence and a batch with no
// label are no answers of the owner's, and keep no folder.
func testPruneDropsWhatWasOnlySuggested(t *testing.T, l Store) {
	var own, dropped []c.FileID
	asIfLongAgo(l, func() {
		file := func(dir string) c.FileID { return twoIn(t, l, dir) }
		found, found2, step, step2, offered, batched, grouped := file("/found/a"), file("/found/b"), file("/own/a"), file("/own/b"), file("/offered"), file("/batched"), file("/grouped")
		own, dropped = []c.FileID{step, step2}, []c.FileID{found, found2, offered, batched, grouped}
		id, err := l.MakeSequence(ctx, 0, c.Sequence{Name: "Knight", Steps: steps(step, step2)})
		testkit.Must(t, err)
		testkit.Must(t, l.SaveFoundSequences(ctx, nil, []c.Sequence{
			{Name: "Found", FoundBy: "clues", Steps: steps(found, found2)}, {ID: id, Steps: steps(offered)},
		}))
		_, err = l.CreateBatch(ctx, c.Batch{StartedAt: t0}, []c.FileID{batched})
		testkit.Must(t, err)
		foundWithBeside(t, l, grouped)
	})
	_, err := l.PruneVisited(ctx, t0.Add(24*time.Hour), nil)
	testkit.Must(t, err)
	left, err := l.ExistingFiles(ctx, append(slices.Clone(own), dropped...))
	testkit.Must(t, err)
	testkit.Same(t, "left", left, own)
}

// asIfLongAgo runs fn with the clock at t0, and leaves it two days later.
func asIfLongAgo(l Store, fn func()) {
	now := t0
	l.SetClock(func() time.Time { return now })
	fn()
	now = t0.Add(48 * time.Hour)
}

// twoIn scans f.png and g.png in a folder, and returns f.png.
func twoIn(t *testing.T, l Store, dir string) c.FileID {
	t.Helper()
	testkit.Must(t, l.UpsertScan(ctx, p(dir), []c.ScanEntry{entry("f.png", 1, t0), entry("g.png", 2, t0)}))
	d, err := l.DirByPath(ctx, p(dir))
	testkit.Must(t, err)
	return query(t, l, c.Query{Dirs: []c.DirID{d.ID}, Order: byName})[0]
}

// dirOf is the folder of a file.
func dirOf(t *testing.T, l Store, f c.FileID) c.DirID {
	t.Helper()
	files, err := l.Files(ctx, []c.FileID{f})
	testkit.Must(t, err)
	return files[0].Dir
}

// besideOf is the file beside f.png in its folder, as twoIn scans them.
func besideOf(t *testing.T, l Store, f c.FileID) c.FileID {
	t.Helper()
	return query(t, l, c.Query{Dirs: []c.DirID{dirOf(t, l, f)}, Order: byName})[1]
}

// foundWithBeside groups the file and the one beside it as a grouper does.
func foundWithBeside(t *testing.T, l Store, f c.FileID) {
	t.Helper()
	testkit.Must(t, l.SetFoundGroups(ctx, dirOf(t, l, f), []c.FoundGroup{foundGroup("f.png", "g.png")}))
}
