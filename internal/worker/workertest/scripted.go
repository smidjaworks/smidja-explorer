package workertest

import (
	"crypto/md5"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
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
	// id names the process in the log: its ID and when it started, as
	// Windows soon gives a new process the ID of one that ended.
	id string
	busy    bool // a Busy request is held: the end of the input does not end the fake
	// protocol is the version its hello reports: the app's, or the one
	// after it in ModeProtocol.
	protocol int
}

func newFake() *fake {
	f := &fake{
		models: map[string]c.LoadModelParams{}, protocol: c.ProtocolVersion,
		id: fmt.Sprintf("%d-%d", os.Getpid(), time.Now().UnixNano()),
	}
	if os.Getenv(Env) == ModeProtocol {
		f.protocol++
	}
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
	case c.MethodThumbnail, c.MethodHeader:
		return p.Path
	case c.MethodLoadRuntime:
		return p.Dir
	case c.MethodEmbed, c.MethodTag, c.MethodDetect:
		return inputName(p.Input)
	default:
		return p.Model
	}
}

// record appends "pid method name" to the log, for tests of what was sent
// in which order.
func (f *fake) record(method, name string) {
	if f.log != nil {
		_, _ = fmt.Fprintf(f.log, "%s %s %s\n", f.id, method, name)
	}
}

func (f *fake) answer(req c.Request) (any, *c.WorkerError) {
	switch req.Method {
	case c.MethodHello:
		return c.HelloResult{Protocol: f.protocol, Version: "fake", Formats: []string{"jpeg"}}, nil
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
	case c.MethodDetect:
		return f.detect(req.Params)
	case c.MethodThumbnail:
		return thumbnail(req.Params)
	case c.MethodHeader:
		return header(req.Params)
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

// DetectorFamily is the family whose models answer detect, and nothing
// else.
const DetectorFamily = "yunet"

// ready finds a loaded model that answers the method for the input, or
// says why not.
func (f *fake) ready(method, model string, in c.InputParams) (c.LoadModelParams, *c.WorkerError) {
	p, ok := f.models[model]
	reads := in.Kind
	if reads == c.InputWarp {
		reads = c.InputImage // a warp is made for a model that reads images
	}
	switch {
	case !f.runtime:
		return p, fail(c.ErrNoRuntime, "no runtime")
	case !ok:
		return p, fail(c.ErrModelNotReady, "model "+model+" is not loaded")
	case (method == c.MethodDetect) != (p.Family == DetectorFamily):
		return p, fail(c.ErrUnsupported, "model "+model+" does not answer "+method)
	case method == c.MethodDetect && in.Kind == c.InputTokens:
		return p, fail(c.ErrUnsupported, "detect reads an image or a warp input")
	case !slices.Contains(p.Inputs, reads):
		return p, fail(c.ErrUnsupported, "model "+model+" does not read "+string(in.Kind))
	}
	return p, inputProblem(in)
}

// inputProblem says what is wrong with an input's own fields, or nil.
func inputProblem(in c.InputParams) *c.WorkerError {
	switch in.Kind {
	case c.InputTokens:
		if len(in.IDs) == 0 {
			return fail(c.ErrBadRequest, "no ids")
		}
		return nil
	case c.InputWarp:
		if m := in.Matrix; len(m) != 6 || m[0]*m[3]-m[1]*m[2] == 0 {
			return fail(c.ErrBadRequest, "input.matrix must be six numbers with an inverse")
		}
	}
	if _, err := os.Stat(in.Path); err != nil {
		return fail(c.ErrNotFound, in.Path)
	}
	return nil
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
	if p.Frames > 0 {
		return animation(p)
	}
	res := c.ThumbnailResult{Width: 1, Height: 1, Data: []byte("fake thumbnail of " + filepath.Base(p.Path))}
	if p.Probe {
		sum := md5.Sum(body)
		res.MD5, res.SourceFormat = hex.EncodeToString(sum[:]), formatOf(p.Path)
		res.Grey, res.Metadata = make([]byte, 32*32), map[string]string{}
		res.Frames, res.DurationMs = framesOf(p.Path)
	}
	return res, nil
}

// isAnimated says whether a name scripts an animation.
func isAnimated(name string) bool { return strings.Contains(filepath.Base(name), Animated) }

// formatOf is the format the fake reads a file as: "gif" for an animation,
// else "png".
func formatOf(name string) string {
	if isAnimated(name) {
		return "gif"
	}
	return "png"
}

// framesOf is the frames of a file and how long they play: AnimFrames and
// AnimMs for an Animated name, one frame for any other.
func framesOf(name string) (frames int, ms int64) {
	if isAnimated(name) {
		return AnimFrames, AnimMs
	}
	return 1, 0
}

// animation answers a thumbnail asked for with frames: a few bytes naming
// the file and the frames kept for an Animated name, unsupported for any
// other, as the worker refuses a file of one frame.
func animation(p c.ThumbnailParams) (any, *c.WorkerError) {
	if !isAnimated(p.Path) {
		return nil, fail(c.ErrUnsupported, p.Path+": not an animation")
	}
	kept := min(p.Frames, AnimFrames)
	data := fmt.Sprintf("fake animation of %s, %d frames", filepath.Base(p.Path), kept)
	return c.ThumbnailResult{Width: 1, Height: 1, Data: []byte(data)}, nil
}

// header answers the header of a file that exists; any other path is
// unsupported.
func header(raw json.RawMessage) (any, *c.WorkerError) {
	var p c.HeaderParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, fail(c.ErrBadRequest, err.Error())
	}
	if _, err := os.Stat(p.Path); err != nil {
		return nil, fail(c.ErrUnsupported, "not in the fake")
	}
	frames, ms := framesOf(p.Path)
	return c.HeaderResult{Width: 1, Height: 1, SourceFormat: formatOf(p.Path), Frames: frames, DurationMs: ms}, nil
}

func (f *fake) embed(raw json.RawMessage) (any, *c.WorkerError) {
	var p c.EmbedParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, fail(c.ErrBadRequest, err.Error())
	}
	m, werr := f.ready(c.MethodEmbed, p.Model, p.Input)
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
	if _, werr := f.ready(c.MethodTag, p.Model, p.Input); werr != nil {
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

func (f *fake) detect(raw json.RawMessage) (any, *c.WorkerError) {
	var p c.DetectParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, fail(c.ErrBadRequest, err.Error())
	}
	m, werr := f.ready(c.MethodDetect, p.Model, p.Input)
	if werr != nil {
		return nil, werr
	}
	size := m.Preprocess[c.InputImage].Size
	r := DetectedAt(p.Model, inputKey(p.Input), m.Outputs, size, p.Encoding)
	// A warp's outputs are its own; the picture's size is the picture's.
	whole := DetectedAt(p.Model, p.Input.Path, m.Outputs, size, p.Encoding)
	r.Width, r.Height = whole.Width, whole.Height
	return r, nil
}

// DetectOutputs are the outputs the fake's detector has when load_model
// names none.
var DetectOutputs = []string{"boxes", "scores"}

// Detected is the fake's answer to detect for key: a picture size from
// its hash, and for the i-th output named a tensor of 1 by i+2 by 4
// numbers from -1 to 1, the same every run, in the encoding asked for.
func Detected(model, key string, names []string, encoding string) c.DetectReply {
	return DetectedAt(model, key, names, 0, encoding)
}

// gridParts are the numbers a cell of YuNet's outputs has, by the
// output's prefix.
var gridParts = map[string]int{"cls_": 1, "obj_": 1, "bbox_": 4, "kps_": 10}

// gridShape is the shape of an output named as one of YuNet's grids, a
// prefix and a stride that divides size (cls_8): one row a cell of the
// grid of size/stride cells a side. ok is false for any other name.
func gridShape(name string, size int) (shape []int, ok bool) {
	for prefix, per := range gridParts {
		stride, err := strconv.Atoi(strings.TrimPrefix(name, prefix))
		if strings.HasPrefix(name, prefix) && err == nil && stride > 0 && size > 0 && size%stride == 0 {
			side := size / stride
			return []int{1, side * side, per}, true
		}
	}
	return nil, false
}

// DetectedAt is Detected for a model whose input is size pixels a side:
// an output named as one of YuNet's grids has that grid's shape, so the
// answer can be read by a layout; the numbers are made the same way.
func DetectedAt(model, key string, names []string, size int, encoding string) c.DetectReply {
	if len(names) == 0 {
		names = DetectOutputs
	}
	h := hashOf(key)
	r := c.DetectReply{Model: model, Width: 64 + int(h%960), Height: 64 + int(h>>32%960)}
	for i, name := range names {
		shape, ok := gridShape(name, size)
		if !ok {
			shape = []int{1, i + 2, 4}
		}
		values := make([]float32, shape[1]*shape[2])
		for j := range values {
			values[j] = float32(hashOf(fmt.Sprint(key, name, j))%2001)/1000 - 1
		}
		r.Outputs = append(r.Outputs, c.DetectOutput{Name: name, Shape: shape, Data: tensorBytes(values, encoding)})
	}
	return r
}

// tensorBytes is values little endian: float32, or half precision for
// EncodingF16.
func tensorBytes(values []float32, encoding string) []byte {
	if encoding == c.EncodingF16 {
		return vectors.Encode(values)
	}
	out := make([]byte, 0, 4*len(values))
	for _, v := range values {
		out = binary.LittleEndian.AppendUint32(out, math.Float32bits(v))
	}
	return out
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
	switch in.Kind {
	case c.InputTokens:
		return fmt.Sprint(in.IDs)
	case c.InputWarp:
		return fmt.Sprint(in.Path, in.Matrix) // each warp of a picture its own answer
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
