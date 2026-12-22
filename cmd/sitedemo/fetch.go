package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"golang.org/x/image/draw"

	"reflib/internal/palette"
	"reflib/internal/productsite"
)

// The museum's Open Access API, the height the thumbnails are made at, and the client's name.
const (
	api       = "https://openaccess-api.clevelandart.org/api/artworks/"
	height    = 240
	userAgent = "smidja-explorer-sitedemo"
)

var client = &http.Client{Timeout: 60 * time.Second}

// record is what the tool reads of a picture's record.
type record struct {
	Data struct {
		Title   string `json:"title"`
		Type    string `json:"type"`
		Licence string `json:"share_license_status"`
		Images  struct {
			Web struct {
				URL string `json:"url"`
			} `json:"web"`
		} `json:"images"`
	} `json:"data"`
}

// fetchTile reads one picture's record and image and writes its thumbnail.
func fetchTile(siteDir string, c productsite.Credit, n int) (productsite.DemoTile, error) {
	var r record
	if err := getJSON(api+path.Base(c.Source), &r); err != nil {
		return productsite.DemoTile{}, err
	}
	if r.Data.Licence != "CC0" || r.Data.Images.Web.URL == "" {
		return productsite.DemoTile{}, errors.New("not CC0, or no image")
	}
	img, err := getImage(r.Data.Images.Web.URL)
	if err != nil {
		return productsite.DemoTile{}, err
	}
	small := shrink(img)
	name := fmt.Sprintf("%02d-%s.jpg", n, strings.TrimSuffix(path.Base(filepath.ToSlash(c.File)), path.Ext(c.File)))
	if err := writeJPEG(filepath.Join(siteDir, "img", "demo", name), small); err != nil {
		return productsite.DemoTile{}, err
	}
	b := small.Bounds()
	return productsite.DemoTile{
		ID: fmt.Sprintf("d%d", n), File: "img/demo/" + name, From: c.File, Title: c.Title,
		Width: b.Dx(), Height: b.Dy(), Words: words(c.File, r.Data.Type, c.Title), Palette: hexes(small),
	}, nil
}

func get(url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 32<<20))
}

func getJSON(url string, v any) error {
	data, err := get(url)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

func getImage(url string) (image.Image, error) {
	data, err := get(url)
	if err != nil {
		return nil, err
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	return img, err
}

// shrink makes the picture height pixels high, keeping its shape.
func shrink(img image.Image) image.Image {
	b := img.Bounds()
	w := max(1, b.Dx()*height/b.Dy())
	out := image.NewRGBA(image.Rect(0, 0, w, height))
	draw.CatmullRom.Scale(out, out.Bounds(), img, b, draw.Src, nil)
	return out
}

func writeJPEG(name string, img image.Image) error {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 80}); err != nil {
		return err
	}
	return os.WriteFile(name, buf.Bytes(), 0o644)
}

// hexes is the picture's palette as the app makes it: its colours as hex codes, each with its share.
func hexes(img image.Image) []productsite.DemoSwatch {
	var out []productsite.DemoSwatch
	for _, s := range palette.Of(img).Swatches {
		out = append(out, productsite.DemoSwatch{Hex: palette.Hex(s.Lab), Share: s.Share})
	}
	return out
}

// folderTag is the tag a folder of the demo library gives its pictures, as the import from a folder makes it.
var folderTag = map[string]string{
	"Armor": "armor", "Horses": "horse", "Portraits": "portrait", "Landscapes": "landscape",
	"Studies": "study", "Flowers": "flower", "Photos": "photo",
}

// stop are the words of a title the demo leaves out.
var stop = map[string]bool{"the": true, "and": true, "with": true, "for": true, "from": true, "of": true, "a": true, "an": true, "in": true, "on": true, "at": true, "to": true}

// words are what the demo searches a picture by: its folder's tag, its kind and the words of its title.
func words(file, kind, title string) []string {
	out := []string{folderTag[filepath.ToSlash(filepath.Dir(file))]}
	seen := map[string]bool{out[0]: true}
	for _, w := range strings.FieldsFunc(strings.ToLower(kind+" "+title), func(r rune) bool { return !unicode.IsLetter(r) }) {
		if len(w) >= 3 && !stop[w] && !seen[w] {
			seen[w] = true
			out = append(out, w)
		}
	}
	return out
}
