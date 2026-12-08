package browse

import (
	"path/filepath"
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/library/memlib"

	c "reflib/internal/contracts"
)

// collectionsOn is the collections' service over a library with three
// files, and their IDs.
func collectionsOn(t *testing.T) (*CollectionService, []int64) {
	t.Helper()
	lib := memlib.New()
	k, _ := newBrowser(t, lib)
	dir := filepath.Join(t.TempDir(), "Refs")
	must(t, lib.UpsertScan(tctx, dir, []c.ScanEntry{{Name: "a.png", Size: 1}, {Name: "b.png", Size: 1}, {Name: "c.png", Size: 1}}))
	d, err := lib.DirByPath(tctx, dir)
	must(t, err)
	names, err := lib.FileNames(tctx, d.ID)
	must(t, err)
	ids := make([]int64, len(names))
	for i, f := range names {
		ids[i] = int64(f.ID)
	}
	slices.Sort(ids)
	return NewCollectionService(k), ids
}

// names are the collections' names in the sidebar's order.
func collectionNames(t *testing.T, s *CollectionService) []string {
	t.Helper()
	all, err := s.Collections()
	must(t, err)
	return conv.Map(all, func(col api.Collection) string { return col.Name })
}

func TestACollectionIsMadeNamedAndRefusedWithoutAName(t *testing.T) {
	t.Parallel()
	s, ids := collectionsOn(t)
	made, err := s.Create("  Pose   studies ", ids[:2])
	if err != nil || made.Name != "Pose studies" || made.Files != 2 {
		t.Fatalf("made %+v, %v; want the name's words single-spaced and two files", made, err)
	}
	if _, err := s.Create(" \t", nil); reason(err) != api.ReasonCollectionNameless {
		t.Errorf("a blank name: %v", err)
	}
	if _, err := s.Create("pose STUDIES", nil); reason(err) != api.ReasonCollectionTaken {
		t.Errorf("a name taken in another case: %v", err)
	}
	if err := s.Rename(made.ID, " "); reason(err) != api.ReasonCollectionNameless {
		t.Errorf("renamed to nothing: %v", err)
	}
	other, err := s.Create("Hands", nil)
	must(t, err)
	if err := s.Rename(other.ID, "Pose studies"); reason(err) != api.ReasonCollectionTaken {
		t.Errorf("renamed to a name taken: %v", err)
	}
	must(t, s.Rename(other.ID, "Hands  and feet"))
	if got := collectionNames(t, s); !slices.Contains(got, "Hands and feet") {
		t.Errorf("after the rename: %v", got)
	}
}

func TestFavouritesAreNotRenamedMovedOrDeleted(t *testing.T) {
	t.Parallel()
	s, _ := collectionsOn(t)
	all, err := s.Collections()
	must(t, err)
	fav := all[0]
	if fav.Builtin != api.BuiltinFavourites {
		t.Fatalf("the first collection is %+v, want favourites", fav)
	}
	for what, err := range map[string]error{"rename": s.Rename(fav.ID, "Mine"), "move": s.Move(fav.ID, 1), "delete": s.Delete(fav.ID)} {
		if reason(err) != api.ReasonCollectionBuiltin {
			t.Errorf("%s of favourites: %v", what, err)
		}
	}
}

func TestACollectionsFilesAreRemovedReorderedAndItsPlaceMoved(t *testing.T) {
	t.Parallel()
	s, ids := collectionsOn(t)
	first, err := s.Create("First", ids)
	must(t, err)
	_, err = s.Create("Second", nil)
	must(t, err)
	must(t, s.Reorder(first.ID, []int64{ids[2]}, 0))
	if got, err := s.Files(first.ID); err != nil || !slices.Equal(got, []int64{ids[2], ids[0], ids[1]}) {
		t.Errorf("after the reorder: %v, %v", got, err)
	}
	if n, err := s.Remove(first.ID, []int64{ids[0], ids[0]}); err != nil || n != 1 {
		t.Errorf("removed %d, %v; want one", n, err)
	}
	if in, err := s.Of(ids[0]); err != nil || len(in) != 0 {
		t.Errorf("the removed file is still in %v, %v", in, err)
	}
	if in, err := s.Of(ids[1]); err != nil || !slices.Equal(in, []int64{first.ID}) {
		t.Errorf("the file kept is in %v, %v", in, err)
	}
	must(t, s.Move(first.ID, 2))
	if got := collectionNames(t, s); !slices.Equal(got[1:], []string{"Second", "First"}) {
		t.Errorf("after the move: %v", got)
	}
}

func TestADeletedCollectionIsUnknown(t *testing.T) {
	t.Parallel()
	s, ids := collectionsOn(t)
	made, err := s.Create("Gone soon", ids[:1])
	must(t, err)
	must(t, s.Delete(made.ID))
	if got := collectionNames(t, s); slices.Contains(got, "Gone soon") {
		t.Errorf("still listed: %v", got)
	}
	if in, err := s.Of(ids[0]); err != nil || len(in) != 0 {
		t.Errorf("its file is still in %v, %v", in, err)
	}
	if err := s.Rename(made.ID, "Back"); reason(err) != api.ReasonCollectionUnknown {
		t.Errorf("rename of a deleted collection: %v", err)
	}
	if files, err := s.Files(made.ID); reason(err) != api.ReasonCollectionUnknown {
		t.Errorf("the files of a deleted collection: %v, %v", files, err)
	}
	if files, err := s.Files(9999); reason(err) != api.ReasonCollectionUnknown {
		t.Errorf("the files of a collection never made: %v, %v", files, err)
	}
}
