package app

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	"reflib/internal/app/feature/extensions"
	"reflib/internal/extensions/canvas"
	"reflib/internal/mcp"

	c "reflib/internal/contracts"
)

// bridgeRig is the assistants' rig with a second library folder, Other,
// holding d.png: an extension kept to Refs must not see it.
func bridgeRig(t *testing.T) (r *assistantRig, refs, other c.DirID) {
	t.Helper()
	r = newAssistantRig(t)
	dir := filepath.Join(filepath.Dir(r.root), "Other")
	d, err := r.k.Lib.EnsureDir(tctx, dir)
	must(t, err)
	must(t, r.k.Lib.SetLibrary(tctx, d.ID, true))
	r.scan(t, dir, "d.png")
	root, err := r.k.Lib.DirByPath(tctx, r.root)
	must(t, err)
	return r, root.ID, d.ID
}

// refOf is a file's ref as a call's arguments write it.
func refOf(r *assistantRig, name string) string { return strconv.FormatInt(int64(r.ids[name]), 10) }

// found are the names of the files a bridge search answers with.
func found(t *testing.T, r *assistantRig, scope []c.DirID, args string) []string {
	t.Helper()
	value, files, err := r.k.extensionBridgeRead(tctx, scope, canvas.OpSearch, json.RawMessage(args))
	must(t, err)
	ans, ok := value.(mcp.SearchAnswer)
	if !ok || len(files) != len(ans.Files) {
		t.Fatalf("the answer %T names %d files, %d told", value, len(ans.Files), len(files))
	}
	var names []string
	for _, f := range ans.Files {
		names = append(names, f.Name)
	}
	slices.Sort(names)
	return names
}

// A bridge's search sees the extension's folders alone, less what the
// never-send rules hold back; with no folders named, every library folder.
func TestTheBridgeSearchesItsFoldersOnly(t *testing.T) {
	t.Parallel()
	r, refs, other := bridgeRig(t)
	if got := found(t, r, []c.DirID{refs}, `{}`); !slices.Equal(got, []string{"a.png"}) {
		t.Errorf("kept to Refs: %v", got)
	}
	if got := found(t, r, []c.DirID{other}, `{}`); !slices.Equal(got, []string{"d.png"}) {
		t.Errorf("kept to Other: %v", got)
	}
	if got := found(t, r, nil, `{}`); !slices.Equal(got, []string{"a.png", "d.png"}) {
		t.Errorf("every folder: %v", got)
	}
	if got := found(t, r, []c.DirID{refs}, `{"folder":"Other"}`); !slices.Equal(got, []string{"a.png"}) {
		t.Errorf("a folder named in the arguments is not taken: %v", got)
	}
	if got := found(t, r, []c.DirID{987654}, `{}`); len(got) != 0 {
		t.Errorf("folders that are no library folder now: %v", got)
	}
}

// A read's refusal comes in the bridge's codes: a file outside the
// extension's folders is not found, as one that does not exist.
func TestTheBridgesReadsRefuseInItsCodes(t *testing.T) {
	t.Parallel()
	r, refs, _ := bridgeRig(t)
	cases := map[string]struct{ op, args string }{
		canvas.CodeNotFound + " outside": {canvas.OpSimilar, `{"ref":` + refOf(r, "d.png") + `,"by":"palette"}`},
		canvas.CodeNotFound + " held":    {canvas.OpSimilar, `{"ref":` + refOf(r, "b.png") + `,"by":"palette"}`},
		canvas.CodeInvalid + " no ref":   {canvas.OpSimilar, `{"by":"palette"}`},
		canvas.CodeInvalid + " by":       {canvas.OpSimilar, `{"ref":` + refOf(r, "a.png") + `,"by":"smell"}`},
		canvas.CodeInvalid + " args":     {canvas.OpSearch, `[1]`},
		canvas.CodeInvalid + " op":       {"files.list", `{}`},
	}
	for want, k := range cases {
		_, _, err := r.k.extensionBridgeRead(tctx, []c.DirID{refs}, k.op, json.RawMessage(k.args))
		var f *extensions.BridgeFailure
		if !errors.As(err, &f) || want[:len(f.Code)] != f.Code {
			t.Errorf("%s: %v", want, err)
		}
	}
}

// The tags a bridge lists are those of its folders' files, never a
// never-send tag.
func TestTheBridgeListsItsFoldersTags(t *testing.T) {
	t.Parallel()
	r, refs, _ := bridgeRig(t)
	value, files, err := r.k.extensionBridgeRead(tctx, []c.DirID{refs}, canvas.OpTags, nil)
	must(t, err)
	page, ok := value.(mcp.TagPage)
	if !ok || len(files) != 0 {
		t.Fatalf("the answer %T, %d files", value, len(files))
	}
	for _, tag := range page.Tags {
		if tag.Name == "secret" {
			t.Errorf("a tag held back is listed: %+v", tag)
		}
	}
}
