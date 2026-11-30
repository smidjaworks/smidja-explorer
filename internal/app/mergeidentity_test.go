package app

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	c "reflib/internal/contracts"
)

// The merge of ADR 0049 in the app, with memlib: tag identity, the name
// census and the aliases under suspicion.

// sidecarTags writes a sidecar's raw tags as a file's evidence.
func (r *modelRig) sidecarTags(t *testing.T, file c.FileID, tags ...c.RawTag) {
	t.Helper()
	payload, err := json.Marshal(tags)
	must(t, err)
	must(t, r.lib.PutEvidence(context.Background(), []c.Evidence{{
		File: file, View: c.ViewRef{Kind: c.ViewImage}, Producer: c.ProducerSidecar, Model: "json",
		Kind: c.EvidenceRawTags, Payload: payload,
	}}))
}

// putTag makes a tag and returns its ID.
func (r *modelRig) putTag(t *testing.T, kind c.TagType, name string) c.TagID {
	t.Helper()
	id, err := r.lib.PutTag(context.Background(), 0, c.Tag{Type: kind, Name: name})
	must(t, err)
	return id
}

// states is the states of a file's tags, by tag.
func (r *modelRig) states(t *testing.T, file c.FileID) map[c.TagID]c.TagState {
	t.Helper()
	all, err := r.lib.Assignments(context.Background(), file)
	must(t, err)
	out := map[c.TagID]c.TagState{}
	for _, a := range all {
		out[a.Tag] = a.State
	}
	return out
}

// unsureOf says whether a file has an unsure item of a tag.
func (r *modelRig) unsureOf(t *testing.T, file c.FileID, tag c.TagID) bool {
	t.Helper()
	items, err := r.lib.ReviewOf(context.Background(), file)
	must(t, err)
	for _, it := range items {
		if it.Kind == c.ReviewUnsure && it.Key == c.ReviewKey([]c.TagID{tag}) {
			return true
		}
	}
	return false
}

func TestShenheDrawnByFiveArtistsInTheApp(t *testing.T) {
	r := newModelRig(t, 5)
	ctx := context.Background()
	shenhe := r.putTag(t, c.TagCharacter, "Shenhe")
	genshin := r.putTag(t, c.TagSeries, "Genshin Impact")
	must(t, r.lib.SetSeries(ctx, 0, shenhe, []c.TagID{genshin}))
	artists := make([]c.TagID, len(r.files))
	for i, f := range r.files {
		name := string(rune('a'+i)) + "rtist"
		artists[i] = r.putTag(t, c.TagArtist, name)
		r.sidecarTags(t, f, c.RawTag{Text: "shenhe", Namespace: "character", Score: 1}, c.RawTag{Text: name, Namespace: "artist", Score: 1})
	}
	r.mergeAll(t)
	for i, f := range r.files {
		want := map[c.TagID]c.TagState{shenhe: c.TagSuggested, genshin: c.TagSuggested, artists[i]: c.TagSuggested}
		if got := r.states(t, f); !reflect.DeepEqual(got, want) {
			t.Fatalf("file %d: %v, want %v", i, got, want)
		}
	}
	must(t, r.lib.SettleTags(ctx, 0, r.files, []c.TagDecision{{Tag: shenhe, State: c.TagConfirmed}}))
	for i, f := range r.files {
		must(t, r.lib.SettleTags(ctx, 0, []c.FileID{f}, []c.TagDecision{{Tag: artists[i], State: c.TagConfirmed}}))
	}
	r.mergeAll(t)
	aliases, err := r.lib.Aliases(ctx)
	must(t, err)
	if len(aliases) != 0 {
		t.Errorf("aliases %+v", aliases)
	}
	related, err := r.lib.Related(ctx, shenhe)
	must(t, err)
	want := make([]c.TagCooccurrence, len(artists))
	for i, a := range artists {
		want[i] = c.TagCooccurrence{Tag: a, Files: 1}
	}
	if !reflect.DeepEqual(related, want) {
		t.Errorf("drawn by %+v, want %+v", related, want)
	}
}

func TestTheCensusPutsTheOldWrongAliasUnderSuspicion(t *testing.T) {
	r := newModelRig(t, 5)
	ctx := context.Background()
	shenhe := r.putTag(t, c.TagCharacter, "Shenhe")
	must(t, r.lib.PutAlias(ctx, 0, c.Alias{Text: "xyz", Tag: shenhe}))
	for _, f := range r.files[:4] {
		r.sidecarTags(t, f, c.RawTag{Text: "xyz", Namespace: "artist", Score: 1})
	}
	pixiv := r.files[4] // a plain tag list: xyz, bare
	r.sidecarTags(t, pixiv, c.RawTag{Text: "xyz", Score: 1})
	r.mergeAll(t)
	for _, f := range r.files[:4] {
		if _, ok := r.states(t, f)[shenhe]; ok || r.unsureOf(t, f, shenhe) || !r.hasNewName(t, "xyz") {
			t.Errorf("a stated artist reached Shenhe on file %d", f)
		}
	}
	if r.states(t, pixiv)[shenhe] != c.TagSuggested {
		t.Fatalf("before the census, the alias holds: %v", r.states(t, pixiv))
	}
	must(t, r.core.Census.Run(ctx, taggerRules(r.roles.Registry())))
	kinds, err := r.lib.NameKinds(ctx, []string{"xyz"})
	must(t, err)
	if want := []c.NameKind{{Key: "xyz", Kind: c.TagArtist, Files: 4}}; !reflect.DeepEqual(kinds["xyz"], want) {
		t.Errorf("name kinds %+v, want %+v", kinds, want)
	}
	if due, err := r.lib.IsMergeDue(ctx, pixiv); err != nil || !due {
		t.Fatalf("the file of the suspect alias is not due: %v %v", due, err)
	}
	r.mergeAll(t)
	if _, ok := r.states(t, pixiv)[shenhe]; ok || !r.unsureOf(t, pixiv, shenhe) {
		t.Errorf("under suspicion, Shenhe is still suggested: %v", r.states(t, pixiv))
	}
}

func TestTheCensusGuessesABareNamesKind(t *testing.T) {
	r := newModelRig(t, 4)
	ctx := context.Background()
	for _, f := range r.files[:3] {
		r.sidecarTags(t, f, c.RawTag{Text: "lena", Namespace: "cosplayer", Score: 1})
	}
	bare := r.files[3]
	r.sidecarTags(t, bare, c.RawTag{Text: "lena", Score: 1})
	r.mergeAll(t)
	must(t, r.core.Census.Run(ctx, taggerRules(r.roles.Registry())))
	r.mergeAll(t)
	items, err := r.lib.ReviewOf(ctx, bare)
	must(t, err)
	if len(items) != 1 || items[0].Type != c.TagPerson || items[0].KindSource != c.KindGuessed {
		t.Errorf("the bare name %+v", items)
	}
}
