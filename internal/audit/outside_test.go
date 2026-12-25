package audit

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"io"
	"testing"
	"time"

	"reflib/internal/index"
	"reflib/internal/library/memlib"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// watched is the context of a watch's listing.
var watched = c.WithActor(context.Background(), c.Actor{By: c.ByWatch, Action: "a1-9", Job: "scan"})

// A change seen outside the app is one entry of its own kind, by Outside
// the app, saying how it was seen; it is counted apart in the summary.
func TestAChangeSeenOutsideIsAnEntryOfItsOwn(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.log.Outside(watched, []c.Seen{
		{Op: c.SeenAppeared, Path: r.at("new.png"), Size: 4},
		{Op: c.SeenChanged, Path: r.at("grew.png"), Size: 9, Was: 5},
	})
	moved := c.SeeingBy(ctx, c.SeenByContent)
	r.log.Outside(moved, []c.Seen{{Op: c.SeenMoved, Path: r.at("b/m.png"), From: r.at("a/m.png"), Kept: map[string]int{"tags": 2}}})
	got := all(t, r.log, Query{Kind: KindOutside})
	if len(got) != 3 {
		t.Fatalf("entries %+v", got)
	}
	m, grew, added := got[0], got[1], got[2]
	if added.Op != c.SeenAppeared || added.By != c.ByOutside || added.Seen != c.SeenByWatch || added.Result != resultOK ||
		added.Path != r.at("new.png") || added.Ms != nil {
		t.Errorf("appeared: %+v", added)
	}
	if grew.Was != 5 || grew.Size != 9 {
		t.Errorf("changed: %+v", grew)
	}
	if m.From != r.at("a/m.png") || m.To != r.at("b/m.png") || m.Seen != c.SeenByContent || m.Counts["tags"] != 2 {
		t.Errorf("moved: %+v", m)
	}
	if n := len(all(t, r.log, Query{Kind: KindChange})); n != 0 {
		t.Errorf("%d changes of the app's", n)
	}
	sum, err := r.log.Summary(time.Time{}, time.Time{}, nil)
	testkit.Must(t, err)
	if sum.Outside[c.SeenAppeared] != 1 || sum.Outside[c.SeenMoved] != 1 || len(sum.Ops) != 0 || len(sum.Results) != 0 {
		t.Errorf("summary %+v", sum)
	}
}

// A change the app made, which the log has by its begin line, is not
// recorded again when a listing finds it; one made by another program
// is, once. The app's own stays its own only for a while.
func TestTheAppsOwnChangeIsNotSeenAsOutside(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	for _, name := range []string{"a.png", "c.png"} { // made by another program: not through the log
		n, err := r.fake.CreateNew(ctx, r.at(name))
		testkit.Must(t, err)
		testkit.Must(t, n.Commit())
	}
	testkit.Must(t, r.files.Rename(ctx, r.at("a.png"), r.at("b.png")))
	testkit.Must(t, r.files.MakeDir(ctx, r.at("made")))
	r.log.Outside(watched, []c.Seen{
		{Op: c.SeenGone, Path: r.at("a.png")},
		{Op: c.SeenAppeared, Path: r.at("b.png")},
		{Op: c.SeenAppeared, Path: r.at("made/inside.png")},
		{Op: c.SeenGone, Path: r.at("c.png")},
	})
	got := all(t, r.log, Query{Kind: KindOutside})
	if len(got) != 1 || got[0].Path != r.at("c.png") {
		t.Fatalf("outside %+v, want only c.png gone", got)
	}
	r.clock.add(ownFor)
	r.log.Outside(watched, []c.Seen{{Op: c.SeenChanged, Path: r.at("b.png"), Size: 2, Was: 1}})
	if got := all(t, r.log, Query{Kind: KindOutside}); len(got) != 2 {
		t.Errorf("a change long after the app's is not recorded: %+v", got)
	}
}

// Opening a file with another program, or showing a folder in the file
// manager, changes nothing: what is changed there next is the owner's work
// and is recorded.
func TestAChangeAfterAHandOffIsSeenAsOutside(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	for _, name := range []string{"a.png", "sub/b.png"} { // made by another program: not through the log
		if name == "sub/b.png" {
			testkit.Must(t, r.fake.MakeDir(ctx, r.at("sub")))
		}
		n, err := r.fake.CreateNew(ctx, r.at(name))
		testkit.Must(t, err)
		testkit.Must(t, n.Commit())
	}
	testkit.Must(t, r.files.OpenWithSystem(ctx, r.at("a.png")))
	testkit.Must(t, r.files.Reveal(ctx, r.at("sub")))
	if n := len(all(t, r.log, Query{Kind: KindChange})); n != 2 {
		t.Errorf("%d entries of the two hand-offs", n)
	}
	r.log.Outside(watched, []c.Seen{
		{Op: c.SeenChanged, Path: r.at("a.png"), Size: 9, Was: 5},
		{Op: c.SeenGone, Path: r.at("sub/b.png")},
	})
	if got := all(t, r.log, Query{Kind: KindOutside}); len(got) != 2 {
		t.Errorf("outside %+v, want a.png changed and b.png gone", got)
	}
}

// The metadata files the app writes beside a picture, its JSON sidecar
// and an XMP sidecar, written and written over through the log, are not
// changes made outside the app when a watch's listing finds them (review
// 2026-12-04, D29); a picture another program put beside them is.
func TestASidecarTheAppWroteIsNotSeenAsOutside(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.put(t, "a.png", "p")
	lib := memlib.New()
	d, err := lib.EnsureDir(ctx, r.root)
	testkit.Must(t, err)
	testkit.Must(t, lib.SetLibrary(ctx, d.ID, true))
	scan := &index.Scanner{Files: r.files, Store: lib, Seen: r.log.Outside}
	_, err = scan.ScanTree(ctx, r.root, nil)
	testkit.Must(t, err)

	r.put(t, "a.png.reflib.json", "{}")
	r.put(t, "a.png.xmp", "<x/>")
	sum := md5.Sum([]byte("{}"))
	n, err := r.files.ReplaceOwn(ctx, r.at("a.png.reflib.json"), hex.EncodeToString(sum[:]))
	testkit.Must(t, err)
	_, _ = io.WriteString(n, `{"tags":[]}`)
	testkit.Must(t, n.Commit())
	other, err := r.fake.CreateNew(ctx, r.at("b.png")) // another program's
	testkit.Must(t, err)
	testkit.Must(t, other.Commit())

	_, err = scan.ScanDir(c.SeeingBy(watched, c.SeenByWatch), r.root)
	testkit.Must(t, err)
	got := all(t, r.log, Query{Kind: KindOutside})
	if len(got) != 1 || got[0].Path != r.at("b.png") || got[0].Op != c.SeenAppeared {
		t.Errorf("outside %+v, want only b.png appeared", got)
	}
}
