package app

import (
	"context"
	"reflect"
	"slices"
	"testing"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// Board 49: "New tag", Merge into a name no tag has, and Another name for a
// new tag; each one step of undo.

func TestNewTagReadsItsPrefixAndIsRefusedAsEverywhere(t *testing.T) {
	r := newIdentityRig(t, 1)
	miku := r.tag(t, c.TagCharacter, "hatsune miku")
	must(t, r.lib.PutAlias(context.Background(), 0, c.Alias{Text: "初音ミク", Tag: miku}))

	made, err := r.tags.Create("character", "artist:mori_k")
	if err != nil || made.Type != "artist" || made.Name != "mori_k" || made.Count != 0 {
		t.Fatalf("the prefix names the kind: %+v, %v", made, err)
	}
	if made, err := r.tags.Create("", "  long   hair "); err != nil || made.Type != "general" || made.Name != "long hair" {
		t.Errorf("no kind and no prefix: %+v, %v", made, err)
	}
	if _, err := r.tags.Create("character", "Hatsune Miku"); refusal(err) != api.ReasonTagNameTaken {
		t.Errorf("a name taken in the kind: %v", err)
	}
	var e *api.APIError
	_, err = r.tags.Create("series", "初音ミク")
	if refusal(err) != api.ReasonTagNameIsAlias || !errorAs(err, &e) || e.Values["tag"] != itoa(miku) {
		t.Errorf("another tag's other name, in another kind: %v", err)
	}
	if made, err := r.tags.Create("person", "hatsune miku"); err != nil || made.Type != "person" {
		t.Errorf("the same name in another kind: %+v, %v", made, err)
	}
	if _, err := r.tags.Create("colour", "red"); refusal(err) != api.ReasonTagKindUnknown {
		t.Errorf("an unknown kind: %v", err)
	}
	if _, err := r.tags.Create("general", "artist:  "); refusal(err) != api.ReasonTagNameEmpty {
		t.Errorf("a prefix alone: %v", err)
	}
}

func TestNewTagIsOneUndoStep(t *testing.T) {
	r := newIdentityRig(t, 1)
	before := r.count(t)
	made, err := r.tags.Create("artist", "mori_k")
	must(t, err)
	history, err := NewUndoService(r.core).History(1)
	must(t, err)
	if top := history.Steps[0]; top.Action != "tag.new" || top.Args["tag"] != "mori_k" || top.Args["tagKind"] != "artist" {
		t.Errorf("the step %+v", top)
	}
	if _, err := NewUndoService(r.core).Undo(); err != nil {
		t.Fatal(err)
	}
	if _, ok := managed(t, r.tags)[made.ID]; ok || r.count(t) != before {
		t.Error("the undo left the new tag")
	}
}

func TestMergeIntoANameNoTagHasRenamesAndKeepsTheOldName(t *testing.T) {
	r := newIdentityRig(t, 1)
	raiden := r.tag(t, c.TagCharacter, "raiden")
	must(t, r.lib.SetState(context.Background(), 0, r.files, raiden, c.TagConfirmed))
	must(t, r.tags.RenameKeeping(int64(raiden), " raiden  shogun "))
	got := managed(t, r.tags)[int64(raiden)]
	if got.Name != "raiden shogun" || got.Type != "character" || got.Count != 1 || !slices.Equal(got.Aliases, []string{"raiden"}) {
		t.Errorf("after the rename %+v", got)
	}
	if got.OtherNames[0].Origin != string(c.AliasMerge) {
		t.Errorf("the old name's origin %+v", got.OtherNames)
	}
	if _, err := NewUndoService(r.core).Undo(); err != nil {
		t.Fatal(err)
	}
	got = managed(t, r.tags)[int64(raiden)]
	if got.Name != "raiden" || len(got.Aliases) != 0 {
		t.Errorf("one undo brings back the name without the other name: %+v", got)
	}
}

func TestMergeIntoANameIsRefusedBeforeAnythingChanges(t *testing.T) {
	r := newIdentityRig(t, 1)
	raiden := r.tag(t, c.TagCharacter, "raiden")
	r.tag(t, c.TagCharacter, "raiden mei")
	r.tag(t, c.TagArtist, "raiden")
	if err := r.tags.RenameKeeping(int64(raiden), "Raiden Mei"); refusal(err) != api.ReasonTagNameTaken {
		t.Errorf("a name the kind has: %v", err)
	}
	if err := r.tags.RenameKeeping(int64(raiden), "raiden shogun"); refusal(err) != api.ReasonAliasIsTag {
		t.Errorf("the old name is an artist's name: %v", err)
	}
	if got := managed(t, r.tags)[int64(raiden)]; got.Name != "raiden" {
		t.Errorf("a refusal changed the tag: %+v", got)
	}
}

func TestAnotherNameForANewTagIsOneStep(t *testing.T) {
	r := newIdentityRig(t, 2)
	r.sidecar(t, r.files[0], "八重神子")
	r.sidecar(t, r.files[1], "八重神子")
	r.mergeAll(t)
	before := r.count(t)
	made, err := r.review.MapToNewTag("八重神子", "character", "yae miko")
	must(t, err)
	if made.Type != "character" || made.Name != "yae miko" || r.count(t) != before+1 {
		t.Fatalf("made %+v", made)
	}
	if got := r.aliasesOf(t, c.TagID(made.ID)); !reflect.DeepEqual(got, []string{"八重神子"}) {
		t.Errorf("its other names %v", got)
	}
	history, err := NewUndoService(r.core).History(1)
	must(t, err)
	if top := history.Steps[0]; top.Action != "review.aliasNew" || top.Args["name"] != "八重神子" || top.Args["tag"] != "yae miko" {
		t.Errorf("the step %+v", top)
	}
	if _, err := NewUndoService(r.core).Undo(); err != nil {
		t.Fatal(err)
	}
	if r.count(t) != before || len(r.aliasesOf(t, c.TagID(made.ID))) != 0 {
		t.Error("one undo leaves the tag or the other name")
	}
	if _, err := r.review.MapToNewTag("八重神子", "general", "yae miko"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.review.MapToNewTag("x", "general", "Yae Miko"); refusal(err) != api.ReasonTagNameTaken {
		t.Errorf("a name the kind has: %v", err)
	}
}

func TestTagsInViewCountSuggestedByKind(t *testing.T) {
	r := newIdentityRig(t, 3)
	ctx := context.Background()
	wlop := r.tag(t, c.TagArtist, "wlop")
	frieren := r.tag(t, c.TagCharacter, "frieren")
	solo := r.tag(t, c.TagGeneral, "solo")
	must(t, r.lib.SetState(ctx, 0, r.files[:1], solo, c.TagConfirmed))
	must(t, r.lib.SetState(ctx, 0, r.files[1:2], frieren, c.TagRejected))
	_, err := r.lib.SaveMerges(ctx, []c.MergeOutput{
		{File: r.files[1], Result: c.MergeResult{Assignments: []c.TagAssignment{{Tag: wlop, Confidence: 0.9}, {Tag: solo, Confidence: 0.9}}}},
		{File: r.files[2], Result: c.MergeResult{Assignments: []c.TagAssignment{{Tag: frieren, Confidence: 0.9}}}},
	})
	must(t, err)
	got, err := r.tags.InView(api.Filter{Dirs: []int64{int64(r.dir)}, SuggestedTags: []int64{int64(solo)}})
	must(t, err)
	want := []api.TagInView{
		{Tag: int64(frieren), Kind: "character", Suggested: 1},
		{Tag: int64(wlop), Kind: "artist", Suggested: 1},
		{Tag: int64(solo), Kind: "general", Count: 1, Suggested: 1},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("in view: got %+v, want %+v", got, want)
	}
}
