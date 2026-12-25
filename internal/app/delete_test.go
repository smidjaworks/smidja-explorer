package app

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"

	c "reflib/internal/contracts"
)

func allowDelete(t *testing.T, core *Core, on bool) {
	t.Helper()
	s := NewSettingsService(core)
	got, err := s.get()
	if err != nil {
		t.Fatal(err)
	}
	got.AllowDelete = on
	if err := s.Set(got); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteIsOffUntilSwitchedOn(t *testing.T) {
	t.Parallel()
	core, plat, root := newCore(t)
	o := openRoot(t, core, root)

	if got, _ := NewSettingsService(core).get(); got.AllowDelete {
		t.Fatalf("deleting is on in a new library")
	}
	res, err := o.lib.Delete([]int64{o.rows[0].ID})
	if reason(err) != api.ReasonDeleteOff || code(err) != api.APIDenied || len(res.Recycled) != 0 {
		t.Errorf("with the switch off: %+v, %v", res, err)
	}
	allowDelete(t, core, true)
	allowDelete(t, core, false)
	if _, err := o.lib.Delete([]int64{o.rows[0].ID}); reason(err) != api.ReasonDeleteOff {
		t.Errorf("after switching it off again: %v", err)
	}
	if len(plat.Trashed) != 0 {
		t.Errorf("something reached the recycle bin: %v", plat.Trashed)
	}
	if boot, err := NewAppService("t", NewWorkerHost(func(string, any) {}, os.Stderr), core).Boot(); err != nil || boot.Settings.AllowDelete {
		t.Errorf("boot: %+v, %v", boot.Settings, err)
	}
}

func TestDeleteMovesFilesToTheBinAndHidesThem(t *testing.T) {
	t.Parallel()
	ctx := tctx
	core, plat, root := newCore(t)
	o := openRoot(t, core, root)
	allowDelete(t, core, true)
	a, b := o.rows[0], o.rows[1] // a.png, b.tif
	if err := o.lib.SetNote(a.ID, "keep"); err != nil {
		t.Fatal(err)
	}

	res, err := o.lib.Delete([]int64{a.ID, b.ID})
	if err != nil || len(res.Recycled) != 2 || res.Skipped != 0 {
		t.Fatalf("delete: %+v, %v", res, err)
	}
	want := []string{filepath.Join(root, "a.png"), filepath.Join(root, "b.tif")}
	if len(plat.Trashed) != 2 || plat.Trashed[0] != want[0] || plat.Trashed[1] != want[1] {
		t.Errorf("the recycle bin got %v, want %v", plat.Trashed, want)
	}
	left, _ := o.lib.Query(ctx, api.Filter{Dirs: []int64{o.loc.Dir.ID}})
	if len(left.IDs) != 1 || left.IDs[0] != o.rows[2].ID {
		t.Errorf("still listed: %v", left.IDs)
	}
	rows, _ := core.Lib.Files(ctx, []c.FileID{c.FileID(a.ID)})
	if len(rows) != 1 || rows[0].DeletedAt.IsZero() || rows[0].Note != "keep" {
		t.Errorf("the row must stay with its note and a time: %+v", rows)
	}

	// A second delete of the same file finds nothing to do.
	res, err = o.lib.Delete([]int64{a.ID, 9999})
	if err != nil || len(res.Recycled) != 0 || res.Skipped != 2 || len(plat.Trashed) != 2 {
		t.Errorf("deleting again: %+v, %v, bin %v", res, err, plat.Trashed)
	}

	// Restored from the recycle bin, the next listing shows them again, note
	// and all.
	for _, path := range want {
		if err := plat.Restore(ctx, path, time.Time{}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := o.nav.Open(ctx, root); err != nil {
		t.Fatal(err)
	}
	back, _ := o.lib.Query(ctx, api.Filter{Dirs: []int64{o.loc.Dir.ID}})
	if len(back.IDs) != 3 {
		t.Errorf("after the restore: %v", back.IDs)
	}
}

func TestDeleteSkipsWhatIsNotAsListed(t *testing.T) {
	t.Parallel()
	core, plat, root := newCore(t)
	o := openRoot(t, core, root)
	allowDelete(t, core, true)
	a, b, notes := o.rows[0], o.rows[1], o.rows[2]

	// a.png gets new content, b.tif is replaced by a folder of that name.
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.WriteFile(filepath.Join(root, "a.png"), []byte("other bytes, other size"), 0o644))
	must(os.Remove(filepath.Join(root, "b.tif")))
	must(os.Mkdir(filepath.Join(root, "b.tif"), 0o755))
	// notes.txt keeps its size and gets another time.
	later := time.Now().Add(time.Hour)
	must(os.Chtimes(filepath.Join(root, "notes.txt"), later, later))

	res, err := o.lib.Delete([]int64{a.ID, b.ID, notes.ID})
	if err != nil || len(res.Recycled) != 0 || res.Skipped != 3 {
		t.Errorf("changed files: %+v, %v", res, err)
	}
	if len(plat.Trashed) != 0 {
		t.Errorf("a changed file reached the recycle bin: %v", plat.Trashed)
	}
}

func TestDeleteReportsARefusalOfTheBin(t *testing.T) {
	t.Parallel()
	ctx := tctx
	core, plat, root := newCore(t)
	o := openRoot(t, core, root)
	allowDelete(t, core, true)

	for want, cause := range map[string]error{
		api.ReasonNoRecycleBin:   c.ErrNoRecycleBin,
		api.ReasonTooLargeForBin: c.ErrTooLargeForBin,
		api.ReasonTooLongForBin:  c.ErrTooLongForBin,
		api.ReasonDeleteFailed:   c.ErrNotRecycled,
	} {
		plat.FailTrash = map[string]error{"a.png": cause}
		res, err := o.lib.Delete([]int64{o.rows[0].ID})
		if reason(err) != want || len(res.Recycled) != 0 {
			t.Errorf("%v: got %+v, %v", cause, res, err)
		}
	}
	plat.FailTrash = nil
	if left, _ := o.lib.Query(ctx, api.Filter{Dirs: []int64{o.loc.Dir.ID}}); len(left.IDs) != 3 {
		t.Errorf("a refused file was hidden: %v", left.IDs)
	}
}

func TestTheTabsAreStoredApartFromTheOtherSettings(t *testing.T) {
	t.Parallel()
	core := newBareCore(t)
	s := NewSettingsService(core)
	if got, err := s.get(); err != nil || got.Tabs != "" {
		t.Fatalf("a new library: %q, %v", got.Tabs, err)
	}
	const record = `{"active":0,"tabs":[{"kind":"folder","path":"C:\\x"}]}`
	if err := s.SaveTabs(record); err != nil {
		t.Fatal(err)
	}
	allowDelete(t, core, true) // Set leaves the tabs as they are
	got, err := s.get()
	if err != nil || got.Tabs != record || !got.AllowDelete {
		t.Errorf("after saving: %q, %v, %v", got.Tabs, got.AllowDelete, err)
	}
}

func TestTheDefaultOrderIsAddedNewestFirstUntilChanged(t *testing.T) {
	t.Parallel()
	core := newBareCore(t)
	s := NewSettingsService(core)
	got, err := s.get()
	if err != nil || len(got.DefaultOrder) != 1 || got.DefaultOrder[0] != (api.SortBy{Key: "created"}) {
		t.Fatalf("a new library: %+v, %v", got.DefaultOrder, err)
	}
	got.DefaultOrder = []api.SortBy{{Key: "kind", Ascending: true}, {Key: "nonsense"}, {Key: "name", Ascending: true}}
	if err := s.Set(got); err != nil {
		t.Fatal(err)
	}
	want := []api.SortBy{{Key: "kind", Ascending: true}, {Key: "name", Ascending: true}}
	if again, _ := s.get(); !reflect.DeepEqual(again.DefaultOrder, want) {
		t.Errorf("after storing: %+v", again.DefaultOrder)
	}
}

func TestAFolderKeepsTheOrderPickedInIt(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	nav := browse.NewNavService(core.Browser)
	loc, err := nav.Open(tctx, root)
	if err != nil || len(loc.Order) != 0 {
		t.Fatalf("a folder never sorted: %+v, %v", loc.Order, err)
	}
	order := []api.SortBy{{Key: "ext", Ascending: true}, {Key: "size"}}
	if err := nav.SetOrder(loc.Dir.ID, order); err != nil {
		t.Fatal(err)
	}
	if again, _ := nav.OpenDir(tctx, loc.Dir.ID); !reflect.DeepEqual(again.Order, order) {
		t.Errorf("opened again: %+v", again.Order)
	}
	if err := nav.SetOrder(loc.Dir.ID, nil); err != nil {
		t.Fatal(err)
	}
	if again, _ := nav.OpenDir(tctx, loc.Dir.ID); len(again.Order) != 0 {
		t.Errorf("after going back to the default: %+v", again.Order)
	}
}

func TestAFolderKeepsTheKindFilterPickedInIt(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	nav := browse.NewNavService(core.Browser)
	loc, err := nav.Open(tctx, root)
	if err != nil || loc.Shows != "" {
		t.Fatalf("a folder never filtered: %q, %v", loc.Shows, err)
	}
	if err := nav.SetShows(loc.Dir.ID, "media"); err != nil {
		t.Fatal(err)
	}
	if again, _ := nav.Open(tctx, root); again.Shows != "media" {
		t.Errorf("opened again: %q", again.Shows)
	}
	if sub, _ := nav.Open(tctx, root+`\sub`); sub.Shows != "" {
		t.Errorf("a subfolder took the filter: %q", sub.Shows)
	}
	if err := nav.SetShows(999999, "media"); code(err) != api.APINotFound {
		t.Errorf("an unknown folder: %v", err)
	}
}
