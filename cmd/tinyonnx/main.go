// Command tinyonnx writes the tiny ONNX models the worker's tests run on the
// CPU build of ONNX Runtime (ADR 0047 §15, Testing), with their labels and
// the outputs they must give. It was run once; its output is committed in
// worker/testdata, and running it again writes the same bytes.
//
//	go run ./cmd/tinyonnx -out worker/testdata
//
// The image models read a 16 by 16 RGB tensor, channels first, and give 8
// numbers through one fixed linear layer: `logits`, then `prediction` (their
// sigmoid, the tagger form) and `pooler_output` (L2-normalised, the
// embedder form). The text model reads token IDs, averages a fixed table's
// rows and gives `last_hidden_state` and `pooler_output`. The detector
// (tiny-detect.onnx) reads one image, its batch fixed at 1, and gives three
// outputs of two shapes: `boxes` (the same linear layer), `scores` (their
// sigmoid) and `mean` (each channel's mean, 1 by 3 by 1 by 1). The protobuf
// is written by hand (proto.go): no ONNX library, no Python. Beside them, a
// few small images for the worker to read: a wide one with transparent
// parts, a tall JPEG, one stored on its side with an orientation tag, a
// gradient to warp (warp.go), an animated GIF, a PNG cut inside its header
// and a file that is no image.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

const (
	side    = 16
	pixels  = 3 * side * side
	outputs = 8
	vocab   = 256
)

func main() {
	out := flag.String("out", "worker/testdata", "the folder to write into")
	flag.Parse()
	if err := write(*out); err != nil {
		fmt.Fprintln(os.Stderr, "tinyonnx:", err)
		os.Exit(1)
	}
}

// files is every file written, by name.
func files() (map[string][]byte, error) {
	exp, err := expected()
	if err != nil {
		return nil, err
	}
	wide, tall, err := images()
	if err != nil {
		return nil, err
	}
	turned, err := turnedJPEG()
	if err != nil {
		return nil, err
	}
	grid, err := gridPNG()
	if err != nil {
		return nil, err
	}
	anim, err := animGIF()
	if err != nil {
		return nil, err
	}
	batch := dim{param: "batch_size"}
	return map[string][]byte{
		"anim.gif":         anim,
		"wide.png":         wide,
		"tall.jpg":         tall,
		"turned.jpg":       turned,
		"grid.png":         grid,
		"tiny-detect.onnx": detectModel(),
		"broken.png":       wide[:20],
		"not-an-image.txt": []byte("This file is text, not an image.\n"),
		"tiny.onnx":        imageModel(typeFloat, batch),
		"tiny-f16.onnx":    imageModel(typeFloat16, batch),
		"tiny-batch1.onnx": imageModel(typeFloat, dim{size: 1}),
		"tiny-int8.onnx":   imageModel(typeInt8, batch),
		"tiny-text.onnx":   textModel(),
		"tiny-tags.csv":    []byte(tagsCSV),
		"tiny-tags.txt":    []byte(tagsTXT),
		"tiny.json":        exp,
	}, nil
}

func write(dir string) error {
	all, err := files()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	for name, data := range all {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			return err
		}
	}
	return nil
}

// weight is the linear layer's number at row i, column j: small and
// spread over both signs, the same every run.
func weight(i, j int) float32 {
	return float32((i*31+j*17)%41-20) / 400
}

func bias(j int) float32 { return float32(j-4) / 8 }

// embedding is the text table's number for token t, column j.
func embedding(t, j int) float32 {
	return float32((t*13+j*7)%29-14) / 14
}

// linear is the layer's initializers: W and B.
func linear() []msg {
	w := make([]float32, 0, pixels*outputs)
	for i := range pixels {
		for j := range outputs {
			w = append(w, weight(i, j))
		}
	}
	b := make([]float32, outputs)
	for j := range b {
		b[j] = bias(j)
	}
	return []msg{floats("W", w, pixels, outputs), floats("B", b, outputs)}
}

// detectModel is a model with several outputs of different shapes, as a
// detector has: the linear layer as boxes, its sigmoid as scores, and each
// channel's mean. Its batch is fixed at 1.
func detectModel() []byte {
	one := dim{size: 1}
	row := []dim{one, {size: outputs}}
	return model("tiny-detect", graph{
		nodes: []msg{
			node("Flatten", []string{"input"}, []string{"flat"}, attr{name: "axis", i: 1}),
			node("MatMul", []string{"flat", "W"}, []string{"mm"}),
			node("Add", []string{"mm", "B"}, []string{"boxes"}),
			node("Sigmoid", []string{"boxes"}, []string{"scores"}),
			node("ReduceMean", []string{"input"}, []string{"mean"}, attr{name: "axes", ints: []int64{2, 3}}, attr{name: "keepdims", i: 1}),
		},
		inits:  linear(),
		inputs: []msg{valueInfo("input", typeFloat, one, dim{size: 3}, dim{size: side}, dim{size: side})},
		outputs: []msg{
			valueInfo("boxes", typeFloat, row...),
			valueInfo("scores", typeFloat, row...),
			valueInfo("mean", typeFloat, one, dim{size: 3}, one, one),
		},
	})
}

// imageModel is the linear layer over an input of element type elem; a
// type other than float is cast to it first.
func imageModel(elem int64, batch dim) []byte {
	x := "pixel_values"
	var nodes []msg
	if elem != typeFloat {
		nodes = append(nodes, node("Cast", []string{x}, []string{"x"}, attr{name: "to", i: typeFloat}))
		x = "x"
	}
	nodes = append(nodes,
		node("Flatten", []string{x}, []string{"flat"}, attr{name: "axis", i: 1}),
		node("MatMul", []string{"flat", "W"}, []string{"mm"}),
		node("Add", []string{"mm", "B"}, []string{"logits"}),
		node("Sigmoid", []string{"logits"}, []string{"prediction"}),
		node("LpNormalization", []string{"logits"}, []string{"pooler_output"}, attr{name: "axis", i: 1}, attr{name: "p", i: 2}),
	)
	row := []dim{batch, {size: outputs}}
	return model("tiny", graph{
		nodes:   nodes,
		inits:   linear(),
		inputs:  []msg{valueInfo("pixel_values", elem, batch, dim{size: 3}, dim{size: side}, dim{size: side})},
		outputs: []msg{valueInfo("logits", typeFloat, row...), valueInfo("prediction", typeFloat, row...), valueInfo("pooler_output", typeFloat, row...)},
	})
}

// textModel looks each token up in a fixed table and averages the rows.
func textModel() []byte {
	e := make([]float32, 0, vocab*outputs)
	for t := range vocab {
		for j := range outputs {
			e = append(e, embedding(t, j))
		}
	}
	batch, seq := dim{param: "batch_size"}, dim{param: "sequence_length"}
	return model("tiny-text", graph{
		nodes: []msg{
			node("Gather", []string{"E", "input_ids"}, []string{"last_hidden_state"}, attr{name: "axis", i: 0}),
			node("ReduceMean", []string{"last_hidden_state"}, []string{"mean"}, attr{name: "axes", ints: []int64{1}}, attr{name: "keepdims", i: 0}),
			node("LpNormalization", []string{"mean"}, []string{"pooler_output"}, attr{name: "axis", i: 1}, attr{name: "p", i: 2}),
		},
		inits:  []msg{floats("E", e, vocab, outputs)},
		inputs: []msg{valueInfo("input_ids", typeInt64, batch, seq)},
		outputs: []msg{
			valueInfo("last_hidden_state", typeFloat, batch, seq, dim{size: outputs}),
			valueInfo("pooler_output", typeFloat, batch, dim{size: outputs}),
		},
	})
}

// testInput is the number at flat index i of the k-th test tensor. Every
// value is a multiple of 1/16 in -1..1, exact in half precision too.
func testInput(k, i int) float64 {
	return float64((i*7+k*3)%32)/16 - 1
}

// testIDs are the token lists the text model is checked with.
var testIDs = [][]int{{5, 17, 42, 1}, {9, 9, 9, 9}}

// reference is tiny.json: what the models give for the test inputs.
type reference struct {
	About  string      `json:"about"`
	Logits [][]float64 `json:"logits"`
	IDs    [][]int     `json:"ids"`
	Text   [][]float64 `json:"text"`
	Detect detected    `json:"detect"`
	Warps  []warpCase  `json:"warps"`
}

// detected is what tiny-detect.onnx gives for image input 0.
type detected struct {
	Boxes  []float64 `json:"boxes"`
	Scores []float64 `json:"scores"`
	Mean   []float64 `json:"mean"`
}

func expected() ([]byte, error) {
	ref := reference{
		About: "Outputs of the tiny models, in float64 from their float32 weights. Image input k (k = 0, 1) " +
			"has at flat index i (channels first, 3x16x16) the value ((i*7 + k*3) mod 32)/16 - 1. " +
			"logits are before the sigmoid and before L2 normalisation; text is the L2-normalised mean of the table's rows. " +
			"detect is tiny-detect.onnx on image input 0: boxes (1x8, the logits), scores (1x8, their sigmoid), mean (1x3x1x1, each channel's mean). " +
			"warps are embeddings (pooler_output) of grid.png moved by each matrix (a, b, c, d, tx, ty: out = [a b; c d] in + [tx ty], " +
			"in pixels from the centre of the top left one) into 16 by 16, bilinear, white outside, mean and std 0.5.",
		IDs:    testIDs,
		Detect: detect(),
		Warps:  warps(),
	}
	for k := range 2 {
		ref.Logits = append(ref.Logits, logits(k))
	}
	for _, ids := range testIDs {
		ref.Text = append(ref.Text, pooled(ids))
	}
	data, err := json.MarshalIndent(ref, "", "  ")
	return append(data, '\n'), err
}

func logits(k int) []float64 {
	row := make([]float64, outputs)
	for j := range row {
		sum := float64(bias(j))
		for i := range pixels {
			sum += testInput(k, i) * float64(weight(i, j))
		}
		row[j] = sum
	}
	return row
}

// detect is the detector's outputs for test input 0.
func detect() detected {
	d := detected{Boxes: logits(0)}
	for _, x := range d.Boxes {
		d.Scores = append(d.Scores, 1/(1+math.Exp(-x)))
	}
	for c := range 3 {
		var sum float64
		for i := range side * side {
			sum += testInput(0, c*side*side+i)
		}
		d.Mean = append(d.Mean, sum/(side*side))
	}
	return d
}

func pooled(ids []int) []float64 {
	row := make([]float64, outputs)
	for _, t := range ids {
		for j := range row {
			row[j] += float64(embedding(t, j)) / float64(len(ids))
		}
	}
	var norm float64
	for _, v := range row {
		norm += v * v
	}
	norm = math.Sqrt(norm)
	for j := range row {
		row[j] /= norm
	}
	return row
}

// The labels in a CSV as PixAI's and WD's (Danbooru's category numbers,
// a quoted name with a comma and a doubled quote, a series list) and the
// same eight as a plain list, as JoyTag's.
const tagsCSV = `id,tag_id,name,category,count,ips
0,100,red,0,500,[]
1,101,round,0,400,[]
2,102,hatsune_miku,4,300,"[""vocaloid""]"
3,103,vocaloid,3,200,[]
4,104,general,9,100,[]
5,105,"say_""hi"", twice",0,90,[]
6,106,blue,0,80,[]
7,107,artist_x,1,70,[]
`

const tagsTXT = "red\nround\nhatsune_miku\nvocaloid\ngeneral\nsay_\"hi\", twice\nblue\nartist_x"

// animDelays are the delays of anim.gif's frames, in hundredths of a
// second: 100 ms each, one of 200 ms and one of none, which plays as 100 ms.
var animDelays = []int{10, 10, 0, 20, 10, 10}

// animGIF is anim.gif: 40 by 24, six frames, a red square that moves to the
// right on blue, looping for ever. It plays for 700 ms.
func animGIF() ([]byte, error) {
	pal := color.Palette{color.RGBA{B: 160, A: 255}, color.RGBA{R: 255, A: 255}}
	g := &gif.GIF{}
	for i, delay := range animDelays {
		frame := image.NewPaletted(image.Rect(0, 0, 40, 24), pal)
		for y := 8; y < 16; y++ {
			for x := i * 6; x < i*6+8; x++ {
				frame.SetColorIndex(x, y, 1)
			}
		}
		g.Image = append(g.Image, frame)
		g.Delay = append(g.Delay, delay)
	}
	var b bytes.Buffer
	if err := gif.EncodeAll(&b, g); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// images are the test pictures: wide.png, 32 by 16, red on the left half and
// fully transparent on the right; tall.jpg, 16 by 32, a gradient.
func images() (wide, tall []byte, err error) {
	w := image.NewNRGBA(image.Rect(0, 0, 32, 16))
	for y := range 16 {
		for x := range 16 {
			w.SetNRGBA(x, y, color.NRGBA{R: 255, A: 255})
		}
	}
	var wb bytes.Buffer
	if err := png.Encode(&wb, w); err != nil {
		return nil, nil, err
	}
	t := image.NewRGBA(image.Rect(0, 0, 16, 32))
	for y := range 32 {
		for x := range 16 {
			t.SetRGBA(x, y, color.RGBA{R: uint8(x * 16), G: uint8(y * 8), B: 128, A: 255})
		}
	}
	var tb bytes.Buffer
	if err := jpeg.Encode(&tb, t, &jpeg.Options{Quality: 90}); err != nil {
		return nil, nil, err
	}
	return wb.Bytes(), tb.Bytes(), nil
}
