// Package modeltest holds fakes of contracts.Tagger, contracts.Embedder,
// contracts.Captioner and the face models (faces.go), a scripted
// OpenAI-style model server and the test binary as a fake llama-server
// (server.go: LlamaMain, and LlamaExe, whose Prepare sets the fake on the
// command, not in the test's environment), and the conformance tests every tagger,
// embedder, captioner, face model and model server passes (ADR 0047 §15,
// 0059 §2, 0065 §2). The fakes answer from a hash of the
// view's path or text, the same every run, without reading files beyond
// checking they are there.
package modeltest

import (
	"context"
	"fmt"
	"hash/fnv"
	"math"
	"os"
	"slices"
	"sync"
	"time"

	c "reflib/internal/contracts"
)

// fake is what both fakes share: the info, the delay and errors set by the
// test, and the batches seen.
type fake struct {
	info c.ModelInfo
	// Delay is how long each batch takes; a cancelled context ends it.
	Delay time.Duration
	// Fail is the error of an input, by its image path or its text.
	Fail map[string]error

	mu      sync.Mutex
	batches [][]c.Input
}

// Info is the model's info as given.
func (f *fake) Info() c.ModelInfo { return f.info }

// Batches are the batches answered so far, in order.
func (f *fake) Batches() [][]c.Input {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.batches)
}

// answer runs a batch as a model would: nothing once ctx is cancelled, the
// batch recorded, the delay, then each input on its own.
func answer[R any](ctx context.Context, f *fake, in []c.Input, one func(c.Input, string) R) ([]R, []error, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	f.mu.Lock()
	f.batches = append(f.batches, slices.Clone(in))
	f.mu.Unlock()
	if f.Delay > 0 {
		select {
		case <-time.After(f.Delay):
		case <-ctx.Done():
			return nil, nil, ctx.Err()
		}
	}
	out, errs := make([]R, len(in)), make([]error, len(in))
	for i, input := range in {
		key, err := f.check(input)
		if errs[i] = err; err == nil {
			out[i] = one(input, key)
		}
	}
	return out, errs, nil
}

// check is an input's key, or why it fails: a set error, a view the model
// does not read, an image that is not there.
func (f *fake) check(in c.Input) (string, error) {
	key := in.View.ImagePath
	if in.View.Ref.Kind == c.ViewText {
		key = in.View.Text
	}
	if err := f.Fail[key]; err != nil {
		return "", err
	}
	if !f.info.Reads(in.View.Ref.Kind) {
		return "", &c.WorkerError{Code: c.ErrUnsupported, Message: string(in.View.Ref.Kind) + " is not read"}
	}
	if in.View.Ref.Kind == c.ViewImage {
		if _, err := os.Stat(key); err != nil {
			return "", &c.WorkerError{Code: c.ErrNotFound, Message: key}
		}
	}
	return key, nil
}

func hashOf(parts ...any) uint64 {
	h := fnv.New64a()
	_, _ = fmt.Fprint(h, parts...)
	return h.Sum64()
}

// FakeTagger is a tagger made from a ModelInfo. Its tags are names of the
// vocabulary's labels (tag_N without labels), scored by a hash, above the
// vocabulary's floors, highest first.
type FakeTagger struct{ fake }

var _ c.Tagger = (*FakeTagger)(nil)

// NewFakeTagger is a fake tagger of info.
func NewFakeTagger(info c.ModelInfo) *FakeTagger {
	return &FakeTagger{fake{info: info, Fail: map[string]error{}}}
}

func (f *FakeTagger) Tag(ctx context.Context, in []c.Input) ([]c.TagResult, error) {
	tags, errs, err := answer(ctx, &f.fake, in, func(_ c.Input, key string) []c.RawTag { return f.tags(key) })
	if err != nil {
		return nil, err
	}
	out := make([]c.TagResult, len(in))
	for i, input := range in {
		out[i] = c.TagResult{File: input.File, Ref: input.View.Ref, Tags: tags[i], Err: errs[i]}
	}
	return out, nil
}

func (f *FakeTagger) tags(key string) []c.RawTag {
	vocab := f.info.Vocabulary
	tags := []c.RawTag{}
	for i := range 8 {
		h := hashOf(key, "#", i)
		t := c.RawTag{Text: fmt.Sprintf("tag_%d", i), Namespace: "general", Score: float32(h%1000) / 1000}
		if n := len(vocab.Labels); n > 0 {
			l := vocab.Labels[(h/1000)%uint64(n)]
			t.Text, t.Namespace = l.Name, l.NS
		}
		floor, ok := vocab.Thresholds[t.Namespace]
		if !ok {
			floor = vocab.Floor
		}
		if t.Score >= floor && !slices.ContainsFunc(tags, func(o c.RawTag) bool { return o.Text == t.Text }) {
			tags = append(tags, t)
		}
	}
	slices.SortStableFunc(tags, func(a, b c.RawTag) int { return cmpDesc(a.Score, b.Score) })
	return tags
}

func cmpDesc(a, b float32) int {
	switch {
	case a > b:
		return -1
	case a < b:
		return 1
	}
	return 0
}

// FakeEmbedder is an embedder made from a ModelInfo: vectors of Info.Dim
// numbers from a hash, L2-normalised; a text lands beside nothing in
// particular, but always on the same vector.
type FakeEmbedder struct {
	fake
	// TextLimit is how many bytes of a text the fake reads whole; 0 reads
	// any text whole.
	TextLimit int
}

var _ c.Embedder = (*FakeEmbedder)(nil)

// NewFakeEmbedder is a fake embedder of info.
func NewFakeEmbedder(info c.ModelInfo) *FakeEmbedder {
	return &FakeEmbedder{fake: fake{info: info, Fail: map[string]error{}}}
}

// TextFits says whether the text is within TextLimit.
func (f *FakeEmbedder) TextFits(_ context.Context, text string) bool {
	return f.TextLimit == 0 || len(text) <= f.TextLimit
}

func (f *FakeEmbedder) Embed(ctx context.Context, in []c.Input) ([]c.EmbedResult, error) {
	vecs, errs, err := answer(ctx, &f.fake, in, func(_ c.Input, key string) []float32 { return Vector(key, f.info.Dim) })
	if err != nil {
		return nil, err
	}
	out := make([]c.EmbedResult, len(in))
	for i, input := range in {
		out[i] = c.EmbedResult{File: input.File, Ref: input.View.Ref, Vector: vecs[i], Err: errs[i]}
	}
	return out, nil
}

// FakeCaptioner is a captioner made from a ModelInfo: a description of
// each image from a hash of its path, the same every run.
type FakeCaptioner struct{ fake }

var _ c.Captioner = (*FakeCaptioner)(nil)

// NewFakeCaptioner is a fake captioner of info.
func NewFakeCaptioner(info c.ModelInfo) *FakeCaptioner {
	return &FakeCaptioner{fake{info: info, Fail: map[string]error{}}}
}

func (f *FakeCaptioner) Describe(ctx context.Context, in []c.Input) ([]c.CaptionResult, error) {
	caps, errs, err := answer(ctx, &f.fake, in, func(_ c.Input, key string) c.Caption {
		cp := Caption(key)
		cp.Prompt = f.info.PromptVersion
		return cp
	})
	if err != nil {
		return nil, err
	}
	out := make([]c.CaptionResult, len(in))
	for i, input := range in {
		out[i] = c.CaptionResult{File: input.File, Ref: input.View.Ref, Caption: caps[i], Err: errs[i]}
	}
	return out, nil
}

// subjects are what the fakes' descriptions are of.
var subjects = []string{"a red fox", "a lighthouse", "two people", "a bowl of fruit", "a city street"}

// Caption is the fakes' description of key: two sentences and the
// schema's other fields, from a hash.
func Caption(key string) c.Caption {
	h := hashOf(key)
	subject := subjects[h%uint64(len(subjects))]
	return c.Caption{
		Text:   fmt.Sprintf("A picture of %s. It is drawn in style %d.", subject, h%7),
		Fields: map[string]string{"subject": subject, "people": fmt.Sprint(h % 3)},
	}
}

// Vector is the fake embedders' vector of key: dim numbers, L2-normalised.
func Vector(key string, dim int) []float32 {
	vec := make([]float32, max(dim, 1))
	var sum float64
	for i := range vec {
		v := float64(hashOf(key, "#", i)%2001)/1000 - 1
		vec[i] = float32(v)
		sum += v * v
	}
	if sum == 0 {
		vec[0], sum = 1, 1
	}
	norm := math.Sqrt(sum)
	for i := range vec {
		vec[i] = float32(float64(vec[i]) / norm)
	}
	return vec
}
