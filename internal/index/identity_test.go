package index

import (
	"crypto/md5"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"reflib/internal/library/memlib"
	"reflib/internal/library/sqlitelib"
	"reflib/internal/platform/platformtest"
	"reflib/internal/sqlitedb/dbtest"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// identityStore is a library whose clock a test can stop.
type identityStore interface {
	c.Library
	SetClock(now func() time.Time)
}

// eachStore runs a test against the library in memory and the SQLite one.
func eachStore(t *testing.T, test func(t *testing.T, lib identityStore)) {
	t.Run("memory", func(t *testing.T) { test(t, memlib.New()) })
	t.Run("sqlite", func(t *testing.T) {
		test(t, dbtest.Opened(t, sqlitelib.Open, dbtest.Template(t, sqlitelib.Open, sqlitelib.FileName)))
	})
}

// probeAll does what the worker's first read of each new file does: it
// stores the file's MD5, then matches it against the missing files.
func probeAll(t *testing.T, lib c.Library) {
	t.Helper()
	ctx := bg
	ids, err := lib.QueryIDs(ctx, c.Query{Unprobed: true, ShowHidden: true})
	testkit.Must(t, err)
	for _, id := range ids {
		path, err := lib.Path(ctx, id)
		testkit.Must(t, err)
		body, err := os.ReadFile(path)
		testkit.Must(t, err)
		sum := md5.Sum(body)
		testkit.Must(t, lib.SetProbe(ctx, id, c.ProbeInfo{Width: 1, Height: 1, MD5: hex.EncodeToString(sum[:])}))
		if _, err := (Identity{Store: lib}).Match(ctx, id); err != nil {
			t.Fatalf("match of %s: %v", path, err)
		}
	}
}

// fileAt is the ID of the file at path; 0 when it has no row.
func fileAt(t *testing.T, lib c.Library, path string) c.FileID {
	t.Helper()
	ctx := bg
	d, err := lib.DirByPath(ctx, filepath.Dir(path))
	if err != nil {
		return 0
	}
	ids, err := lib.QueryIDs(ctx, c.Query{Dirs: []c.DirID{d.ID}, ShowHidden: true})
	testkit.Must(t, err)
	files, err := lib.Files(ctx, ids)
	testkit.Must(t, err)
	for _, f := range files {
		if f.Name == filepath.Base(path) {
			return f.ID
		}
	}
	return 0
}

// scanAll walks the library folder, as the scans and the watch do, and
// reads the new files.
func scanAll(t *testing.T, lib c.Library, root string) {
	t.Helper()
	asLibrary(t, lib, root)
	if _, err := (&Scanner{Files: platformtest.NewFake(), Store: lib}).ScanTree(bg, root, nil); err != nil {
		t.Fatal(err)
	}
	probeAll(t, lib)
}

// Done when (ADR 0043): a tagged folder renamed and moved outside the app
// loses nothing.
func TestAMovedTaggedFolderLosesNothing(t *testing.T) {
	t.Parallel()
	eachStore(t, func(t *testing.T, lib identityStore) {
		ctx := bg
		root := t.TempDir()
		was := filepath.Join(root, "downloads", "batch")
		write(t, filepath.Join(was, "a.png"), "picture a")
		write(t, filepath.Join(was, "b.png"), "picture b")
		write(t, filepath.Join(was, "sub", "c.jpg"), "picture c")
		scanAll(t, lib, root)

		tag, err := lib.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "hands"})
		testkit.Must(t, err)
		a, b, cc := fileAt(t, lib, filepath.Join(was, "a.png")), fileAt(t, lib, filepath.Join(was, "b.png")), fileAt(t, lib, filepath.Join(was, "sub", "c.jpg"))
		testkit.Must(t, lib.SetState(ctx, 0, []c.FileID{a, b}, tag, c.TagConfirmed))
		testkit.Must(t, lib.SetNote(ctx, 0, b, "pose study"))
		src, err := lib.PutSource(ctx, c.Source{Site: "pixiv", PostURL: "https://www.pixiv.net/artworks/1"})
		testkit.Must(t, err)
		testkit.Must(t, lib.LinkSource(ctx, cc, src))

		now := filepath.Join(root, "sorted", "poses")
		testkit.Must(t, os.MkdirAll(filepath.Dir(now), 0o755))
		testkit.Must(t, os.Rename(was, now)) // outside the app
		testkit.Must(t, os.Rename(filepath.Join(now, "a.png"), filepath.Join(now, "renamed.png")))
		scanAll(t, lib, root)

		checkMovedFolder(t, lib, now, tag, src, [3]c.FileID{a, b, cc})
	})
}

// checkMovedFolder checks the files at their new paths kept their rows,
// tags, note and source, and that nothing is missing.
func checkMovedFolder(t *testing.T, lib c.Library, now string, tag c.TagID, src c.SourceID, rows [3]c.FileID) {
	t.Helper()
	ctx := bg
	got := [3]c.FileID{
		fileAt(t, lib, filepath.Join(now, "renamed.png")),
		fileAt(t, lib, filepath.Join(now, "b.png")),
		fileAt(t, lib, filepath.Join(now, "sub", "c.jpg")),
	}
	if got != rows {
		t.Fatalf("the files at their new paths are rows %v, want %v", got, rows)
	}
	missing, err := lib.QueryIDs(ctx, c.Query{Missing: true, ShowHidden: true})
	testkit.Must(t, err)
	if len(missing) != 0 {
		t.Errorf("missing rows left: %v", missing)
	}
	tagged, err := lib.CountTags(ctx, rows[:2])
	testkit.Must(t, err)
	if tagged[tag] != 2 {
		t.Errorf("the tag is on %d files, want 2", tagged[tag])
	}
	files, err := lib.Files(ctx, rows[1:2])
	testkit.Must(t, err)
	if files[0].Note != "pose study" {
		t.Errorf("the note: %q", files[0].Note)
	}
	srcs, err := lib.SourcesOf(ctx, rows[2])
	testkit.Must(t, err)
	if len(srcs) != 1 || srcs[0].ID != src {
		t.Errorf("the sources: %v", srcs)
	}
	all, err := lib.QueryIDs(ctx, c.Query{ShowHidden: true})
	testkit.Must(t, err)
	if len(all) != 3 {
		t.Errorf("%d rows, want the 3 files", len(all))
	}
}

// Two identical files went missing: the one with the file's name wins; when
// the rules cannot tell them apart, the owner chooses.
func TestIdenticalMissingFilesGoByTheTieRules(t *testing.T) {
	t.Parallel()
	eachStore(t, func(t *testing.T, lib identityStore) {
		ctx := bg
		lib.SetClock(func() time.Time { return time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC) }) // one listing time
		root, away := t.TempDir(), t.TempDir()
		for _, p := range []string{"one/pics/x.png", "two/pics/x.png", "three/y.png"} {
			write(t, filepath.Join(root, filepath.FromSlash(p)), "the same bytes")
		}
		scanAll(t, lib, root)
		one, two := fileAt(t, lib, filepath.Join(root, "one", "pics", "x.png")), fileAt(t, lib, filepath.Join(root, "two", "pics", "x.png"))
		y := fileAt(t, lib, filepath.Join(root, "three", "y.png"))

		// y.png and one/pics/x.png leave; x.png comes back elsewhere.
		testkit.Must(t, os.Rename(filepath.Join(root, "three"), filepath.Join(away, "three")))
		testkit.Must(t, os.MkdirAll(filepath.Join(root, "four"), 0o755))
		testkit.Must(t, os.Rename(filepath.Join(root, "one", "pics", "x.png"), filepath.Join(root, "four", "x.png")))
		scanAll(t, lib, root)
		if got := fileAt(t, lib, filepath.Join(root, "four", "x.png")); got != one {
			t.Errorf("the same name: row %d, want %d", got, one)
		}

		// Both x.png in a folder named pics leave, at the same time; one
		// comes back in another folder named pics.
		testkit.Must(t, os.Rename(filepath.Join(root, "four", "x.png"), filepath.Join(root, "one", "pics", "x.png")))
		scanAll(t, lib, root)
		testkit.Must(t, os.Rename(filepath.Join(root, "one"), filepath.Join(away, "one")))
		testkit.Must(t, os.Rename(filepath.Join(root, "two"), filepath.Join(away, "two")))
		write(t, filepath.Join(root, "five", "pics", "x.png"), "the same bytes")
		scanAll(t, lib, root)

		back := fileAt(t, lib, filepath.Join(root, "five", "pics", "x.png"))
		choices, err := lib.IdentityChoices(ctx)
		testkit.Must(t, err)
		want := []c.FileID{min(one, two), max(one, two)}
		if back == one || back == two || len(choices) != 1 || choices[0].File != back || !slices.Equal(choices[0].Candidates, want) {
			t.Errorf("a full tie: file %d (rows %d, %d, %d), choices %+v", back, one, two, y, choices)
		}
	})
}

// The rules in turn: the same name of the parent folder when no name
// matches, then the file that went missing last.
func TestTheTieRulesInTurn(t *testing.T) {
	t.Parallel()
	ctx := bg
	day := time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC)
	cases := []struct {
		name string
		was  []string // the missing files, each listed and marked missing an hour after the one before
		back string
		want int // index in was
	}{
		{"parent folder", []string{"/a/pics/x.png", "/b/other/y.png"}, "/c/pics/n.png", 0},
		{"missing last", []string{"/a/p/x.png", "/b/q/x.png", "/d/r/z.png"}, "/c/s/x.png", 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lib := memlib.New()
			var rows []c.FileID
			for i, p := range tc.was {
				lib.SetClock(func() time.Time { return day.Add(time.Duration(i) * time.Hour) })
				rows = append(rows, readFile(t, lib, p))
				testkit.Must(t, lib.MarkMissing(ctx, rows[i:]))
			}
			back := readFile(t, lib, tc.back)
			got, err := Identity{Store: lib}.Match(ctx, back)
			testkit.Must(t, err)
			if got.Kept != rows[tc.want] {
				t.Errorf("took row %d, want %d", got.Kept, rows[tc.want])
			}
		})
	}
}

// readFile stores one file of the same bytes at path, read, and returns its
// ID.
func readFile(t *testing.T, lib *memlib.Library, path string) c.FileID {
	t.Helper()
	ctx := bg
	path = filepath.FromSlash(path)
	testkit.Must(t, lib.UpsertScan(ctx, filepath.Dir(path), []c.ScanEntry{{Name: filepath.Base(path), Kind: c.KindImage, Size: 5}}))
	id := fileAt(t, lib, path)
	testkit.Must(t, lib.SetProbe(ctx, id, c.ProbeInfo{MD5: "same"}))
	return id
}
