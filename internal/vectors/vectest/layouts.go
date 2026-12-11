package vectest

import (
	"bytes"
	"errors"
	"slices"
	"testing"

	c "reflib/internal/contracts"
)

// The tests of the pictures' layouts (ADR 0077).
var layoutTests = map[string]func(*testing.T, c.VectorStore){
	"LayoutsComeBackOfTheirVersion": testLayoutsComeBackOfTheirVersion,
	"EachLayoutGoesByFile":          testEachLayoutGoesByFile,
	"LayoutsGoWithTheirFiles":       testLayoutsGoWithTheirFiles,
}

// cellsOf is a layout of 256 bytes, each v.
func cellsOf(v byte) []byte { return bytes.Repeat([]byte{v}, 256) }

func putLayout(t *testing.T, s c.VectorStore, file c.FileID, version int, cells []byte) {
	t.Helper()
	if err := s.PutLayout(ctx, file, version, cells); err != nil {
		t.Fatalf("put layout %d: %v", file, err)
	}
}

func testLayoutsComeBackOfTheirVersion(t *testing.T, s c.VectorStore) {
	putLayout(t, s, 4, 1, cellsOf(9))
	putLayout(t, s, 5, 1, cellsOf(1))
	mine := cellsOf(2)
	putLayout(t, s, 5, 2, mine) // replaces version 1
	mine[0] = 77                // the store keeps its own copy
	got, err := s.Layouts(ctx, 1, []c.FileID{4, 5, 6})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !bytes.Equal(got[4], cellsOf(9)) {
		t.Errorf("version 1: %d files; want only 4", len(got))
	}
	got, err = s.Layouts(ctx, 2, []c.FileID{5})
	if err != nil || !bytes.Equal(got[5], cellsOf(2)) {
		t.Errorf("version 2: %v, %v", got[5][:2], err)
	}
	if none, err := s.Layouts(ctx, 1, nil); err != nil || len(none) != 0 {
		t.Errorf("no files: %v, %v", none, err)
	}
}

func testEachLayoutGoesByFile(t *testing.T, s c.VectorStore) {
	putLayout(t, s, 9, 1, cellsOf(3))
	putLayout(t, s, 2, 1, cellsOf(4))
	putLayout(t, s, 7, 2, cellsOf(5))
	var files []c.FileID
	err := s.EachLayout(ctx, 1, func(f c.FileID, cells []byte) error {
		files = append(files, f)
		if len(cells) != 256 {
			t.Errorf("file %d: %d bytes", f, len(cells))
		}
		return nil
	})
	if err != nil || !slices.Equal(files, []c.FileID{2, 9}) {
		t.Errorf("each: %v, %v; want 2 then 9", files, err)
	}
	stop := errors.New("stop")
	if err := s.EachLayout(ctx, 1, func(c.FileID, []byte) error { return stop }); !errors.Is(err, stop) {
		t.Errorf("each stops at an error: %v", err)
	}
}

func testLayoutsGoWithTheirFiles(t *testing.T, s c.VectorStore) {
	putLayout(t, s, 3, 1, cellsOf(1))
	putLayout(t, s, 8, 1, cellsOf(1))
	ids, err := s.FileIDs(ctx, 0, -1)
	if err != nil || !slices.Equal(ids, []c.FileID{3, 8}) {
		t.Errorf("the sweep's files: %v, %v; want 3 and 8", ids, err)
	}
	if err := s.DeleteFileVectors(ctx, []c.FileID{3}); err != nil {
		t.Fatal(err)
	}
	got, err := s.Layouts(ctx, 1, []c.FileID{3, 8})
	if err != nil || len(got) != 1 || got[8] == nil {
		t.Errorf("after deleting 3: %d layouts, %v; want 8's", len(got), err)
	}
}
