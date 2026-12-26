package sqlitedb

import (
	"context"
	"database/sql"
	"errors"
	"testing"
)

// serialized is the bytes of a database made by running the statements.
func serialized(t *testing.T, stmts ...string) []byte {
	t.Helper()
	ctx := context.Background()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	for _, s := range stmts {
		if _, err := conn.ExecContext(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	var out []byte
	err = conn.Raw(func(dc any) error {
		s, ok := dc.(interface{ Serialize() ([]byte, error) })
		if !ok {
			return errors.New("no Serialize")
		}
		out, err = s.Serialize()
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestAnEmbeddedDatabaseIsReadOnlyInMemory(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	data := serialized(t, "CREATE TABLE t (v TEXT)", "INSERT INTO t VALUES ('kept')")
	e, err := OpenEmbedded(ctx, data)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	var v string
	if err := e.QueryRowContext(ctx, "SELECT v FROM t").Scan(&v); err != nil || v != "kept" {
		t.Errorf("read %q, %v", v, err)
	}
	if err := e.QueryRowContext(ctx, "INSERT INTO t VALUES ('more') RETURNING v").Scan(&v); err == nil {
		t.Error("a write was allowed")
	}
}

func TestAnEmbeddedDatabaseThatIsNotOne(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	if _, err := OpenEmbedded(ctx, nil); err == nil {
		t.Error("no bytes opened")
	}
	e, err := OpenEmbedded(ctx, []byte("this is not a database, only some text that goes on"))
	if err == nil {
		defer e.Close()
		var n int
		if err := e.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_master").Scan(&n); err == nil {
			t.Error("text read as a database")
		}
	}
}
