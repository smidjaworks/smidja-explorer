package app

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"slices"
	"testing"
	"time"
)

var (
	pngHead  = []byte("\x89PNG\r\n\x1a\n0000")
	jpegHead = []byte{0xFF, 0xD8, 0xFF, 0xE0, 0, 0}
	webpHead = []byte("RIFF\x00\x00\x00\x00WEBPVP8 ")
)

func TestAPictureIsKnownByItsFirstBytes(t *testing.T) {
	t.Parallel()
	for want, b := range map[string][]byte{
		".png":  pngHead,
		".jpg":  jpegHead,
		".gif":  []byte("GIF89a....."),
		".webp": webpHead,
		".avif": []byte("\x00\x00\x00\x1cftypavif0000"),
		".tif":  []byte("II*\x00...."),
		"":      []byte("<!doctype html><html>"),
	} {
		if got := pictureType(b); got != want {
			t.Errorf("%q: %q, want %q", b, got, want)
		}
	}
	if pictureType(nil) != "" {
		t.Error("nothing is a picture")
	}
}

func TestAPictureFromABrowserIsNamed(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 12, 4, 15, 30, 12, 0, time.UTC)
	takes := func(string) bool { return true }
	cases := []struct{ given, address, ext, want string }{
		{"cat.png", "", ".png", "cat.png"},
		{"cat.jpeg", "", ".jpg", "cat.jpeg"},
		{"cat.png", "", ".webp", "cat.webp"}, // the name says PNG, the bytes WebP
		{"", "https://x.org/i/photo%20one.jpg?w=200", ".jpg", "photo one.jpg"},
		{"", "https://x.org/i/12345", ".webp", "12345.webp"},
		{`a:b*c?.png`, "", ".png", "a_b_c_.png"},
		{"", "https://x.org/", ".png", "pasted-20261204-153012.png"},
		{"", "data:image/png;base64,AAAA", ".gif", "pasted-20261204-153012.gif"},
		{"...", "", ".png", "pasted-20261204-153012.png"},
	}
	for _, c := range cases {
		if got := webFileName(c.given, c.address, c.ext, at, takes); got != c.want {
			t.Errorf("%q %q %s: %q, want %q", c.given, c.address, c.ext, got, c.want)
		}
	}
	refuse := func(string) bool { return false }
	if got := webFileName("CON.png", "", ".png", at, refuse); got != "pasted-20261204-153012.png" {
		t.Errorf("a name the system refuses: %q", got)
	}
}

func TestAPictureInADataAddressIsRead(t *testing.T) {
	t.Parallel()
	addr := "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngHead)
	if b := fromDataAddress(addr); !bytes.Equal(b, pngHead) {
		t.Fatalf("read %q", b)
	}
	for _, other := range []string{"https://x.org/a.png", "data:text/plain;base64,AAAA", "data:image/png,raw", "data:image/png;base64,%%%"} {
		if fromDataAddress(other) != nil {
			t.Errorf("%q read as a picture", other)
		}
	}
}

func TestTheAddressesOfTheHTMLDraggedAreMadeWhole(t *testing.T) {
	t.Parallel()
	body := `<html><body><!--StartFragment--><a href="/p"><IMG alt="x" SRC='/img/a.png?x=1&amp;y=2'></a>` +
		`<img src=https://cdn.org/b.jpg><img src=""><!--EndFragment--></body></html>`
	head := "Version:0.9\r\nStartHTML:%08d\r\nEndHTML:%08d\r\nSourceURL:https://site.org/post/9\r\n"
	n := len(fmt.Sprintf(head, 0, 0))
	cf := fmt.Sprintf(head, n, n+len(body)) + body
	got := htmlAddresses(cf)
	want := []string{"https://site.org/img/a.png?x=1&y=2", "https://cdn.org/b.jpg"}
	if !slices.Equal(got, want) {
		t.Fatalf("%q, want %q", got, want)
	}
	if got := htmlAddresses(`<img src="data:image/png;base64,AA">`); !slices.Equal(got, []string{"data:image/png;base64,AA"}) {
		t.Fatalf("without the header: %q", got)
	}
}
