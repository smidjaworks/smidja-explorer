package modeltest

import (
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/vectors"
)

// model is what the conformance tests every kind of model runs need of
// one: its info, a batch answered, and of each result its file, view and
// error.
type model[R any] struct {
	info c.ModelInfo
	run  func(context.Context, []c.Input) ([]R, error)
}

// runModel runs the tests every kind of model passes: its Info is valid; a
// batch gets one result per input, in order, each checked by check; a bad
// input fails alone; a cancelled context stops before the batch; an empty
// batch is answered with nothing. newModel makes the model, once per test.
func runModel[R any](t *testing.T, producer string, newModel func() model[R],
	of func(R) (c.FileID, c.ViewRef, error), check func(t *testing.T, i int, r R, info c.ModelInfo),
) {
	t.Run("Info", func(t *testing.T) { checkInfo(t, newModel().info, producer) })
	t.Run("OneResultPerInputInOrder", func(t *testing.T) {
		m := newModel()
		in := Inputs(t, m.info, false)
		res, err := m.run(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		checkOrder(t, in, res, of)
		for i, r := range res {
			check(t, i, r, m.info)
		}
	})
	t.Run("ABadInputFailsAlone", func(t *testing.T) {
		m := newModel()
		in := Inputs(t, m.info, true)
		res, err := m.run(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		checkBad(t, in, res, of)
	})
	t.Run("ACancelledContextStops", func(t *testing.T) {
		m := newModel()
		res, err := m.run(cancelled(), Inputs(t, m.info, false))
		checkCancelled(t, len(res), err)
	})
	t.Run("AnEmptyBatch", func(t *testing.T) {
		res, err := newModel().run(context.Background(), nil)
		if err != nil || len(res) != 0 {
			t.Errorf("an empty batch: %d results, %v", len(res), err)
		}
	})
}

// RunTagger runs the conformance tests of a tagger: runModel's, with tags
// highest first, and the same input getting the same tags.
func RunTagger(t *testing.T, newTagger func() c.Tagger) {
	runModel(t, c.ProducerTagger, func() model[c.TagResult] {
		tg := newTagger()
		return model[c.TagResult]{info: tg.Info(), run: tg.Tag}
	}, func(r c.TagResult) (c.FileID, c.ViewRef, error) { return r.File, r.Ref, r.Err },
		func(t *testing.T, i int, r c.TagResult, _ c.ModelInfo) { checkTags(t, i, r.Tags) })
	t.Run("TheSameInputTheSameTags", func(t *testing.T) {
		tg := newTagger()
		in := Inputs(t, tg.Info(), false)[:1]
		first, err1 := tg.Tag(context.Background(), in)
		again, err2 := tg.Tag(context.Background(), in)
		if err1 != nil || err2 != nil {
			t.Fatal(err1, err2)
		}
		if len(first[0].Tags) > 0 && (len(again[0].Tags) == 0 || first[0].Tags[0].Text != again[0].Tags[0].Text) {
			t.Errorf("the top tag changed: %v, then %v", first[0].Tags, again[0].Tags)
		}
	})
}

// RunEmbedder runs the conformance tests of an embedder: runModel's, with
// vectors of Info.Dim numbers, L2-normalised, the same input giving the
// same vector, and a short text read whole.
func RunEmbedder(t *testing.T, newEmbedder func() c.Embedder) {
	runModel(t, c.ProducerEmbedder, func() model[c.EmbedResult] {
		e := newEmbedder()
		return model[c.EmbedResult]{info: e.Info(), run: e.Embed}
	}, func(r c.EmbedResult) (c.FileID, c.ViewRef, error) { return r.File, r.Ref, r.Err },
		func(t *testing.T, i int, r c.EmbedResult, info c.ModelInfo) { checkVector(t, i, r.Vector, info.Dim) })
	t.Run("DimIsSet", func(t *testing.T) {
		if dim := newEmbedder().Info().Dim; dim < 1 {
			t.Errorf("Dim %d", dim)
		}
	})
	t.Run("AShortTextFits", func(t *testing.T) {
		if !newEmbedder().TextFits(context.Background(), "a cat") {
			t.Error("a text of two words is cut")
		}
	})
	t.Run("TheSameInputTheSameVector", func(t *testing.T) {
		e := newEmbedder()
		in := Inputs(t, e.Info(), false)
		first, err1 := e.Embed(context.Background(), in)
		again, err2 := e.Embed(context.Background(), in)
		if err1 != nil || err2 != nil {
			t.Fatal(err1, err2)
		}
		for i := range in {
			if cos := vectors.Cosine(first[i].Vector, again[i].Vector); cos < 0.999 {
				t.Errorf("input %d: cosine %.4f between two runs", i, cos)
			}
		}
	})
}

// RunCaptioner runs the conformance tests of a captioner (ADR 0059 §2):
// runModel's, with a description of some words for each image, its
// prompt's version set, and the same image getting the same description.
func RunCaptioner(t *testing.T, newCaptioner func() c.Captioner) {
	runModel(t, c.ProducerCaptioner, func() model[c.CaptionResult] {
		k := newCaptioner()
		return model[c.CaptionResult]{info: k.Info(), run: k.Describe}
	}, func(r c.CaptionResult) (c.FileID, c.ViewRef, error) { return r.File, r.Ref, r.Err },
		func(t *testing.T, i int, r c.CaptionResult, _ c.ModelInfo) {
			if len(r.Caption.Text) < 2 {
				t.Errorf("input %d: the description %q", i, r.Caption.Text)
			}
		})
	t.Run("PromptVersionIsSet", func(t *testing.T) {
		if v := newCaptioner().Info().PromptVersion; v < 1 {
			t.Errorf("prompt version %d", v)
		}
	})
	t.Run("TheSameImageTheSameDescription", func(t *testing.T) {
		k := newCaptioner()
		in := Inputs(t, k.Info(), false)[:1]
		first, err1 := k.Describe(context.Background(), in)
		again, err2 := k.Describe(context.Background(), in)
		if err1 != nil || err2 != nil {
			t.Fatal(err1, err2)
		}
		if first[0].Caption.Text != again[0].Caption.Text {
			t.Errorf("the description changed: %q, then %q", first[0].Caption.Text, again[0].Caption.Text)
		}
	})
}

// RunModelServer runs the conformance tests of a model server: once
// started it is healthy and has an address; starting it again is a no-op;
// a cancelled context stops Start; stopping it twice is no error.
// newServer makes the server, once per test; the test stops it after.
func RunModelServer(t *testing.T, newServer func(t *testing.T) c.ModelServer) {
	started := func(t *testing.T) c.ModelServer {
		t.Helper()
		s := newServer(t)
		t.Cleanup(func() { _ = s.Stop(context.Background()) })
		if err := s.Start(context.Background()); err != nil {
			t.Fatal(err)
		}
		return s
	}
	t.Run("StartedItIsHealthy", func(t *testing.T) {
		s := started(t)
		if err := s.Health(context.Background()); err != nil {
			t.Error(err)
		}
		if s.BaseURL() == "" {
			t.Error("no address once started")
		}
	})
	t.Run("StartingItAgainIsANoOp", func(t *testing.T) {
		s := started(t)
		base := s.BaseURL()
		if err := s.Start(context.Background()); err != nil || s.BaseURL() != base {
			t.Errorf("started again: %v, at %q then %q", err, base, s.BaseURL())
		}
	})
	t.Run("ACancelledContextStopsStart", func(t *testing.T) {
		s := newServer(t)
		t.Cleanup(func() { _ = s.Stop(context.Background()) })
		if err := s.Start(cancelled()); !errors.Is(err, context.Canceled) {
			t.Errorf("a cancelled Start: %v", err)
		}
	})
	t.Run("StoppingItTwice", func(t *testing.T) {
		s := started(t)
		if err1, err2 := s.Stop(context.Background()), s.Stop(context.Background()); err1 != nil || err2 != nil {
			t.Errorf("stopped twice: %v, %v", err1, err2)
		}
	})
}

// Inputs are, for a model that reads images, three generated images in a
// folder of the test's, files 1 to 3, and a text of no file when the model
// reads text too; with bad, a fourth image that is not there comes second,
// file 4. For a model of text alone they are three texts of files 1 to 3,
// and the bad one an image, which it does not read.
func Inputs(t *testing.T, info c.ModelInfo, bad bool) []c.Input {
	t.Helper()
	if !info.Reads(c.ViewImage) {
		return texts(t, bad)
	}
	dir := t.TempDir()
	colours := []color.RGBA{{200, 30, 30, 255}, {30, 160, 60, 255}, {40, 60, 210, 255}}
	var in []c.Input
	for i, col := range colours {
		p := filepath.Join(dir, "picture-"+string(rune('a'+i))+".png")
		writePicture(t, p, col)
		in = append(in, c.Input{File: c.FileID(i + 1), View: c.View{Ref: c.ViewRef{Kind: c.ViewImage}, ImagePath: p}})
	}
	if bad {
		gone := c.Input{File: 4, View: c.View{Ref: c.ViewRef{Kind: c.ViewImage}, ImagePath: filepath.Join(dir, "gone.png")}}
		in = slices.Insert(in, 1, gone)
	}
	if info.Reads(c.ViewText) {
		in = append(in, c.Input{View: c.View{Ref: c.ViewRef{Kind: c.ViewText}, Text: "a red square on a white background"}})
	}
	return in
}

// texts are the inputs of a model of text alone.
func texts(t *testing.T, bad bool) []c.Input {
	var in []c.Input
	for i, s := range []string{"a red square on white", "a green square on white", "a blue square on white"} {
		in = append(in, c.Input{File: c.FileID(i + 1), View: c.View{Ref: c.ViewRef{Kind: c.ViewText}, Text: s}})
	}
	if bad {
		pic := c.Input{File: 4, View: c.View{Ref: c.ViewRef{Kind: c.ViewImage}, ImagePath: filepath.Join(t.TempDir(), "a.png")}}
		in = slices.Insert(in, BadIndex, pic)
	}
	return in
}

// BadIndex is where Inputs puts the input that is not there.
const BadIndex = 1

// writePicture writes a 64 by 64 PNG: a square of col on white.
func writePicture(t *testing.T, path string, col color.RGBA) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := range 64 {
		for x := range 64 {
			img.Set(x, y, color.RGBA{255, 255, 255, 255})
			if x >= 16 && x < 48 && y >= 16 && y < 48 {
				img.Set(x, y, col)
			}
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func checkInfo(t *testing.T, info c.ModelInfo, producer string) {
	t.Helper()
	switch {
	case info.ID == "" || info.Name == "":
		t.Errorf("no ID or name: %+v", info)
	case info.Producer != producer:
		t.Errorf("producer %q, want %q", info.Producer, producer)
	case len(info.FileKinds) == 0 || len(info.Inputs) == 0:
		t.Errorf("no file kinds or inputs: %v, %v", info.FileKinds, info.Inputs)
	case info.Trust < 0 || info.Trust > 1 || math.IsNaN(info.Trust):
		t.Errorf("trust %v is not from 0 to 1", info.Trust)
	case info.Licence.SPDX == "":
		t.Error("no licence")
	}
}

func checkOrder[R any](t *testing.T, in []c.Input, res []R, of func(R) (c.FileID, c.ViewRef, error)) {
	t.Helper()
	if len(res) != len(in) {
		t.Fatalf("%d results for %d inputs", len(res), len(in))
	}
	for i, r := range res {
		file, ref, err := of(r)
		if file != in[i].File || ref != in[i].View.Ref {
			t.Errorf("result %d is of file %d %+v, want %d %+v", i, file, ref, in[i].File, in[i].View.Ref)
		}
		if err != nil {
			t.Errorf("input %d: %v", i, err)
		}
	}
}

func checkBad[R any](t *testing.T, in []c.Input, res []R, of func(R) (c.FileID, c.ViewRef, error)) {
	t.Helper()
	if len(res) != len(in) {
		t.Fatalf("%d results for %d inputs", len(res), len(in))
	}
	for i, r := range res {
		file, _, err := of(r)
		switch {
		case file != in[i].File:
			t.Errorf("result %d is of file %d, want %d", i, file, in[i].File)
		case i == BadIndex && err == nil:
			t.Errorf("the missing file %d has no error", file)
		case i != BadIndex && err != nil:
			t.Errorf("input %d failed with the bad one: %v", i, err)
		}
	}
}

func cancelled() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

func checkCancelled(t *testing.T, results int, err error) {
	t.Helper()
	if !errors.Is(err, context.Canceled) || results != 0 {
		t.Errorf("a cancelled batch: %d results, %v; want none and context.Canceled", results, err)
	}
}

func checkTags(t *testing.T, i int, tags []c.RawTag) {
	t.Helper()
	for j, tag := range tags {
		if tag.Text == "" || tag.Score < 0 || tag.Score > 1 {
			t.Errorf("input %d, tag %d: %+v", i, j, tag)
		}
		if j > 0 && tag.Score > tags[j-1].Score {
			t.Errorf("input %d: tags not highest first: %v", i, tags)
		}
	}
}

func checkVector(t *testing.T, i int, vec []float32, dim int) {
	t.Helper()
	if len(vec) != dim {
		t.Fatalf("input %d: %d numbers, want %d", i, len(vec), dim)
	}
	if n := math.Sqrt(float64(vectors.Dot32(vec, vec))); math.Abs(n-1) > 0.01 {
		t.Errorf("input %d: length %.4f, want 1", i, n)
	}
}
