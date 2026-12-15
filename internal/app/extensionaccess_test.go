package app

import (
	"path/filepath"
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/extensions"

	c "reflib/internal/contracts"
)

// What an extension may be given and told (ADR 0072): the files of its
// folders less those held back, asked without making anything of them; the
// held tags come back to be left unnamed; a file gone is judged as before.
func TestAnExtensionMayBeGivenWhatIsNotHeld(t *testing.T) {
	t.Parallel()
	r, refs, _ := bridgeRig(t)
	ids := []c.FileID{r.ids["a.png"], r.ids["b.png"], r.ids["c.png"], r.ids["d.png"]}
	may := func(scope ...c.DirID) []c.FileID {
		t.Helper()
		ok, err := r.k.extensionMayGive(tctx, scope, ids)
		must(t, err)
		return slices.DeleteFunc(slices.Clone(ids), func(id c.FileID) bool { return !ok[id] })
	}
	if got := may(refs); !slices.Equal(got, ids[:1]) {
		t.Errorf("of Refs: %v", got)
	}
	if got := may(); !slices.Equal(got, []c.FileID{ids[0], ids[3]}) {
		t.Errorf("of every folder: %v", got)
	}
	if got := may(999); len(got) != 0 {
		t.Errorf("of a folder gone: %v", got)
	}
	must(t, r.k.Lib.MarkMissing(tctx, []c.FileID{ids[0], ids[1]}))
	held, tags, err := r.k.extensionHeldBack(tctx, ids)
	must(t, err)
	if held[ids[0]] || !held[ids[1]] || !held[ids[2]] || held[ids[3]] || !tags[r.tag(t, "secret")] {
		t.Errorf("held %v, tags %v", held, tags)
	}
}

// A never-send folder is named to an extension by no way: not as a form's
// value, not by a command on it.
func TestANeverSendFolderIsNotNamed(t *testing.T) {
	t.Parallel()
	r, refs, _ := bridgeRig(t)
	for path, want := range map[string]bool{"Refs": true, "Refs/private": false, "Other": false, "Refs/none": false, "Refs/../Other": false} {
		if in, err := r.k.extensionFolderIn(tctx, []c.DirID{refs}, path); err != nil || in != want {
			t.Errorf("%s: %v, %v; want %v", path, in, err, want)
		}
	}
	private, err := r.k.Lib.DirByPath(tctx, filepath.Join(r.root, "private"))
	must(t, err)
	if _, _, err := r.k.extensionFolder(tctx, nil, private.ID); reason(err) != api.ReasonExtensionScope {
		t.Errorf("a command on a never-send folder: %v", err)
	}
	if _, _, err := r.k.extensionFolder(tctx, nil, refs); err != nil {
		t.Errorf("a command on its parent: %v", err)
	}
}

// A file the window hides as NSFW is given to no extension, also with NSFW
// taken off the never-send list; shown again, it is.
func TestAFileHiddenAsNsfwIsNotGiven(t *testing.T) {
	t.Parallel()
	r := newLeakRig(t, true)
	must(t, r.core.changeRules(tctx, func(n *neverSend) { n.Tags, n.NsfwSent = nil, true }))
	id := r.files64("zzhidfile.png")
	if len(id) != 1 {
		t.Fatalf("files %v", id)
	}
	given := func() bool {
		t.Helper()
		may, err := r.core.extensionMayGive(tctx, nil, id)
		must(t, err)
		files, err := r.core.giveExtension(tctx, nil, extensions.Grant{}, id)
		must(t, err)
		made := len(files) == 1 && !files[0].Held
		if made != may[id[0]] {
			t.Errorf("may be given %v, given %v", may[id[0]], made)
		}
		return made
	}
	r.core.ShowNsfw(false)
	if given() {
		t.Error("given while the window hides it")
	}
	r.core.ShowNsfw(true)
	if !given() {
		t.Error("not given though shown and off the never-send list")
	}
}
