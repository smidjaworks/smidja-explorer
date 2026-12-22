package app

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"reflib/internal/testkit"

	"reflib/internal/api"
	"reflib/internal/library/memlib"
	"reflib/internal/models/modeltest"
	"reflib/internal/tags/tagtext"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

const textModel = "qwen-fake"

// captionRig is a library of described files, their description vectors
// by a fake text model, and three tags: two describing, one a character.
type captionRig struct {
	lib            *memlib.Library
	texts          *vectors.Memory
	k              *CaptionMatch
	emb            *modeltest.FakeEmbedder
	files          []c.FileID
	desc           map[c.FileID]string
	fog, rim, miku c.TagID
}

func newCaptionRig(t *testing.T) *captionRig {
	t.Helper()
	r := &captionRig{lib: memlib.New(), texts: vectors.NewMemory(), desc: map[c.FileID]string{}}
	dir, err := r.lib.EnsureDir(tctx, "/lib")
	must(t, err)
	must(t, r.lib.SetLibrary(tctx, dir.ID, true))
	entries := make([]c.ScanEntry, 4)
	for i := range entries {
		entries[i] = c.ScanEntry{Name: fmt.Sprintf("f%d.png", i), Kind: c.KindImage, Size: int64(i + 1)}
	}
	must(t, r.lib.UpsertScan(tctx, "/lib", entries))
	r.files, err = r.lib.QueryIDs(tctx, c.Query{Dirs: []c.DirID{dir.ID}, Order: []c.SortBy{{Key: c.SortName, Ascending: true}}})
	must(t, err)
	r.fog = r.tag(t, c.TagGeneral, "fog", `Mist that hides the distance; "haze".`)
	r.rim = r.tag(t, c.TagGeneral, "rim light", "")
	r.miku = r.tag(t, c.TagCharacter, "miku", "")
	r.emb = modeltest.NewFakeEmbedder(c.ModelInfo{ID: textModel, Producer: c.ProducerEmbedder, Inputs: []c.ViewKind{c.ViewText}, Dim: 64})
	r.k = NewCaptionMatch(r.lib, r.texts)
	r.k.Model = func() (CaptionModel, bool) { return CaptionModel{Embedder: r.emb}, true }
	r.k.Texts = func(_ context.Context, files []c.FileID) (map[c.FileID]string, error) {
		out := map[c.FileID]string{}
		for _, f := range files {
			out[f] = r.desc[f]
		}
		return out, nil
	}
	// f0 reads as the fog tag's passage, f1 says haze, f2 names miku, f3 nothing.
	r.describe(t, 0, "A street at dusk.", tagtext.Passage("fog", nil, `Mist that hides the distance; "haze".`))
	r.describe(t, 1, "Haze over the hills.", "")
	r.describe(t, 2, "Miku waves.", "")
	r.describe(t, 3, "A bowl of fruit.", "")
	return r
}

func (r *captionRig) tag(t *testing.T, kind c.TagType, name, desc string) c.TagID {
	t.Helper()
	id, err := r.lib.PutTag(tctx, 0, c.Tag{Type: kind, Name: name, Description: desc})
	must(t, err)
	return id
}

// describe gives file i its description and a vector: of like, when
// given, else of the text.
func (r *captionRig) describe(t *testing.T, i int, text, like string) {
	t.Helper()
	f := r.files[i]
	r.desc[f] = text
	key := text
	if like != "" {
		key = like
	}
	must(t, r.texts.PutVector(tctx, textModel, f, c.ViewRef{Kind: c.ViewText}, modeltest.Vector(key, 64)))
}

// matched are the tags of the file's caption_match row of the model.
func (r *captionRig) matched(t *testing.T, i int, model string) []c.TagID {
	t.Helper()
	f := r.files[i]
	have, err := r.lib.EvidenceOf(tctx, c.ProducerCaptionMatch, []c.FileID{f})
	must(t, err)
	for _, e := range have[f] {
		if e.Model == model {
			var ts c.TagScores
			must(t, json.Unmarshal(e.Payload, &ts))
			if len(ts.Descs) != len(ts.Tags) {
				t.Errorf("row %s of file %d carries %d description hashes for %d tags", model, i, len(ts.Descs), len(ts.Tags))
			}
			return ts.Tags
		}
	}
	return nil
}

func TestCaptionMatchReadsTheTagsAndMatchesEveryDescription(t *testing.T) {
	t.Parallel()
	r := newCaptionRig(t)
	must(t, r.k.pass(tctx))
	stored, err := r.texts.TagVectors(tctx, textModel)
	must(t, err)
	got := make([]c.TagID, len(stored))
	for i, v := range stored {
		got[i] = v.Tag
	}
	if !slices.Contains(got, r.fog) || !slices.Contains(got, r.rim) || slices.Contains(got, r.miku) {
		t.Errorf("tags read %v; want the describing tags %d and %d, never the character %d", got, r.fog, r.rim, r.miku)
	}
	vectorsRow := c.CaptionMatchVectors + textModel
	if m := r.matched(t, 0, vectorsRow); !slices.Contains(m, r.fog) {
		t.Errorf("file 0, which reads as fog's passage, matched %v by the vectors", m)
	}
	if m := r.matched(t, 1, c.CaptionMatchWords); !slices.Equal(m, []c.TagID{r.fog}) {
		t.Errorf("file 1 says haze, fog's quoted phrase: matched %v by the words", m)
	}
	if m := r.matched(t, 2, c.CaptionMatchWords); m != nil {
		t.Errorf("file 2 names a character, which is never matched: %v", m)
	}
}

func TestCaptionMatchRedoesATagWhoseDescriptionChanged(t *testing.T) {
	t.Parallel()
	r := newCaptionRig(t)
	must(t, r.k.pass(tctx))
	before := inputsOf(r.emb)
	must(t, r.lib.SetTagDescription(tctx, 0, r.rim, `A bright outline; "fruit" for the test.`))
	must(t, r.k.pass(tctx))
	if read := inputsOf(r.emb) - before; read != 1 {
		t.Errorf("the text model was asked %d times; want one text, the one tag changed", read)
	}
	if m := r.matched(t, 3, c.CaptionMatchWords); !slices.Equal(m, []c.TagID{r.rim}) {
		t.Errorf("file 3 has the changed tag's new phrase: matched %v", m)
	}
	if m := r.matched(t, 1, c.CaptionMatchWords); !slices.Equal(m, []c.TagID{r.fog}) {
		t.Errorf("file 1 keeps fog, a tag not redone: %v", m)
	}
	must(t, r.lib.SetTagDescription(tctx, 0, r.rim, ""))
	must(t, r.k.pass(tctx))
	if m := r.matched(t, 3, c.CaptionMatchWords); m != nil {
		t.Errorf("the phrase gone, file 3 keeps %v", m)
	}
}

func TestCaptionMatchMatchesTheFilesTheTextModelReads(t *testing.T) {
	t.Parallel()
	r := newCaptionRig(t)
	must(t, r.k.pass(tctx))
	r.describe(t, 3, "Thick fog at sea.", "")
	r.k.Enqueue([]c.FileID{r.files[3]})
	must(t, r.k.pass(tctx))
	if m := r.matched(t, 3, c.CaptionMatchWords); !slices.Equal(m, []c.TagID{r.fog}) {
		t.Errorf("file 3, read again, matched %v", m)
	}
}

func TestCaptionMatchWaitsWithoutATextModel(t *testing.T) {
	t.Parallel()
	r := newCaptionRig(t)
	r.k.Model = func() (CaptionModel, bool) { return CaptionModel{}, false }
	must(t, r.k.pass(tctx))
	if stored, _ := r.texts.TagVectors(tctx, textModel); len(stored) != 0 {
		t.Errorf("without a text model %d tags were read", len(stored))
	}
}

func TestLikeTagsRanksTheTagsBySentence(t *testing.T) {
	t.Parallel()
	r := newCaptionRig(t)
	must(t, r.k.pass(tctx))
	got, err := r.k.LikeTags(tctx, tagtext.Passage("rim light", nil, ""), 5)
	must(t, err)
	if len(got) == 0 || got[0].Tag != r.rim {
		t.Errorf("tags like rim light's passage: %+v", got)
	}
}

// inputsOf is how many texts the fake has been given.
func inputsOf(e *modeltest.FakeEmbedder) int {
	n := 0
	for _, b := range e.Batches() {
		n += len(b)
	}
	return n
}

// The app's end halts the matching with the other readers: a pass deep in
// a batch ends at the runner's halt, before its stop comes in its turn,
// and takes no further batch.
func TestTheRunnersHaltEndsTheCaptionMatchInABatch(t *testing.T) {
	t.Parallel()
	r := newCaptionRig(t)
	in, ended := make(chan struct{}), make(chan struct{})
	var batches atomic.Int32
	r.k.Texts = func(ctx context.Context, _ []c.FileID) (map[c.FileID]string, error) {
		if batches.Add(1) == 1 {
			close(in)
		}
		<-ctx.Done()
		return nil, ctx.Err()
	}
	r.k.jobLoop = newLoop(api.JobCaptionMatch, func(ctx context.Context) {
		r.k.loop(ctx)
		close(ended)
	})
	runner := newJobRunner(NewJobBoard(r.lib), func() (func(string) func() bool, c.Governor) { return nil, nil })
	runner.Add(r.k)
	t.Cleanup(r.k.Stop)
	r.k.Enqueue(r.files)
	runner.Start()
	select {
	case <-in:
	case <-time.After(testkit.Patience):
		t.Fatal("the matching took no batch")
	}
	runner.Halt()
	select {
	case <-ended:
	case <-time.After(testkit.Patience):
		t.Fatal("the runner's halt left the matching in its batch")
	}
	if n := batches.Load(); n != 1 {
		t.Errorf("the matching took %d batches, want the one the halt cut", n)
	}
}
