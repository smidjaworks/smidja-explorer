package sqlitethumbs

import (
	"path/filepath"
	"testing"
)

// autoVacuum reads the file's vacuum mode: 2 is INCREMENTAL.
func autoVacuum(t *testing.T, s *Store) int {
	t.Helper()
	var mode int
	must(t, s.DB.QueryRowContext(ctx, "PRAGMA auto_vacuum").Scan(&mode))
	return mode
}

// The vacuum mode is the schema's, checked at every open: a file that lost
// it after its migration ran takes it again.
func TestAFileThatLostIncrementalVacuumTakesItAgainAtOpen(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	s, err := Open(ctx, path)
	must(t, err)
	if mode := autoVacuum(t, s); mode != 2 {
		t.Fatalf("a new file has auto_vacuum %d, want 2", mode)
	}
	conn, err := s.DB.Conn(ctx)
	must(t, err)
	for _, step := range []string{"PRAGMA auto_vacuum = NONE", "VACUUM"} {
		_, err := conn.ExecContext(ctx, step)
		must(t, err)
	}
	must(t, conn.Close())
	if mode := autoVacuum(t, s); mode != 0 {
		t.Fatalf("the test's file kept auto_vacuum %d", mode)
	}
	must(t, s.Close())
	if mode := autoVacuum(t, open(t, path)); mode != 2 {
		t.Errorf("after opening again auto_vacuum is %d, want 2", mode)
	}
}
