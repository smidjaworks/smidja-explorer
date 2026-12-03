package workertest

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/vectors"
)

// fake is the scripted worker's state: the runtime and the models loaded.
type fake struct {
	runtime bool
	models  map[string]c.LoadModelParams
	log     *os.File
	busy    bool // a Busy request is held: the end of the input does not end the fake
}

func newFake() *fake {
	f := &fake{models: map[string]c.LoadModelParams{}}
	if dir := os.Getenv(DirEnv); dir != "" {
		f.log, _ = os.OpenFile(filepath.Join(dir, "requests.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	}
	return f
}

func (f *fake) serve() {
	serveLines(func(req c.Request, _ []byte) {
		name := subject(req)
		f.record(req.Method, name)
		crash, hang := scripted(name)
		switch {
		case crash:
			os.Exit(3)
		case hang:
			f.busy = f.busy || isBusy(name)
		default:
			result, werr := f.answer(req)
			reply(req.ID, result, werr)
		}
	})
	if f.busy {
		for { // as a worker deep in a model call: only a kill ends it
			time.Sleep(time.Hour)
		}
	}
}

// isBusy says whether a name scripts a Busy request.
func isBusy(name string) bool { return strings.Contains(filepath.Base(name), Busy) }

// subject is the name in a request that scripts it: the path, the model
// or the runtime's folder.
func subject(req c.Request) string {
	var p struct {
		Path  string        `json:"path"`
		Dir   string        `json:"dir"`
		Model string        `json:"model"`
		Input c.InputParams `json:"input"`
	}
	_ = json.Unmarshal(req.Params, &p)
	switch req.Method {
	case c.MethodThumbnail:
		return p.Path
	case c.MethodLoadRuntime:
		return p.Dir
	case c.MethodEmbed, c.MethodTag:
		return inputName(p.Input)
	default:
		return p.Model
	}
}

// record appends "pid method name" to the log, for tests of what was sent
// in which order.
func (f *fake) record(method, name string) {
	if f.log != nil {
		_, _ = fmt.Fprintf(f.log, "%d %s %s\n", os.Getpid(), method, name)
	}
}

func (f *fake) answer(req c.Request) (any, *c.WorkerError) {
	switch req.Method {
	case c.MethodHello:
		return c.HelloResult{Protocol: c.ProtocolVersion, Version: "fake", Formats: []string{"jpeg"}}, nil
	case c.MethodLoadRuntime:
		return f.loadRuntime(req.Params)
	case c.MethodLoadModel:
		return f.loadModel(req.Params)
	case c.MethodUnloadModel:
		delete(f.models, subject(req))
		return struct{}{}, nil
	case c.MethodEmbed:
		return f.embed(req.Params)
	case c.MethodTag:
		return f.tag(req.Params)
	case c.MethodThumbnail:
		return thumbnail(req.Params)
	default:
		return nil, fail(c.ErrUnsupported, "not in the fake")
	}
}

func fail(code, message string) *c.WorkerError {
	return &c.WorkerError{Code: code, Message: message}
}

func (f *fake) loadRuntime(raw json.RawMessage) (any, *c.WorkerError) {
	var p c.LoadRuntimeParams
	if err := json.Unmarshal(raw, &p); err != nil || p.Dir == "" {
		return nil, fail(c.ErrBadRequest, "no dir")
	}
	if strings.Contains(p.Dir, "missing") {
		return nil, fail(c.ErrNoRuntime, "no onnxruntime.dll in "+p.Dir)
	}
	f.runtime = true
	return c.LoadRuntimeResult{OrtVersion: "fake", Providers: []string{"cuda", "cpu"}}, nil
}

func (f *fake) loadModel(raw json.RawMessage) (any, *c.WorkerError) {
	var p c.LoadModelParams
	if err := json.Unmarshal(raw, &p); err != nil || p.Model == "" || len(p.Inputs) == 0 {
		return nil, fail(c.ErrBadRequest, "no model or inputs")
	}
	switch {
	case !f.runtime:
		return nil, fail(c.ErrNoRuntime, "load_runtime first")
	case strings.Contains(p.Model, "oom"):
		return nil, fail(c.ErrOutOfMemory, "fake: out of memory")
	}
	f.models[p.Model] = p
	return struct{}{}, nil
}

// ready finds a loaded model that reads the input, or says why not.
func (f *fake) ready(model string, in c.InputParams) (c.LoadModelParams, *c.WorkerError) {
	p, ok := f.models[model]
	switch {
	case !f.runtime:
		return p, fail(c.ErrNoRuntime, "no runtime")
	case !ok:
		return p, fail(c.ErrModelNotReady, "model "+model+" is not loaded")
	case !slices.Contains(p.Inputs, in.Kind):
		return p, fail(c.ErrUnsupported, "model "+model+" does not read "+string(in.Kind))
	}
	if in.Kind == c.InputImage {
		if _, err := os.Stat(in.Path); err != nil {
			return p, fail(c.ErrNotFound, in.Path)
		}
	}
	if in.Kind == c.InputTokens && len(in.IDs) == 0 {
		return p, fail(c.ErrBadRequest, "no ids")
	}
	return p, nil
}

// thumbnail answers a thumbnail of a file that exists with a few bytes
// naming it, and the probe made from its content when asked; any other path
// is unsupported.
func thumbnail(raw json.RawMessage) (any, *c.WorkerError) {
	var p c.ThumbnailParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, fail(c.ErrBadRequest, err.Error())
	}
	body, err := os.ReadFile(p.Path)
	if err != nil {
		return nil, fail(c.ErrUnsupported, "not in the fake")
	}
	res := c.ThumbnailResult{Width: 1, Height: 1, Data: []byte("fake thumbnail of " + filepath.Base(p.Path))}
	if p.Probe {
		sum := md5.Sum(body)
		res.MD5, res.SourceFormat = hex.EncodeToString(sum[:]), "png"
		res.Grey, res.Metadata = make([]byte, 32*32), map[string]string{}
	}
	return res, nil
}

func (f *fake) embed(raw json.RawMessage) (any, *c.WorkerError) {
	var p c.EmbedParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, fail(c.ErrBadRequest, err.Error())
	}
	m, werr := f.ready(p.Model, p.Input)
	if werr != nil {
		return nil, werr
	}
	vec := Vector(inputKey(p.Input), max(m.Dim, 1))
	if p.Encoding == c.EncodingF16 {
		return c.EmbedReply{Model: p.Model, VectorF16: vectors.Encode(vec)}, nil
	}
	return c.EmbedReply{Model: p.Model, Vector: vec}, nil
}

func (f *fake) tag(raw json.RawMessage) (any, *c.WorkerError) {
	var p c.TagParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, fail(c.ErrBadRequest, err.Error())
	}
	if _, werr := f.ready(p.Model, p.Input); werr != nil {
		return nil, werr
	}
	var kept []c.RawTag
	for _, t := range Tags(inputKey(p.Input)) {
		floor, ok := p.Thresholds[t.Namespace]
		if !ok {
			floor = p.Threshold
		}
		if t.Score >= floor {
			kept = append(kept, t)
		}
	}
	return c.TagReply{Model: p.Model, Tags: kept}, nil
}

// inputName is the name that scripts an input: its path, or for text the
// token IDs read as characters, so IDs spelling "hang" hang.
func inputName(in c.InputParams) string {
	if in.Kind != c.InputTokens {
		return in.Path
	}
	runes := make([]rune, len(in.IDs))
	for i, id := range in.IDs {
		runes[i] = rune(id)
	}
	return string(runes)
}

// inputKey is what an input's answer is made from.
func inputKey(in c.InputParams) string {
	if in.Kind == c.InputTokens {
		return fmt.Sprint(in.IDs)
	}
	return in.Path
}

func hashOf(s string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(s))
	return h.Sum64()
}

// Vector is the fake's embedding of key: dim numbers from its hash,
// L2-normalised, the same every run.
func Vector(key string, dim int) []float32 {
	vec := make([]float32, dim)
	var sum float64
	for i := range vec {
		v := float64(hashOf(fmt.Sprint(key, i))%2001)/1000 - 1
		vec[i] = float32(v)
		sum += v * v
	}
	if sum == 0 {
		vec[0], sum = 1, 1
	}
	for i := range vec {
		vec[i] = float32(float64(vec[i]) / math.Sqrt(sum))
	}
	return vec
}

// Tags is the fake's tags of key before any threshold: six, in the
// namespaces general and character, highest score first.
func Tags(key string) []c.RawTag {
	tags := make([]c.RawTag, 6)
	for i := range tags {
		ns := "general"
		if i%3 == 2 {
			ns = "character"
		}
		h := hashOf(fmt.Sprint(key, "#", i))
		tags[i] = c.RawTag{Text: fmt.Sprintf("tag_%d_%d", i, h%50), Namespace: ns, Score: float32(h%1000) / 1000}
	}
	slices.SortStableFunc(tags, func(a, b c.RawTag) int {
		switch {
		case a.Score > b.Score:
			return -1
		case a.Score < b.Score:
			return 1
		}
		return 0
	})
	return tags
}
