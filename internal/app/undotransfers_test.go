package app

import (
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/api"
)

// Undoing copies and moves that merged folders: what was there before the
// step is there after its undo.

// write makes a file below the rig's root, and its folder.
func (r *transferRig) write(t *testing.T, rel, text string) {
	t.Helper()
	must(t, os.MkdirAll(filepath.Dir(r.at(rel)), 0o755))
	must(t, os.WriteFile(r.at(rel), []byte(text), 0o600))
}

// holds checks what files below the rig's root hold; "" is no file.
func (r *transferRig) holds(t *testing.T, when string, want map[string]string) {
	t.Helper()
	for rel, text := range want {
		b, err := os.ReadFile(r.at(rel))
		if string(b) != text || (err == nil) != (text != "") {
			t.Errorf("%s, %s holds %q, %v; want %q", when, rel, b, err, text)
		}
	}
}

// The undo of a copy removes the folders the copy made, and leaves an empty
// one that was there before.
func TestUndoOfACopyLeavesTheFolderThatWasThere(t *testing.T) {
	t.Parallel()
	r, wait := newFollowRig(t)
	allowDelete(t, r.core, true)
	must(t, os.MkdirAll(r.at("other/outer"), 0o755))
	id, err := r.ops.Copy(nil, []int64{r.dir(t, r.at("outer")).ID}, r.dir(t, r.at("other")).ID)
	must(t, err)
	wait(id, "done")
	r.holds(t, "copied", map[string]string{"other/outer/deep/d.png": "d"})
	mustTurn(t, newUndo(r.core).Undo, api.StepUndone)
	if free(r.at("other/outer")) || !free(r.at("other/outer/deep")) {
		t.Errorf("undone, the folder that was there is gone: %v, the one made is there: %v",
			free(r.at("other/outer")), !free(r.at("other/outer/deep")))
	}
}

// Two folders of one name moved into one go back each with its own files,
// and together again.
func TestUndoOfTwoFoldersMovedIntoOne(t *testing.T) {
	t.Parallel()
	r, wait := newFollowRig(t)
	r.write(t, "one/set/deep/f.png", "one")
	r.write(t, "two/set/deep/f.png", "two")
	r.write(t, "two/set/g.png", "g")
	apart := map[string]string{
		"one/set/deep/f.png": "one", "two/set/deep/f.png": "two", "two/set/g.png": "g",
		"one/set/g.png": "", "other/set/deep/f.png": "", "other/set/deep/f (2).png": "", "other/set/g.png": "",
	}
	together := map[string]string{
		"other/set/deep/f.png": "one", "other/set/deep/f (2).png": "two", "other/set/g.png": "g",
		"one/set/deep/f.png": "", "two/set/deep/f.png": "", "two/set/g.png": "",
	}
	id, err := r.ops.Move(nil, []int64{r.dir(t, r.at("one/set")).ID, r.dir(t, r.at("two/set")).ID}, r.dir(t, r.at("other")).ID)
	must(t, err)
	asked := wait(id, "asking")
	must(t, r.ops.AnswerClash(id, asked.Clash.Seq, "keep_both", true))
	wait(id, "done")
	r.holds(t, "moved", together)
	u := newUndo(r.core)
	for range 2 {
		wait(mustTurn(t, u.Undo, api.StepUndone).Transfer, "done")
		r.holds(t, "undone", apart)
		wait(mustTurn(t, u.Redo, api.StepDone).Transfer, "done")
		r.holds(t, "done again", together)
	}
}
