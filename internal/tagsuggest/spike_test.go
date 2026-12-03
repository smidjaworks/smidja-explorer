// Package tagsuggest is a spike, not product code (board 111, "Tag context
// and tags from descriptions"): it checks that ranking the library's tags
// against an image's description by the text embedder's vectors is cheap
// enough, that a tag's description raises the precision of what it
// suggests, and how the result plugs into the merge as evidence.
//
// Nothing here downloads or runs a model. The vectors for timing come from
// modeltest.Vector (the fake embedders' vectors); the precision check uses a
// bag-of-words embedder built from the same vectors, one per word, so two
// texts are close as far as they share words. That shows the mechanism, not
// the real model's quality: Qwen3-Embedding also knows that "backlit" and
// "lit from behind" mean the same, which the toy cannot.
package tagsuggest

import (
	"cmp"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode"

	"reflib/internal/merge"
	"reflib/internal/models/modeltest"
	"reflib/internal/tagkey"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// tag is a library tag as the proposal reads it: name, other names and
// description.
type tag struct {
	id          c.TagID
	name        string
	aliases     []string
	description string
}

// passage is what a tag is embedded as: its name, its other names, then its
// description when it has one. The proposal embeds it with the text model's
// query prefix, since a tag is asked of the descriptions as a sentence is.
func (t tag) passage(withDescription bool) string {
	s := t.name
	if len(t.aliases) > 0 {
		s += " (" + strings.Join(t.aliases, ", ") + ")"
	}
	if withDescription && t.description != "" {
		s += ": " + t.description
	}
	return s
}

// phrases are the word signal's phrases of a tag: its name, its other names,
// and the phrases quoted in its description.
func (t tag) phrases() [][]string {
	out := [][]string{words(t.name)}
	for _, a := range t.aliases {
		out = append(out, words(a))
	}
	parts := strings.Split(t.description, `"`)
	for i := 1; i < len(parts); i += 2 {
		out = append(out, words(parts[i]))
	}
	return out
}

// words are a text's words folded as search folds them, without a plural s.
func words(text string) []string {
	fields := strings.FieldsFunc(tagkey.Fold(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	for i, w := range fields {
		if len(w) > 3 && strings.HasSuffix(w, "s") && !strings.HasSuffix(w, "ss") {
			fields[i] = w[:len(w)-1]
		}
	}
	return fields
}

var stop = map[string]bool{
	"a": true, "an": true, "the": true, "of": true, "in": true, "on": true, "and": true, "with": true, "is": true,
	"it": true, "its": true, "his": true, "her": true, "at": true, "to": true, "from": true, "by": true, "or": true,
	"one": true, "two": true, "that": true, "this": true, "are": true, "as": true, "where": true, "also": true,
	"seen": true, "shown": true, "picture": true, "image": true, "drawing": true, "photo": true, "for": true, "no": true,
}

// bow is the toy text embedder: the sum of one fixed vector per content
// word, L2-normalised.
type bow struct{ dim int }

func (b bow) embed(text string) []float32 {
	sum := make([]float32, b.dim)
	for _, w := range words(text) {
		if stop[w] {
			continue
		}
		for i, v := range modeltest.Vector("w:"+w, b.dim) {
			sum[i] += v
		}
	}
	var n float64
	for _, v := range sum {
		n += float64(v) * float64(v)
	}
	if n == 0 {
		return sum
	}
	inv := float32(1 / math.Sqrt(n))
	for i := range sum {
		sum[i] *= inv
	}
	return sum
}

// scored is a tag and its cosine with a description.
type scored struct {
	tag    c.TagID
	cosine float32
}

// rank scores every tag's vector (rows of dim numbers in one slice) against
// a description's vector and keeps the k best above floor.
func rank(desc []float32, tagVecs []float32, ids []c.TagID, dim, k int, floor float32) []scored {
	if k <= 0 {
		return nil
	}
	best := make([]scored, 0, k+1)
	for i, id := range ids {
		cos := vectors.Dot32(desc, tagVecs[i*dim:(i+1)*dim])
		if cos < floor || (len(best) == k && cos <= best[k-1].cosine) {
			continue
		}
		at, _ := slices.BinarySearchFunc(best, cos, func(s scored, v float32) int { return cmp.Compare(v, s.cosine) })
		best = slices.Insert(best, at, scored{id, cos})
		if len(best) > k {
			best = best[:k]
		}
	}
	return best
}

// TestRankingTheLibrarysTagsIsCheap times ranking 3,000 tags of 1,024
// numbers against one description, the work per file of the backlog, and
// ranking one changed tag against the descriptions, the work when the owner
// edits a description.
func TestRankingTheLibrarysTagsIsCheap(t *testing.T) {
	const dim, tags, files = 1024, 3000, 15000
	tagVecs, ids := make([]float32, 0, tags*dim), make([]c.TagID, tags)
	for i := range tags {
		tagVecs = append(tagVecs, modeltest.Vector(fmt.Sprint("tag", i), dim)...)
		ids[i] = c.TagID(i + 1)
	}
	desc := modeltest.Vector("a description", dim)

	perFile := testing.Benchmark(func(b *testing.B) {
		for b.Loop() {
			rank(desc, tagVecs, ids, dim, 5, 0)
		}
	})
	t.Logf("one description against %d tags of %d numbers: %v (%.1f MB of tag vectors as float32)",
		tags, dim, time.Duration(perFile.NsPerOp()), float64(len(tagVecs)*4)/1e6)
	t.Logf("so 150,000 described files: %v on one core", time.Duration(perFile.NsPerOp()*150000).Round(time.Second))

	descs := make([]float32, 0, files*dim)
	for i := range files {
		descs = append(descs, modeltest.Vector(fmt.Sprint("file", i), dim)...)
	}
	one := tagVecs[:dim]
	perTag := testing.Benchmark(func(b *testing.B) {
		for b.Loop() {
			for i := range files {
				_ = vectors.Dot32(one, descs[i*dim:(i+1)*dim])
			}
		}
	})
	t.Logf("one edited tag against %d descriptions: %v, so 150,000: %v",
		files, time.Duration(perTag.NsPerOp()), time.Duration(perTag.NsPerOp()*10).Round(time.Millisecond))
	if perFile.NsPerOp() > int64(50*time.Millisecond) {
		t.Errorf("one file takes %v, over the 50 ms the backlog can spare", time.Duration(perFile.NsPerOp()))
	}
}

// library are the toy's tags: half of them described, the rest named only.
// Each pair shares a word with another tag ("light"), so names alone are
// ambiguous.
var library = []tag{
	{1, "rim light", []string{"backlighting"}, `A thin bright outline of light along the edges of a figure, lit from behind against a darker background; "edge light", "backlit".`},
	{2, "light armor", []string{"leather armor"}, `Armour of leather, padding or thin plates that leaves the body free to move; "gambeson", "brigandine", "jerkin".`},
	{3, "plate armor", nil, `Armour of shaped steel plates covering the body: breastplate, pauldrons, greaves, gauntlets; "full plate", "breastplate".`},
	{4, "torn banner", nil, `A flag or banner ripped or tattered, often on a pole, frayed cloth hanging in strips; "tattered flag".`},
	{5, "dutch angle", []string{"canted angle"}, `The camera tilted so the horizon runs diagonally across the frame; "tilted horizon".`},
	{6, "foreshortening", nil, `A limb or body pointing toward the viewer, so it looks shorter and the near part much larger; "hand reaching toward the viewer".`},
	{7, "sunset", nil, ""},
	{8, "fog", nil, ""},
	{9, "sword", nil, ""},
	{10, "cloak", nil, ""},
	{11, "night", nil, ""},
	{12, "crowd", nil, ""},
}

// captions are toy descriptions in the captioner's style, each with the
// tags it truly shows.
var captions = []struct {
	text string
	tags []c.TagID
}{
	{"A knight seen from behind on a hill, a thin bright outline of light along the edges of his figure against a darker sky.", []c.TagID{1}},
	{"A woman backlit by a window, the edges of her hair glowing with light, her face in shadow against the dark room.", []c.TagID{1}},
	{"A rogue in a leather jerkin and padded gambeson crouches on a rooftop, free to move, a short sword at his belt.", []c.TagID{2, 9}},
	{"A soldier in a quilted gambeson with leather straps walks through morning fog.", []c.TagID{2, 8}},
	{"A knight in full plate armour, breastplate, pauldrons and greaves of polished steel plates, raises a sword.", []c.TagID{3, 9}},
	{"Close view of a steel breastplate and gauntlets, shaped plates riveted together.", []c.TagID{3}},
	{"A tattered flag on a broken pole, its cloth ripped and hanging in frayed strips over a battlefield at sunset.", []c.TagID{4, 7}},
	{"A torn banner flutters above a crowd at night, the cloth ripped along one edge.", []c.TagID{4, 12, 11}},
	{"A street scene with a tilted horizon, the camera canted so the buildings lean diagonally across the frame.", []c.TagID{5}},
	{"A duel drawn at a canted angle, the horizon running diagonally behind two swordsmen.", []c.TagID{5, 9}},
	{"A hand reaching toward the viewer, the near fingers much larger than the arm behind, pointing out of the frame.", []c.TagID{6}},
	{"A fighter punches toward the viewer, his fist large in the near part of the frame and his body shorter behind it.", []c.TagID{6}},
	{"A lone figure in a long cloak stands on a cliff at sunset, the sky orange.", []c.TagID{10, 7}},
	{"A city at night in thick fog, a crowd under street lamps with light on the wet stones.", []c.TagID{11, 8, 12}},
	{"A light sketch of a horse, quick pencil lines on white paper.", nil},
	{"A bright, light-filled kitchen with a bowl of fruit on the table.", nil},
	// A negation: the word signal finds fog in it, as FTS would.
	{"A clear night over a harbour; there is no fog, and the stars are sharp.", []c.TagID{11}},
}

// result is how the suggestions of one configuration fared.
type result struct{ precision, recall, rPrecision float64 }

// evaluate ranks the tags against every caption and keeps, per caption, at
// most k tags at or above the floor; rPrecision is the precision of each
// caption's best len(truth) tags, which needs no floor.
func evaluate(emb bow, withDescription bool, k int, floor float32) result {
	tagVecs, ids := make([]float32, 0, len(library)*emb.dim), make([]c.TagID, 0, len(library))
	for _, t := range library {
		tagVecs = append(tagVecs, emb.embed(t.passage(withDescription))...)
		ids = append(ids, t.id)
	}
	var tp, fp, fn, rHit, rAll float64
	for _, cp := range captions {
		v := emb.embed(cp.text)
		for _, s := range rank(v, tagVecs, ids, emb.dim, k, floor) {
			if slices.Contains(cp.tags, s.tag) {
				tp++
			} else {
				fp++
			}
		}
		for _, want := range cp.tags {
			if !slices.ContainsFunc(rank(v, tagVecs, ids, emb.dim, k, floor), func(s scored) bool { return s.tag == want }) {
				fn++
			}
		}
		for _, s := range rank(v, tagVecs, ids, emb.dim, len(cp.tags), -1) {
			rAll++
			if slices.Contains(cp.tags, s.tag) {
				rHit++
			}
		}
	}
	return result{precision: tp / max(tp+fp, 1), recall: tp / max(tp+fn, 1), rPrecision: rHit / max(rAll, 1)}
}

// TestADescriptionRaisesPrecision compares the tags' passages with and
// without their descriptions on the toy, at one floor and over the best few.
func TestADescriptionRaisesPrecision(t *testing.T) {
	emb := bow{dim: 1024}
	const k, floor = 3, 0.3
	without := evaluate(emb, false, k, floor)
	with := evaluate(emb, true, k, floor)
	t.Logf("names and other names only:  precision %.2f, recall %.2f, R-precision %.2f", without.precision, without.recall, without.rPrecision)
	t.Logf("with the descriptions:       precision %.2f, recall %.2f, R-precision %.2f", with.precision, with.recall, with.rPrecision)
	for _, d := range []bool{false, true} {
		var line []string
		for _, f := range []float32{0.2, 0.25, 0.3, 0.35, 0.4} {
			r := evaluate(emb, d, k, f)
			line = append(line, fmt.Sprintf("%.2f: P %.2f R %.2f", f, r.precision, r.recall))
		}
		t.Logf("described %v, by floor: %s", d, strings.Join(line, " | "))
	}
	if with.rPrecision <= without.rPrecision {
		t.Errorf("the descriptions did not raise R-precision: %.2f against %.2f", with.rPrecision, without.rPrecision)
	}
}

// wordHits are the tags one of whose phrases is in the text as whole words,
// in order: the second signal.
func wordHits(text string) []c.TagID {
	ws := words(text)
	var out []c.TagID
	for _, t := range library {
		if slices.ContainsFunc(t.phrases(), func(p []string) bool { return containsRun(ws, p) }) {
			out = append(out, t.id)
		}
	}
	return out
}

// containsRun says whether p is a run of ws.
func containsRun(ws, p []string) bool {
	for i := 0; len(p) > 0 && i+len(p) <= len(ws); i++ {
		if slices.Equal(ws[i:i+len(p)], p) {
			return true
		}
	}
	return false
}

// TestQuotedPhrasesAreASecondSignal counts the word signal's hits on the
// toy with the names alone and with the quoted phrases too.
func TestQuotedPhrasesAreASecondSignal(t *testing.T) {
	count := func(quoted bool) (tp, fp int) {
		for _, cp := range captions {
			for _, id := range wordHits(cp.text) {
				if !quoted && !nameHit(id, cp.text) {
					continue
				}
				if slices.Contains(cp.tags, id) {
					tp++
				} else {
					fp++
				}
			}
		}
		return tp, fp
	}
	ntp, nfp := count(false)
	qtp, qfp := count(true)
	t.Logf("word signal, names and other names: %d right, %d wrong; with quoted phrases: %d right, %d wrong", ntp, nfp, qtp, qfp)
	if qtp <= ntp {
		t.Errorf("quoted phrases found nothing more: %d against %d", qtp, ntp)
	}
}

// nameHit says whether a tag's name or other names alone are in the text.
func nameHit(id c.TagID, text string) bool {
	i := slices.IndexFunc(library, func(t tag) bool { return t.id == id })
	ws := words(text)
	if containsRun(ws, words(library[i].name)) {
		return true
	}
	return slices.ContainsFunc(library[i].aliases, func(a string) bool { return containsRun(ws, words(a)) })
}

// TestTheMatchesAreEvidenceForTheMerge writes one file's matches as two
// tag_scores rows, the vectors' and the words', and runs the merge on them:
// suggestions and unsure items come out, never a confirmed tag.
func TestTheMatchesAreEvidenceForTheMerge(t *testing.T) {
	emb := bow{dim: 1024}
	cp := captions[4] // the knight in full plate with a sword
	v := emb.embed(cp.text)
	tagVecs, ids := make([]float32, 0, len(library)*emb.dim), make([]c.TagID, 0, len(library))
	for _, tg := range library {
		tagVecs = append(tagVecs, emb.embed(tg.passage(true))...)
		ids = append(ids, tg.id)
	}
	// Until the scale is fitted on the owner's answers (Platt, as the
	// classifier's), the toy maps a cosine of 0.3 to 0.5 and 0.5 to 0.88.
	scale := func(cos float32) float64 { return 1 / (1 + math.Exp(-(10*float64(cos) - 3))) }
	var vec c.TagScores
	for _, s := range rank(v, tagVecs, ids, emb.dim, 5, 0.25) {
		vec.Tags = append(vec.Tags, s.tag)
		vec.Scores = append(vec.Scores, uint16(math.Round(1000*scale(s.cosine))))
		vec.Descs = append(vec.Descs, 0) // the hash of the passage embedded
	}
	word := c.TagScores{}
	for _, id := range wordHits(cp.text) {
		word.Tags, word.Scores = append(word.Tags, id), append(word.Scores, 1000)
	}
	ev := []c.Evidence{row(t, "caption:qwen3-embedding-0.6b", vec), row(t, "words:caption", word)}

	var vocab []c.Tag
	for _, tg := range library {
		vocab = append(vocab, c.Tag{ID: tg.id, Type: c.TagGeneral, Name: tg.name, Description: tg.description})
	}
	rules := merge.DefaultRules()
	// The proposal's producer is its own, at the rank of the description
	// model's check (6, capped at 0.6); the spike rides on the classifier's
	// (rank 5, capped at 0.75), whose trust is per model. At 0.5 each, one
	// signal alone is an unsure item and the two together a suggestion.
	rules.Models = []merge.ModelTrust{
		{Producer: c.ProducerClassifier, Model: "caption:qwen3-embedding-0.6b", Trust: 0.5},
		{Producer: c.ProducerClassifier, Model: "words:caption", Trust: 0.5},
	}
	out := merge.Merge(c.MergeInput{File: 1, Kind: c.KindImage, Evidence: ev}, merge.NewVocabulary(vocab, nil, nil), rules)
	for _, a := range out.Assignments {
		t.Logf("suggested: %s at %.0f%% from %v", library[a.Tag-1].name, 100*a.Confidence, a.Producers)
		if a.State != c.TagSuggested {
			t.Errorf("the merge confirmed %d", a.Tag)
		}
	}
	for _, r := range out.Review {
		t.Logf("review item: %s %q %+v", r.Kind, r.Key, r.Candidates)
	}
	t.Logf("vectors: %+v; words: %+v", vec, word)
	if !slices.ContainsFunc(out.Assignments, func(a c.TagAssignment) bool { return a.Tag == 3 }) {
		t.Errorf("plate armor, matched by both signals, is not suggested: %+v", out)
	}
}

// row is a file's tag_scores row of the classifier's model.
func row(t *testing.T, model string, ts c.TagScores) c.Evidence {
	t.Helper()
	payload, err := json.Marshal(ts)
	if err != nil {
		t.Fatal(err)
	}
	return c.Evidence{File: 1, Producer: c.ProducerClassifier, Model: model, Kind: c.EvidenceTagScores, Payload: payload}
}
