package app

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/api"
)

// A turn is kept in the library and comes with the file's row; the file on
// disk is not touched (ADR 0042).
func TestATurnComesWithTheRowAndLeavesTheFileAlone(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	a := o.rows[0] // a.png
	path := filepath.Join(root, a.Name)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	info, _ := os.Stat(path)
	if err := o.lib.SetTurn(a.ID, -1); err != nil {
		t.Fatal(err)
	}
	rows, err := o.lib.Rows([]int64{a.ID, o.rows[1].ID})
	if err != nil || len(rows) != 2 || rows[0].Turn != 3 || rows[1].Turn != 0 {
		t.Fatalf("rows: %+v, %v", rows, err)
	}
	after, _ := os.ReadFile(path)
	again, _ := os.Stat(path)
	if !bytes.Equal(before, after) || !again.ModTime().Equal(info.ModTime()) {
		t.Errorf("the file changed")
	}
	if err := o.lib.SetTurn(9999, 1); reason(err) != api.ReasonFileUnknown {
		t.Errorf("a turn of an unknown file: %v", err)
	}
}
