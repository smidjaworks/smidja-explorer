package sqlitedb

import (
	"bytes"
	"context"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A value bun cannot write into SQL fails the query with SQLite's
// `unrecognized token: "!"`; the log says what bun could not write.
func TestAValueBunCannotWriteIsLogged(t *testing.T) {
	t.Parallel()
	db, err := connect(filepath.Join(t.TempDir(), "x.db"), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	var out bytes.Buffer
	log.SetOutput(&out)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	var n int
	err = db.NewSelect().ColumnExpr("?", "a\x00b").Scan(context.Background(), &n)
	if err == nil || !strings.Contains(err.Error(), `unrecognized token: "!"`) {
		t.Fatalf("err %v; want SQLite's unrecognized token", err)
	}
	if got := out.String(); !strings.Contains(got, `query not formed area=db why="bun: string contains a NUL byte (0x00)"`) {
		t.Errorf("log %q; want bun's error", got)
	}
}

func TestFormError(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		query, want string
		ok          bool
	}{
		{"SELECT 1", "", false},
		{"SELECT ?!(bun: string contains a NUL byte (0x00)) AS x", "bun: string contains a NUL byte (0x00)", true},
		{"SELECT ?!(cut", "cut", true},
	} {
		got, ok := formError(tc.query)
		if got != tc.want || ok != tc.ok {
			t.Errorf("formError(%q) = %q, %v; want %q, %v", tc.query, got, ok, tc.want, tc.ok)
		}
	}
}
