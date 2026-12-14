package sqlitethumbs

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/sqlitedb"
	"reflib/internal/sqlitedb/dbtest"
	"reflib/internal/thumbs/thumbtest"
)

var ctx = context.Background()

var must = dbtest.Must

func open(t *testing.T, path string) *Store {
	t.Helper()
	return dbtest.Opened(t, Open, path)
}

// fresh opens a new thumbs.db in the test's folder, a copy of the template.
func fresh(t *testing.T) *Store {
	t.Helper()
	return open(t, dbtest.Template(t, Open, FileName))
}

func TestConformance(t *testing.T) {
	t.Parallel()
	thumbtest.Run(t, func(t *testing.T) c.ThumbStore { return fresh(t) })
}

func TestSchema(t *testing.T) {
	t.Parallel()
	dbtest.Run(t, Schema, "thumbs", "previews", "preview_pictures", "animations", "animation_pictures")
}

func TestWhatWasStoredIsThereAfterReopening(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "data", FileName)
	s := open(t, path)
	must(t, s.Put(ctx, 7, c.ThumbNormal, "v1", []byte("normal")))
	must(t, s.Put(ctx, 7, c.ThumbLarge, "v1", []byte("large")))
	must(t, s.Close())

	s = open(t, path)
	for size, want := range map[c.ThumbSize]string{c.ThumbNormal: "normal", c.ThumbLarge: "large"} {
		got, ok, err := s.Get(ctx, 7, size, "v1")
		must(t, err)
		if !ok || string(got) != want {
			t.Errorf("size %s after reopening: %q, %v", size, got, ok)
		}
	}
	if b, _ := sqlitedb.NewestBackup(path); b != "" {
		t.Errorf("thumbs.db was copied; it can be made again and is not to be")
	}
}

// The numbers the plan cares about, at a scale that still runs in seconds:
// thumbnails of 30 KB written one by one, read in the order written and in a
// random order, and half of them deleted. It prints timings and the file's
// size; it does not judge them.
func TestManyThumbnails(t *testing.T) {
	if testing.Short() {
		t.Skip("skipped with -short")
	}
	const n, size = 5_000, 30_000
	path := filepath.Join(t.TempDir(), FileName)
	s := open(t, path)
	rng := rand.New(rand.NewSource(1))
	webp := make([]byte, size)

	timed := func(what string, fn func()) { dbtest.Timed(t, what, n, fn) }
	timed("write, one Put per thumbnail", func() {
		for id := c.FileID(1); id <= n; id++ {
			rng.Read(webp) // random bytes, like WebP, do not compress or repeat
			must(t, s.Put(ctx, id, c.ThumbNormal, "v1", webp))
		}
	})
	read := func(ids []int) {
		for _, i := range ids {
			got, ok, err := s.Get(ctx, c.FileID(i+1), c.ThumbNormal, "v1")
			must(t, err)
			if !ok || len(got) != size {
				t.Fatalf("file %d: %d bytes, %v", i+1, len(got), ok)
			}
		}
	}
	inOrder := make([]int, n)
	for i := range inOrder {
		inOrder[i] = i
	}
	timed("read, in the order written", func() { read(inOrder) })
	timed("read, in a random order", func() { read(rng.Perm(n)) })
	timed("miss, another version", func() {
		for id := c.FileID(1); id <= n; id++ {
			if _, ok, _ := s.Get(ctx, id, c.ThumbNormal, "v2"); ok {
				t.Fatalf("file %d: a hit for another version", id)
			}
		}
	})
	timed("replace, one Put per thumbnail", func() {
		for id := c.FileID(1); id <= n; id++ {
			must(t, s.Put(ctx, id, c.ThumbNormal, "v2", webp))
		}
	})
	ids := make([]c.FileID, n/2)
	for i := range ids {
		ids[i] = c.FileID(2*i + 1)
	}
	timed("delete half, one call", func() { must(t, s.Delete(ctx, ids)) })
	must(t, s.Close()) // folds the write-ahead log into the file
	info, err := os.Stat(path)
	must(t, err)
	t.Logf("file: %.1f MB for %d thumbnails of %d KB written, half deleted (the pages stay in the file)",
		float64(info.Size())/(1<<20), n, size/1000)
}

// A cache's picture lies in a table of its own and goes with its small
// row, whichever way the row goes: a delete of the file, the trim, or a new
// picture in its place. No picture is left without its row.
func TestACachedPictureGoesWithItsRow(t *testing.T) {
	t.Parallel()
	s := fresh(t)
	for _, k := range caches {
		for id := c.FileID(1); id <= 3; id++ {
			must(t, s.putCached(ctx, k, id, "v1", bytes.Repeat([]byte{1}, 100)))
		}
		must(t, s.putCached(ctx, k, 3, "v2", []byte("new")))
		must(t, s.Delete(ctx, []c.FileID{1}))
		must(t, s.trimCache(ctx, k, 0)) // keeps the last one used, file 3
		rows, err := s.DB.NewSelect().TableExpr("?", k.table).Count(ctx)
		must(t, err)
		pictures, err := s.DB.NewSelect().TableExpr("?", k.pictures).Count(ctx)
		must(t, err)
		if rows != 1 || pictures != 1 {
			t.Errorf("%s: %d rows and %d pictures, want 1 of each", k.table, rows, pictures)
		}
		got, ok, err := s.getCached(ctx, k, 3, "v2")
		must(t, err)
		if !ok || string(got) != "new" {
			t.Errorf("%s: file 3 reads %q, %v", k.table, got, ok)
		}
	}
}

// The use, the sum and the trim of a cache read and write its small rows
// alone, never a picture.
func TestACacheIsKeptWithoutReadingItsPictures(t *testing.T) {
	t.Parallel()
	s := fresh(t)
	for _, k := range caches {
		for _, q := range []string{
			"SELECT file_id, bytes FROM " + string(k.table) + " ORDER BY used DESC",
			"SELECT COALESCE(SUM(bytes), 0) FROM " + string(k.table),
		} {
			if p := dbtest.Plan(t, s.DB, q); strings.Contains(p, string(k.pictures)) {
				t.Errorf("%s reads the pictures: %s", q, p)
			}
		}
		var cols []string
		must(t, s.DB.NewRaw("SELECT name FROM pragma_table_info(?)", string(k.table)).Scan(ctx, &cols))
		if fmt.Sprint(cols) != "[file_id version bytes used]" {
			t.Errorf("%s has the columns %v, want no picture among them", k.table, cols)
		}
	}
}

// A call whose context is cancelled, or a call on a closed store, is an
// error: never a miss, nor a write that seems to have gone through.
func TestACancelledCallOrAClosedStoreIsAnError(t *testing.T) {
	t.Parallel()
	s := fresh(t)
	must(t, s.Put(ctx, 1, c.ThumbNormal, "v1", []byte("a")))
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if err := s.Put(cancelled, 2, c.ThumbNormal, "v1", []byte("b")); !errors.Is(err, context.Canceled) {
		t.Errorf("a put with its context cancelled: %v", err)
	}
	if _, ok, err := s.Get(cancelled, 1, c.ThumbNormal, "v1"); !errors.Is(err, context.Canceled) || ok {
		t.Errorf("a get with its context cancelled: %v, %v", ok, err)
	}
	must(t, s.Close())
	if _, ok, err := s.Get(ctx, 1, c.ThumbNormal, "v1"); err == nil || ok {
		t.Errorf("a get from a closed store: %v, %v", ok, err)
	}
	if err := s.Put(ctx, 2, c.ThumbNormal, "v1", []byte("b")); err == nil {
		t.Error("a put into a closed store is no error")
	}
	if err := s.Delete(ctx, []c.FileID{1}); err == nil {
		t.Error("a delete from a closed store is no error")
	}
}
