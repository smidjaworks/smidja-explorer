package app

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"reflib/internal/api"
	"reflib/internal/merge"

	c "reflib/internal/contracts"
)

// The services of ADR 0049 (phase 4b WP5): each faulty path of
// docs/tagging-analysis.md §2 refused or made right, and the repairs.

// identityRig is a library of files with tags made directly in the store.
type identityRig struct {
	*modelRig
	tags   *TagService
	review *ReviewService
}

func newIdentityRig(t *testing.T, files int) *identityRig {
	t.Helper()
	r := newModelRig(t, files)
	return &identityRig{modelRig: r, tags: NewTagService(r.core), review: NewReviewService(r.core)}
}

// tag makes a tag of a kind.
func (r *identityRig) tag(t *testing.T, kind c.TagType, name string) c.TagID {
	t.Helper()
	id, err := r.lib.PutTag(context.Background(), 0, c.Tag{Type: kind, Name: name})
	must(t, err)
	return id
}

// sidecar gives a file a sidecar's raw tags, each "ns:text" or bare.
func (r *identityRig) sidecar(t *testing.T, file c.FileID, tags ...string) {
	t.Helper()
	raw := make([]c.RawTag, len(tags))
	for i, text := range tags {
		raw[i] = c.RawTag{Text: text, Score: 1}
	}
	payload, err := json.Marshal(raw)
	must(t, err)
	must(t, r.lib.PutEvidence(context.Background(), []c.Evidence{{
		File: file, Producer: c.ProducerSidecar, Model: "txt", Kind: c.EvidenceRawTags, Payload: payload,
	}}))
}

// aliasesOf are a tag's other names by text.
func (r *identityRig) aliasesOf(t *testing.T, tag c.TagID) []string {
	t.Helper()
	all, err := r.lib.Aliases(context.Background())
	must(t, err)
	out := []string{}
	for _, a := range all {
		if a.Tag == tag {
			out = append(out, a.Text)
		}
	}
	return out
}

// count is how many tags the library has.
func (r *identityRig) count(t *testing.T) int {
	t.Helper()
	all, err := r.lib.Tags(context.Background(), "")
	must(t, err)
	return len(all)
}

// A3: "Create the tag" with an existing tag's name made the key its alias
// silently. It is refused now, naming the tag, and nothing is made.
func TestCreateTagsNeverTakesAnExistingTag(t *testing.T) {
	r := newIdentityRig(t, 1)
	shenhe := r.tag(t, c.TagCharacter, "Shenhe")
	before := r.count(t)
	_, err := r.review.CreateTags([]api.NewTagDTO{
		{Key: "abc", Name: "abc", Kind: "artist"},
		{Key: "xyz", Name: " shenhe ", Kind: "character", KeepKey: true},
	})
	var e *api.APIError
	if refusal(err) != api.ReasonTagNameTaken || !errorAs(err, &e) || e.Values["tag"] != itoa(shenhe) {
		t.Fatalf("a taken name: %v", err)
	}
	if got := r.aliasesOf(t, shenhe); len(got) != 0 || r.count(t) != before {
		t.Errorf("Shenhe's aliases %v, %d tags; nothing is made", got, r.count(t)-before)
	}
	_, err = r.review.CreateTags([]api.NewTagDTO{{Key: "a", Name: "Ganyu", Kind: "character"}, {Key: "b", Name: "ganyu", Kind: "character"}})
	if refusal(err) != api.ReasonTagNameTaken || r.count(t) != before {
		t.Errorf("one name twice: %v", err)
	}
	if _, err := r.review.CreateTags([]api.NewTagDTO{{Key: "xyz", Name: "Shenhe", Kind: "artist"}}); err != nil {
		t.Errorf("the name in another kind: %v", err)
	}
}

// A new tag keeps its key as an other name only when asked, and a new
// character takes its series.
func TestCreateTagsKeepsTheKeyWhenTickedAndTheSeries(t *testing.T) {
	r := newIdentityRig(t, 1)
	fate, fgo := r.tag(t, c.TagSeries, "Fate/stay night"), r.tag(t, c.TagSeries, "Fate/Grand Order")
	general := r.tag(t, c.TagGeneral, "sword")
	made, err := r.review.CreateTags([]api.NewTagDTO{
		{Key: "saber (fate)", Name: "Saber", Kind: "character", KeepKey: true, Series: []int64{int64(fgo), int64(fate)}},
		{Key: "rin_(fate)", Name: "Rin", Kind: "character"},
	})
	must(t, err)
	if got := r.aliasesOf(t, c.TagID(made[0].ID)); !slices.Equal(got, []string{"saber (fate)"}) {
		t.Errorf("Saber's other names %v", got)
	}
	if got := r.aliasesOf(t, c.TagID(made[1].ID)); len(got) != 0 {
		t.Errorf("Rin's other names %v: not ticked", got)
	}
	if want := []int64{int64(fate), int64(fgo)}; !slices.Equal(made[0].Series, want) {
		t.Errorf("Saber's series %v, want %v", made[0].Series, want)
	}
	series, err := r.lib.Series(context.Background(), []c.TagID{c.TagID(made[0].ID)})
	must(t, err)
	if len(series[c.TagID(made[0].ID)]) != 2 {
		t.Errorf("stored series %v", series)
	}
	_, err = r.review.CreateTags([]api.NewTagDTO{{Key: "x", Name: "Archer", Kind: "character", Series: []int64{int64(general)}}})
	if refusal(err) != api.ReasonTagNotSeries {
		t.Errorf("a series that is none: %v", err)
	}
	_, err = r.review.CreateTags([]api.NewTagDTO{{Key: "y", Name: "y", Kind: "general", Series: []int64{int64(fate)}}})
	if refusal(err) != api.ReasonTagNotCharacter {
		t.Errorf("a series of a general tag: %v", err)
	}
}

// A4 and A2: a name a source stated as an artist is not kept as the other
// name of a character, nor mapped onto one.
func TestAStatedNameStaysInItsKind(t *testing.T) {
	r := newIdentityRig(t, 2)
	shenhe := r.tag(t, c.TagCharacter, "Shenhe")
	r.sidecar(t, r.files[0], "artist:xyz", "申鶴")
	r.sidecar(t, r.files[1], "artist:abc")
	r.mergeAll(t)
	page, err := r.review.Groups(string(c.ReviewUnresolved), api.ReviewQuery{}, 0, 10)
	must(t, err)
	for _, g := range page.Groups {
		if g.Key == "xyz" && (g.From == nil || g.From.Producer != c.ProducerSidecar || g.From.Text != "xyz" || g.From.Format != "txt") {
			t.Errorf("where xyz came from: %+v", g.From)
		}
		if g.Key == "xyz" && (g.KindSource != "stated" || g.KindReason != "") {
			t.Errorf("xyz's kind %q, %q: stated", g.KindSource, g.KindReason)
		}
		if g.Key == "申鶴" && (g.KindSource != "guessed" || g.KindReason != string(c.RuleGeneral)) {
			t.Errorf("申鶴's kind %q, %q: guessed as general", g.KindSource, g.KindReason)
		}
	}

	err = r.review.MapName("xyz", int64(shenhe))
	var e *api.APIError
	if refusal(err) != api.ReasonAliasKindMismatch || !errorAs(err, &e) ||
		e.Values["kind"] != "artist" || e.Values["tagKind"] != "character" || e.Values["name"] != "Shenhe" {
		t.Fatalf("a stated artist onto a character: %v", err)
	}
	if got := r.aliasesOf(t, shenhe); len(got) != 0 {
		t.Errorf("Shenhe's other names %v", got)
	}
	must(t, r.review.MapName("申鶴", int64(shenhe))) // a bare name: no obstacle
	if got := r.aliasesOf(t, shenhe); !slices.Equal(got, []string{"申鶴"}) {
		t.Errorf("Shenhe's other names %v", got)
	}
	made, err := r.review.CreateTags([]api.NewTagDTO{{Key: "abc", Name: "Ganyu", Kind: "character", KeepKey: true}})
	must(t, err)
	if got := r.aliasesOf(t, c.TagID(made[0].ID)); len(got) != 0 {
		t.Errorf("a stated artist kept as a character's other name: %v", got)
	}
	xyzArt := r.tag(t, c.TagArtist, "xyz art")
	must(t, r.review.MapName("xyz", int64(xyzArt)))
	if got := r.aliasesOf(t, xyzArt); !slices.Equal(got, []string{"xyz"}) {
		t.Errorf("the artist's other names %v", got)
	}
}

// A new name's group says the translated name it came with.
func TestANewNameCarriesItsPair(t *testing.T) {
	var g api.ReviewGroupDTO
	fillOrigin(&g, merge.Candidate{
		KindSource: c.KindGuessed, KindReason: c.RuleTagger,
		Pieces: []merge.Piece{{Producer: c.ProducerSidecar, Format: "json", Text: "申鶴"}},
		Raw:    []c.RawTag{{Text: "申鶴"}, {Text: "申鶴", Pair: "Shenhe"}},
	})
	if g.Pair != "Shenhe" || g.KindReason != string(c.RuleTagger) || g.From == nil || g.From.Text != "申鶴" {
		t.Errorf("group %+v", g)
	}
}

// A1: "Add a name" refuses another kind's name and a text the sources
// state as another kind, the second unless anyway.
func TestAddAliasRefusesAnotherThing(t *testing.T) {
	r := newIdentityRig(t, 1)
	ctx := context.Background()
	shenhe := r.tag(t, c.TagCharacter, "Shenhe")
	xyz := r.tag(t, c.TagArtist, "xyz")
	kaya := r.tag(t, c.TagPerson, "Kaya")
	must(t, r.lib.PutNameKinds(ctx, []c.NameKind{{Key: "def", Kind: c.TagArtist, Files: 34}, {Key: "申鶴", Kind: c.TagCharacter, Files: 3}}))

	err := r.tags.AddAlias(int64(shenhe), "XYZ", false)
	var e *api.APIError
	if refusal(err) != api.ReasonAliasIsTag || !errorAs(err, &e) || e.Values["tag"] != itoa(xyz) || e.Values["kind"] != "artist" {
		t.Errorf("an artist's name: %v", err)
	}
	if refusal(r.tags.AddAlias(int64(shenhe), "xyz", true)) != api.ReasonAliasIsTag {
		t.Error("anyway let another kind's name through")
	}
	err = r.tags.AddAlias(int64(shenhe), "def", false)
	if refusal(err) != api.ReasonAliasKindStated || !errorAs(err, &e) || e.Values["count"] != "34" || e.Values["kind"] != "artist" {
		t.Errorf("a stated artist: %v", err)
	}
	must(t, r.tags.AddAlias(int64(shenhe), "def", true))
	must(t, r.tags.AddAlias(int64(shenhe), "申鶴", false))
	must(t, r.tags.AddAlias(int64(kaya), "xyz", false)) // a person and an artist of one name
	list := managed(t, r.tags)[int64(shenhe)]
	if !slices.Equal(list.Aliases, []string{"def", "申鶴"}) || list.OtherNames[0].Origin != string(c.AliasManual) {
		t.Errorf("Shenhe's other names %+v", list.OtherNames)
	}
}

// A5: a merge of two kinds is refused; "Change the kind and merge" is one
// step; two characters keep the series of both.
func TestMergeStaysInOneKind(t *testing.T) {
	r := newIdentityRig(t, 1)
	shenhe, def := r.tag(t, c.TagCharacter, "Shenhe"), r.tag(t, c.TagArtist, "def")
	err := r.tags.Merge(int64(def), int64(shenhe))
	var e *api.APIError
	if refusal(err) != api.ReasonTagMergeKind || !errorAs(err, &e) || e.Values["kind"] != "artist" || e.Values["intoKind"] != "character" {
		t.Fatalf("an artist into a character: %v", err)
	}
	if got := r.aliasesOf(t, shenhe); len(got) != 0 {
		t.Errorf("Shenhe's other names %v", got)
	}
	gen := r.tag(t, c.TagGeneral, "shenhe")
	must(t, r.tags.ChangeKindAndMerge(int64(gen), int64(shenhe)))
	if r.count(t) != 2+seeded(t, r) {
		t.Errorf("the general tag was not merged")
	}

	g1, g2 := r.tag(t, c.TagSeries, "Genshin Impact"), r.tag(t, c.TagSeries, "Honkai")
	other := r.tag(t, c.TagCharacter, "shenhe genshin")
	must(t, r.tags.SetSeries(int64(shenhe), []int64{int64(g1)}))
	must(t, r.tags.SetSeries(int64(other), []int64{int64(g2), int64(g1)}))
	must(t, r.tags.Merge(int64(other), int64(shenhe)))
	if got := managed(t, r.tags)[int64(shenhe)].Series; !slices.Equal(got, []int64{int64(g1), int64(g2)}) {
		t.Errorf("Shenhe's series %v", got)
	}
}

// seeded is how many medium tags a new library is seeded with.
func seeded(t *testing.T, r *identityRig) int {
	t.Helper()
	media, err := r.lib.Tags(context.Background(), c.TagMedium)
	must(t, err)
	return len(media)
}

// Several series round trip and undo as one step.
func TestSeveralSeriesUndo(t *testing.T) {
	r := newIdentityRig(t, 1)
	saber := r.tag(t, c.TagCharacter, "Saber")
	fate, fgo := r.tag(t, c.TagSeries, "Fate"), r.tag(t, c.TagSeries, "FGO")
	must(t, r.tags.SetSeries(int64(saber), []int64{int64(fgo), int64(fate), int64(fate)}))
	if got := managed(t, r.tags); !slices.Equal(got[int64(saber)].Series, []int64{int64(fate), int64(fgo)}) || got[int64(fate)].Characters != 1 {
		t.Errorf("after setting: %+v, %+v", got[int64(saber)], got[int64(fate)])
	}
	_, err := NewUndoService(r.core).Undo()
	must(t, err)
	if got := managed(t, r.tags)[int64(saber)].Series; len(got) != 0 {
		t.Errorf("after the undo: %v", got)
	}
}

// The repair (ADR 0049 §7): a wrong other name made before 0049 is listed,
// split off as an artist in one undo step, and the confirmed files that
// lose their support are asked again.
func TestSplitAliasIsOneUndoStep(t *testing.T) {
	r := newIdentityRig(t, 3)
	ctx := context.Background()
	shenhe := r.tag(t, c.TagCharacter, "Shenhe")
	must(t, r.lib.PutAlias(ctx, 0, c.Alias{Text: "xyz", Tag: shenhe})) // made before 0049
	must(t, r.lib.PutNameKinds(ctx, []c.NameKind{{Key: "xyz", Kind: c.TagArtist, Files: 34}}))
	r.sidecar(t, r.files[0], "xyz")           // only the wrong alias gives Shenhe
	r.sidecar(t, r.files[1], "xyz", "shenhe") // its own name too
	r.sidecar(t, r.files[2], "xyz")
	must(t, r.lib.SetState(ctx, 0, r.files[:2], shenhe, c.TagConfirmed))
	r.mergeAll(t)

	checks, err := r.tags.AliasesToCheck()
	must(t, err)
	want := []api.AliasCheckDTO{{Text: "xyz", Tag: int64(shenhe), Reason: api.AliasCheckLegacy, Kind: "artist", Count: 34}}
	if !reflect.DeepEqual(checks, want) {
		t.Errorf("to check %+v, want %+v", checks, want)
	}
	if got := managed(t, r.tags)[int64(shenhe)].OtherNames; len(got) != 1 || !got[0].Suspect {
		t.Errorf("Shenhe's other names %+v: under suspicion", got)
	}

	made, err := r.tags.SplitAlias(int64(shenhe), "xyz", "artist", "xyz")
	must(t, err)
	if made.Type != "artist" || made.Name != "xyz" || len(r.aliasesOf(t, shenhe)) != 0 {
		t.Fatalf("made %+v; Shenhe's other names %v", made, r.aliasesOf(t, shenhe))
	}
	page, err := r.review.Groups(string(c.ReviewRecheck), api.ReviewQuery{}, 0, 10)
	must(t, err)
	if page.Total != 1 || page.Groups[0].Files != 1 || page.Groups[0].Name != "xyz" || page.Groups[0].Tags[0] != int64(shenhe) {
		t.Fatalf("Check again %+v", page)
	}
	files, err := r.review.GroupFiles(string(c.ReviewRecheck), page.Groups[0].Key)
	must(t, err)
	if len(files) != 1 || files[0].File != int64(r.files[0]) {
		t.Errorf("Check again on %+v, want the file whose support went", files)
	}
	if counts, _ := r.review.Counts(); counts.Recheck != 1 {
		t.Errorf("counts %+v", counts)
	}
	r.mergeAll(t)
	if counts, _ := r.review.Counts(); counts.Recheck != 1 {
		t.Errorf("the merge took Check again away: %+v", counts)
	}

	_, err = NewUndoService(r.core).Undo()
	must(t, err)
	if got := r.aliasesOf(t, shenhe); !slices.Equal(got, []string{"xyz"}) {
		t.Errorf("after the undo Shenhe's other names %v", got)
	}
	if _, ok := managed(t, r.tags)[made.ID]; ok {
		t.Error("the new tag stayed after the undo")
	}
	if counts, _ := r.review.Counts(); counts.Recheck != 0 {
		t.Errorf("Check again of a split undone stayed: %+v", counts)
	}

	_, err = NewUndoService(r.core).Redo()
	must(t, err)
	if counts, _ := r.review.Counts(); counts.Recheck != 1 {
		t.Errorf("the redo did not bring Check again back: %+v", counts)
	}
}

// Check again answered: kept leaves the tag confirmed, Take off takes it
// off; the items go either way.
func TestRecheckKeepsOrTakesOff(t *testing.T) {
	r := newIdentityRig(t, 2)
	ctx := context.Background()
	shenhe := r.tag(t, c.TagCharacter, "Shenhe")
	must(t, r.lib.PutAlias(ctx, 0, c.Alias{Text: "xyz", Tag: shenhe}))
	r.sidecar(t, r.files[0], "xyz")
	r.sidecar(t, r.files[1], "xyz")
	must(t, r.lib.SetState(ctx, 0, r.files, shenhe, c.TagConfirmed))
	r.mergeAll(t)
	_, err := r.tags.SplitAlias(int64(shenhe), "xyz", "artist", "")
	must(t, err)

	must(t, r.review.Recheck([]int64{int64(r.files[0])}, int64(shenhe), true))
	must(t, r.review.Recheck([]int64{int64(r.files[1])}, int64(shenhe), false))
	if counts, _ := r.review.Counts(); counts.Recheck != 0 {
		t.Errorf("counts %+v", counts)
	}
	state := func(f c.FileID) c.TagState {
		as, err := r.lib.Assignments(ctx, f)
		must(t, err)
		for _, a := range as {
			if a.Tag == shenhe {
				return a.State
			}
		}
		return ""
	}
	if state(r.files[0]) != c.TagConfirmed || state(r.files[1]) == c.TagConfirmed {
		t.Errorf("kept %q, taken off %q", state(r.files[0]), state(r.files[1]))
	}
}

// "It is the same" takes a row out of Other names to check until its count
// doubles, in one undo step.
func TestKeepAliasUntilItsCountDoubles(t *testing.T) {
	r := newIdentityRig(t, 1)
	ctx := context.Background()
	shenhe := r.tag(t, c.TagCharacter, "Shenhe")
	must(t, r.lib.PutAlias(ctx, 0, c.Alias{Text: "shenhe art", Tag: shenhe, Origin: c.AliasManual}))
	must(t, r.lib.PutNameKinds(ctx, []c.NameKind{{Key: "shenhe art", Kind: c.TagArtist, Files: 3}}))
	listed := func() int {
		checks, err := r.tags.AliasesToCheck()
		must(t, err)
		return len(checks)
	}
	if listed() != 1 {
		t.Fatal("the stated artist is not listed")
	}
	if refusal(r.tags.KeepAlias(int64(shenhe), "nobody")) != api.ReasonAliasUnknown {
		t.Error("kept an alias the tag has not")
	}
	must(t, r.tags.KeepAlias(int64(shenhe), "Shenhe_Art"))
	if listed() != 0 {
		t.Error("listed after It is the same")
	}
	must(t, r.lib.PutNameKinds(ctx, []c.NameKind{{Key: "shenhe art", Kind: c.TagArtist, Files: 5}}))
	if listed() != 0 {
		t.Error("listed again before the count doubled")
	}
	must(t, r.lib.PutNameKinds(ctx, []c.NameKind{{Key: "shenhe art", Kind: c.TagArtist, Files: 6}}))
	if listed() != 1 {
		t.Error("not listed again once the count doubled")
	}
	must(t, r.lib.PutNameKinds(ctx, []c.NameKind{{Key: "shenhe art", Kind: c.TagArtist, Files: 3}}))
	_, err := NewUndoService(r.core).Undo()
	must(t, err)
	if listed() != 1 {
		t.Error("the undo of It is the same left it out")
	}
}

// Shenhe drawn by five artists (ADR 0049 §12): her other names stay empty
// and "Drawn by" lists the artists, the most files first.
func TestRelatedListsWhoDrewACharacter(t *testing.T) {
	r := newIdentityRig(t, 6)
	ctx := context.Background()
	shenhe, ganyu := r.tag(t, c.TagCharacter, "Shenhe"), r.tag(t, c.TagCharacter, "Ganyu")
	genshin := r.tag(t, c.TagSeries, "Genshin Impact")
	must(t, r.tags.SetSeries(int64(shenhe), []int64{int64(genshin)}))
	must(t, r.lib.SetState(ctx, 0, r.files, shenhe, c.TagConfirmed))
	must(t, r.lib.SetState(ctx, 0, r.files, genshin, c.TagConfirmed))
	must(t, r.lib.SetState(ctx, 0, r.files[:1], ganyu, c.TagConfirmed))
	artists := make([]c.TagID, 5)
	for i, name := range []string{"xyz", "abc", "def", "ghi", "jkl"} {
		artists[i] = r.tag(t, c.TagArtist, name)
		must(t, r.lib.SetState(ctx, 0, r.files[i:i+1], artists[i], c.TagConfirmed))
	}
	must(t, r.lib.SetState(ctx, 0, r.files[5:], artists[0], c.TagConfirmed))

	got, err := r.tags.Related(int64(shenhe))
	must(t, err)
	byCode := map[string]api.RelationDTO{}
	for _, rel := range got {
		byCode[rel.Relation] = rel
	}
	drawn := byCode["drawn_by"].Tags
	if len(drawn) != 5 || drawn[0] != (api.RelatedDTO{Tag: int64(artists[0]), Files: 2}) || drawn[1].Files != 1 {
		t.Errorf("drawn by %+v", drawn)
	}
	if s := byCode["series"].Tags; len(s) != 1 || s[0] != (api.RelatedDTO{Tag: int64(genshin), Files: 6}) {
		t.Errorf("series %+v", s)
	}
	if w := byCode["appears_with"].Tags; len(w) != 1 || w[0].Tag != int64(ganyu) {
		t.Errorf("appears with %+v", w)
	}
	if len(got) != 4 || len(byCode["cosplayed_by"].Tags) != 0 {
		t.Errorf("relations %+v", got)
	}
	if a := managed(t, r.tags)[int64(shenhe)].Aliases; len(a) != 0 {
		t.Errorf("Shenhe's other names %v", a)
	}
	draws, err := r.tags.Related(int64(artists[0]))
	must(t, err)
	if len(draws) != 2 || draws[0].Relation != "draws" || draws[0].Tags[0].Tag != int64(shenhe) || draws[1].Kind != "series" {
		t.Errorf("the artist draws %+v", draws)
	}
	chars, err := r.tags.Related(int64(genshin))
	must(t, err)
	if chars[0].Relation != "characters" || len(chars[0].Tags) != 1 || chars[0].Tags[0].Tag != int64(shenhe) {
		t.Errorf("the series' characters %+v", chars)
	}
}

// A6: a cross-kind alias is no possible duplicate, and a pair of two kinds
// says so.
func TestDuplicatesAcrossKinds(t *testing.T) {
	r := newIdentityRig(t, 1)
	shenhe := r.tag(t, c.TagCharacter, "Shenhe")
	gen := r.tag(t, c.TagGeneral, "shenhe")
	xyz := r.tag(t, c.TagArtist, "xyz")
	must(t, r.lib.PutAlias(context.Background(), 0, c.Alias{Text: "xyz", Tag: shenhe}))
	got, err := r.tags.Duplicates()
	must(t, err)
	want := []api.TagPairDTO{{A: int64(shenhe), B: int64(gen), Reason: "kind", Across: true}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("pairs %+v, want %+v (xyz %d is to check, not a duplicate)", got, want, xyz)
	}
}

// A7: an import skips an other name that is the name of a tag of another
// kind here, and one another tag has, and lists them.
func TestImportSkipsAliasesOfAnotherThing(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "Refs")
	must(t, os.MkdirAll(root, 0o755))
	rig := newExportRig(t, root)
	ctx := context.Background()
	_, err := rig.core.Lib.PutTag(ctx, 0, c.Tag{Type: c.TagArtist, Name: "xyz"})
	must(t, err)
	ganyu, err := rig.core.Lib.PutTag(ctx, 0, c.Tag{Type: c.TagCharacter, Name: "Ganyu"})
	must(t, err)
	must(t, rig.core.Lib.PutAlias(ctx, 0, c.Alias{Text: "taken", Tag: ganyu}))
	export := filepath.Join(dir, "e.jsonl")
	must(t, os.WriteFile(export, []byte(strings.Join([]string{
		`{"format":"reflib-export","version":2,"roots":[{"id":1,"path":"D:\\Refs","library":true,"files":0}],"counts":{"tags":1}}`,
		`{"type":"tag","id":1,"kind":"character","name":"Shenhe","aliases":["xyz","申鶴","taken"]}`,
	}, "\n")+"\n"), 0o644))
	rig.importInto(t, export)

	res := rig.core.exchangeNow().Import
	if res == nil || res.AliasesSkipped != 2 {
		t.Fatalf("result %+v", res)
	}
	reasons := []string{res.SkippedAliases[0].Reason, res.SkippedAliases[1].Reason}
	if !slices.Equal(reasons, []string{api.ReasonAliasIsTag, api.ReasonAliasTaken}) || res.SkippedAliases[0].Kind != "character" {
		t.Errorf("skipped %+v", res.SkippedAliases)
	}
	aliases, err := rig.core.Lib.Aliases(ctx)
	must(t, err)
	for _, a := range aliases {
		if a.Text == "申鶴" && a.Origin != c.AliasImport {
			t.Errorf("the imported alias %+v", a)
		}
		if a.Text == "xyz" {
			t.Errorf("the artist's name became an other name: %+v", a)
		}
	}
}

// errorAs is errors.As for an API error.
func errorAs(err error, e **api.APIError) bool { return errors.As(err, e) }

// itoa is a tag's ID as an error's values give it.
func itoa(id c.TagID) string { return strconv.FormatInt(int64(id), 10) }
