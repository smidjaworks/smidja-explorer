package sqlitethumbs

import (
	"bytes"
	"context"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/sqlitedb"
	"reflib/internal/sqlitedb/dbtest"
	"reflib/internal/thumbs/thumbtest"
)

var ctx = context.Background()

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func open(t *testing.T, path string) *Store {
	t.Helper()
	s, err := Open(ctx, path)
	must(t, err)
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestConformance(t *testing.T) {
	thumbtest.Run(t, func(t *testing.T) c.ThumbStore {
		return open(t, filepath.Join(t.TempDir(), FileName))
	})
}

func TestSchema(t *testing.T) {
	dbtest.Run(t, Schema, "thumbs")
}

func TestWhatWasStoredIsThereAfterReopening(t *testing.T) {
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
	if _, err := os.Stat(path + sqlitedb.BackupSuffix); err == nil {
		t.Errorf("thumbs.db was copied; it can be made again and is not to be")
	}
}

func TestPutKeepsOneRowPerFileAndSize(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), FileName))
	for _, version := range []string{"v1", "v2", "v3"} {
		must(t, s.Put(ctx, 1, c.ThumbNormal, version, []byte(version)))
	}
	must(t, s.Put(ctx, 1, c.ThumbLarge, "v1", []byte("l")))
	n, err := s.db.NewSelect().Model((*thumbRow)(nil)).Count(ctx)
	must(t, err)
	if n != 2 {
		t.Errorf("%d rows, want 2", n)
	}
}

// A thumbnail far larger than any real one: Bun writes the bytes into the
// statement, and that must not run into a limit.
func TestAVeryLargeThumbnail(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), FileName))
	webp := make([]byte, 4<<20)
	rand.New(rand.NewSource(1)).Read(webp)
	must(t, s.Put(ctx, 1, c.ThumbLarge, "v1", webp))
	got, ok, err := s.Get(ctx, 1, c.ThumbLarge, "v1")
	must(t, err)
	if !ok || !bytes.Equal(got, webp) {
		t.Errorf("got %d bytes, %v", len(got), ok)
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

	timed := func(what string, fn func()) {
		start := time.Now()
		fn()
		took := time.Since(start)
		t.Logf("%-34s %8v  (%v each)", what, took.Round(time.Millisecond), (took / n).Round(time.Microsecond))
	}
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
