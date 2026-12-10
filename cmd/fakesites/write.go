package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
)

// DeadTag is the tag the checker gives a picture with a dead address.
const DeadTag = "dead link"

// side is the width and height of a picture, in pixels.
const side = 16

// Expected is expected.json: what the checker must find in the folder.
type Expected struct {
	Seed   uint64    `json:"seed"`
	Base   string    `json:"base"`
	Tag    string    `json:"tag"`
	Totals Totals    `json:"totals"`
	Files  []Picture `json:"files"`
}

// Totals are the numbers the checker's toast states for the whole folder:
// links checked, dead ones, pictures with one, and those it could not check.
type Totals struct {
	Files         int `json:"files"`
	Links         int `json:"links"`
	Dead          int `json:"dead"`
	DeadFiles     int `json:"deadFiles"`
	CouldNotCheck int `json:"couldNotCheck"`
}

// Picture is one picture of the folder, its addresses and whether it must
// be tagged.
type Picture struct {
	Name      string    `json:"name"`
	Addresses []Address `json:"addresses"`
	DeadLink  bool      `json:"deadLink"`
	color     color.RGBA
	index     int // drawn into the first pixel, so no two pictures are the same
}

// Address is one post address of a picture: the sidecar that names it, the
// answer kind and the checker's verdict.
type Address struct {
	URL     string `json:"url"`
	Sidecar string `json:"sidecar"`
	Kind    string `json:"kind"`
	Verdict string `json:"verdict"`
}

// Plan is the folder for n pictures: the same for the same seed. Each
// picture has 0, 1 or 2 addresses; the first addresses take every kind once,
// in a shuffled order, so a folder of a few pictures meets them all.
func Plan(n int, seed uint64, base string) Expected {
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	order := rng.Perm(len(Kinds))
	e := Expected{Seed: seed, Base: strings.TrimRight(base, "/"), Tag: DeadTag, Files: make([]Picture, n)}
	used := 0
	for i := range e.Files {
		p := Picture{Name: fmt.Sprintf("p%04d.png", i+1), Addresses: []Address{}, index: i}
		p.color = color.RGBA{uint8(rng.IntN(256)), uint8(rng.IntN(256)), uint8(rng.IntN(256)), 255}
		for j := range rng.IntN(3) {
			k := Kinds[rng.IntN(len(Kinds))]
			if used < len(order) {
				k = Kinds[order[used]]
			}
			used++
			p.Addresses = append(p.Addresses, p.address(e.Base, j, k))
			p.DeadLink = p.DeadLink || k.Verdict == Dead
		}
		e.Files[i] = p
	}
	e.Totals = totals(e.Files)
	return e
}

// address is the picture's j-th address, of kind k: a path of its own.
func (p Picture) address(base string, j int, k Kind) Address {
	stem := strings.TrimSuffix(p.Name, ".png")
	return Address{
		URL:     fmt.Sprintf("%s/%s/%s-%d", base, k.Name, stem, j+1),
		Sidecar: sidecarName(p.Name, j),
		Kind:    k.Name,
		Verdict: k.Verdict,
	}
}

// sidecarName is the file of a picture's j-th address: gallery-dl's
// "<picture>.json" for the first, "<stem>.yaml" for the second, as
// internal/sources reads one sidecar of each format.
func sidecarName(picture string, j int) string {
	if j == 0 {
		return picture + ".json"
	}
	return strings.TrimSuffix(picture, filepath.Ext(picture)) + ".yaml"
}

func totals(files []Picture) Totals {
	t := Totals{Files: len(files)}
	for _, p := range files {
		for _, a := range p.Addresses {
			t.Links++
			switch a.Verdict {
			case Dead:
				t.Dead++
			case CouldNotCheck:
				t.CouldNotCheck++
			}
		}
		if p.DeadLink {
			t.DeadFiles++
		}
	}
	return t
}

// write makes the folder the command line asks for.
func write(args []string) error {
	fs := flag.NewFlagSet("fakesites write", flag.ContinueOnError)
	out := fs.String("out", "", "the folder to write the pictures into (required); a scratch folder, never one of the owner's")
	n := fs.Int("n", 40, "how many pictures")
	seed := fs.Uint64("seed", 1, "the seed: the same seed and count give the same folder")
	base := fs.String("base", "http://host.docker.internal:8790", "where the fake sites are, as the checker sees them")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *out == "" || *n <= 0 {
		return errors.New("-out is required and -n must be above 0")
	}
	e := Plan(*n, *seed, *base)
	if err := Write(*out, e); err != nil {
		return err
	}
	fmt.Printf("fakesites: %d pictures in %s: %d links, %d dead on %d pictures, %d not checkable\n",
		e.Totals.Files, *out, e.Totals.Links, e.Totals.Dead, e.Totals.DeadFiles, e.Totals.CouldNotCheck)
	return nil
}

// Write writes the planned pictures, their sidecars and expected.json into
// dir, making it when missing.
func Write(dir string, e Expected) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, p := range e.Files {
		if err := writePicture(dir, p); err != nil {
			return err
		}
	}
	raw, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "expected.json"), append(raw, '\n'), 0o644)
}

// writePicture writes one picture and a sidecar per address.
func writePicture(dir string, p Picture) error {
	data, err := p.Bytes()
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, p.Name), data, 0o644); err != nil {
		return err
	}
	for _, a := range p.Addresses {
		if err := os.WriteFile(filepath.Join(dir, a.Sidecar), sidecar(a), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// sidecar is the text of an address's sidecar file: {post_url} in its
// format.
func sidecar(a Address) []byte {
	if strings.HasSuffix(a.Sidecar, ".yaml") {
		return []byte("post_url: " + a.URL + "\n")
	}
	raw, _ := json.Marshal(map[string]string{"post_url": a.URL}) // a map of strings always marshals
	return append(raw, '\n')
}

// Bytes is the picture as a PNG of one colour.
func (p Picture) Bytes() ([]byte, error) {
	img := image.NewRGBA(image.Rect(0, 0, side, side))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = p.color.R, p.color.G, p.color.B, p.color.A
	}
	img.Pix[0], img.Pix[1], img.Pix[2] = uint8(p.index>>16), uint8(p.index>>8), uint8(p.index)
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
