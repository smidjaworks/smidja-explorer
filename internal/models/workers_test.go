package models

import (
	"errors"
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
	"reflib/internal/worker/workertest"
)

// The worker runners over the scripted fake worker (workertest), through
// the real supervisor: the conformance tests, and what the runner adds: the
// re-run one at a time after the worker went away, and the errors that are
// the whole batch's.

func TestMain(m *testing.M) {
	if workertest.Main() || modeltest.LlamaMain() {
		return
	}
	os.Exit(m.Run())
}

var testPreprocess = map[c.InputKind]c.Preprocess{c.InputImage: {Size: 16, Resize: "squash", Mean: [3]float32{0.5, 0.5, 0.5}, Std: [3]float32{0.5, 0.5, 0.5}}}

func taggerEntry() Entry {
	return Entry{
		Info: c.ModelInfo{
			ID: "test-tagger-v1", Name: "Test tagger", Producer: c.ProducerTagger,
			FileKinds: []c.MediaKind{c.KindImage}, Inputs: []c.ViewKind{c.ViewImage},
			Vocabulary: c.Vocabulary{Thresholds: map[string]float32{"character": 0.5}, Floor: 0.2},
			Trust:      0.8, Licence: c.Licence{SPDX: "Apache-2.0"},
		},
		Load: c.LoadModelParams{
			Model: "test-tagger-v1", Family: "danbooru-tagger", Dir: `C:\models\test-tagger-v1`,
			Inputs: []c.InputKind{c.InputImage}, ImageFile: "model.onnx", LabelsFile: "tags.csv", Preprocess: testPreprocess,
		},
	}
}

func embedderEntry() Entry {
	return Entry{
		Info: c.ModelInfo{
			ID: "test-embed-v1", Name: "Test embedder", Producer: c.ProducerEmbedder,
			FileKinds: []c.MediaKind{c.KindImage}, Inputs: []c.ViewKind{c.ViewImage, c.ViewText},
			Dim: 16, Trust: 1, Licence: c.Licence{SPDX: "Apache-2.0"},
		},
		Load: c.LoadModelParams{
			Model: "test-embed-v1", Family: "siglip", Dir: `C:\models\test-embed-v1`,
			Inputs: []c.InputKind{c.InputImage, c.InputTokens}, ImageFile: "vision.onnx", TextFile: "text.onnx",
			Dim: 16, Preprocess: testPreprocess,
		},
	}
}

// detectorEntry is a detector whose layout the fake worker's answers can
// be read by: one grid of eight cells a side.
func detectorEntry() Entry {
	spec := FaceSpec{Strides: []int{4}, Cls: "cls_", Obj: "obj_", Box: "bbox_", Points: "kps_", Least: 0.6, Overlap: 0.3}
	return Entry{
		Info: c.ModelInfo{
			ID: "test-detector-v1", Name: "Test detector", Producer: c.ProducerFaceDetector,
			FileKinds: []c.MediaKind{c.KindImage}, Inputs: []c.ViewKind{c.ViewImage}, Licence: c.Licence{SPDX: "MIT"},
		},
		Load: c.LoadModelParams{
			Model: "test-detector-v1", Family: familyDetector, Dir: `C:\models	est-detector-v1`,
			Inputs: []c.InputKind{c.InputImage}, ImageFile: "model.onnx", Outputs: spec.outputs(),
			Preprocess: map[c.InputKind]c.Preprocess{c.InputImage: {Size: 32, Resize: "pad", Std: [3]float32{1, 1, 1}}},
		},
		Faces: spec,
	}
}

func recogniserEntry() Entry {
	return Entry{
		Info: c.ModelInfo{
			ID: "test-recogniser-v1", Name: "Test recogniser", Producer: c.ProducerFaceRecogniser,
			FileKinds: []c.MediaKind{c.KindImage}, Inputs: []c.ViewKind{c.ViewImage},
			Dim: 16, Trust: 0.85, Licence: c.Licence{SPDX: "Apache-2.0"},
		},
		Load: c.LoadModelParams{
			Model: "test-recogniser-v1", Family: familyRecogniser, Dir: `C:\models	est-recogniser-v1`,
			Inputs: []c.InputKind{c.InputImage}, ImageFile: "model.onnx", Dim: 16, Preprocess: testPreprocess,
		},
		Faces: FaceSpec{Template: [][2]float64{{38, 52}, {74, 52}, {56, 72}, {42, 92}, {71, 92}}},
	}
}

// supervised is a supervisor of the fake worker, with the runtime loaded
// unless noRuntime.
func supervised(t *testing.T, noRuntime bool) *worker.Supervisor {
	t.Helper()
	f := workertest.Exe(t, workertest.ModeScripted)
	s := worker.NewSupervisor(f.Exe, io.Discard, nil)
	s.Prepare = f.Prepare
	go s.Run()
	t.Cleanup(s.Stop)
	if !noRuntime {
		if _, err := s.LoadRuntime(testkit.CtxWithin(t, 30*time.Second), c.LoadRuntimeParams{Dir: `C:\pack`}); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

func testTokenizer(t *testing.T) *tokenize.Tokenizer {
	t.Helper()
	tok, err := tokenize.Open(filepath.Join("..", "tokenize", "testdata", "tokenizer.model"), 64)
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func TestTheWorkerTaggerConforms(t *testing.T) {
	t.Parallel()
	modeltest.RunTagger(t, func() c.Tagger { return NewWorkerTagger(taggerEntry(), supervised(t, false)) })
}

func TestTheWorkerEmbedderConforms(t *testing.T) {
	t.Parallel()
	tok := testTokenizer(t)
	modeltest.RunEmbedder(t, func() c.Embedder { return NewWorkerEmbedder(embedderEntry(), supervised(t, false), tok) })
}

func TestTheWorkerFaceDetectorConforms(t *testing.T) {
	t.Parallel()
	modeltest.RunFaceDetector(t, func() c.FaceDetector { return NewWorkerFaceDetector(detectorEntry(), supervised(t, false)) })
}

func TestTheWorkerFaceRecogniserConforms(t *testing.T) {
	t.Parallel()
	modeltest.RunFaceRecogniser(t, func() c.FaceRecogniser { return NewWorkerFaceRecogniser(recogniserEntry(), supervised(t, false)) })
}

// The fake worker's grids are read by the layout: among a few pictures
// some cell scores enough to be a face, and each face is in its picture.
func TestTheWorkerFaceDetectorReadsFacesOutOfTheGrids(t *testing.T) {
	t.Parallel()
	d := NewWorkerFaceDetector(detectorEntry(), supervised(t, false))
	var in []c.Input
	for i, name := range []string{"a.png", "b.png", "c.png", "d.png", "e.png", "f.png"} {
		in = append(in, scriptedInput(t, c.FileID(i+1), name))
	}
	res, err := d.Detect(testkit.CtxWithin(t, 30*time.Second), in)
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, r := range res {
		if r.Err != nil || len(r.Faces) > mostFaces {
			t.Fatalf("%d faces, %v", len(r.Faces), r.Err)
		}
		found += len(r.Faces)
	}
	if found == 0 {
		t.Error("no face read out of any grid")
	}
}

func TestTheTaggerSendsTheVocabularysFloors(t *testing.T) {
	t.Parallel()
	tg := NewWorkerTagger(taggerEntry(), supervised(t, false))
	res, err := tg.Tag(testkit.CtxWithin(t, 30*time.Second), modeltest.Inputs(t, tg.Info(), false))
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range res {
		for _, tag := range r.Tags {
			if tag.Score < 0.2 || tag.Namespace == "character" && tag.Score < 0.5 {
				t.Errorf("a tag under its floor: %+v", tag)
			}
		}
	}
}

func TestATextWithoutATokenizerFailsAlone(t *testing.T) {
	t.Parallel()
	e := NewWorkerEmbedder(embedderEntry(), supervised(t, false), nil)
	in := modeltest.Inputs(t, e.Info(), false)
	res, err := e.Embed(testkit.CtxWithin(t, 30*time.Second), in)
	if err != nil {
		t.Fatal(err)
	}
	last := len(res) - 1
	if res[last].Err == nil || res[0].Err != nil {
		t.Errorf("the text: %v; an image: %v", res[last].Err, res[0].Err)
	}
}

// scriptedInput is an image input whose name scripts the fake.
func scriptedInput(t *testing.T, file c.FileID, name string) c.Input {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte("not read"), 0o600); err != nil {
		t.Fatal(err)
	}
	return c.Input{File: file, View: c.View{Ref: c.ViewRef{Kind: c.ViewImage}, ImagePath: p}}
}

func TestAFileThatStopsTheWorkerFailsAloneAndTheRestAreAnswered(t *testing.T) {
	t.Parallel()
	s := supervised(t, false)
	tg := NewWorkerTagger(taggerEntry(), s)
	in := []c.Input{scriptedInput(t, 1, "a.png"), scriptedInput(t, 2, workertest.Crash+".png"), scriptedInput(t, 3, "b.png")}
	res, err := tg.Tag(testkit.CtxWithin(t, 30*time.Second), in)
	if err != nil {
		t.Fatal(err)
	}
	if !errors.Is(res[1].Err, worker.ErrStopped) || res[0].Err != nil || res[2].Err != nil {
		t.Errorf("errors %v, %v, %v", res[0].Err, res[1].Err, res[2].Err)
	}
	// Each exit counted against the model: the third disables it, and the
	// batch after that fails as a whole.
	if _, err := tg.Tag(testkit.CtxWithin(t, 30*time.Second), in[1:2]); err != nil {
		t.Fatal(err)
	}
	if _, err := tg.Tag(testkit.CtxWithin(t, 30*time.Second), in[:1]); !errors.Is(err, worker.ErrModelDisabled) {
		t.Errorf("after three exits: got %v", err)
	}
	if st := s.State(); len(st.Disabled) != 1 || st.State == worker.StateFailed {
		t.Errorf("state %+v", st)
	}
}

func TestABatchTheWorkerWentAwayOnOnceIsAnsweredWhole(t *testing.T) {
	t.Parallel()
	e := NewWorkerEmbedder(embedderEntry(), supervised(t, false), nil)
	in := []c.Input{scriptedInput(t, 1, "a.png"), scriptedInput(t, 2, workertest.CrashOnce+".png"), scriptedInput(t, 3, "b.png")}
	res, err := e.Embed(testkit.CtxWithin(t, 30*time.Second), in)
	if err != nil {
		t.Fatal(err)
	}
	for i, r := range res {
		if r.Err != nil || len(r.Vector) != 16 {
			t.Errorf("input %d: %d numbers, %v", i, len(r.Vector), r.Err)
		}
	}
}

func TestNoRuntimeFailsTheWholeBatch(t *testing.T) {
	t.Parallel()
	tg := NewWorkerTagger(taggerEntry(), supervised(t, true))
	_, err := tg.Tag(testkit.CtxWithin(t, 30*time.Second), modeltest.Inputs(t, tg.Info(), false))
	var werr *c.WorkerError
	if !errors.As(err, &werr) || werr.Code != c.ErrNoRuntime {
		t.Errorf("got %v, want runtime_missing for the batch", err)
	}
}
