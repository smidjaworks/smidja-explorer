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
)

// RunTagger runs the conformance tests of a tagger: its Info is valid; a
// batch gets one result per input, in order; a bad input fails alone; a
// cancelled context stops before the batch; an empty batch is answered
// with nothing; the same input gets the same tags. newTagger makes the
// tagger, once per test.
func RunTagger(t *testing.T, newTagger func() c.Tagger) {
	t.Run("Info", func(t *testing.T) { checkInfo(t, newTagger().Info(), c.ProducerTagger) })
	t.Run("OneResultPerInputInOrder", func(t *testing.T) {
		tg := newTagger()
		in := Inputs(t, tg.Info(), false)
		res, err := tg.Tag(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		checkOrder(t, in, res, func(r c.TagResult) (c.FileID, c.ViewRef, error) { return r.File, r.Ref, r.Err })
		for i, r := range res {
			checkTags(t, i, r.Tags)
		}
	})
	t.Run("ABadInputFailsAlone", func(t *testing.T) {
		tg := newTagger()
		in := Inputs(t, tg.Info(), true)
		res, err := tg.Tag(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		checkBad(t, in, res, func(r c.TagResult) (c.FileID, c.ViewRef, error) { return r.File, r.Ref, r.Err })
	})
	t.Run("ACancelledContextStops", func(t *testing.T) {
		tg := newTagger()
		res, err := tg.Tag(cancelled(), Inputs(t, tg.Info(), false))
		checkCancelled(t, len(res), err)
	})
	t.Run("AnEmptyBatch", func(t *testing.T) {
		res, err := newTagger().Tag(context.Background(), nil)
		if err != nil || len(res) != 0 {
			t.Errorf("an empty batch: %d results, %v", len(res), err)
		}
	})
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

// RunEmbedder runs the conformance tests of an embedder: as RunTagger's,
// with vectors of Info.Dim numbers, L2-normalised, the same input giving
// the same vector, and text read when Info says so.
func RunEmbedder(t *testing.T, newEmbedder func() c.Embedder) {
	t.Run("Info", func(t *testing.T) {
		info := newEmbedder().Info()
		checkInfo(t, info, c.ProducerEmbedder)
		if info.Dim < 1 {
			t.Errorf("Dim %d", info.Dim)
		}
	})
	t.Run("OneResultPerInputInOrder", func(t *testing.T) {
		e := newEmbedder()
		in := Inputs(t, e.Info(), false)
		res, err := e.Embed(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		checkOrder(t, in, res, func(r c.EmbedResult) (c.FileID, c.ViewRef, error) { return r.File, r.Ref, r.Err })
		for i, r := range res {
			checkVector(t, i, r.Vector, e.Info().Dim)
		}
	})
	t.Run("ABadInputFailsAlone", func(t *testing.T) {
		e := newEmbedder()
		in := Inputs(t, e.Info(), true)
		res, err := e.Embed(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		checkBad(t, in, res, func(r c.EmbedResult) (c.FileID, c.ViewRef, error) { return r.File, r.Ref, r.Err })
	})
	t.Run("ACancelledContextStops", func(t *testing.T) {
		e := newEmbedder()
		res, err := e.Embed(cancelled(), Inputs(t, e.Info(), false))
		checkCancelled(t, len(res), err)
	})
	t.Run("AnEmptyBatch", func(t *testing.T) {
		res, err := newEmbedder().Embed(context.Background(), nil)
		if err != nil || len(res) != 0 {
			t.Errorf("an empty batch: %d results, %v", len(res), err)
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
			if cos := cosine(first[i].Vector, again[i].Vector); cos < 0.999 {
				t.Errorf("input %d: cosine %.4f between two runs", i, cos)
			}
		}
	})
}

// Inputs are three generated images in a folder of the test's, files 1 to
// 3, and a text of no file when the model reads text. With bad, a fourth
// image that is not there comes second, file 4.
func Inputs(t *testing.T, info c.ModelInfo, bad bool) []c.Input {
	t.Helper()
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
	if n := math.Sqrt(dot(vec, vec)); math.Abs(n-1) > 0.01 {
		t.Errorf("input %d: length %.4f, want 1", i, n)
	}
}

func dot(a, b []float32) float64 {
	var s float64
	for i := range a {
		s += float64(a[i]) * float64(b[i])
	}
	return s
}

func cosine(a, b []float32) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}
	return dot(a, b) / math.Sqrt(dot(a, a)*dot(b, b))
}
