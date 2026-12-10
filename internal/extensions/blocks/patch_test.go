package blocks

import (
	"encoding/json"
	"errors"
	"strconv"
	"testing"
)

// patch is one patch of id with block's JSON.
func patch(id, block string) []PatchBlock {
	return []PatchBlock{{ID: id, Block: json.RawMessage(block)}}
}

// A patch is checked as part of the view it goes into: the view's count
// of blocks goes on from the blocks it keeps.
func TestAPatchKeepsTheViewsCount(t *testing.T) {
	v, _ := checked(t, view(many(MaxBlocks, func(i int) string {
		return `{"type":"text","id":"t` + strconv.Itoa(i) + `","text":"x"}`
	})), testEnv(PlaceTab))
	got, err := Patch(v, patch("t0", `{"type":"section","title":"S","blocks":[{"type":"text","text":"a"},{"type":"text","text":"b"}]}`), testEnv(PlaceTab))
	if err != nil {
		t.Fatal(err)
	}
	if n := len(got.Blocks[0].(*Section).Blocks); n != 0 {
		t.Errorf("the section kept %d blocks past the view's %d", n, MaxBlocks)
	}
	wantProblem(t, got.Problems, "patch[0].blocks[0]")
}

// An id the view has elsewhere is left out of a patch.
func TestAPatchKeepsTheViewsIDsOnce(t *testing.T) {
	v, _ := checked(t, view(`{"type":"text","id":"a","text":"x"}`, `{"type":"text","id":"b","text":"y"}`), testEnv(PlaceTab))
	got, err := Patch(v, patch("a", `{"type":"section","title":"S","blocks":[{"type":"text","id":"b","text":"z"}]}`), testEnv(PlaceTab))
	if err != nil {
		t.Fatal(err)
	}
	if n := len(got.Blocks[0].(*Section).Blocks); n != 0 {
		t.Errorf("a block of an id the view has was kept: %d", n)
	}
	wantProblem(t, got.Problems, "patch[0].blocks[0].id")
	if _, err := Patch(v, patch("a", `{"type":"text","id":"b","text":"z"}`), testEnv(PlaceTab)); !errors.Is(err, ErrRefused) {
		t.Errorf("a block given another block's id: %v", err)
	}
}

// A block inside a section is checked at that depth: a group in its place
// is not taken; a text is.
func TestAPatchInsideAGroupKeepsItsDepth(t *testing.T) {
	v, _ := checked(t, view(`{"type":"section","id":"s","title":"S","blocks":[{"type":"text","id":"in","text":"x"}]}`), testEnv(PlaceTab))
	group := `{"type":"card","id":"in","title":"C","blocks":[{"type":"text","text":"y"}]}`
	if _, err := Patch(v, patch("in", group), testEnv(PlaceTab)); !errors.Is(err, ErrRefused) {
		t.Fatalf("a group in a group: %v", err)
	}
	got, err := Patch(v, patch("in", `{"type":"text","text":"y"}`), testEnv(PlaceTab))
	if err != nil {
		t.Fatal(err)
	}
	if s := got.View.Blocks[0].(*Section); s.Blocks[0].(*Text).Text != "y" || v.Blocks[0].(*Section).Blocks[0].(*Text).Text != "x" {
		t.Errorf("patched %+v, the view before changed too", s.Blocks[0])
	}
}

// A patch without an id is refused, even when a block of the view has none.
func TestAPatchWithoutAnIDIsRefused(t *testing.T) {
	v, _ := checked(t, view(`{"type":"text","text":"x"}`), testEnv(PlaceTab))
	if _, err := Patch(v, patch("", `{"type":"text","text":"y"}`), testEnv(PlaceTab)); !errors.Is(err, ErrRefused) {
		t.Fatalf("got %v, want ErrRefused", err)
	}
}
