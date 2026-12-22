package app

import (
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/tags/tagalike"

	c "reflib/internal/contracts"
)

// mediumNamed is the library's medium tag of a name.
func mediumNamed(t *testing.T, r *identityRig, name string) c.TagID {
	t.Helper()
	media, err := r.lib.Tags(tctx, c.TagMedium)
	must(t, err)
	for _, m := range media {
		if m.Name == name {
			return m.ID
		}
	}
	t.Fatalf("no medium %q among %+v", name, media)
	return 0
}

// stateOn is a tag's state on a file; "" when the file does not have it.
func stateOn(t *testing.T, r *identityRig, file c.FileID, tag c.TagID) c.TagState {
	t.Helper()
	all, err := r.lib.Assignments(tctx, file)
	must(t, err)
	for _, a := range all {
		if a.Tag == tag {
			return a.State
		}
	}
	return ""
}

// Plan 4c, the medium AI-generated (owner, 2026-12-02): an older tag
// ai-generated of another kind is a pair of the medium in Possible
// duplicates, and "Change the kind and merge" folds it into the medium as
// one step of undo: its files have the medium confirmed, the tag goes, its
// other names stay with the medium. Nothing happens until the owner asks.
func TestAnOlderAiGeneratedTagFoldsIntoTheMedium(t *testing.T) {
	t.Parallel()
	r := newIdentityRig(t, 2)
	medium := mediumNamed(t, r, "AI-generated")
	old := r.tag(t, c.TagGeneral, "ai-generated")
	must(t, r.tags.AddAlias(int64(old), "ai art", false))
	must(t, r.tags.Add([]int64{int64(r.files[0])}, int64(old)))
	if stateOn(t, r, r.files[0], medium) != "" {
		t.Fatal("the medium was put on a file before the owner asked")
	}

	pairs, err := r.tags.Duplicates()
	must(t, err)
	paired := slices.ContainsFunc(pairs, func(p api.TagPair) bool {
		return p.Reason == tagalike.Kind && p.Across && c.NewTagPair(c.TagID(p.A), c.TagID(p.B)) == c.NewTagPair(old, medium)
	})
	if !paired {
		t.Fatalf("ai-generated and the medium are no pair of two kinds: %+v", pairs)
	}

	must(t, r.tags.ChangeKindAndMerge(int64(old), int64(medium)))
	if got := stateOn(t, r, r.files[0], medium); got != c.TagConfirmed {
		t.Errorf("the medium on the tagged file: %q, want confirmed", got)
	}
	if stateOn(t, r, r.files[1], medium) != "" {
		t.Error("the medium went onto a file the tag was not on")
	}
	if got := r.aliasesOf(t, medium); !slices.Contains(got, "ai art") {
		t.Errorf("the medium's other names %v, want ai art kept", got)
	}
	if _, ok := managed(t, r.tags)[int64(old)]; ok {
		t.Error("the older tag is still there")
	}

	_, err = newUndo(r.core).Undo()
	must(t, err)
	if stateOn(t, r, r.files[0], old) != c.TagConfirmed || stateOn(t, r, r.files[0], medium) != "" {
		t.Errorf("one undo did not bring the tag back: old %q, medium %q",
			stateOn(t, r, r.files[0], old), stateOn(t, r, r.files[0], medium))
	}
}
