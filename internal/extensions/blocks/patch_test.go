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

// A patch does not get round a view's one primary button: a primary in
// the blocks kept makes the patch's secondary; a row's does not count, and
// the block holding the primary may be patched with one.
func TestAPatchKeepsTheViewsOnePrimary(t *testing.T) {
	go1 := `{"type":"actions","id":"go","items":[{"id":"go","label":"Go","variant":"primary"}]}`
	v, _ := checked(t, view(
		`{"type":"card","id":"c","title":"C","blocks":[`+go1+`]}`,
		`{"type":"text","id":"t","text":"x"}`), testEnv(PlaceTab))
	more := `{"type":"actions","items":[{"id":"more","label":"More","variant":"primary"}]}`
	got, err := Patch(v, patch("t", more), testEnv(PlaceTab))
	if err != nil {
		t.Fatal(err)
	}
	if is := got.Blocks[0].(*Actions).Items[0].Variant; is != "secondary" {
		t.Errorf("a second primary by a patch is %q", is)
	}
	wantProblem(t, got.Problems, "patch[0].items[0].variant")
	if got, err = Patch(v, patch("go", more), testEnv(PlaceTab)); err != nil || got.Blocks[0].(*Actions).Items[0].Variant != "primary" {
		t.Errorf("the primary's own block patched: %+v %v", got.Blocks, err)
	}
	rows, _ := checked(t, view(
		`{"type":"list","id":"l","items":[{"id":"a","title":"A","actions":[{"id":"use","label":"Use","variant":"primary"}]}]}`,
		`{"type":"text","id":"t","text":"x"}`), testEnv(PlaceTab))
	if got, err = Patch(rows, patch("t", more), testEnv(PlaceTab)); err != nil || got.Blocks[0].(*Actions).Items[0].Variant != "primary" {
		t.Errorf("a row's primary counted as the view's: %+v %v", got.Blocks, err)
	}
}

// A patch does not get round a view's three notices: one that would be
// the fourth is not taken, those inside a group are left out; a notice
// patched with a notice is.
func TestAPatchKeepsTheViewsNotices(t *testing.T) {
	notice := func(id string) string { return `{"type":"notice","id":"` + id + `","text":"n"}` }
	v, _ := checked(t, view(notice("a"), `{"type":"section","id":"s","title":"S","blocks":[`+notice("b")+`]}`, notice("c"),
		`{"type":"text","id":"t","text":"x"}`), testEnv(PlaceTab))
	if _, err := Patch(v, patch("t", `{"type":"notice","text":"n"}`), testEnv(PlaceTab)); !errors.Is(err, ErrRefused) {
		t.Errorf("a fourth notice: %v", err)
	}
	got, err := Patch(v, patch("t", `{"type":"section","title":"T","blocks":[`+notice("d")+`,{"type":"text","text":"y"}]}`), testEnv(PlaceTab))
	if err != nil {
		t.Fatal(err)
	}
	if n := len(got.Blocks[0].(*Section).Blocks); n != 1 {
		t.Errorf("the section kept %d blocks, want the text alone", n)
	}
	if got, err = Patch(v, patch("b", `{"type":"notice","text":"new"}`), testEnv(PlaceTab)); err != nil || got.Blocks[0].(*Notice).Text != "new" {
		t.Errorf("a notice patched with a notice: %+v %v", got.Blocks, err)
	}
}

// A folder field holds any folder's name a library has; no path out of it.
func TestAFolderFieldsValue(t *testing.T) {
	for path, want := range map[string]bool{
		"Reference art/Kočky": true, "Refs": true, "Refs/(old) & new, 2": true, "Refs/.hidden": true, "Refs/日本語": true,
		"../x": false, "Refs/../x": false, "/Refs": false, "Refs//x": false, "Refs/": false, `C:\Windows`: false, "Refs/./x": false, "a\u0001b": false,
	} {
		value, err := json.Marshal(path)
		if err != nil {
			t.Fatal(err)
		}
		v, _ := checked(t, view(`{"type":"form","id":"f","fields":[{"name":"in","kind":"folder","label":"In","value":`+string(value)+`}]}`), testEnv(PlaceTab))
		if kept := len(v.Blocks[0].(*Form).Fields[0].Value) > 0; kept != want {
			t.Errorf("%q kept %v, want %v", path, kept, want)
		}
	}
}
