package app

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"testing"

	"reflib/internal/classify"
	"reflib/internal/library/memlib"
	"reflib/internal/models/modeltest"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// trainedDim is the length of the vectors the trained rule reads, and
// trainedPictures the media of the pictures in its answers, in order.
const trainedDim = 1152

var trainedPictures = []string{"photo", "illustration", "3D render", "screenshot", "pixel art", "AI-generated"}

// trainedRig is a library of one picture a medium and the classifier over
// it, with the media's trained rule.
func trainedRig(t *testing.T) *classifyRig {
	t.Helper()
	r := &classifyRig{lib: memlib.New(), vecs: vectors.NewMemory(), ctx: tctx}
	dir, err := r.lib.EnsureDir(r.ctx, "/lib")
	must(t, err)
	must(t, r.lib.SetLibrary(r.ctx, dir.ID, true))
	entries := make([]c.ScanEntry, len(trainedPictures))
	for i := range entries {
		entries[i] = c.ScanEntry{Name: fmt.Sprintf("f%d.png", i), Kind: c.KindImage, Size: int64(i + 1)}
	}
	must(t, r.lib.UpsertScan(r.ctx, "/lib", entries))
	r.files, err = r.lib.QueryIDs(r.ctx, c.Query{Dirs: []c.DirID{dir.ID}, Order: []c.SortBy{{Key: c.SortName, Ascending: true}}})
	must(t, err)
	data, err := os.ReadFile("../classify/testdata/trained-answers.bin")
	must(t, err)
	stride := len(data) / 4 / len(trainedPictures)
	for i, f := range r.files {
		v := make([]float32, trainedDim)
		for j := range v {
			v[j] = math.Float32frombits(binary.LittleEndian.Uint32(data[4*(i*stride+j):]))
		}
		must(t, r.vecs.PutVector(r.ctx, classifyModel, f, c.ViewRef{Kind: c.ViewImage}, v))
	}
	emb := modeltest.NewFakeEmbedder(c.ModelInfo{ID: classifyModel, Producer: c.ProducerEmbedder, Inputs: []c.ViewKind{c.ViewImage, c.ViewText}, Dim: trainedDim})
	r.held = vectors.NewLoader(r.vecs)
	r.k = NewClassifier(r.lib, r.vecs, r.held)
	r.k.Model = func() (ClassifierModel, bool) {
		return ClassifierModel{Embedder: emb, Scale: classify.Scale{Logit: 110, Bias: -16}, Trained: classify.TrainedFor("siglip2-so400m-16-384-v1")}, true
	}
	return r
}

// The media as they came are told by the trained rule; once the owner
// describes one in other words, all of them by their words, and back.
func TestTheMediaAreToldByTheTrainedRule(t *testing.T) {
	t.Parallel()
	r := trainedRig(t)
	told := func(when string) {
		t.Helper()
		r.pass(t)
		for i, name := range trainedPictures {
			if got := r.scored(t, r.medium(t, name), c.RuleTrained)[r.files[i]]; got < 850 {
				t.Errorf("%s, the %s: %d of 1000", when, name, got)
			}
		}
	}
	told("as they came")
	if _, ok := r.rule(t, r.medium(t, "sketch")); ok {
		t.Error("sketch, which the trained rule has no class for, has a rule")
	}
	photo := r.medium(t, "photo")
	must(t, r.lib.SetTagDescription(r.ctx, 0, photo, "a holiday photo"))
	r.pass(t)
	for _, name := range append([]string{"sketch"}, trainedPictures...) {
		if rule, ok := r.rule(t, r.medium(t, name)); !ok || rule.Kind != c.RulePhrase {
			t.Errorf("%s beside the owner's words: %q", name, rule.Kind)
		}
	}
	must(t, r.lib.SetTagDescription(r.ctx, 0, photo, "a photograph"))
	told("described as before")
}
