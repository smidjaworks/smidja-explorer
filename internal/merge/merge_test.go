package merge

import (
	"encoding/json"
	"math"
	"reflect"
	"testing"

	"reflib/internal/sources"

	c "reflib/internal/contracts"
)

const (
	miku     c.TagID = 1
	vocaloid c.TagID = 2
	portrait c.TagID = 3
	alpha    c.TagID = 4
	beta     c.TagID = 5
	someone  c.TagID = 6
)

// vocab is the vocabulary of the tests; with someArtist, the artist of
// the second worked example is known.
func vocab(someArtist bool, aliases ...c.Alias) *Vocabulary {
	tags := []c.Tag{
		{ID: miku, Type: c.TagCharacter, Name: "Hatsune Miku"},
		{ID: vocaloid, Type: c.TagSeries, Name: "Vocaloid"},
		{ID: portrait, Type: c.TagGeneral, Name: "portrait"},
		{ID: alpha, Type: c.TagArtist, Name: "alpha"},
		{ID: beta, Type: c.TagArtist, Name: "beta"},
	}
	if someArtist {
		tags = append(tags, c.Tag{ID: someone, Type: c.TagArtist, Name: "some-artist"})
	}
	return NewVocabulary(tags, aliases, nil)
}

func payload(t *testing.T, v any) json.RawMessage {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// sidecar is a sidecar's raw tags, in its format.
func sidecar(t *testing.T, format string, tags ...c.RawTag) c.Evidence {
	return c.Evidence{Producer: c.ProducerSidecar, Model: format, Kind: c.EvidenceRawTags, Payload: payload(t, tags)}
}

func raw(text string) c.RawTag { return c.RawTag{Text: text, Score: 1} }

// claim is a source claim of a producer.
func claim(t *testing.T, producer, format string, cl c.SourceClaim) c.Evidence {
	return c.Evidence{Producer: producer, Model: format, Kind: c.EvidenceSource, Payload: payload(t, cl)}
}

// xmpSubjects is the probe's metadata with these XMP subjects.
func xmpSubjects(t *testing.T, subjects ...string) c.Evidence {
	bag := ""
	for _, s := range subjects {
		bag += "<rdf:li>" + s + "</rdf:li>"
	}
	packet := `<x:xmpmeta xmlns:x="adobe:ns:meta/"><rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#">` +
		`<rdf:Description xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:subject><rdf:Bag>` + bag +
		`</rdf:Bag></dc:subject></rdf:Description></rdf:RDF></x:xmpmeta>`
	return c.Evidence{Producer: c.ProducerMetadata, Kind: c.EvidenceMetadata, Payload: payload(t, map[string]string{"xmp.packet": packet})}
}

// danbooru is what the reading of sources writes for a Danbooru name.
func danbooru(t *testing.T, name string) []c.Evidence {
	t.Helper()
	return sources.Derive(sources.Input{File: 1, Name: name}).Evidence
}

func near(a float32, b float64) bool { return math.Abs(float64(a)-b) < 1e-6 }

// The worked examples of ADR 0045 §2.
func TestTheWorkedExamples(t *testing.T) {
	r := DefaultRules()
	t.Run("a txt sidecar alone", func(t *testing.T) {
		got := Merge(c.MergeInput{Evidence: []c.Evidence{sidecar(t, "txt", raw("hatsune_miku"))}}, vocab(false), r)
		wantSuggestions(t, got, map[c.TagID]float64{miku: 0.8})
	})
	t.Run("a name and a recorded referrer", func(t *testing.T) {
		ev := []c.Evidence{
			claim(t, c.ProducerFilename, "", c.SourceClaim{Site: "deviantart", Artist: "some-artist", Confidence: 0.7}),
			claim(t, c.ProducerOrigin, "", c.SourceClaim{Site: "deviantart", Artist: "some-artist", Confidence: 0.9}),
		}
		wantSuggestions(t, Merge(c.MergeInput{Evidence: ev}, vocab(true), r), map[c.TagID]float64{someone: 0.85})
		got := Merge(c.MergeInput{Evidence: ev}, vocab(false), r)
		if len(got.Review) != 1 || got.Review[0].Kind != c.ReviewUnresolved || got.Review[0].Key != "some-artist" ||
			got.Review[0].Proposed.Type != c.TagArtist || !near(got.Review[0].Score, 0.85) {
			t.Errorf("an unknown artist: %+v", got.Review)
		}
	})
	t.Run("an XMP keyword and a json sidecar", func(t *testing.T) {
		ev := []c.Evidence{xmpSubjects(t, "portrait"), sidecar(t, "json", raw("portrait"))}
		wantSuggestions(t, Merge(c.MergeInput{Evidence: ev}, vocab(false), r), map[c.TagID]float64{portrait: 0.94})
	})
	t.Run("two sidecars name two artists: a collaboration", func(t *testing.T) {
		ev := []c.Evidence{
			claim(t, c.ProducerSidecar, "json", c.SourceClaim{Artist: "alpha"}),
			sidecar(t, "txt", raw("artist:beta")),
		}
		got := Merge(c.MergeInput{Evidence: ev}, vocab(false), r)
		wantSuggestions(t, got, map[c.TagID]float64{alpha: 0.8, beta: 0.8})
		if len(got.Review) != 0 {
			t.Errorf("items %+v", got.Review)
		}
	})
	t.Run("a Danbooru name alone, then with the sidecar", func(t *testing.T) {
		name := "__hatsune_miku_vocaloid_drawn_by_x__0123456789abcdef0123456789abcdef.png"
		got := Merge(c.MergeInput{Evidence: danbooru(t, name)}, vocab(false), r)
		wantUnsure(t, got, map[c.TagID]float64{miku: 0.5, vocaloid: 0.5})
		ev := append(danbooru(t, name), sidecar(t, "txt", raw("hatsune_miku")))
		got = Merge(c.MergeInput{Evidence: ev}, vocab(false), r)
		wantSuggestions(t, got, map[c.TagID]float64{miku: 0.9})
	})
}

// wantSuggestions checks a merge's suggestions and their confidence.
func wantSuggestions(t *testing.T, got c.MergeResult, want map[c.TagID]float64) {
	t.Helper()
	if len(got.Assignments) != len(want) {
		t.Fatalf("suggestions %+v, want %v", got.Assignments, want)
	}
	for _, a := range got.Assignments {
		if p, ok := want[a.Tag]; !ok || !near(a.Confidence, p) || a.State != c.TagSuggested {
			t.Errorf("suggestion %+v, want %v", a, want)
		}
	}
}

// wantUnsure checks a merge's unsure items.
func wantUnsure(t *testing.T, got c.MergeResult, want map[c.TagID]float64) {
	t.Helper()
	n := 0
	for _, item := range got.Review {
		if item.Kind != c.ReviewUnsure {
			continue
		}
		n++
		tag := item.Candidates[0].Tag
		if p, ok := want[tag]; !ok || !near(item.Score, p) || item.Key != c.ReviewKey([]c.TagID{tag}) {
			t.Errorf("unsure %+v, want %v", item, want)
		}
	}
	if n != len(want) {
		t.Errorf("%d unsure items, want %d: %+v", n, len(want), got.Review)
	}
}

func TestTheOwnersTagsAreLeftAlone(t *testing.T) {
	ev := []c.Evidence{
		sidecar(t, "txt", raw("hatsune_miku"), raw("portrait")),
		claim(t, c.ProducerSidecar, "json", c.SourceClaim{Artist: "beta"}),
	}
	decided := []c.TagAssignment{
		{Tag: miku, State: c.TagRejected},
		{Tag: alpha, State: c.TagConfirmed}, // an artist is set: another is still suggested
	}
	got := Merge(c.MergeInput{Evidence: ev, Decided: decided}, vocab(false), DefaultRules())
	wantSuggestions(t, got, map[c.TagID]float64{portrait: 0.8, beta: 0.8})
	if len(got.Review) != 0 {
		t.Errorf("items %+v", got.Review)
	}
}

func TestNewNamesAndIgnoredNames(t *testing.T) {
	ev := []c.Evidence{
		sidecar(t, "txt", raw("Neko_Mimi"), raw("highres"), raw("#watermark")),
		sidecar(t, "json", c.RawTag{Text: "neko mimi", Namespace: "general", Score: 1}),
	}
	v := NewVocabulary(nil, nil, []c.IgnoredName{{Key: "watermark", Ignored: true}})
	got := Merge(c.MergeInput{Evidence: ev}, v, DefaultRules())
	if len(got.Review) != 1 {
		t.Fatalf("items %+v", got.Review)
	}
	item := got.Review[0]
	want := c.ReviewItem{
		Kind: c.ReviewUnresolved, Type: c.TagGeneral, Key: "neko mimi", Score: 0.8,
		Candidates: []c.TagAssignment{{Confidence: 0.8, Producers: []string{c.ProducerSidecar}}},
		Raw:        []c.RawTag{raw("Neko_Mimi"), {Text: "neko mimi", Namespace: "general", Score: 1}},
		Proposed:   &c.Tag{Type: c.TagGeneral, Name: "Neko Mimi"},
		KindSource: c.KindStated,
	}
	if !reflect.DeepEqual(item, want) {
		t.Errorf("new name\n got %+v\nwant %+v", item, want)
	}
	// Mapped by an alias, the name is a suggestion; stopped ignoring, highres is new.
	v = NewVocabulary([]c.Tag{{ID: 9, Type: c.TagGeneral, Name: "kemonomimi"}},
		[]c.Alias{{Text: "neko mimi", Tag: 9}}, []c.IgnoredName{{Key: "highres", Ignored: false}})
	got = Merge(c.MergeInput{Evidence: ev}, v, DefaultRules())
	wantSuggestions(t, got, map[c.TagID]float64{9: 0.8})
	if len(got.Review) != 2 || got.Review[0].Key != "highres" || got.Review[1].Key != "watermark" {
		t.Errorf("items %+v", got.Review)
	}
}

func TestAWeakRunnerUpIsDropped(t *testing.T) {
	ev := []c.Evidence{
		sidecar(t, "txt", raw("photo")),
		xmpSubjects(t, "portrait", "illustration"),
	}
	r := DefaultRules()
	r.Conflict = 0.75 // the illustration's 0.7 is weaker
	got := Merge(c.MergeInput{Evidence: ev}, mediumVocab(), r)
	wantSuggestions(t, got, map[c.TagID]float64{photoTag: 0.8, portrait: 0.7})
	if len(got.Review) != 0 {
		t.Errorf("items %+v", got.Review)
	}
}

func TestTheSameEvidenceGivesTheSameResult(t *testing.T) {
	ev := append(danbooru(t, "__hatsune_miku_vocaloid_drawn_by_x__0123456789abcdef0123456789abcdef.png"),
		sidecar(t, "txt", raw("portrait"), raw("artist:beta"), raw("cat_ears")), xmpSubjects(t, "Portrait", "sky"))
	first := Merge(c.MergeInput{Evidence: ev}, vocab(false), DefaultRules())
	for range 20 {
		if again := Merge(c.MergeInput{Evidence: ev}, vocab(false), DefaultRules()); !reflect.DeepEqual(again, first) {
			t.Fatalf("a second merge differs:\n%+v\n%+v", again, first)
		}
	}
}

func TestCapsAndCombination(t *testing.T) {
	pieces := []Piece{
		{Producer: c.ProducerFilename, P: 0.7},
		{Producer: c.ProducerOrigin, P: 0.9},
		{Producer: c.ProducerMetadata, P: 0.7},
		{Producer: c.ProducerFilename, P: 0.5},
	}
	if got := combine(pieces); math.Abs(got-0.85) > 1e-9 {
		t.Errorf("rank 3 capped: %v", got)
	}
	pieces = append(pieces, Piece{Producer: c.ProducerSidecar, P: 0.8}, Piece{Producer: c.ProducerSourcePost, P: 0.85})
	if got := combine(pieces); math.Abs(got-0.99) > 1e-9 {
		t.Errorf("at most 0.99: %v", got)
	}
}

func TestRulesVersionHasTheThresholds(t *testing.T) {
	if got := DefaultRules().Version(); got != Version+":0.6:0.3:0.5" {
		t.Errorf("version %q", got)
	}
}

func TestIgnoredNamesAreListed(t *testing.T) {
	ev := []c.Evidence{
		sidecar(t, "txt", raw("Neko_Mimi"), raw("highres"), raw("#watermark")),
		sidecar(t, "json", raw("HighRes")),
	}
	v := NewVocabulary(nil, nil, []c.IgnoredName{{Key: "watermark", Ignored: true}})
	got := Ignored(ev, v, DefaultRules())
	if len(got) != 2 || got[0].Key != "highres" || got[0].Name != "highres" || len(got[0].Pieces) != 2 ||
		got[1].Key != "watermark" || got[1].Name != "watermark" || got[0].Confidence != 0 {
		t.Errorf("ignored %+v", got)
	}
	if got := Ignored(ev, NewVocabulary(nil, nil, []c.IgnoredName{{Key: "highres"}}), DefaultRules()); len(got) != 0 {
		t.Errorf("with none ignored %+v", got)
	}
}

// A Zerochan name's tag is read whole, at the trust of a name's tag: a
// known tag by its whole name, an unknown one as one new name, never split
// into words.
func TestAZerochanNameIsOneTag(t *testing.T) {
	got := Candidates(danbooru(t, "Hatsune.Miku.full.1234567.png"), vocab(false), DefaultRules())
	if len(got) != 1 || got[0].Tag != miku || got[0].Confidence != nameTagTrust ||
		got[0].Pieces[0].From != FromNameTag || got[0].Pieces[0].Producer != c.ProducerFilename {
		t.Errorf("a known tag: %+v", got)
	}
	got = Candidates(danbooru(t, "Portrait.(Vocaloid).full.42.jpg"), vocab(false), DefaultRules())
	want := Candidate{
		Type: c.TagCharacter, Key: "portrait (vocaloid)", Name: "Portrait (Vocaloid)", Confidence: nameTagTrust,
		Pieces:     []Piece{{Producer: c.ProducerFilename, From: FromNameTag, Text: "Portrait (Vocaloid)", P: nameTagTrust}},
		Raw:        []c.RawTag{raw("Portrait (Vocaloid)")},
		KindSource: c.KindGuessed, KindReason: c.RuleNameSeries, Series: []c.TagID{vocaloid},
	}
	if len(got) != 1 || !reflect.DeepEqual(got[0], want) {
		t.Errorf("a new name, not portrait and vocaloid:\n got %+v\nwant %+v", got, want)
	}
}

func TestTwoModelsOfOneProducerAreTwoProducers(t *testing.T) {
	one := []Piece{{Producer: c.ProducerTagger, Model: "pixai", P: 0.5}, {Producer: c.ProducerTagger, Model: "pixai", P: 0.4}}
	if got := combine(one); math.Abs(got-0.5) > 1e-9 {
		t.Errorf("one model keeps its strongest piece: %v", got)
	}
	two := []Piece{{Producer: c.ProducerTagger, Model: "pixai", P: 0.5}, {Producer: c.ProducerTagger, Model: "joytag", P: 0.4}}
	if got := combine(two); math.Abs(got-0.7) > 1e-9 {
		t.Errorf("two taggers, noisy-OR within rank 4: %v", got)
	}
	strong := []Piece{{Producer: c.ProducerTagger, Model: "pixai", P: 0.8}, {Producer: c.ProducerTagger, Model: "joytag", P: 0.8}}
	if got := combine(strong); math.Abs(got-0.8) > 1e-9 {
		t.Errorf("rank 4 is capped at 0.8: %v", got)
	}
}

func TestVersionFollowsTheModelsTrust(t *testing.T) {
	r := DefaultRules()
	r.Models = []ModelTrust{{Producer: c.ProducerTagger, Model: "pixai", Trust: 0.9}, {Producer: c.ProducerTagger, Model: "joytag", Trust: 0.8}}
	swapped := r
	swapped.Models = []ModelTrust{r.Models[1], r.Models[0]}
	if r.Version() == DefaultRules().Version() || r.Version() != swapped.Version() {
		t.Errorf("versions %q, %q, %q", DefaultRules().Version(), r.Version(), swapped.Version())
	}
	trusted := r
	trusted.Models = []ModelTrust{{Producer: c.ProducerTagger, Model: "pixai", Trust: 0.85}, r.Models[1]}
	if trusted.Version() == r.Version() {
		t.Errorf("a changed trust keeps the version %q", r.Version())
	}
	if p, ok := r.Trust(c.ProducerTagger, "joytag"); !ok || p != 0.8 {
		t.Errorf("joytag's trust %v %v", p, ok)
	}
	if _, ok := r.Trust(c.ProducerTagger, "wd-eva02"); ok {
		t.Errorf("a model not counted has a trust")
	}
}

// A tag for images is not suggested on a video, nor a tag for videos on
// an image; a tag for any file, and a file of another kind, are as before.
func TestATagIsSuggestedOnlyOnTheFilesItIsFor(t *testing.T) {
	const still, walk c.TagID = 7, 8
	v := NewVocabulary([]c.Tag{
		{ID: portrait, Type: c.TagGeneral, Name: "portrait", Media: c.TagForAny},
		{ID: still, Type: c.TagGeneral, Name: "still life", Media: c.TagForImage},
		{ID: walk, Type: c.TagGeneral, Name: "walk cycle", Media: c.TagForVideo},
	}, nil, nil)
	ev := []c.Evidence{sidecar(t, "txt", raw("portrait"), raw("still_life"), raw("walk_cycle"))}
	for _, tc := range []struct {
		kind c.MediaKind
		want map[c.TagID]float64
	}{
		{c.KindImage, map[c.TagID]float64{portrait: 0.8, still: 0.8}},
		{c.KindVideo, map[c.TagID]float64{portrait: 0.8, walk: 0.8}},
		{c.KindDocument, map[c.TagID]float64{portrait: 0.8, still: 0.8, walk: 0.8}},
	} {
		t.Run(string(tc.kind), func(t *testing.T) {
			got := Merge(c.MergeInput{Kind: tc.kind, Evidence: ev}, v, DefaultRules())
			wantSuggestions(t, got, tc.want)
			if len(got.Review) != 0 {
				t.Errorf("items %+v", got.Review)
			}
		})
	}
}
