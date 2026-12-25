package shell

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/feature/datafolder"
	"reflib/internal/library/sqlitelib"
	"reflib/internal/platform/platformtest"
	"reflib/internal/sqlitedb/dbtest"
	"reflib/internal/thumbs/sqlitethumbs"
	"reflib/internal/vectors/sqlitevec"
)

// remakeable are the files that are set aside and made again when damaged,
// each opened as the app opens it.
var remakeable = map[string]func(ctx context.Context, path string) (io.Closer, bool, error){
	sqlitethumbs.FileName: func(ctx context.Context, path string) (io.Closer, bool, error) {
		return openRemakeable(ctx, path, sqlitethumbs.Open)
	},
	sqlitevec.FileName: func(ctx context.Context, path string) (io.Closer, bool, error) {
		return openRemakeable(ctx, path, sqlitevec.Open)
	},
}

func TestADamagedFileThatCanBeMadeAgainIsSetAside(t *testing.T) {
	t.Parallel()
	for name, open := range remakeable {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, name)
			junk := bytes.Repeat([]byte("not a database "), 1000)
			if err := os.WriteFile(path, junk, 0o644); err != nil {
				t.Fatal(err)
			}
			store, remade, err := open(context.Background(), path)
			if err != nil || !remade {
				t.Fatalf("remade %v, %v", remade, err)
			}
			_ = store.Close()
			if !keptAside(t, dir, name, junk) {
				t.Errorf("the damaged file is not kept as it was")
			}
		})
	}
}

// keptAside reports whether the file set aside as damaged holds junk.
func keptAside(t *testing.T, dir, name string, junk []byte) bool {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), name+".damaged-") && !strings.HasSuffix(e.Name(), "-wal") && !strings.HasSuffix(e.Name(), "-shm") {
			got, _ := os.ReadFile(filepath.Join(dir, e.Name()))
			return bytes.Equal(got, junk)
		}
	}
	return false
}

func TestAWholeFileIsOpenedAsItIs(t *testing.T) {
	t.Parallel()
	for name, open := range remakeable {
		path := filepath.Join(t.TempDir(), name)
		for range 2 {
			store, remade, err := open(context.Background(), path)
			if err != nil || remade {
				t.Fatalf("%s: remade %v, %v", name, remade, err)
			}
			_ = store.Close()
		}
	}
}

// The app opens vectors.db with the others, at 32 KB pages (ADR 0047 §6),
// and brings it up to date in the start-up window like them.
func TestTheAppOpensVectorsDBAt32KBPages(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	opened, err := openStores(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if opened.vectors == nil {
		t.Fatal("vectors.db was not opened")
	}
	if space, err := opened.vectors.Space(context.Background()); err != nil || space.Bytes%sqlitevec.PageSize != 0 {
		t.Errorf("vectors.db: %+v, %v; want whole pages of %d", space, err, sqlitevec.PageSize)
	}
	if opened.texts == nil {
		t.Fatal("textvectors.db was not opened")
	}
	for _, closer := range []io.Closer{opened.texts, opened.vectors, opened.thumbs, opened.lib} {
		_ = closer.Close()
	}
	for _, name := range []string{sqlitevec.FileName, sqlitevec.TextFileName} {
		found := false
		for _, db := range databasesOf(dir) {
			found = found || db.path == filepath.Join(dir, name)
		}
		if !found {
			t.Errorf("%s is not one of the data folder's databases", name)
		}
	}
}

func TestTheLastVersionIsReadWithoutChangingTheLibrary(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	if got := lastVersion(filepath.Join(t.TempDir(), sqlitelib.FileName)); got != "" {
		t.Errorf("no library gave %q", got)
	}
	path := dbtest.Template(t, sqlitelib.Open, sqlitelib.FileName)
	lib, err := sqlitelib.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	if err := datafolder.RecordVersion(ctx, lib, "0.0.9"); err != nil {
		t.Fatal(err)
	}
	_ = lib.Close()
	if got := lastVersion(path); got != "0.0.9" {
		t.Errorf("last version %q", got)
	}
}

// A damaged file that can be made again does not stop the start: the
// look for updates passes over it, and opening it sets it aside.
func TestADamagedFileThatCanBeMadeAgainPassesTheLookForUpdates(t *testing.T) {
	t.Parallel()
	for name := range remakeable {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, name), bytes.Repeat([]byte("not a database "), 1000), 0o644); err != nil {
			t.Fatal(err)
		}
		if found, err := lookAt(dir); err != nil || found.newer != "" || found.damaged != nil {
			t.Errorf("%s: %+v, %v", name, found, err)
		}
	}
}

// A library.db damaged where its schema is does not end the start: the
// start-up window opens on it, for a restore that waits when there is one,
// whatever was chosen for the file before.
func TestALibraryDamagedAtItsStartOpensTheStartUpWindow(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	lib := filepath.Join(dir, sqlitelib.FileName)
	if err := os.WriteFile(lib, bytes.Repeat([]byte("not a database "), 1000), 0o644); err != nil {
		t.Fatal(err)
	}
	found, err := lookAt(dir)
	if err != nil || found.damaged == nil || found.newer != "" {
		t.Fatalf("found %+v, %v", found, err)
	}
	sessions := datafolder.OpenSessions(dir)
	if err := sessions.Change(func(s *datafolder.Session) { s.OpenAnyway, s.Damaged = true, true }); err != nil {
		t.Fatal(err)
	}
	plat := platformtest.NewFake()
	if got := startReason(found, "", lib, sessions, plat); got != api.CheckDamaged {
		t.Errorf("without a restore the reason is %q", got)
	}
	if got := startReason(found, "library.db.bak", lib, sessions, plat); got != api.CheckRestore {
		t.Errorf("with a restore that waits the reason is %q", got)
	}
}

// The new library the start-up window makes is one the next start opens
// without a check or an update.
func TestANewLibraryNeedsNoCheckAtTheNextStart(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	lib := filepath.Join(dir, sqlitelib.FileName)
	if err := newLibrary(context.Background(), lib); err != nil {
		t.Fatal(err)
	}
	found, err := lookAt(dir)
	if err != nil || len(found.updates) != 0 || found.newer != "" {
		t.Fatalf("found %+v, %v", found, err)
	}
	if got := startReason(found, "", lib, datafolder.OpenSessions(dir), platformtest.NewFake()); got != "" {
		t.Errorf("a new library is checked: %q", got)
	}
}
