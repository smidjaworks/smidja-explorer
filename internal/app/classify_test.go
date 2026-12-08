package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"testing"

	"reflib/internal/classify"
	"reflib/internal/classify/classtest"
	"reflib/internal/library/memlib"
	"reflib/internal/models/modeltest"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

const classifyModel = "siglip-fake"

// classifyRig is a library of files with vectors: the first tagFiles
// around one tag's centre, the rest the library's.
type classifyRig struct {
	lib   *memlib.Library
	vecs  *vectors.Memory
	k     *Classifier
	held  *vectors.Loader
	gen   *classtest.Gen
	files []c.FileID
	tag   c.TagID // "miku", a character
	ctx   context.Context
}

const (
	rigFiles = 2000
	tagFiles = 10
)

func newClassifyRig(t *testing.T) *classifyRig {
	t.Helper()
	r := &classifyRig{lib: memlib.New(), vecs: vectors.NewMemory(), gen: classtest.New(5, 20), ctx: tctx}
	dir, err := r.lib.EnsureDir(r.ctx, "/lib")
	must(t, err)
	must(t, r.lib.SetLibrary(r.ctx, dir.ID, true))
	entries := make([]c.ScanEntry, rigFiles)
	for i := range entries {
		entries[i] = c.ScanEntry{Name: fmt.Sprintf("f%03d.png", i), Kind: c.KindImage, Size: int64(i + 1)}
	}
	must(t, r.lib.UpsertScan(r.ctx, "/lib", entries))
	r.files, err = r.lib.QueryIDs(r.ctx, c.Query{Dirs: []c.DirID{dir.ID}, Order: []c.SortBy{{Key: c.SortName, Ascending: true}}})
	must(t, err)
	centre := r.gen.Centre()
	for i, f := range r.files {
		v := r.gen.Image()
		if i < tagFiles {
			v = r.gen.At(centre, 0.8)
		}
		must(t, r.vecs.PutVector(r.ctx, classifyModel, f, c.ViewRef{Kind: c.ViewImage}, v))
	}
	r.tag, err = r.lib.PutTag(r.ctx, 0, c.Tag{Type: c.TagCharacter, Name: "miku"})
	must(t, err)
	emb := modeltest.NewFakeEmbedder(c.ModelInfo{ID: classifyModel, Producer: c.ProducerEmbedder, Inputs: []c.ViewKind{c.ViewImage, c.ViewText}, Dim: classtest.Dim})
	r.held = vectors.NewLoader(r.vecs)
	r.k = NewClassifier(r.lib, r.vecs, r.held)
	r.k.Model = func() (ClassifierModel, bool) {
		return ClassifierModel{Embedder: emb, Scale: classify.Scale(classtest.SigLIP)}, true
	}
	return r
}

func (r *classifyRig) pass(t *testing.T) {
	t.Helper()
	must(t, r.k.pass(r.ctx))
	due, err := r.lib.ClassifierDue(r.ctx, 100)
	must(t, err)
	if len(due) != 0 {
		t.Errorf("%d tags still due after a pass", len(due))
	}
}

// rule is the tag's rule; ok is false when it has none.
func (r *classifyRig) rule(t *testing.T, tag c.TagID) (c.ClassifierRule, bool) {
	t.Helper()
	rules, err := r.lib.ClassifierRules(r.ctx, classifyModel)
	must(t, err)
	for _, rule := range rules {
		if rule.Tag == tag {
			return rule, true
		}
	}
	return c.ClassifierRule{}, false
}

// scored is the tag's score on each file, from the classifier's evidence
// of a rule kind.
func (r *classifyRig) scored(t *testing.T, tag c.TagID, kind c.RuleKind) map[c.FileID]uint16 {
	t.Helper()
	out := map[c.FileID]uint16{}
	for _, f := range r.files {
		ev, err := r.lib.EvidenceFor(r.ctx, f)
		must(t, err)
		for _, e := range ev {
			if e.Producer != c.ProducerClassifier || e.Model != classify.EvidenceModel(kind, classifyModel) {
				continue
			}
			var ts c.TagScores
			must(t, json.Unmarshal(e.Payload, &ts))
			for i, id := range ts.Tags {
				if id == tag {
					out[f] = ts.Scores[i]
				}
			}
		}
	}
	return out
}

func (r *classifyRig) medium(t *testing.T, name string) c.TagID {
	t.Helper()
	media, err := r.lib.Tags(r.ctx, c.TagMedium)
	must(t, err)
	for _, m := range media {
		if m.Name == name {
			return m.ID
		}
	}
	t.Fatalf("no medium %s", name)
	return 0
}

// The seeded media get phrase rules, and photo's score is kept for every
// file, low ones too: the scored mark of the photo tagger's routing.
func TestTheMediaGetPhraseRulesAndPhotoScores(t *testing.T) {
	t.Parallel()
	r := newClassifyRig(t)
	r.pass(t)
	photo := r.medium(t, "photo")
	rule, ok := r.rule(t, photo)
	if !ok || rule.Kind != c.RulePhrase || rule.CalibA != classtest.SigLIP.Logit {
		t.Fatalf("photo's rule %+v %v", rule.Kind, ok)
	}
	scores, err := r.lib.ConditionScores(r.ctx, photo, classifyModel, r.files)
	must(t, err)
	if len(scores) != rigFiles {
		t.Errorf("photo scored on %d files of %d", len(scores), rigFiles)
	}
	if _, ok := r.rule(t, r.tag); ok {
		t.Error("a tag with neither examples nor a description has a rule")
	}
}

// Five confirms make a centroid that finds the tag's other images; five
// rejections more make it linear; the evidence is marked for the merge.
func TestExamplesRefitTheRuleWhenDue(t *testing.T) {
	t.Parallel()
	r := newClassifyRig(t)
	r.pass(t)
	must(t, r.lib.SetState(r.ctx, 0, r.files[:5], r.tag, c.TagConfirmed))
	r.pass(t)
	rule, ok := r.rule(t, r.tag)
	if !ok || rule.Kind != c.RuleCentroid || rule.Positives != 5 {
		t.Fatalf("after five confirms: %+v", rule)
	}
	found := r.scored(t, r.tag, c.RuleCentroid)
	for _, f := range r.files[5:tagFiles] {
		if found[f] < 500 {
			t.Errorf("file %d of the tag scored %d", f, found[f])
		}
	}
	for _, f := range r.files[tagFiles:] {
		if _, ok := found[f]; ok {
			t.Errorf("library file %d found", f)
		}
	}
	due, err := r.lib.MergeDue(r.ctx, rigFiles)
	must(t, err)
	if len(due) < tagFiles-5 {
		t.Errorf("%d files due for the merge", len(due))
	}

	must(t, r.lib.SetState(r.ctx, 0, r.files[tagFiles:tagFiles+5], r.tag, c.TagRejected))
	r.pass(t)
	if rule, _ := r.rule(t, r.tag); rule.Kind != c.RuleLinear || rule.Negatives != 5 {
		t.Fatalf("after five rejections: %+v", rule)
	}
	if left := r.scored(t, r.tag, c.RuleCentroid); len(left) != 0 {
		t.Errorf("the centroid's evidence stayed on %d files", len(left))
	}
	if found := r.scored(t, r.tag, c.RuleLinear); len(found) < tagFiles-5 {
		t.Errorf("the linear rule found %d files", len(found))
	}
}

// A new vector is scored against every rule without a refit.
func TestNewVectorsAreScored(t *testing.T) {
	t.Parallel()
	r := newClassifyRig(t)
	must(t, r.lib.SetState(r.ctx, 0, r.files[:5], r.tag, c.TagConfirmed))
	late := r.files[5]
	stored, err := r.vecs.GetVectors(r.ctx, classifyModel, []c.FileID{late})
	must(t, err)
	must(t, r.vecs.DeleteFileVectors(r.ctx, []c.FileID{late}))
	r.pass(t)
	if _, ok := r.scored(t, r.tag, c.RuleCentroid)[late]; ok {
		t.Fatal("scored before its vector")
	}
	must(t, r.vecs.PutVector(r.ctx, classifyModel, late, c.ViewRef{Kind: c.ViewImage}, stored[late][0].Vec))
	r.k.Enqueue([]c.FileID{late})
	r.pass(t)
	if got := r.scored(t, r.tag, c.RuleCentroid)[late]; got < 500 {
		t.Errorf("the new vector scored %d", got)
	}
	photo := r.medium(t, "photo")
	if s, err := r.lib.ConditionScores(r.ctx, photo, classifyModel, []c.FileID{late}); err != nil || len(s) != 1 {
		t.Errorf("no photo score for the new vector: %v %v", s, err)
	}
}

// A description gives a tag a phrase rule; "Find images for this tag"
// ranks the library by it and writes nothing.
func TestADescriptionMakesAPhraseRuleAndFindsImages(t *testing.T) {
	t.Parallel()
	r := newClassifyRig(t)
	r.pass(t)
	const text = "a girl with long teal twin tails"
	must(t, r.lib.SetTagDescription(r.ctx, 0, r.tag, text))
	target := r.files[40]
	must(t, r.vecs.PutVector(r.ctx, classifyModel, target, c.ViewRef{Kind: c.ViewImage}, modeltest.Vector(text, classtest.Dim)))
	r.held.Release() // as the app does when vectors change under it
	r.pass(t)
	if rule, ok := r.rule(t, r.tag); !ok || rule.Kind != c.RulePhrase {
		t.Fatalf("rule %+v %v", rule.Kind, ok)
	}
	got, err := r.k.FindForTag(r.ctx, r.tag, 3)
	must(t, err)
	if len(got) != 3 || got[0].File != target {
		t.Errorf("found %+v", got)
	}
	scale := classify.Scale(classtest.SigLIP)
	if want := scale.Estimate(1); len(got) > 0 && math.Abs(got[0].Cosine-want) > 1e-3 {
		t.Errorf("the best shows %v, want the model's estimate %v, as a sentence does", got[0].Cosine, want)
	}
	plain, err := r.lib.PutTag(r.ctx, 0, c.Tag{Type: c.TagGeneral, Name: "coat"})
	must(t, err)
	if _, err := r.k.FindForTag(r.ctx, plain, 3); !errors.Is(err, errNoDescription) {
		t.Errorf("a tag without a description: %v", err)
	}
}

// Held heavy work fits nothing; with no embedding model nothing runs.
func TestTheClassifierWaitsForHeavyWork(t *testing.T) {
	t.Parallel()
	r := newClassifyRig(t)
	ctx, cancel := context.WithCancel(r.ctx)
	r.k.Held = func() bool { cancel(); return true }
	if err := r.k.pass(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("held: %v", err)
	}
	if rules, _ := r.lib.ClassifierRules(r.ctx, classifyModel); len(rules) != 0 {
		t.Errorf("%d rules fitted while held", len(rules))
	}
	r.k.Held = nil
	r.k.Model = func() (ClassifierModel, bool) { return ClassifierModel{}, false }
	must(t, r.k.pass(r.ctx))
	if _, err := r.k.FindForTag(r.ctx, r.tag, 1); !errors.Is(err, errNoEmbedder) {
		t.Errorf("no model: %v", err)
	}
}

// A medium taught by five confirms is fitted among the media's phrases:
// its rule keeps its phrase folded in, and it keeps winning on its own
// images, its share of the softmax kept as photo's score. The rig's
// phrases are noise but photo's: its images lie near its description, and
// the noise has photo win on some of the library before teaching too, on
// no more after.
func TestATaughtMediumWinsAmongTheMedia(t *testing.T) {
	t.Parallel()
	r := newClassifyRig(t)
	phrase := modeltest.Vector("a photograph", classtest.Dim)
	for _, f := range r.files[:tagFiles] {
		must(t, r.vecs.PutVector(r.ctx, classifyModel, f, c.ViewRef{Kind: c.ViewImage}, r.gen.At(phrase, 0.3)))
	}
	r.pass(t)
	photo := r.medium(t, "photo")
	before := r.scored(t, photo, c.RulePhrase)
	must(t, r.lib.SetState(r.ctx, 0, r.files[:5], photo, c.TagConfirmed))
	r.pass(t)
	rule, ok := r.rule(t, photo)
	if !ok || rule.Kind != c.RuleCentroid || rule.CalibA != 1 {
		t.Fatalf("photo's rule %+v", rule)
	}
	found := r.scored(t, photo, c.RuleCentroid)
	scores, err := r.lib.ConditionScores(r.ctx, photo, classifyModel, r.files)
	must(t, err)
	for _, f := range r.files[5:tagFiles] {
		if found[f] < 900 || scores[f] < 0.9 {
			t.Errorf("photo %d on file %d, its score %v", found[f], f, scores[f])
		}
	}
	if len(found) > len(before) {
		t.Errorf("photo won on %d files, on %d by its phrase", len(found), len(before))
	}
}

// rulesReads counts the reads of the classifier's rules.
type rulesReads struct {
	*memlib.Library
	reads int
}

func (l *rulesReads) ClassifierRules(ctx context.Context, model string) ([]c.ClassifierRule, error) {
	l.reads++
	return l.Library.ClassifierRules(ctx, model)
}

// The rules are read once while new vectors are scored a batch at a time,
// and again only after a rule was written (ADR 0051).
func TestTheRulesAreReadAgainOnlyWhenOneChanged(t *testing.T) {
	t.Parallel()
	r := newClassifyRig(t)
	lib := &rulesReads{Library: r.lib}
	r.k.lib = lib
	r.pass(t) // fits the media, then scores every file, eight batches
	if lib.reads > 2 {
		t.Errorf("the rules were read %d times in a pass of %d batches", lib.reads, rigFiles/classifyNewBatch)
	}
	lib.reads = 0
	r.k.Enqueue(r.files[:classifyNewBatch])
	r.k.Enqueue(r.files[classifyNewBatch : 2*classifyNewBatch])
	r.pass(t)
	if lib.reads != 0 {
		t.Errorf("the rules were read %d times with none changed", lib.reads)
	}
	must(t, r.lib.SetState(r.ctx, 0, r.files[:5], r.tag, c.TagConfirmed))
	r.pass(t)
	r.k.Enqueue(r.files[5:6])
	r.pass(t)
	if lib.reads != 1 {
		t.Errorf("the rules were read %d times after one was written, want once", lib.reads)
	}
	if got := r.scored(t, r.tag, c.RuleCentroid); got[r.files[5]] < 500 {
		t.Errorf("the new rule did not score: %v", got[r.files[5]])
	}
}

// "Find images for this tag" for a medium ranks by its share of the
// media's softmax, the score its condition and evidence are written at,
// not its rule's own probability.
func TestFindImagesForAMediumRanksByItsShare(t *testing.T) {
	t.Parallel()
	r := newClassifyRig(t)
	phrase := modeltest.Vector("a photograph", classtest.Dim)
	for _, f := range r.files[:tagFiles] {
		must(t, r.vecs.PutVector(r.ctx, classifyModel, f, c.ViewRef{Kind: c.ViewImage}, r.gen.At(phrase, 0.3)))
	}
	r.pass(t)
	photo := r.medium(t, "photo")
	got, from, err := r.k.RankForTag(r.ctx, photo, rigFiles)
	must(t, err)
	if from != matchFromDescription || len(got) != rigFiles {
		t.Fatalf("ranked %d from %s", len(got), from)
	}
	shares, err := r.lib.ConditionScores(r.ctx, photo, classifyModel, r.files)
	must(t, err)
	stored, err := r.vecs.GetVectors(r.ctx, classifyModel, r.files)
	must(t, err)
	rule, _ := r.rule(t, photo)
	apart := 0
	for _, m := range got {
		if math.Abs(m.Cosine-float64(shares[m.File])) > 1e-3 {
			t.Fatalf("file %d ranked at %.4f, its share %.4f", m.File, m.Cosine, shares[m.File])
		}
		if math.Abs(classify.Score(rule, stored[m.File][0].Vec)-m.Cosine) > 0.1 {
			apart++
		}
	}
	if apart == 0 {
		t.Error("every file ranked at its rule's own probability: the rivals do not count")
	}
}

// quitAtDue is a library that ends the pass's context as soon as the
// tags due are read: what a quit does while the rules are fitted.
type quitAtDue struct {
	*memlib.Library
	quit context.CancelFunc
}

func (l *quitAtDue) ClassifierDue(ctx context.Context, limit int) ([]c.ClassifierTicket, error) {
	l.quit()
	return l.Library.ClassifierDue(ctx, limit)
}

// A quit while the rules are fitted stops the pass: no rule is written,
// the tag stays due, and the next pass fits and scores it.
func TestAQuitWhileFittingWritesNothing(t *testing.T) {
	t.Parallel()
	r := newClassifyRig(t)
	r.pass(t)
	must(t, r.lib.SetState(r.ctx, 0, r.files[:5], r.tag, c.TagConfirmed))
	must(t, r.lib.SetState(r.ctx, 0, r.files[tagFiles:tagFiles+5], r.tag, c.TagRejected))
	ctx, cancel := context.WithCancel(r.ctx)
	r.k.lib = &quitAtDue{Library: r.lib, quit: cancel}
	if err := r.k.pass(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("a quit while fitting: %v", err)
	}
	if rule, ok := r.rule(t, r.tag); ok {
		t.Errorf("a %s rule written after a quit", rule.Kind)
	}
	due, err := r.lib.ClassifierDue(r.ctx, 100)
	must(t, err)
	if len(due) != 1 || due[0].Tag != r.tag {
		t.Errorf("due after a quit: %+v", due)
	}
	r.k.lib = r.lib
	r.pass(t)
	if rule, _ := r.rule(t, r.tag); rule.Kind != c.RuleLinear {
		t.Errorf("after the next pass: %+v", rule.Kind)
	}
	if found := r.scored(t, r.tag, c.RuleLinear); len(found) < tagFiles-5 {
		t.Errorf("the linear rule found %d files", len(found))
	}
}
