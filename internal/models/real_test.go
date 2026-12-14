package models

import (
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/models/modeltest"
	"reflib/internal/testkit"
	"reflib/internal/tokenize"
	"reflib/internal/worker"
)

// The conformance tests against the real worker and the real models, only
// with REFLIB_TEST_MODELS set to a folder holding runtime\ (the GPU pack),
// pixai\ and siglip2\ as the phase 4 spike left them (its scratch folder's
// models\, docs/measured-targets.md#models-on-the-card), and the worker
// built into bin\.

// modelsFolder is REFLIB_TEST_MODELS, or skips the test.
func modelsFolder(t *testing.T) string {
	t.Helper()
	dir := os.Getenv("REFLIB_TEST_MODELS")
	if dir == "" {
		t.Skip("REFLIB_TEST_MODELS is not set")
	}
	return dir
}

// realSupervisor runs the built worker with the folder's runtime loaded.
func realSupervisor(t *testing.T, dir string) *worker.Supervisor {
	t.Helper()
	exe, err := filepath.Abs(filepath.Join("..", "..", "bin", worker.ExeName))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(exe); err != nil {
		t.Skip("the worker is not built: ", exe)
	}
	s := worker.NewSupervisor(exe, io.Discard, nil)
	go s.Run()
	t.Cleanup(s.Stop)
	if _, err := s.LoadRuntime(testkit.CtxWithin(t, 30*time.Second), c.LoadRuntimeParams{Dir: filepath.Join(dir, "runtime")}); err != nil {
		t.Fatal(err)
	}
	return s
}

func pixaiEntry(dir string) Entry {
	return Entry{
		Info: c.ModelInfo{
			ID: "pixai-tagger-v0.9", Name: "PixAI tagger v0.9", Producer: c.ProducerTagger,
			FileKinds: []c.MediaKind{c.KindImage}, Inputs: []c.ViewKind{c.ViewImage},
			Vocabulary: c.Vocabulary{Thresholds: map[string]float32{"general": 0.3, "character": 0.85}, Floor: 0.3},
			Trust:      0.8, Licence: c.Licence{SPDX: "Apache-2.0"},
		},
		Load: c.LoadModelParams{
			Model: "pixai-tagger-v0.9", Family: "danbooru-tagger", Dir: filepath.Join(dir, "pixai"),
			Inputs: []c.InputKind{c.InputImage}, ImageFile: "model.onnx", LabelsFile: "selected_tags.csv", ImageOutput: "prediction",
			Preprocess: map[c.InputKind]c.Preprocess{c.InputImage: {
				Size: 448, Resize: "squash", Interp: "bilinear", Mean: [3]float32{0.5, 0.5, 0.5}, Std: [3]float32{0.5, 0.5, 0.5},
			}},
		},
	}
}

func siglipEntry(dir string) Entry {
	return Entry{
		Info: c.ModelInfo{
			ID: "siglip2-so400m-16-384-v1", Name: "SigLIP 2", Producer: c.ProducerEmbedder,
			FileKinds: []c.MediaKind{c.KindImage}, Inputs: []c.ViewKind{c.ViewImage, c.ViewText},
			Dim: 1152, Trust: 1, Licence: c.Licence{SPDX: "Apache-2.0"},
		},
		Load: c.LoadModelParams{
			Model: "siglip2-so400m-16-384-v1", Family: "siglip", Dir: filepath.Join(dir, "siglip2"),
			Inputs: []c.InputKind{c.InputImage, c.InputTokens}, ImageFile: "onnx/vision_model_fp16.onnx", TextFile: "onnx/text_model_fp16.onnx",
			ImageOutput: "pooler_output", TextOutput: "pooler_output", Dim: 1152,
			Preprocess: map[c.InputKind]c.Preprocess{c.InputImage: {
				Size: 384, Resize: "squash", Interp: "bilinear", Mean: [3]float32{0.5, 0.5, 0.5}, Std: [3]float32{0.5, 0.5, 0.5},
			}},
		},
	}
}

func TestTheRealTaggerConforms(t *testing.T) {
	t.Parallel()
	dir := modelsFolder(t)
	s := realSupervisor(t, dir)
	modeltest.RunTagger(t, func() c.Tagger { return NewWorkerTagger(pixaiEntry(dir), s) })
}

func TestTheRealEmbedderConforms(t *testing.T) {
	t.Parallel()
	dir := modelsFolder(t)
	s := realSupervisor(t, dir)
	tok, err := tokenize.Open(filepath.Join(dir, "siglip2", "tokenizer.model"), 64)
	if err != nil {
		t.Fatal(err)
	}
	modeltest.RunEmbedder(t, func() c.Embedder { return NewWorkerEmbedder(siglipEntry(dir), s, tok) })
}
