package merge

import (
	"reflect"
	"testing"
	"time"

	c "reflib/internal/contracts"
)

// The golden cases of ADR 0049 §12.

const (
	shenhe   c.TagID = 101
	genshin  c.TagID = 102
	saber    c.TagID = 103
	fsn      c.TagID = 104
	fgo      c.TagID = 105
	photoTag c.TagID = 106
	illust   c.TagID = 107
	cosplay  c.TagID = 108
	lena     c.TagID = 109
	photog   c.TagID = 110
	roseChar c.TagID = 111
	roseGen  c.TagID = 112
	firstArt c.TagID = 120 // the five artists: 120 to 124
)

var fiveArtists = []string{"abc", "def", "ghi", "jkl", "mno"}

// checked is when the owner answered "It is the same".
var checked = time.Unix(1_800_000_000, 0)

// identityTags are the tags of the golden cases.
func identityTags() []c.Tag {
	tags := []c.Tag{
		{ID: shenhe, Type: c.TagCharacter, Name: "Shenhe", Series: []c.TagID{genshin}},
		{ID: genshin, Type: c.TagSeries, Name: "Genshin Impact"},
		{ID: saber, Type: c.TagCharacter, Name: "Saber", Series: []c.TagID{fsn, fgo}},
		{ID: fsn, Type: c.TagSeries, Name: "Fate/stay night"},
		{ID: fgo, Type: c.TagSeries, Name: "Fate/Grand Order"},
		{ID: photoTag, Type: c.TagMedium, Name: "photo"},
		{ID: illust, Type: c.TagMedium, Name: "illustration"},
		{ID: cosplay, Type: c.TagSubject, Name: "cosplay"},
		{ID: lena, Type: c.TagPerson, Name: "Lena"},
		{ID: photog, Type: c.TagArtist, Name: "Photog"},
		{ID: roseChar, Type: c.TagCharacter, Name: "Rose"},
		{ID: roseGen, Type: c.TagGeneral, Name: "rose"},
	}
	for i, name := range fiveArtists {
		tags = append(tags, c.Tag{ID: firstArt + c.TagID(i), Type: c.TagArtist, Name: name})
	}
	return tags
}

// identityVocab is the golden cases' vocabulary with these aliases.
func identityVocab(aliases ...c.Alias) *Vocabulary {
	return NewVocabulary(identityTags(), aliases, nil)
}

// mediumVocab is a vocabulary of two media and a general tag.
func mediumVocab() *Vocabulary {
	return NewVocabulary([]c.Tag{
		{ID: photoTag, Type: c.TagMedium, Name: "photo"},
		{ID: illust, Type: c.TagMedium, Name: "illustration"},
		{ID: portrait, Type: c.TagGeneral, Name: "portrait"},
	}, nil, nil)
}

func ns(namespace, text string) c.RawTag { return c.RawTag{Text: text, Namespace: namespace, Score: 1} }

// mergeTwice merges a file twice and fails when the two differ.
func mergeTwice(t *testing.T, in c.MergeInput, v *Vocabulary, r Rules) c.MergeResult {
	t.Helper()
	first := Merge(in, v, r)
	if again := Merge(in, v, r); !reflect.DeepEqual(first, again) {
		t.Fatalf("a second merge differs:\n%+v\n%+v", first, again)
	}
	return first
}

// newNameOf is the new-name item of a key, failing when there is none.
func newNameOf(t *testing.T, got c.MergeResult, key string) c.ReviewItem {
	t.Helper()
	for _, item := range got.Review {
		if item.Kind == c.ReviewUnresolved && item.Key == key {
			return item
		}
	}
	t.Fatalf("no new name %q in %+v", key, got.Review)
	return c.ReviewItem{}
}

// hasCandidate says whether a merge proposes a tag in any way.
func hasCandidate(got c.MergeResult, tag c.TagID) bool {
	for _, a := range got.Assignments {
		if a.Tag == tag {
			return true
		}
	}
	for _, item := range got.Review {
		for _, cand := range item.Candidates {
			if cand.Tag == tag {
				return true
			}
		}
	}
	return false
}

func TestShenheDrawnByFiveArtists(t *testing.T) {
	v := identityVocab()
	for i, name := range fiveArtists {
		ev := []c.Evidence{sidecar(t, "json", ns("character", "shenhe"), ns("artist", name))}
		got := mergeTwice(t, c.MergeInput{Evidence: ev}, v, DefaultRules())
		wantSuggestions(t, got, map[c.TagID]float64{shenhe: 0.8, genshin: 0.8, firstArt + c.TagID(i): 0.8})
		if len(got.Review) != 0 {
			t.Errorf("%s: items %+v", name, got.Review)
		}
	}
	if len(v.aliases) != 0 {
		t.Errorf("the merge wrote an alias: %v", v.aliases)
	}
}

func TestACollaboration(t *testing.T) {
	ev := []c.Evidence{sidecar(t, "json", ns("artist", "abc"), ns("artist", "def"))}
	got := mergeTwice(t, c.MergeInput{Evidence: ev}, identityVocab(), DefaultRules())
	wantSuggestions(t, got, map[c.TagID]float64{firstArt: 0.8, firstArt + 1: 0.8})
	if len(got.Review) != 0 {
		t.Errorf("a collaboration is no conflict: %+v", got.Review)
	}
	decided := []c.TagAssignment{{Tag: firstArt, State: c.TagConfirmed}}
	got = mergeTwice(t, c.MergeInput{Evidence: ev, Decided: decided}, identityVocab(), DefaultRules())
	wantSuggestions(t, got, map[c.TagID]float64{firstArt + 1: 0.8})
}

// The alias an owner made before ADR 0049: the artist xyz as another name
// of Shenhe.
var wrongAlias = c.Alias{Text: "xyz", Tag: shenhe, Origin: c.AliasLegacy}

func TestTheOldWrongAlias(t *testing.T) {
	v := identityVocab(wrongAlias)
	md5 := "0123456789abcdef0123456789abcdef"
	for name, ev := range map[string][]c.Evidence{
		"artist:xyz":      {sidecar(t, "txt", raw("artist:xyz"))},
		"a JSON artist":   {claim(t, c.ProducerSidecar, "json", c.SourceClaim{Artist: "xyz"})},
		"drawn_by_xyz":    danbooru(t, "__1girl_drawn_by_xyz__"+md5+".png"),
		"a bare xyz too":  {claim(t, c.ProducerSidecar, "json", c.SourceClaim{Artist: "xyz"}), sidecar(t, "txt", raw("xyz"))},
		"the three again": append(danbooru(t, "__1girl_drawn_by_xyz__"+md5+".png"), sidecar(t, "txt", raw("artist:xyz"))),
	} {
		got := mergeTwice(t, c.MergeInput{Evidence: ev}, v, DefaultRules())
		if hasCandidate(got, shenhe) {
			t.Errorf("%s: Shenhe is a candidate: %+v", name, got)
		}
		item := newNameOf(t, got, "xyz")
		if item.Type != c.TagArtist || item.KindSource != c.KindStated || item.Proposed.Type != c.TagArtist {
			t.Errorf("%s: the new name %+v", name, item)
		}
	}
}

func TestAnAliasUnderSuspicionIsNotSure(t *testing.T) {
	stated := map[string][]c.NameKind{"xyz": {{Key: "xyz", Kind: c.TagArtist, Files: 34}}}
	checks := AliasChecks(AliasCheckInput{Tags: identityTags(), Aliases: []c.Alias{wrongAlias}, Stated: stated})
	if want := []AliasCheck{{Text: "xyz", Tag: shenhe, Reason: CheckLegacy, Count: 34, Kind: c.TagArtist}}; !reflect.DeepEqual(checks, want) {
		t.Fatalf("checks %+v, want %+v", checks, want)
	}
	v := identityVocab(wrongAlias)
	ev := []c.Evidence{sidecar(t, "txt", raw("xyz"), raw("xyz")), sidecar(t, "json", raw("xyz"))}
	wantSuggestions(t, mergeTwice(t, c.MergeInput{Evidence: ev}, v, DefaultRules()), map[c.TagID]float64{shenhe: 0.8, genshin: 0.8})
	v.Suspect(checks)
	got := mergeTwice(t, c.MergeInput{Evidence: ev}, v, DefaultRules())
	wantSuggestions(t, got, nil)
	wantUnsure(t, got, map[c.TagID]float64{shenhe: DefaultRules().Suggest - heldUnder})
}

func TestTheAliasChecks(t *testing.T) {
	tags := identityTags()
	aliases := []c.Alias{
		{Text: "shenhe (genshin impact)", Tag: shenhe, Origin: c.AliasReview},  // a site's spelling: fine
		{Text: "abc", Tag: photog, Origin: c.AliasManual},                      // an artist's name: fine
		{Text: "lena", Tag: photog, Origin: c.AliasManual},                     // a person's name on an artist: fine
		{Text: "lena cos", Tag: lena, Origin: c.AliasImport},                   // an account on a person: fine
		{Text: "rose", Tag: shenhe, Origin: c.AliasManual},                     // a character's and a general tag's name
		{Text: "kemono", Tag: cosplay, Origin: c.AliasReview},                  // stated general, a subject: fine
		{Text: "zzz", Tag: genshin, Origin: c.AliasManual},                     // stated as an artist
		{Text: "www", Tag: genshin, Origin: c.AliasManual},                     // stated as a series, and as a person
		{Text: "genshin daily", Tag: genshin},                                  // an account on a series
		{Text: "yyy", Tag: genshin, Origin: c.AliasManual, CheckedAt: checked}, // kept at 5, now 9
		{Text: "vvv", Tag: genshin, Origin: c.AliasManual, CheckedAt: checked}, // kept at 5, now 10
		{Text: "uuu", Tag: genshin, Origin: c.AliasManual, CheckedAt: checked}, // kept, no count kept
		{Text: "ttt", Tag: 999},                                                // of no tag
	}
	stated := map[string][]c.NameKind{
		"kemono": {{Key: "kemono", Kind: c.TagGeneral, Files: 9}},
		"zzz":    {{Key: "zzz", Kind: c.TagArtist, Files: 5}, {Key: "zzz", Kind: c.TagSeries, Files: 2}},
		"www":    {{Key: "www", Kind: c.TagSeries, Files: 4}, {Key: "www", Kind: c.TagPerson, Files: 3}},
		"yyy":    {{Key: "yyy", Kind: c.TagArtist, Files: 9}},
		"vvv":    {{Key: "vvv", Kind: c.TagArtist, Files: 10}},
		"uuu":    {{Key: "uuu", Kind: c.TagArtist, Files: 50}},
		"ttt":    {{Key: "ttt", Kind: c.TagArtist, Files: 50}},
	}
	in := AliasCheckInput{
		Tags: tags, Aliases: aliases, Stated: stated,
		Accounts: map[string]bool{"lena cos": true, "genshin daily": true},
		Kept:     map[string]int{"yyy": 5, "vvv": 5},
	}
	want := []AliasCheck{
		{Text: "rose", Tag: shenhe, Reason: CheckOtherKindName, Kind: c.TagGeneral, Other: roseGen},
		{Text: "genshin daily", Tag: genshin, Reason: CheckSiteAccount, Kind: c.TagArtist},
		{Text: "vvv", Tag: genshin, Reason: CheckStatedKind, Count: 10, Kind: c.TagArtist},
		{Text: "www", Tag: genshin, Reason: CheckStatedKind, Count: 3, Kind: c.TagPerson},
		{Text: "zzz", Tag: genshin, Reason: CheckStatedKind, Count: 5, Kind: c.TagArtist},
	}
	if got := AliasChecks(in); !reflect.DeepEqual(got, want) {
		t.Errorf("checks\n got %+v\nwant %+v", got, want)
	}
}

func TestALegacyAliasStatedAsAnArtist(t *testing.T) {
	legacy := c.Alias{Text: "abc", Tag: shenhe}
	stated := map[string][]c.NameKind{"abc": {{Key: "abc", Kind: c.TagArtist, Files: 34}}}
	got := AliasChecks(AliasCheckInput{Tags: identityTags(), Aliases: []c.Alias{legacy}, Stated: stated})
	want := []AliasCheck{{Text: "abc", Tag: shenhe, Reason: CheckLegacy, Count: 34, Kind: c.TagArtist}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestKindFamilies(t *testing.T) {
	for _, tc := range []struct {
		stated, kind c.TagType
		same, fits   bool
	}{
		{c.TagArtist, c.TagArtist, true, true},
		{c.TagGeneral, c.TagSubject, true, true},
		{c.TagMeta, c.TagMedium, true, true},
		{c.TagArtist, c.TagCharacter, false, false},
		{c.TagGeneral, c.TagCharacter, false, false},
		{c.TagPerson, c.TagArtist, false, true},
	} {
		if SameFamily(tc.stated, tc.kind) != tc.same || Fits(tc.stated, tc.kind) != tc.fits {
			t.Errorf("%s as %s: same %v, fits %v", tc.stated, tc.kind, SameFamily(tc.stated, tc.kind), Fits(tc.stated, tc.kind))
		}
	}
}

func TestBareNames(t *testing.T) {
	v := identityVocab(wrongAlias)
	t.Run("a bare name the file's artist has is that artist", func(t *testing.T) {
		ev := []c.Evidence{sidecar(t, "txt", raw("xyz")), claim(t, c.ProducerFilename, "", c.SourceClaim{Artist: "xyz", Confidence: 0.7})}
		got := mergeTwice(t, c.MergeInput{Evidence: ev}, v, DefaultRules())
		if hasCandidate(got, shenhe) || len(got.Review) != 1 {
			t.Fatalf("items %+v", got.Review)
		}
		if item := newNameOf(t, got, "xyz"); item.Type != c.TagArtist || !near(item.Score, 0.94) {
			t.Errorf("the artist %+v", item)
		}
	})
	t.Run("a bare name in two kinds is Not sure for each", func(t *testing.T) {
		ev := []c.Evidence{sidecar(t, "txt", raw("rose")), sidecar(t, "json", raw("Rose"))}
		got := mergeTwice(t, c.MergeInput{Evidence: ev}, v, DefaultRules())
		wantSuggestions(t, got, nil)
		held := DefaultRules().Suggest - heldUnder
		wantUnsure(t, got, map[c.TagID]float64{roseChar: held, roseGen: held})
	})
	t.Run("a stated kind finds only its own", func(t *testing.T) {
		ev := []c.Evidence{sidecar(t, "json", ns("character", "rose"))}
		wantSuggestions(t, mergeTwice(t, c.MergeInput{Evidence: ev}, v, DefaultRules()), map[c.TagID]float64{roseChar: 0.8})
	})
}

func TestACosplayPhoto(t *testing.T) {
	v := identityVocab()
	ev := []c.Evidence{
		sidecar(t, "json", ns("cosplayer", "lena"), ns("character", "shenhe"), raw("photo"), raw("cosplay")),
		{Producer: c.ProducerMetadata, Kind: c.EvidenceMetadata, Payload: payload(t, map[string]string{"exif.Artist": "Photog"})},
	}
	got := mergeTwice(t, c.MergeInput{Evidence: ev}, v, DefaultRules())
	wantSuggestions(t, got, map[c.TagID]float64{
		lena: 0.8, photog: 0.7, shenhe: 0.8, genshin: 0.8, photoTag: 0.8, cosplay: 0.8,
	})
	if len(got.Review) != 0 {
		t.Errorf("items %+v", got.Review)
	}
	// A Reddit account has no role: who posted it, a person on a photo.
	account := claim(t, c.ProducerOrigin, "", c.SourceClaim{Site: "reddit", Artist: "u_someone", Confidence: 0.5, Names: []c.RawTag{
		{Text: "u_someone", From: c.FromAccount, Site: "reddit"},
	}})
	cands := Candidates([]c.Evidence{account, sidecar(t, "txt", raw("photo"))}, v, DefaultRules())
	if cand := newCandidate(t, cands, "u someone"); cand.Type != c.TagPerson || cand.KindSource != c.KindGuessed ||
		cand.KindReason != c.RuleAccount {
		t.Errorf("an account on a photo: %+v", cand)
	}
	cands = Candidates([]c.Evidence{account}, v, DefaultRules())
	if cand := newCandidate(t, cands, "u someone"); cand.Type != c.TagArtist || cand.KindReason != c.RuleAccount {
		t.Errorf("an account elsewhere: %+v", cand)
	}
}

// newCandidate is the new name of a key among candidates.
func newCandidate(t *testing.T, cands []Candidate, key string) Candidate {
	t.Helper()
	for _, cand := range cands {
		if cand.Tag == 0 && cand.Key == key {
			return cand
		}
	}
	t.Fatalf("no new name %q in %+v", key, cands)
	return Candidate{}
}

func TestACrossover(t *testing.T) {
	v := identityVocab()
	ev := []c.Evidence{sidecar(t, "json", ns("character", "saber"))}
	wantSuggestions(t, mergeTwice(t, c.MergeInput{Evidence: ev}, v, DefaultRules()), map[c.TagID]float64{saber: 0.8, fsn: 0.8, fgo: 0.8})
	labels := []c.Label{{Name: "artoria_caster", NS: "character", Series: []string{"fate/stay_night", "fate/grand_order"}}}
	m := ModelTrust{
		Producer: c.ProducerTagger, Model: "pixai", Trust: 0.9,
		Vocabulary: c.Vocabulary{Labels: labels, Namespaces: map[string]c.TagType{"character": c.TagCharacter}},
	}
	got := mergeTwice(t, c.MergeInput{Evidence: []c.Evidence{labelScores(t, "pixai", []int32{0}, []uint16{900})}}, v, taggerRules(m))
	item := newNameOf(t, got, "artoria caster")
	if item.Type != c.TagCharacter || item.KindSource != c.KindStated || !reflect.DeepEqual(item.Proposed.Series, []c.TagID{fsn, fgo}) {
		t.Errorf("a new character with two series: %+v %+v", item, item.Proposed)
	}
	wantSuggestions(t, got, map[c.TagID]float64{fsn: 0.729, fgo: 0.729})
}

func TestKindsAndMedium(t *testing.T) {
	v := identityVocab()
	t.Run("general:cosplay finds the subject", func(t *testing.T) {
		ev := []c.Evidence{sidecar(t, "json", ns("general", "cosplay"))}
		wantSuggestions(t, mergeTwice(t, c.MergeInput{Evidence: ev}, v, DefaultRules()), map[c.TagID]float64{cosplay: 0.8})
	})
	t.Run("a meta namespace is meta", func(t *testing.T) {
		ev := []c.Evidence{sidecar(t, "json", ns("meta", "official_art"))}
		item := newNameOf(t, mergeTwice(t, c.MergeInput{Evidence: ev}, v, DefaultRules()), "official art")
		if item.Type != c.TagMeta || item.KindSource != c.KindStated {
			t.Errorf("meta %+v", item)
		}
	})
	t.Run("medium is still a conflict", func(t *testing.T) {
		ev := []c.Evidence{sidecar(t, "txt", raw("photo")), xmpSubjects(t, "illustration")}
		got := mergeTwice(t, c.MergeInput{Evidence: ev}, v, DefaultRules())
		if len(got.Review) != 1 || got.Review[0].Kind != c.ReviewConflict || got.Review[0].Type != c.TagMedium {
			t.Errorf("items %+v", got.Review)
		}
	})
	md5 := "0123456789abcdef0123456789abcdef"
	t.Run("drawn_by_a_and_b with both known", func(t *testing.T) {
		got := mergeTwice(t, c.MergeInput{Evidence: danbooru(t, "__1girl_drawn_by_abc_and_def__"+md5+".png")}, v, DefaultRules())
		if !hasCandidate(got, firstArt) || !hasCandidate(got, firstArt+1) || len(got.Review) != 0 {
			t.Errorf("two artists: %+v", got)
		}
	})
	t.Run("drawn_by_a_and_b with one unknown", func(t *testing.T) {
		got := mergeTwice(t, c.MergeInput{Evidence: danbooru(t, "__1girl_drawn_by_abc_and_zzz__"+md5+".png")}, v, DefaultRules())
		if hasCandidate(got, firstArt) || newNameOf(t, got, "abc and zzz").Type != c.TagArtist {
			t.Errorf("one name: %+v", got)
		}
	})
}

func TestGuessedKinds(t *testing.T) {
	v := identityVocab().With(Hints{
		Stated: map[string][]c.NameKind{"foo": {{Key: "foo", Kind: c.TagArtist, Files: 3}}, "bar": {{Key: "bar", Kind: c.TagArtist, Files: 2}}},
		Labels: map[string]c.TagType{"qux": c.TagCharacter},
	})
	ev := []c.Evidence{sidecar(t, "txt", raw("foo"), raw("bar"), raw("qux"), raw("ganyu_(genshin_impact)"))}
	cands := Candidates(ev, v, DefaultRules())
	for key, want := range map[string]struct {
		kind   c.TagType
		reason c.KindRule
	}{
		"foo":                    {c.TagArtist, c.RuleCensus},
		"bar":                    {c.TagGeneral, c.RuleGeneral},
		"qux":                    {c.TagCharacter, c.RuleTagger},
		"ganyu (genshin impact)": {c.TagCharacter, c.RuleNameSeries},
	} {
		cand := newCandidate(t, cands, key)
		if cand.Type != want.kind || cand.KindReason != want.reason || cand.KindSource != c.KindGuessed {
			t.Errorf("%s: %+v", key, cand)
		}
	}
	if s := newCandidate(t, cands, "ganyu (genshin impact)").Series; !reflect.DeepEqual(s, []c.TagID{genshin}) {
		t.Errorf("the series in brackets: %v", s)
	}
}

func TestLostBeforeAndAfterASplit(t *testing.T) {
	before := identityVocab(wrongAlias)
	after := NewVocabulary(append(identityTags(), c.Tag{ID: 200, Type: c.TagArtist, Name: "xyz"}), nil, nil)
	ev := []c.Evidence{sidecar(t, "txt", raw("xyz"))}
	if got := Lost(ev, before, after, DefaultRules()); !reflect.DeepEqual(got, []c.TagID{shenhe, genshin}) {
		t.Errorf("lost %v", got)
	}
	if got := Lost(ev, after, before, DefaultRules()); !reflect.DeepEqual(got, []c.TagID{200}) {
		t.Errorf("lost the other way %v", got)
	}
}

func TestStatedKindsAndKeys(t *testing.T) {
	ev := []c.Evidence{
		sidecar(t, "json", ns("artist", "abc"), ns("artist", "ABC"), ns("cosplayer", "lena"), raw("smile"), ns("meta", "highres")),
		claim(t, c.ProducerSidecar, "json", c.SourceClaim{Artist: "abc"}),
	}
	want := []c.NameKind{{Key: "abc", Kind: c.TagArtist, Files: 1}, {Key: "lena", Kind: c.TagPerson, Files: 1}}
	if got := StatedKinds(ev, DefaultRules()); !reflect.DeepEqual(got, want) {
		t.Errorf("stated %+v", got)
	}
	if got := Keys(ev, DefaultRules()); !reflect.DeepEqual(got, []string{"abc", "highres", "lena", "smile"}) {
		t.Errorf("keys %v", got)
	}
	m := pixaiTrust(0.9)
	if got := LabelKinds([]ModelTrust{m}); !reflect.DeepEqual(got, map[string]c.TagType{"hatsune miku": c.TagCharacter, "vocaloid": c.TagSeries}) {
		t.Errorf("label kinds %v", got)
	}
}

// The names a read of sources hands over (WP2): stated kinds, a guess as
// the file's artist, an account proposed as another name, a name's own
// confidence, and the people shown in the IPTC data.
func TestTheNamesOfARead(t *testing.T) {
	v := identityVocab(c.Alias{Text: "abc_art", Tag: firstArt})
	ev := []c.Evidence{
		claim(t, c.ProducerSidecar, "json", c.SourceClaim{Artist: "abc", Confidence: 0.8, Names: []c.RawTag{
			{Text: "abc", Kind: c.TagArtist, KindSource: c.KindStated, From: c.FromArtistField},
			{Text: "abc_art", Kind: c.TagArtist, KindSource: c.KindStated, From: c.FromAccount, Of: "abc"},
			{Text: "abc_99", Kind: c.TagArtist, KindSource: c.KindStated, From: c.FromAccount, Of: "abc"},
			{Text: "Lena", Kind: c.TagPerson, KindSource: c.KindStated, From: c.FromPersonField, Score: 0.7},
		}}),
		sidecar(t, "json", c.RawTag{Text: "abc", Score: 1, Kind: c.TagArtist, KindSource: c.KindGuessed, Rule: c.RuleSameFileArtist},
			c.RawTag{Text: "shenhe", Namespace: "character", Score: 1, Kind: c.TagCharacter, KindSource: c.KindStated}),
	}
	got := mergeTwice(t, c.MergeInput{Evidence: ev}, v, DefaultRules())
	wantSuggestions(t, got, map[c.TagID]float64{firstArt: 0.8, lena: 0.7, shenhe: 0.8, genshin: 0.8})
	if len(got.Review) != 0 {
		t.Errorf("an account proposed as another name is no new name: %+v", got.Review)
	}
	packet := `<x:xmpmeta xmlns:x="adobe:ns:meta/"><rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#">` +
		`<rdf:Description xmlns:Iptc4xmpExt="http://iptc.org/std/Iptc4xmpExt/2008-02-29/"><Iptc4xmpExt:PersonInImage><rdf:Bag>` +
		`<rdf:li>Mira</rdf:li></rdf:Bag></Iptc4xmpExt:PersonInImage></rdf:Description></rdf:RDF></x:xmpmeta>`
	shown := c.Evidence{Producer: c.ProducerMetadata, Kind: c.EvidenceMetadata, Payload: payload(t, map[string]string{"xmp.packet": packet})}
	item := newNameOf(t, mergeTwice(t, c.MergeInput{Evidence: []c.Evidence{shown}}, v, DefaultRules()), "mira")
	if item.Type != c.TagPerson || item.KindSource != c.KindStated {
		t.Errorf("the person shown %+v", item)
	}
}
