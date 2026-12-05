package modeltest

import (
	"context"
	"errors"
	"testing"
	"time"

	c "reflib/internal/contracts"
)

// taggerInfo and embedderInfo are valid infos for fakes.
func taggerInfo() c.ModelInfo {
	return c.ModelInfo{
		ID: "fake-tagger-v1", Name: "Fake tagger", Producer: c.ProducerTagger,
		FileKinds: []c.MediaKind{c.KindImage}, Inputs: []c.ViewKind{c.ViewImage},
		Vocabulary: c.Vocabulary{
			Labels:     []c.Label{{Name: "red", NS: "general"}, {Name: "square", NS: "general"}, {Name: "someone", NS: "character"}},
			Thresholds: map[string]float32{"character": 0.5}, Floor: 0.1,
		},
		Trust: 0.8, Licence: c.Licence{SPDX: "Apache-2.0"},
	}
}

func embedderInfo() c.ModelInfo {
	return c.ModelInfo{
		ID: "fake-embedder-v1", Name: "Fake embedder", Producer: c.ProducerEmbedder,
		FileKinds: []c.MediaKind{c.KindImage}, Inputs: []c.ViewKind{c.ViewImage, c.ViewText},
		Dim: 16, Trust: 1, Licence: c.Licence{SPDX: "Apache-2.0"},
	}
}

func faceInfo(id, producer string, dim int) c.ModelInfo {
	return c.ModelInfo{
		ID: id, Name: id, Producer: producer, FileKinds: []c.MediaKind{c.KindImage}, Inputs: []c.ViewKind{c.ViewImage},
		Dim: dim, Trust: 0.85, Licence: c.Licence{SPDX: "MIT"},
	}
}

func TestTheFakeFaceDetectorConforms(t *testing.T) {
	RunFaceDetector(t, func() c.FaceDetector {
		return NewFakeFaceDetector(faceInfo("fake-detector-v1", c.ProducerFaceDetector, 0))
	})
}

func TestTheFakeFaceRecogniserConforms(t *testing.T) {
	RunFaceRecogniser(t, func() c.FaceRecogniser {
		return NewFakeFaceRecogniser(faceInfo("fake-recogniser-v1", c.ProducerFaceRecogniser, 16))
	})
}

func TestTheFakeTaggerConforms(t *testing.T) {
	RunTagger(t, func() c.Tagger { return NewFakeTagger(taggerInfo()) })
}

func TestTheFakeEmbedderConforms(t *testing.T) {
	RunEmbedder(t, func() c.Embedder { return NewFakeEmbedder(embedderInfo()) })
}

func TestTheFakesRecordBatchesAndFailWhatTheyAreTold(t *testing.T) {
	f := NewFakeTagger(taggerInfo())
	in := Inputs(t, f.Info(), false)
	boom := errors.New("boom")
	f.Fail[in[2].View.ImagePath] = boom
	res, err := f.Tag(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if !errors.Is(res[2].Err, boom) || res[0].Err != nil {
		t.Errorf("errors %v, %v", res[0].Err, res[2].Err)
	}
	for _, r := range res[:2] {
		for _, tag := range r.Tags {
			if tag.Namespace == "character" && tag.Score < 0.5 || tag.Score < 0.1 {
				t.Errorf("a tag under its floor: %+v", tag)
			}
		}
	}
	if b := f.Batches(); len(b) != 1 || len(b[0]) != len(in) {
		t.Errorf("batches %v", b)
	}
}

func TestADelayedBatchEndsWithItsContext(t *testing.T) {
	f := NewFakeEmbedder(embedderInfo())
	f.Delay = time.Hour
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := f.Embed(ctx, Inputs(t, f.Info(), false)); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("got %v", err)
	}
}
