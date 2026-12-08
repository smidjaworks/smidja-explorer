package modeltest

import (
	"testing"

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

