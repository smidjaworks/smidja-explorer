package libtest

import (
	"errors"
	"slices"
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// Favourites, collections and saved views (ADR 0046 §1, §2).

var collectionTests = map[string]func(*testing.T, Store){
	"FavouritesIsBuiltIn":            testFavouritesIsBuiltIn,
	"CollectionsKeepTheOwnersOrder":  testCollectionsKeepTheOwnersOrder,
	"CollectionFilesKeepTheirOrder":  testCollectionFilesKeepTheirOrder,
	"CollectionsCountMissingFiles":   testCollectionsCountMissingFiles,
	"CollectionFilesLeaveWithTheRow": testCollectionFilesLeaveWithTheRow,
	"QueryListsACollection":          testQueryListsACollection,
	"PruneKeepsACollectionsFolder":   testPruneKeepsACollectionsFolder,
	"ViewsKeepTheOwnersOrder":        testViewsKeepTheOwnersOrder,
	"ViewFollowsItsFolder":           testViewFollowsItsFolder,
}

func collections(t *testing.T, l Store) []c.Collection {
	t.Helper()
	out, err := l.Collections(ctx, c.NsfwAll)
	testkit.Must(t, err)
	for i, col := range out {
		if col.Position != i {
			t.Errorf("collection %d is at %d, want %d", col.ID, col.Position, i)
		}
	}
	return out
}

func collectionNames(t *testing.T, l Store) []string {
	t.Helper()
	out := []string{}
	for _, col := range collections(t, l) {
		out = append(out, col.Name+col.Builtin)
	}
	return out
}

func newCollection(t *testing.T, l Store, name string) c.Collection {
	t.Helper()
	col, err := l.CreateCollection(ctx, 0, name)
	testkit.Must(t, err)
	return col
}

func favouritesID(t *testing.T, l Store) c.CollectionID {
	t.Helper()
	return collections(t, l)[0].ID
}

func testFavouritesIsBuiltIn(t *testing.T, l Store) {
	all := collections(t, l)
	if len(all) != 1 || all[0].Builtin != c.BuiltinFavourites || all[0].Name != "" {
		t.Fatalf("a new library's collections: %+v", all)
	}
	fav := all[0].ID
	for name, err := range map[string]error{
		"rename": l.RenameCollection(ctx, 0, fav, "Mine"),
		"delete": l.DeleteCollection(ctx, 0, fav),
		"move":   l.MoveCollection(ctx, 0, fav, 3),
	} {
		if !errors.Is(err, c.ErrBuiltin) {
			t.Errorf("%s Favourites: %v, want ErrBuiltin", name, err)
		}
	}
	newCollection(t, l, "Coats")
	if got := collectionNames(t, l); !slices.Equal(got, []string{c.BuiltinFavourites, "Coats"}) {
		t.Errorf("after one is made: %v", got)
	}
}

func testCollectionsKeepTheOwnersOrder(t *testing.T, l Store) {
	a := newCollection(t, l, "Coats")
	newCollection(t, l, "Hands")
	d := newCollection(t, l, "Armor")
	if _, err := l.CreateCollection(ctx, 0, "COATS"); !errors.Is(err, c.ErrNameTaken) {
		t.Errorf("a name taken in another case: %v", err)
	}
	testkit.Must(t, l.MoveCollection(ctx, 0, d.ID, 0)) // held after Favourites
	if got, want := collectionNames(t, l), []string{c.BuiltinFavourites, "Armor", "Coats", "Hands"}; !slices.Equal(got, want) {
		t.Errorf("moved to the top: %v, want %v", got, want)
	}
	testkit.Must(t, l.RenameCollection(ctx, 0, a.ID, "Winter coats"))
	if err := l.RenameCollection(ctx, 0, a.ID, "hands"); !errors.Is(err, c.ErrNameTaken) {
		t.Errorf("renamed onto another's name: %v", err)
	}
	testkit.Must(t, l.DeleteCollection(ctx, 0, d.ID))
	if got, want := collectionNames(t, l), []string{c.BuiltinFavourites, "Winter coats", "Hands"}; !slices.Equal(got, want) {
		t.Errorf("after a delete: %v, want %v", got, want)
	}
	if err := l.DeleteCollection(ctx, 0, 999); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("delete an unknown one: %v", err)
	}
}

func collectionFiles(t *testing.T, l Store, id c.CollectionID) []c.FileID {
	t.Helper()
	ids, err := l.CollectionFiles(ctx, id)
	testkit.Must(t, err)
	return ids
}

func testCollectionFilesKeepTheirOrder(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	col := newCollection(t, l, "Coats")
	n, err := l.AddToCollection(ctx, 0, col.ID, []c.FileID{b, a, b, 9999})
	testkit.Must(t, err)
	if n != 2 {
		t.Errorf("added %d, want 2: a repeat and an unknown file are left out", n)
	}
	n, err = l.AddToCollection(ctx, 0, col.ID, []c.FileID{cc, a})
	testkit.Must(t, err)
	if n != 1 {
		t.Errorf("added again %d, want 1", n)
	}
	testkit.Same(t, "in the order added", collectionFiles(t, l, col.ID), []c.FileID{b, a, cc})
	testkit.Must(t, l.ReorderCollection(ctx, 0, col.ID, []c.FileID{cc, b}, 0))
	testkit.Same(t, "two moved to the start", collectionFiles(t, l, col.ID), []c.FileID{cc, b, a})
	testkit.Must(t, l.ReorderCollection(ctx, 0, col.ID, []c.FileID{cc}, 99))
	testkit.Same(t, "one moved to the end", collectionFiles(t, l, col.ID), []c.FileID{b, a, cc})
	fav := favouritesID(t, l)
	_, err = l.AddToCollection(ctx, 0, fav, []c.FileID{a})
	testkit.Must(t, err)
	of, err := l.CollectionsOf(ctx, a)
	testkit.Must(t, err)
	if !slices.Equal(of, []c.CollectionID{fav, col.ID}) {
		t.Errorf("the collections of a: %v", of)
	}
	n, err = l.RemoveFromCollection(ctx, 0, col.ID, []c.FileID{a, 9999})
	testkit.Must(t, err)
	if n != 1 {
		t.Errorf("removed %d, want 1", n)
	}
	testkit.Same(t, "after the removal", collectionFiles(t, l, col.ID), []c.FileID{b, cc})
	testkit.Same(t, "favourites keep it", collectionFiles(t, l, fav), []c.FileID{a})
	if _, err := l.AddToCollection(ctx, 0, 999, []c.FileID{a}); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("add to an unknown collection: %v", err)
	}
}

func testCollectionsCountMissingFiles(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	col := newCollection(t, l, "Coats")
	_, err := l.AddToCollection(ctx, 0, col.ID, []c.FileID{a, b, cc})
	testkit.Must(t, err)
	testkit.Must(t, l.MarkMissing(ctx, []c.FileID{b}))
	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{cc}, t0))
	got := collections(t, l)[1]
	if got.Files != 2 || got.Missing != 1 {
		t.Errorf("counts: %d files, %d missing; want 2 and 1", got.Files, got.Missing)
	}
	testkit.Same(t, "a missing file keeps its place, a deleted one is hidden", collectionFiles(t, l, col.ID), []c.FileID{a, b})
}

func testQueryListsACollection(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	col := newCollection(t, l, "Coats")
	_, err := l.AddToCollection(ctx, 0, col.ID, []c.FileID{cc, a, b})
	testkit.Must(t, err)
	_, err = l.AddToCollection(ctx, 0, favouritesID(t, l), []c.FileID{b})
	testkit.Must(t, err)
	testkit.Must(t, l.MarkMissing(ctx, []c.FileID{a}))
	yours := []c.SortBy{{Key: c.SortPosition, Ascending: true}}
	deep, err := l.EnsureDir(ctx, p("/lib/a/deep"))
	testkit.Must(t, err)
	testkit.Same(t, "your order, a missing file in its place, from every folder",
		query(t, l, c.Query{Collection: col.ID, Dirs: []c.DirID{deep.ID}, Order: yours}), []c.FileID{cc, a, b})
	testkit.Same(t, "your order turned round",
		query(t, l, c.Query{Collection: col.ID, Order: []c.SortBy{{Key: c.SortPosition}}}), []c.FileID{b, a, cc})
	testkit.Same(t, "another key",
		query(t, l, c.Query{Collection: col.ID, Order: []c.SortBy{{Key: c.SortSize, Ascending: true}}}), []c.FileID{b, cc, a})
	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{cc}, t0))
	testkit.Same(t, "a deleted file is hidden", query(t, l, c.Query{Collection: col.ID, Order: yours}), []c.FileID{a, b})
	testkit.Same(t, "your order without a collection is left out",
		query(t, l, c.Query{Order: append(yours, oldestFirst...)}), []c.FileID{b})
}

func testCollectionFilesLeaveWithTheRow(t *testing.T, l Store) {
	a, b, _ := fill(t, l)
	col := newCollection(t, l, "Coats")
	_, err := l.AddToCollection(ctx, 0, col.ID, []c.FileID{a, b})
	testkit.Must(t, err)
	testkit.Must(t, l.MarkMissing(ctx, []c.FileID{a}))
	_, err = l.RemoveMissing(ctx, []c.FileID{a})
	testkit.Must(t, err)
	testkit.Same(t, "after the row went", collectionFiles(t, l, col.ID), []c.FileID{b})
	if got := collections(t, l)[1].Files; got != 1 {
		t.Errorf("count %d, want 1", got)
	}
}

func testPruneKeepsACollectionsFolder(t *testing.T, l Store) {
	now := t0
	l.SetClock(func() time.Time { return now })
	testkit.Must(t, l.UpsertScan(ctx, p("/out/kept"), []c.ScanEntry{entry("k.png", 1, t0)}))
	testkit.Must(t, l.UpsertScan(ctx, p("/out/plain"), []c.ScanEntry{entry("p.png", 1, t0)}))
	ids := query(t, l, c.Query{Order: []c.SortBy{{Key: c.SortName, Ascending: true}}})
	_, err := l.AddToCollection(ctx, 0, favouritesID(t, l), ids[:1])
	testkit.Must(t, err)
	now = t0.Add(48 * time.Hour)
	removed, err := l.PruneVisited(ctx, t0.Add(24*time.Hour), nil)
	testkit.Must(t, err)
	testkit.Same(t, "pruned", removed, ids[1:])
	if !hasDir(t, l, "out", "kept") {
		t.Errorf("the folder of a favourite was pruned")
	}
}

func viewNames(t *testing.T, l Store) []string {
	t.Helper()
	views, err := l.Views(ctx)
	testkit.Must(t, err)
	out := []string{}
	for i, v := range views {
		if v.Position != i {
			t.Errorf("view %d is at %d, want %d", v.ID, v.Position, i)
		}
		out = append(out, v.Name)
	}
	return out
}

func saveView(t *testing.T, l Store, name, path string) c.SavedView {
	t.Helper()
	q := c.SavedQuery{
		Text: "tag:armor -tag:sketch", Scope: c.ScopeLibrary, Kinds: []string{"image"},
		Order: []c.SortBy{{Key: c.SortMatch}}, Mode: "grid", Size: "large",
	}
	if path != "" {
		q.Scope = c.ScopeBelow
	}
	v, err := l.SaveView(ctx, 0, c.SavedView{Name: name, Query: q, Path: path})
	testkit.Must(t, err)
	return v
}

func testViewsKeepTheOwnersOrder(t *testing.T, l Store) {
	a := saveView(t, l, "Backlit armour", "")
	b := saveView(t, l, "Untagged", "")
	saveView(t, l, "Pixiv", "")
	if _, err := l.SaveView(ctx, 0, c.SavedView{Name: "UNTAGGED"}); !errors.Is(err, c.ErrNameTaken) {
		t.Errorf("a name taken in another case: %v", err)
	}
	testkit.Must(t, l.MoveView(ctx, 0, b.ID, -3))
	if got, want := viewNames(t, l), []string{"Untagged", "Backlit armour", "Pixiv"}; !slices.Equal(got, want) {
		t.Errorf("moved: %v, want %v", got, want)
	}
	a.Name, a.Query.Text = "Armour", "tag:armor"
	testkit.Must(t, l.UpdateView(ctx, 0, a))
	views, err := l.Views(ctx)
	testkit.Must(t, err)
	if got := views[1]; got.Name != "Armour" || got.Query.Text != "tag:armor" || got.Query.Mode != "grid" ||
		len(got.Query.Order) != 1 || got.Query.Order[0].Key != c.SortMatch || got.Query.Kinds[0] != "image" {
		t.Errorf("updated: %+v", got)
	}
	testkit.Must(t, l.DeleteView(ctx, 0, b.ID))
	if got, want := viewNames(t, l), []string{"Armour", "Pixiv"}; !slices.Equal(got, want) {
		t.Errorf("after a delete: %v, want %v", got, want)
	}
	if err := l.UpdateView(ctx, 0, c.SavedView{ID: 999, Name: "x"}); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("update an unknown view: %v", err)
	}
}

func testViewFollowsItsFolder(t *testing.T, l Store) {
	l.SetClock(func() time.Time { return t0 })
	refs, err := l.EnsureDir(ctx, p("/lib/refs"))
	testkit.Must(t, err)
	lib, err := l.EnsureDir(ctx, p("/lib"))
	testkit.Must(t, err)
	v := saveView(t, l, "Refs", p("/lib/refs"))
	if v.Dir != refs.ID {
		t.Fatalf("linked to %d, want %d", v.Dir, refs.ID)
	}
	testkit.Must(t, l.MoveDir(ctx, refs.ID, lib.ID, "References"))
	views, err := l.Views(ctx)
	testkit.Must(t, err)
	if got := views[0]; got.Dir != refs.ID || got.Path != p("/lib/References") {
		t.Errorf("after a rename: %+v", got)
	}
	_, err = l.PruneVisited(ctx, t0.Add(time.Hour), nil)
	testkit.Must(t, err)
	if hasDir(t, l, "lib", "References") {
		t.Fatal("the folder was not pruned")
	}
	views, err = l.Views(ctx)
	testkit.Must(t, err)
	if got := views[0]; got.Dir != 0 || got.Path != p("/lib/References") {
		t.Errorf("after its row went: %+v, want the last path known", got)
	}
}
