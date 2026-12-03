package merge

import (
	"testing"

	c "reflib/internal/contracts"
)

// The description model's answers in the merge (ADR 0036, 0012 step 3).

const rimLight c.TagID = 7

// described is the test vocabulary with a described tag.
func described(description string) *Vocabulary {
	return NewVocabulary([]c.Tag{
		{ID: miku, Type: c.TagCharacter, Name: "Hatsune Miku"},
		{ID: portrait, Type: c.TagGeneral, Name: "portrait"},
		{ID: rimLight, Type: c.TagGeneral, Name: "rim light", Description: description},
	}, []c.Alias{{Text: "miku hatsune", Tag: miku}}, nil)
}

// checkRow is the matcher's answer: each tag with its score, checked
// against the description.
func checkRow(t *testing.T, description string, tags []c.TagID, scores []uint16) c.Evidence {
	descs := make([]uint32, len(tags))
	for i := range descs {
		descs[i] = c.DescriptionHash(description)
	}
	return c.Evidence{
		Producer: c.ProducerMatcher, Model: "cap-v1", Kind: c.EvidenceTagScores,
		Payload: payload(t, c.TagScores{Tags: tags, Scores: scores, Descs: descs}),
	}
}

// resolvedRow is the resolver's answer: each key with its tag.
func resolvedRow(t *testing.T, keys []string, tags []c.TagID) c.Evidence {
	return c.Evidence{Producer: c.ProducerResolver, Model: "cap-v1", Kind: c.EvidenceResolved, Payload: payload(t, c.Resolved{Keys: keys, Tags: tags})}
}

const edge = "A bright edge of light along the outline of the subject."

func TestTheMatchersYesIsASuggestionAtTheCapOfItsRank(t *testing.T) {
	v := described(edge)
	got := Merge(c.MergeInput{Evidence: []c.Evidence{checkRow(t, edge, []c.TagID{rimLight, portrait}, []uint16{1000, 0})}}, v, DefaultRules())
	if len(got.Assignments) != 1 || got.Assignments[0].Tag != rimLight || !near(got.Assignments[0].Confidence, 0.6) {
		t.Fatalf("a yes: %+v", got.Assignments)
	}
	if got.Assignments[0].Producers[0] != c.ProducerMatcher || len(got.Review) != 0 {
		t.Errorf("the no wrote something, or the producer is wrong: %+v", got)
	}
}

func TestAChangedDescriptionMakesTheCheckStale(t *testing.T) {
	ev := []c.Evidence{checkRow(t, edge, []c.TagID{rimLight}, []uint16{1000})}
	if got := confidenceOf(Candidates(ev, described("Light from behind the subject."), DefaultRules()), rimLight); got != -1 {
		t.Errorf("a check against the old description counts: %v", got)
	}
}

func TestTheResolverMapsANewNameWhileItIsOne(t *testing.T) {
	ev := []c.Evidence{
		sidecar(t, "txt", raw("rim_lighting")),
		resolvedRow(t, []string{"rim lighting", "something else"}, []c.TagID{rimLight, 0}),
	}
	got := Merge(c.MergeInput{Evidence: ev}, described(edge), DefaultRules())
	// the sidecar's 0.8 as a new name; the resolver's 0.75 of it
	if len(got.Assignments) != 1 || got.Assignments[0].Tag != rimLight || !near(got.Assignments[0].Confidence, 0.6) {
		t.Fatalf("the mapped name: %+v", got.Assignments)
	}
	if len(got.Review) != 1 || got.Review[0].Kind != c.ReviewUnresolved {
		t.Errorf("the new name is not kept for the owner: %+v", got.Review)
	}
	// Once an other name maps it, the name is no new name: the resolver's
	// choice no longer counts.
	v := NewVocabulary([]c.Tag{{ID: rimLight, Type: c.TagGeneral, Name: "rim light"}, {ID: portrait, Type: c.TagGeneral, Name: "portrait"}},
		[]c.Alias{{Text: "rim lighting", Tag: portrait}}, nil)
	got = Merge(c.MergeInput{Evidence: ev}, v, DefaultRules())
	if confidenceOf(Candidates(ev, v, DefaultRules()), rimLight) != -1 || len(got.Assignments) != 1 || got.Assignments[0].Tag != portrait {
		t.Errorf("an answered name counted after it was mapped: %+v", got.Assignments)
	}
}

func TestTheResolverKeepsAStatedKindsFamily(t *testing.T) {
	ev := []c.Evidence{
		sidecar(t, "json", c.RawTag{Text: "miku", Namespace: "character", Score: 1}),
		resolvedRow(t, []string{"miku"}, []c.TagID{portrait}),
	}
	if got := confidenceOf(Candidates(ev, described(edge), DefaultRules()), portrait); got != -1 {
		t.Errorf("a character mapped to a general tag: %v", got)
	}
}

func TestAWeakNameMappedIsNotSure(t *testing.T) {
	ev := []c.Evidence{xmpSubjects(t, "rim_lighting"), resolvedRow(t, []string{"rim lighting"}, []c.TagID{rimLight})}
	got := Merge(c.MergeInput{Evidence: ev}, described(edge), DefaultRules())
	if len(got.Assignments) != 0 || !hasUnsure(got.Review, rimLight, 0.7*0.75) {
		t.Errorf("a keyword's 0.7 mapped: %+v", got)
	}
}

func hasUnsure(items []c.ReviewItem, tag c.TagID, score float64) bool {
	for _, it := range items {
		if it.Kind == c.ReviewUnsure && it.Key == c.ReviewKey([]c.TagID{tag}) && near(it.Score, score) {
			return true
		}
	}
	return false
}

func TestTheCandidatesOfALeftover(t *testing.T) {
	a := described(edge).Alike()
	names := func(tags []c.Tag) []string {
		var out []string
		for _, tg := range tags {
			out = append(out, tg.Name)
		}
		return out
	}
	cases := []struct {
		key    string
		kind   c.TagType
		source c.KindSource
		want   []string
	}{
		{"rim lighting", c.TagGeneral, c.KindGuessed, []string{"rim light"}},
		{"hatsune miku (vocaloid)", c.TagCharacter, c.KindStated, []string{"Hatsune Miku"}},
		{"hatsunemiku", c.TagCharacter, c.KindStated, []string{"Hatsune Miku"}},
		{"miku", c.TagGeneral, c.KindStated, nil}, // only a character has the word
		{"the light", c.TagGeneral, c.KindGuessed, []string{"rim light"}},
		{"xyz", c.TagGeneral, c.KindGuessed, nil},
	}
	for _, tc := range cases {
		got := names(a.Candidates(tc.key, tc.kind, tc.source))
		if len(got) != len(tc.want) || (len(got) > 0 && got[0] != tc.want[0]) {
			t.Errorf("%q: %v, want %v", tc.key, got, tc.want)
		}
	}
}

func TestLeftoversAreTheUnansweredNamesWithCandidates(t *testing.T) {
	items := []c.ReviewItem{
		{Kind: c.ReviewUnresolved, Key: "rim lighting", Type: c.TagGeneral, Proposed: &c.Tag{Name: "rim lighting"}},
		{Kind: c.ReviewUnresolved, Key: "xyz", Type: c.TagGeneral},
		{Kind: c.ReviewUnresolved, Key: "miku hatsune san", Type: c.TagCharacter, KindSource: c.KindStated},
		{Kind: c.ReviewUnsure, Key: ",3,"},
	}
	got, none := described(edge).Alike().Leftovers(items, map[string]bool{"miku hatsune san": true})
	if len(got) != 1 || got[0].Key != "rim lighting" || got[0].Candidates[0].ID != rimLight || len(none) != 1 || none[0] != "xyz" {
		t.Errorf("the leftovers: %+v, none %v", got, none)
	}
	ev := []c.Evidence{resolvedRow(t, []string{"rim lighting", "xyz"}, []c.TagID{0, 0})}
	if Unanswered(ev, items[:2]) || !Unanswered(ev, items) {
		t.Error("the unanswered names are wrong")
	}
}

func TestTheResolversPieceSaysWhereTheNameCameFrom(t *testing.T) {
	ev := []c.Evidence{
		sidecar(t, "txt", raw("rim_lighting")),
		resolvedRow(t, []string{"rim lighting"}, []c.TagID{rimLight}),
	}
	for _, cand := range Candidates(ev, described(edge), DefaultRules()) {
		if cand.Tag != rimLight {
			continue
		}
		p := cand.Pieces[0]
		if p.Producer != c.ProducerResolver || p.Text != "rim_lighting" || p.Source != c.ProducerSidecar || p.Format != "txt" {
			t.Errorf("the resolver's piece: %+v", p)
		}
		return
	}
	t.Fatal("the mapped name is not a candidate")
}
