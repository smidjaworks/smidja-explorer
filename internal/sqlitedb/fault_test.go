package sqlitedb_test

import (
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"reflib/internal/sqlitedb"
)

// A file that may not grow past its pages fails its writes as a full drive.
func TestFaultOfAFullFile(t *testing.T) {
	t.Parallel()
	db, err := sqlitedb.Open(ctx, filepath.Join(t.TempDir(), "full.db"), schema(false, false))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	conn, err := db.Conn(ctx) // the pragma holds for one connection
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, "PRAGMA max_page_count = 4"); err != nil {
		t.Fatal(err)
	}
	var full error
	for i := range 10000 {
		if _, full = conn.ExecContext(ctx, "INSERT INTO one (id) VALUES (?)", i); full != nil {
			break
		}
	}
	if full == nil {
		t.Fatal("the file never filled")
	}
	if got := sqlitedb.FaultOf(fmt.Errorf("put: %w", full)); got != sqlitedb.DiskFull {
		t.Fatalf("FaultOf(%v) = %v, want DiskFull", full, got)
	}
}

// A connection that may only read fails its writes for good.
func TestFaultOfAReadOnlyFile(t *testing.T) {
	t.Parallel()
	db, err := sqlitedb.Open(ctx, filepath.Join(t.TempDir(), "ro.db"), schema(false, false))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, "PRAGMA query_only = 1"); err != nil {
		t.Fatal(err)
	}
	_, err = conn.ExecContext(ctx, "INSERT INTO one (id) VALUES (1)")
	if got := sqlitedb.FaultOf(err); got != sqlitedb.WriteFailed {
		t.Fatalf("FaultOf(%v) = %v, want WriteFailed", err, got)
	}
}

func TestFaultOfOtherErrors(t *testing.T) {
	t.Parallel()
	for _, err := range []error{nil, errors.New("the worker is not running")} {
		if got := sqlitedb.FaultOf(err); got != sqlitedb.NoFault {
			t.Errorf("FaultOf(%v) = %v, want NoFault", err, got)
		}
	}
}
