package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math/rand/v2"
	"path/filepath"
)

// side is the width and height of a picture, in pixels: not cmd/fakesites'
// 16, so no picture of the two tools is ever the same file.
const side = 24

// picturesOptions is the command line of extlive pictures.
type picturesOptions struct {
	out, prefix string
	n           int
	seed        uint64
}

// pictures writes -n small pictures into -out, <prefix>0001.png onwards:
// the same for the same seed and prefix, no two the same.
func pictures(args []string) error {
	o, err := parsePictures(args)
	if err != nil {
		return err
	}
	rng := rand.New(rand.NewPCG(o.seed, uint64(len(o.prefix))<<32|uint64(o.n)))
	for i := range o.n {
		data, err := picture(color.RGBA{uint8(rng.IntN(256)), uint8(rng.IntN(256)), uint8(rng.IntN(256)), 255}, o.prefix, i)
		if err != nil {
			return err
		}
		if err := writeFile(filepath.Join(o.out, fmt.Sprintf("%s%04d.png", o.prefix, i+1)), data); err != nil {
			return err
		}
	}
	fmt.Printf("extlive: %d pictures in %s\n", o.n, o.out)
	return nil
}

func parsePictures(args []string) (picturesOptions, error) {
	var o picturesOptions
	fs := flag.NewFlagSet("extlive pictures", flag.ContinueOnError)
	fs.StringVar(&o.out, "out", "", "the folder to write the pictures into (required)")
	fs.StringVar(&o.prefix, "prefix", "p", "what the pictures' names start with")
	fs.IntVar(&o.n, "n", 4, "how many pictures")
	fs.Uint64Var(&o.seed, "seed", 1, "the seed")
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	if o.out == "" || o.prefix == "" || o.n <= 0 {
		return o, errors.New("-out is required, -prefix may not be empty, and -n must be above 0")
	}
	return o, nil
}

// picture is one picture: a colour, with its prefix's first letter and its
// index drawn into the first pixels, so pictures of two prefixes and two
// indexes always differ.
func picture(c color.RGBA, prefix string, index int) ([]byte, error) {
	img := image.NewRGBA(image.Rect(0, 0, side, side))
	for i := range img.Pix {
		img.Pix[i] = [4]uint8{c.R, c.G, c.B, c.A}[i%4]
	}
	img.SetRGBA(0, 0, color.RGBA{uint8(index >> 8), uint8(index), prefix[0], 255})
	var buf bytes.Buffer
	err := png.Encode(&buf, img)
	return buf.Bytes(), err
}
