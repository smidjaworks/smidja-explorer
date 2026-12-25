package worker

import (
	"io"
	"reflect"
	"slices"
	"testing"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/testkit"
	"reflib/internal/worker/workertest"
)

// detect and the warp input through the supervisor, against the scripted
// fake: a detector's outputs come back whole in both encodings, the model
// and its outputs are replayed after a restart, a recogniser embeds each
// warp of a picture apart, and what does not fit is refused by its code.

// detector is the load_model of a fake detector; outputs names what detect
// returns, all of them when empty.
func detector(id string, outputs ...string) c.LoadModelParams {
	return c.LoadModelParams{
		Model: id, Family: workertest.DetectorFamily, Dir: `C:\models\` + id, Inputs: []c.InputKind{c.InputImage},
		ImageFile: "detect.onnx", Outputs: outputs, MaxBatch: 1,
		Preprocess: map[c.InputKind]c.Preprocess{c.InputImage: {Size: 640, Resize: "pad", Scale: 1, BGR: true}},
	}
}

// recogniser is the load_model of a fake face recogniser: an embedder that
// reads images only.
func recogniser(id string) c.LoadModelParams {
	return c.LoadModelParams{
		Model: id, Family: "arcface", Dir: `C:\models\` + id, Inputs: []c.InputKind{c.InputImage},
		ImageFile: "face.onnx", Dim: 4,
		Preprocess: map[c.InputKind]c.Preprocess{c.InputImage: {Size: 112, Resize: "squash", Scale: 1, BGR: true}},
	}
}

func detectOf(id, path, encoding string) c.DetectParams {
	return c.DetectParams{Model: id, Input: c.InputParams{Kind: c.InputImage, Path: path}, Encoding: encoding}
}

func warpOf(id, path string, matrix ...float64) c.EmbedParams {
	return c.EmbedParams{Model: id, Input: c.InputParams{Kind: c.InputWarp, Path: path, Matrix: matrix}}
}

// withModels is a supervisor with the runtime and these models loaded.
func withModels(t *testing.T, models ...c.LoadModelParams) *watched {
	t.Helper()
	w := loaded(t)
	for _, m := range models {
		if err := w.LoadModel(testkit.CtxWithin(t, 20*time.Second), m); err != nil {
			t.Fatal(err)
		}
	}
	return w
}

func TestDetectReturnsEveryOutputInBothEncodings(t *testing.T) {
	t.Parallel()
	w := withModels(t, detector("d"), detector("named", "kps", "boxes", "scores"))
	ctx := testkit.CtxWithin(t, 20*time.Second)
	pic := picFile(t, "faces.png")
	for _, encoding := range []string{"", c.EncodingF32, c.EncodingF16} {
		got, err := w.Detect(ctx, detectOf("d", pic, encoding))
		if err != nil {
			t.Fatal(err)
		}
		if want := workertest.Detected("d", pic, nil, encoding); !reflect.DeepEqual(got, want) {
			t.Errorf("encoding %q: got %+v, want %+v", encoding, got, want)
		}
		width := 4
		if encoding == c.EncodingF16 {
			width = 2
		}
		for _, o := range got.Outputs {
			if n := o.Shape[0] * o.Shape[1] * o.Shape[2]; len(o.Data) != n*width {
				t.Errorf("encoding %q, output %s: %d bytes for %d numbers", encoding, o.Name, len(o.Data), n)
			}
		}
	}
	got, err := w.Detect(ctx, detectOf("named", pic, ""))
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, len(got.Outputs))
	for i, o := range got.Outputs {
		names[i] = o.Name
	}
	if want := []string{"kps", "boxes", "scores"}; !slices.Equal(names, want) || got.Width < 1 || got.Height < 1 {
		t.Errorf("the outputs named at load: got %q of a picture %d by %d, want %q", names, got.Width, got.Height, want)
	}
}

func TestADetectorAndARecogniserAreReplayedAfterARestart(t *testing.T) {
	t.Parallel()
	w := withModels(t, detector("d", "boxes"), recogniser("r"))
	ctx := testkit.CtxWithin(t, 20*time.Second)
	crash(t, w)
	pic := picFile(t, "one.png")
	got, err := w.Detect(ctx, detectOf("d", pic, ""))
	if err != nil {
		t.Fatalf("after the restart: %v", err)
	}
	if len(got.Outputs) != 1 || got.Outputs[0].Name != "boxes" {
		t.Errorf("the replayed detector returns %+v, want its one output named at load", got.Outputs)
	}
	if _, err := w.Embed(ctx, warpOf("r", pic, 1, 0, 0, 1, 0, 0)); err != nil {
		t.Fatalf("a warp after the restart: %v", err)
	}
	want := []string{"hello", `load_runtime C:\pack`, "load_model d", "load_model r", "detect " + pic, "embed " + pic}
	if got := lastLog(t, w); !slices.Equal(got, want) {
		t.Errorf("the new worker was sent %q, want %q", got, want)
	}
}

func TestEachWarpOfAPictureHasItsOwnVector(t *testing.T) {
	t.Parallel()
	w := withModels(t, recogniser("r"))
	ctx := testkit.CtxWithin(t, 20*time.Second)
	pic := picFile(t, "two-faces.png")
	left, err := w.Embed(ctx, warpOf("r", pic, 0.5, 0, 0, 0.5, -10, -20))
	if err != nil {
		t.Fatal(err)
	}
	right, err := w.Embed(ctx, warpOf("r", pic, 0.5, 0, 0, 0.5, -200, -20))
	if err != nil {
		t.Fatal(err)
	}
	again, err := w.Embed(ctx, warpOf("r", pic, 0.5, 0, 0, 0.5, -10, -20))
	if err != nil {
		t.Fatal(err)
	}
	if len(left.Vector) != 4 || slices.Equal(left.Vector, right.Vector) || !slices.Equal(left.Vector, again.Vector) {
		t.Errorf("two faces of one picture: %v and %v, the first again %v", left.Vector, right.Vector, again.Vector)
	}
}

// A warp is the part round a face the owner drew (ADR 0065 §8): its own
// outputs, and the whole picture's size.
func TestADetectOfAWarpHasThePicturesSize(t *testing.T) {
	t.Parallel()
	w := withModels(t, detector("d"))
	ctx := testkit.CtxWithin(t, 20*time.Second)
	pic := picFile(t, "faces.png")
	whole, err := w.Detect(ctx, detectOf("d", pic, ""))
	if err != nil {
		t.Fatal(err)
	}
	part, err := w.Detect(ctx, c.DetectParams{Model: "d", Input: warpOf("d", pic, 2, 0, 0, 2, -40, -60).Input})
	if err != nil {
		t.Fatal(err)
	}
	if part.Width != whole.Width || part.Height != whole.Height || reflect.DeepEqual(part.Outputs, whole.Outputs) {
		t.Errorf("a warp: %d by %d with outputs %v; want %d by %d with its own", part.Width, part.Height, part.Outputs, whole.Width, whole.Height)
	}
}

func TestDetectAndWarpRefuseWhatDoesNotFit(t *testing.T) {
	t.Parallel()
	w := withModels(t, detector("d"), recogniser("r"), model("text"))
	ctx := testkit.CtxWithin(t, 20*time.Second)
	pic := picFile(t, "p.png")
	gone := pic + ".gone"
	tokens := c.InputParams{Kind: c.InputTokens, IDs: []int32{1}}
	for name, tc := range map[string]struct {
		call func() error
		want string
	}{
		"detect on an embedder": {func() error { _, err := w.Detect(ctx, detectOf("r", pic, "")); return err }, c.ErrUnsupported},
		"embed on a detector":   {func() error { _, err := w.Embed(ctx, embedOf("d", pic)); return err }, c.ErrUnsupported},
		"tag on a detector": {func() error {
			_, err := w.Tag(ctx, c.TagParams{Model: "d", Input: c.InputParams{Kind: c.InputImage, Path: pic}})
			return err
		}, c.ErrUnsupported},
		"detect of tokens":            {func() error { _, err := w.Detect(ctx, c.DetectParams{Model: "d", Input: tokens}); return err }, c.ErrUnsupported},
		"detect of a missing file":    {func() error { _, err := w.Detect(ctx, detectOf("d", gone, "")); return err }, c.ErrNotFound},
		"detect on an unloaded model": {func() error { _, err := w.Detect(ctx, detectOf("nope", pic, "")); return err }, c.ErrModelNotReady},
		"a matrix with no inverse":    {func() error { _, err := w.Embed(ctx, warpOf("r", pic, 1, 2, 2, 4, 0, 0)); return err }, c.ErrBadRequest},
		"a matrix of five numbers":    {func() error { _, err := w.Embed(ctx, warpOf("r", pic, 1, 0, 0, 1, 0)); return err }, c.ErrBadRequest},
		"a warp of a missing file":    {func() error { _, err := w.Embed(ctx, warpOf("r", gone, 1, 0, 0, 1, 0, 0)); return err }, c.ErrNotFound},
	} {
		if err := tc.call(); !isCode(err, tc.want) {
			t.Errorf("%s: got %v, want %s", name, err, tc.want)
		}
	}
}

// A detect waits its turn with the other model work and has the deadline
// that kills a hung worker.
func TestDetectIsModelWorkWithADeadline(t *testing.T) {
	t.Parallel()
	f := fake(t, scripted)
	cl, err := Start(f.Exe, io.Discard, f.Prepare)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cl.Close() }()
	if cl.slotsOf(c.MethodDetect) != cl.slotsOf(c.MethodEmbed) || cl.slotsOf(c.MethodDetect) == cl.slotsOf(c.MethodThumbnail) {
		t.Error("detect does not share the model lane")
	}
	if cl.deadline(c.MethodDetect) != deadlines[c.MethodEmbed] {
		t.Errorf("detect's deadline is %v, want embed's", cl.deadline(c.MethodDetect))
	}
}
