package sqlitedb_test

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/uptrace/bun"

	"reflib/internal/sqlitedb"
	"reflib/internal/sqlitedb/dbtest"
)

// lockLeft writes the lock of the migrations into the open file, as a start
// that is killed during an update leaves it.
func lockLeft(t *testing.T, db *bun.DB) {
	t.Helper()
	_, err := db.ExecContext(ctx, "INSERT INTO bun_migration_locks (table_name) VALUES ('bun_migrations')")
	dbtest.Must(t, err)
}

// locks counts the locks in the file at path.
func locks(t *testing.T, path string) int {
	t.Helper()
	db, err := sqlitedb.ConnectReadOnly(path)
	dbtest.Must(t, err)
	defer db.Close()
	var n int
	dbtest.Must(t, db.QueryRowContext(ctx, "SELECT COUNT(*) FROM bun_migration_locks").Scan(&n))
	return n
}

// lockedFile is a closed file of the older schema that holds a lock no
// process keeps.
func lockedFile(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "library.db")
	db, err := sqlitedb.Open(ctx, path, schema(false, true))
	dbtest.Must(t, err)
	lockLeft(t, db)
	dbtest.Must(t, db.Close())
	return path
}

// A start killed during an update leaves its lock in the file: the next
// start opens the file and brings it up to date.
func TestALockLeftByAKilledStartIsCleared(t *testing.T) {
	t.Parallel()
	path := lockedFile(t)
	for range 2 {
		db, err := sqlitedb.Open(ctx, path, schema(true, true))
		dbtest.Must(t, err)
		var mode string
		dbtest.Must(t, db.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&mode))
		if mode != "wal" {
			t.Errorf("the file is left in the mode %s", mode)
		}
		dbtest.Must(t, db.Close())
	}
	if n := locks(t, path); n != 0 {
		t.Errorf("%d locks left after opening", n)
	}
	if st, err := schema(true, true).State(ctx, path); err != nil || st.Pending != 0 {
		t.Errorf("the file was not brought up to date: %+v, %v", st, err)
	}
}

// A lock whose writer still has the file open is its own: the file is not
// opened beside it, and is once the writer is gone.
func TestALockOfARunningUpdateIsKept(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "library.db")
	made, err := sqlitedb.Open(ctx, path, schema(false, true))
	dbtest.Must(t, err)
	dbtest.Must(t, made.Close())
	running, err := sqlitedb.Connect(path)
	dbtest.Must(t, err)
	t.Cleanup(func() { _ = running.Close() })
	lockLeft(t, running)

	if db, err := sqlitedb.Open(ctx, path, schema(true, true)); err == nil {
		_ = db.Close()
		t.Fatal("the file was opened beside a running update")
	}
	if n := locks(t, path); n != 1 {
		t.Fatalf("%d locks, want the running update's", n)
	}
	if backup, _ := sqlitedb.NewestBackup(path); backup != "" {
		t.Errorf("a refused opening left the copy %s", backup)
	}
	dbtest.Must(t, running.Close())
	db, err := sqlitedb.Open(ctx, path, schema(true, true))
	dbtest.Must(t, err)
	dbtest.Must(t, db.Close())
}

// The copies earlier builds made before a schema change hold the lock: one
// used for a damaged library opens all the same.
func TestACopyThatHoldsALockOpens(t *testing.T) {
	t.Parallel()
	from := lockedFile(t)
	path := filepath.Join(t.TempDir(), "library.db")
	write(t, path, "damaged")
	backup := sqlitedb.BackupName(path, time.Date(2026, 11, 26, 7, 12, 0, 0, time.UTC))
	copyOf(t, from, backup)
	_, err := sqlitedb.UseCopy(path, backup, time.Now())
	dbtest.Must(t, err)
	db, err := sqlitedb.Open(ctx, path, schema(true, true))
	dbtest.Must(t, err)
	dbtest.Must(t, db.Close())
}

// The copy made before a schema change is written while the file is locked,
// and does not hold the lock itself; it leaves nothing beside it.
func TestACopyBeforeAChangeHoldsNoLock(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "library.db")
	for _, withSecond := range []bool{false, true} {
		db, err := sqlitedb.Open(ctx, path, schema(withSecond, true))
		dbtest.Must(t, err)
		dbtest.Must(t, db.Close())
	}
	if got := listing(t, dir); len(got) != 2 {
		t.Errorf("the folder holds %v, want the file and its copy", got)
	}
	backup, err := sqlitedb.NewestBackup(path)
	dbtest.Must(t, err)
	if n := locks(t, backup); n != 0 {
		t.Errorf("the copy holds %d locks", n)
	}
}
