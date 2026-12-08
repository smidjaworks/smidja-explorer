package sqlitelib

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/search"

	c "reflib/internal/contracts"
	"reflib/internal/sqlitedb"
	"reflib/internal/sqlitedb/dbtest"
)

var ctx = context.Background()

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestWhatWasStoredIsThereAfterReopening(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data", FileName)
	lib, err := Open(ctx, path)
	must(t, err)
	when := time.Date(2026, 1, 2, 3, 4, 5, 678901234, time.UTC)
	dir := filepath.Join(t.TempDir(), "pics")
	must(t, lib.UpsertScan(ctx, dir, []c.ScanEntry{{Name: "A.png", Kind: c.KindImage, Size: 7, CreatedAt: when, ModifiedAt: when}}))
	ids, err := lib.QueryIDs(ctx, c.Query{})
	must(t, err)
	must(t, lib.SetProbe(ctx, ids[0], c.ProbeInfo{Width: 3, Height: 4, PHash: 1<<63 | 5, MD5: "abc"}))
	must(t, lib.SetNote(ctx, 0, ids[0], "kept"))
	must(t, lib.Ensure(ctx, []c.Job{{File: ids[0], Kind: c.JobThumbnail}}, false))
	_, err = lib.Take(ctx, []c.JobKind{c.JobThumbnail}, 1)
	must(t, err)
	must(t, lib.Close())

	lib, err = Open(ctx, path)
	must(t, err)
	defer lib.Close()
	files, err := lib.Files(ctx, ids)
	must(t, err)
	if len(files) != 1 {
		t.Fatalf("files after reopening: %+v", files)
	}
	f := files[0]
	if f.Name != "A.png" || f.Note != "kept" || !f.Probed || f.PHash != 1<<63|5 || f.Height != 4 {
		t.Errorf("row: %+v", f)
	}
	if !f.ModifiedAt.Equal(when) {
		t.Errorf("the modified time lost precision: %v, want %v", f.ModifiedAt, when)
	}
	if got, _ := lib.Path(ctx, ids[0]); got != filepath.Join(dir, "A.png") {
		t.Errorf("path: %s", got)
	}
	jobs, err := lib.Jobs(ctx)
	must(t, err)
	if len(jobs) != 1 || jobs[0].State != c.JobRunning {
		t.Errorf("the job did not survive as it was: %+v", jobs)
	}
}

func TestMigrationsGoUpAndDown(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	db, err := sqlitedb.Connect(path)
	must(t, err)
	defer db.Close()

	ran, err := Schema.Migrate(ctx, db, path)
	must(t, err)
	if len(ran) == 0 {
		t.Fatalf("a new file got no migrations")
	}
	if again, err := Schema.Migrate(ctx, db, path); err != nil || len(again) != 0 {
		t.Errorf("migrating twice: %v, %v", again, err)
	}
	if b, _ := sqlitedb.NewestBackup(path); b != "" {
		t.Errorf("an empty library was copied")
	}

	undone, err := Schema.Rollback(ctx, db, path)
	must(t, err)
	if len(undone) != len(ran) {
		t.Errorf("rolled back %v, applied %v", undone, ran)
	}
	if b, err := sqlitedb.NewestBackup(path); b == "" {
		t.Errorf("no copy was made before the rollback: %v", err)
	}
	var tables int
	must(t, db.NewRaw(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name IN ('dirs', 'files', 'jobs')`).Scan(ctx, &tables))
	if tables != 0 {
		t.Errorf("the down scripts left %d tables", tables)
	}
	if _, err := Schema.Migrate(ctx, db, path); err != nil {
		t.Errorf("up again after down: %v", err)
	}
}

func TestALibraryFromANewerAppIsNotOpened(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	lib, err := Open(ctx, path)
	must(t, err)
	_, err = lib.db.ExecContext(ctx,
		`INSERT INTO bun_migrations (name, group_id, migrated_at) VALUES ('29990101000000', 99, CURRENT_TIMESTAMP)`)
	must(t, err)
	must(t, lib.Close())

	if _, err := Open(ctx, path); !errors.Is(err, ErrNewerSchema) {
		t.Errorf("got %v, want ErrNewerSchema", err)
	}
}

func TestDeletingAFolderTakesItsRowsAlong(t *testing.T) {
	lib := open(t)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	lib.SetClock(func() time.Time { return now })
	dir := filepath.Join(t.TempDir(), "gone")
	must(t, lib.UpsertScan(ctx, dir, []c.ScanEntry{{Name: "x.png", Kind: c.KindImage, CreatedAt: now, ModifiedAt: now}}))
	ids, _ := lib.QueryIDs(ctx, c.Query{})
	must(t, lib.SaveSourceRead(ctx, c.SourceRead{File: ids[0], Origin: c.Origin{HostURL: "https://example.test/x.png"}, HasOrigin: true}))
	must(t, lib.PutEvidence(ctx, []c.Evidence{{File: ids[0], Producer: c.ProducerMetadata, Kind: c.EvidenceMetadata, Payload: []byte(`{}`)}}))
	must(t, lib.Ensure(ctx, []c.Job{{File: ids[0], Kind: c.JobThumbnail}}, false))

	removed, err := lib.PruneVisited(ctx, now.Add(time.Hour), nil)
	must(t, err)
	if len(removed) != 1 {
		t.Fatalf("removed: %v", removed)
	}
	for _, table := range []string{"dirs", "files", "origins", "evidence", "jobs"} {
		var n int
		must(t, lib.db.NewSelect().TableExpr(table).ColumnExpr("COUNT(*)").Scan(ctx, &n))
		if n != 0 {
			t.Errorf("%s still holds %d rows", table, n)
		}
	}
}

// The numbers the plan cares about: a folder of 150,000 files, listed again,
// and its ID list read back. It prints timings; it does not judge them.
func TestALargeFolder(t *testing.T) {
	if testing.Short() {
		t.Skip("skipped with -short")
	}
	const n = 150_000
	lib := open(t)
	entries := manyImages(n)
	dir := filepath.Join(t.TempDir(), "big")

	timed := func(what string, fn func()) { dbtest.Timed(t, what, 0, fn) }
	timed("first listing", func() { must(t, lib.UpsertScan(ctx, dir, entries)) })
	timed("listing again, unchanged", func() { must(t, lib.UpsertScan(ctx, dir, entries)) })
	d, err := lib.EnsureDir(ctx, dir)
	must(t, err)
	var ids []c.FileID
	timed("every ID, newest first", func() {
		ids, err = lib.QueryIDs(ctx, c.Query{Dirs: []c.DirID{d.ID}})
		must(t, err)
	})
	if len(ids) != n {
		t.Fatalf("got %d IDs, want %d", len(ids), n)
	}
	timed("every ID, by name", func() {
		_, err = lib.QueryIDs(ctx, c.Query{Dirs: []c.DirID{d.ID}, Order: []c.SortBy{{Key: c.SortName, Ascending: true}}})
		must(t, err)
	})
	timed("text search", func() {
		got, err := lib.QueryIDs(ctx, c.Query{Words: search.Parse("pic-14999").Words})
		must(t, err)
		if len(got) != 10 {
			t.Errorf("text search found %d, want 10", len(got))
		}
	})
	timed("100 rows for the screen", func() {
		rows, err := lib.Files(ctx, ids[:100])
		must(t, err)
		if len(rows) != 100 || rows[0].Name != "pic-149999.png" {
			t.Errorf("rows: %d, first %q", len(rows), rows[0].Name)
		}
	})
}

// manyImages is the listing of a folder of n images, one a second from the
// start of 2026, named and sized in order.
func manyImages(n int) []c.ScanEntry {
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	entries := make([]c.ScanEntry, n)
	for i := range entries {
		at := base.Add(time.Duration(i) * time.Second)
		entries[i] = c.ScanEntry{Name: fmt.Sprintf("pic-%06d.png", i), Kind: c.KindImage, Size: int64(i), CreatedAt: at, ModifiedAt: at}
	}
	return entries
}

// A scheduled copy holds what was written, even what is still in the
// write-ahead log, and opens as a library of its own.
func TestAScheduledCopyHoldsTheLibrary(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	lib, err := Open(ctx, path)
	must(t, err)
	defer lib.Close()
	must(t, lib.UpsertScan(ctx, t.TempDir(), []c.ScanEntry{{Name: "A.png", Kind: c.KindImage, Size: 7}}))
	name, err := lib.ScheduledCopy(ctx, 7)
	must(t, err)
	if all, err := sqlitedb.ScheduledCopies(path); err != nil || len(all) != 1 || all[0] != name {
		t.Fatalf("copies %v, %v; want %s", all, err, name)
	}
	copied, err := Open(ctx, name)
	must(t, err)
	defer copied.Close()
	if ids, err := copied.QueryIDs(ctx, c.Query{}); err != nil || len(ids) != 1 {
		t.Errorf("the copy holds %v, %v", ids, err)
	}
}
