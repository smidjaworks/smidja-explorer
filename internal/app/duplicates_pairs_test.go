package app

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"
	"reflib/internal/app/feature/origins"
	"reflib/internal/sources"

	c "reflib/internal/contracts"
)

// A chain of near copies: chain-a like chain-b, chain-b like chain-c, and
// chain-a and chain-c eight bits apart. Far from the near pair's hashes.
var chainFiles = map[string]string{"chain-a.jpg": "chain one", "chain-b.jpg": "chain two", "chain-c.jpg": "chain three"}

var chainHashes = map[string]uint64{
	"chain-a.jpg": 0xF0F0_F0F0_F0F0_F000,
	"chain-b.jpg": 0xF0F0_F0F0_F0F0_F01F, // 5 bits from a
	"chain-c.jpg": 0xF0F0_F0F0_F0F0_F0FF, // 3 bits from b, 8 from a
}

// groupWith is the group of the first page that holds the file.
func groupWith(t *testing.T, d *dupLib, name string) api.DuplicateGroup {
	t.Helper()
	page, err := d.lib.DuplicateGroups(tctx, api.DuplicateQuery{}, 0, 100)
	must(t, err)
	for _, g := range page.Groups {
		for _, f := range g.Files {
			if f.ID == int64(d.id[name]) {
				return g
			}
		}
	}
	t.Fatalf("no group holds %s", name)
	return api.DuplicateGroup{}
}

// copyOf is the card of a file in its group.
func copyOf(t *testing.T, g api.DuplicateGroup, id c.FileID) api.DuplicateCopy {
	t.Helper()
	for _, cp := range g.Copies {
		if cp.ID == int64(id) {
			return cp
		}
	}
	t.Fatalf("no card for %d", id)
	return api.DuplicateCopy{}
}

// A page is read in one pass for all its groups: each group still has its
// own files only, and a card for each, in the same order.
func TestEachGroupOfAPageHasItsOwnCards(t *testing.T) {
	t.Parallel()
	d := newDupLibWith(t, chainFiles, chainHashes)
	page, err := d.lib.DuplicateGroups(tctx, api.DuplicateQuery{}, 0, 100)
	must(t, err)
	if len(page.Groups) < 2 {
		t.Fatalf("%d groups; the page needs several", len(page.Groups))
	}
	seen := map[int64]bool{}
	for _, g := range page.Groups {
		if len(g.Copies) != len(g.Files) || len(g.Files) < 2 {
			t.Fatalf("%d cards for %d files", len(g.Copies), len(g.Files))
		}
		for i, f := range g.Files {
			if g.Copies[i].ID != f.ID || seen[f.ID] {
				t.Errorf("card %d is %d for file %d, seen before %v", i, g.Copies[i].ID, f.ID, seen[f.ID])
			}
			seen[f.ID] = true
		}
	}
}

// Each card has the file's folder inside its library folder, its note,
// its site and its pairs; the group says why its copy to keep was chosen.
func TestDuplicateCopiesSayWhereAndWhy(t *testing.T) {
	t.Parallel()
	ctx := tctx
	d := newDupLibWith(t, chainFiles, chainHashes)
	must(t, d.lib.SetNote(int64(d.id["copy.png"]), "a note"))
	must(t, d.core.Lib.SaveSourceRead(ctx, c.SourceRead{File: d.id["copy.png"], Version: "t", Site: "pixiv", Confidence: 1}))

	exact := groupWith(t, d, "keep.png")
	if exact.Keep != int64(d.id["copy.png"]) || exact.KeepReason != api.KeepOwned {
		t.Errorf("keep %d for %q, want copy.png for tags_or_note", exact.Keep, exact.KeepReason)
	}
	if len(exact.Copies) != len(exact.Files) {
		t.Fatalf("%d cards for %d files", len(exact.Copies), len(exact.Files))
	}
	cp := copyOf(t, exact, d.id["copy.png"])
	if cp.Place != filepath.Base(d.root) || cp.Note != "a note" || cp.Site != "pixiv" || cp.SiteName != "Pixiv" || !cp.AllPairs || len(cp.Pairs) != 0 {
		t.Errorf("the card of copy.png: %+v", cp)
	}
	if other := copyOf(t, exact, d.id["keep.png"]); other.Note != "" || other.Site != "" {
		t.Errorf("the card of keep.png: %+v", other)
	}
	chain := groupWith(t, d, "chain-a.jpg")
	if chain.KeepReason != api.KeepLargest || chain.Keep != int64(d.id["chain-c.jpg"]) {
		t.Errorf("the chain keeps %d for %q", chain.Keep, chain.KeepReason)
	}
	if got := copyOf(t, chain, d.id["chain-a.jpg"]).Pairs; !reflect.DeepEqual(got, d.ids("chain-b.jpg")) {
		t.Errorf("chain-a pairs with %v, want chain-b only", got)
	}
}

// (a) Groups are built through chains: a copy in the kept file's group
// that is no pair of it stays.
func TestRemovingDuplicatesTakesOnlyPairsOfTheKeptCopy(t *testing.T) {
	t.Parallel()
	d := newDupLibWith(t, chainFiles, chainHashes)
	allowDelete(t, d.core, true)
	res, err := d.lib.RemoveDuplicates(int64(d.id["chain-a.jpg"]), d.ids("chain-b.jpg", "chain-c.jpg"))
	must(t, err)
	want := []api.DuplicateRemoval{
		{ID: int64(d.id["chain-b.jpg"]), Recycled: true},
		{ID: int64(d.id["chain-c.jpg"]), Reason: api.ReasonNotDuplicate},
	}
	if !reflect.DeepEqual(res.Files, want) {
		t.Errorf("results %+v, want %+v", res.Files, want)
	}
	if want := []string{filepath.Join(d.root, "chain-b.jpg")}; !reflect.DeepEqual(d.plat.Trashed, want) {
		t.Errorf("the bin got %v, want %v", d.plat.Trashed, want)
	}
}

// (b) A copy the owner said is not the same picture as the kept one stays;
// a copy kept beside it is still its pair, and goes when asked (board 51).
func TestRemovingDuplicatesHeedsTheAnswers(t *testing.T) {
	t.Parallel()
	d := newDupLib(t)
	allowDelete(t, d.core, true)
	must(t, d.lib.NotADuplicate(int64(d.id["near-a.jpg"])))
	must(t, d.lib.KeepAllDuplicates(d.ids("keep.png", "copy.png")))
	res, err := d.lib.RemoveDuplicates(int64(d.id["near-b.jpg"]), d.ids("near-a.jpg"))
	must(t, err)
	if len(res.Files) != 1 || res.Files[0].Reason != api.ReasonNotDuplicate {
		t.Errorf("an answered near pair: %+v", res.Files)
	}
	res, err = d.lib.RemoveDuplicates(int64(d.id["keep.png"]), d.ids("copy.png", "refused.png"))
	must(t, err)
	if !res.Files[0].Recycled || !res.Files[1].Recycled {
		t.Errorf("a pair kept with keep all, then a pair not answered: %+v", res.Files)
	}
	if want := []string{filepath.Join(d.root, "copy.png"), filepath.Join(d.root, "refused.png")}; !reflect.DeepEqual(d.plat.Trashed, want) {
		t.Errorf("the bin got %v, want %v", d.plat.Trashed, want)
	}
}

// (c) A file outside the library folders with the same bytes is no copy
// the screen offered, and stays.
func TestRemovingDuplicatesStaysInTheLibrary(t *testing.T) {
	t.Parallel()
	ctx := tctx
	d := newDupLib(t)
	allowDelete(t, d.core, true)
	outside := t.TempDir()
	must(t, os.WriteFile(filepath.Join(outside, "twin.png"), []byte("same"), 0o644))
	loc, err := browse.NewNavService(d.core.Browser).Open(ctx, outside)
	must(t, err)
	ids, err := d.core.Lib.QueryIDs(ctx, c.Query{Dirs: []c.DirID{c.DirID(loc.Dir.ID)}})
	must(t, err)
	if len(ids) != 1 {
		t.Fatalf("the outside folder lists %v", ids)
	}
	must(t, d.core.Lib.SetProbe(ctx, ids[0], d.probe("twin.png", "same")))

	res, err := d.lib.RemoveDuplicates(int64(d.id["keep.png"]), []int64{int64(ids[0])})
	must(t, err)
	if len(res.Files) != 1 || res.Files[0].Reason != api.ReasonNotDuplicate {
		t.Errorf("a file outside the library: %+v", res.Files)
	}
	res, err = d.lib.RemoveDuplicates(int64(ids[0]), d.ids("copy.png"))
	must(t, err)
	if len(res.Files) != 1 || res.Files[0].Reason != api.ReasonNotDuplicate {
		t.Errorf("keeping a file outside the library: %+v", res.Files)
	}
	if len(d.plat.Trashed) != 0 {
		t.Errorf("the bin got %v", d.plat.Trashed)
	}
}

// A copy folded into the kept one names it in tags.changed and resets the
// sources; a removal that moved nothing sends neither.
func TestRemovingDuplicatesAnnouncesTheFold(t *testing.T) {
	t.Parallel()
	d := newDupLib(t)
	ev := &events{}
	d.core.UseEvents(ev.Add)
	allowDelete(t, d.core, true)
	_, err := d.lib.RemoveDuplicates(int64(d.id["keep.png"]), d.ids("near-a.jpg"))
	must(t, err)
	_, err = d.lib.RemoveDuplicates(int64(d.id["keep.png"]), d.ids("copy.png"))
	must(t, err)
	eventually(t, "tags.changed and sources.changed", func() bool {
		return ev.Count(api.EvTagsChanged) == 1 && ev.Count(api.EvSourcesChanged) == 1
	})
	if got := idEvents(ev, api.EvTagsChanged)[0].IDs; !reflect.DeepEqual(got, d.ids("keep.png")) {
		t.Errorf("tags.changed named %v, want keep.png", got)
	}
	if !idEvents(ev, api.EvSourcesChanged)[0].Reset {
		t.Errorf("sources.changed is no reset")
	}
}

// The sources job reads the file kept again once a copy was folded into
// it, and not after a removal that moved nothing.
func TestRemovingDuplicatesRereadsTheKeptSources(t *testing.T) {
	t.Parallel()
	d := newDupLib(t)
	src := origins.NewSources(d.core.Lib, d.core.Files, aRun())
	d.core.UseSources(src)
	allowDelete(t, d.core, true)
	kept := d.id["keep.png"]
	must(t, d.core.Lib.SaveSourceRead(tctx, c.SourceRead{File: kept, Version: sources.Version()})) // read already
	queued := func(id c.FileID) bool {
		unread, err := d.core.Lib.SourcesUnread(tctx, sources.Version(), []c.FileID{id})
		must(t, err)
		return len(unread) == 1 // Reread forgot the read, so the next pass reads it again
	}
	_, err := d.lib.RemoveDuplicates(int64(d.id["keep.png"]), d.ids("near-a.jpg"))
	must(t, err)
	if queued(d.id["keep.png"]) {
		t.Errorf("read again after nothing was folded")
	}
	_, err = d.lib.RemoveDuplicates(int64(d.id["keep.png"]), d.ids("copy.png"))
	must(t, err)
	if !queued(d.id["keep.png"]) {
		t.Errorf("the file kept is not read again")
	}
}

func TestDuplicateCountIsTheGroups(t *testing.T) {
	t.Parallel()
	d := newDupLibWith(t, chainFiles, chainHashes)
	if n, err := d.lib.DuplicateCount(); err != nil || n != 3 {
		t.Errorf("count %d, %v; want 3", n, err)
	}
}
