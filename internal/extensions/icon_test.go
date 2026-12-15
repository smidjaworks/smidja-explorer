package extensions

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"
)

// pngHeader is a PNG's header of w by h pixels: what the check reads.
func pngHeader(w, h uint32) []byte {
	b := append([]byte("\x89PNG\r\n\x1a\n\x00\x00\x00\x0dIHDR"), make([]byte, 8)...)
	binary.BigEndian.PutUint32(b[16:], w)
	binary.BigEndian.PutUint32(b[20:], h)
	return b
}

func TestAnIconPictureIsCheckedAsTheMarketplaceDoes(t *testing.T) {
	const clean = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path fill="url(#g)" d="M0 0h16v16z"/></svg>`
	cases := []struct {
		name string
		data []byte
		why  string
	}{
		{"icon.svg", []byte(clean), ""},
		{"icon.svg", []byte(`<?xml version="1.0"?><!-- a mark --><svg></svg>`), ""},
		{"Icon.PNG", pngHeader(128, 128), ""},
		{"icon.png", pngHeader(512, 512), ""},
		{"icon.png", pngHeader(128, 96), IconNotSquare},
		{"icon.png", pngHeader(64, 64), IconTooSmall},
		{"icon.png", []byte("not a png at all, not at all"), IconNotPicture},
		{"icon.svg", []byte("<html></html>"), IconNotPicture},
		{"icon.svg", []byte{0xff, 0xfe}, IconNotPicture},
		{"icon.gif", []byte("GIF89a"), IconNotPicture},
		{"icon.svg", []byte(`<svg><script>alert(1)</script></svg>`), IconUnsafe},
		{"icon.svg", []byte(`<svg onload="x()"></svg>`), IconUnsafe},
		{"icon.svg", []byte(`<svg><foreignObject/></svg>`), IconUnsafe},
		{"icon.svg", []byte(`<svg><image href="https://example.com/a.png"/></svg>`), IconUnsafe},
		{"icon.svg", []byte(`<svg><rect style="fill:url(https://x/y)"/></svg>`), IconUnsafe},
		{"icon.svg", []byte(`<svg><style>@import "x.css";</style></svg>`), IconUnsafe},
		{"icon.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"><rect fill="u\72l(https://x/y)"/></svg>`), IconUnsafe},
		{"icon.svg", []byte(`<svg><rect fill="&#117;rl(https://x/y)"/></svg>`), IconUnsafe},
		{"icon.svg", []byte(`<svg><style>rect{fill:&#117;rl(https://x/y)}</style></svg>`), IconUnsafe},
		{"icon.svg", []byte(`<svg><rect fill="image-set('https://x/y' 1x)"/></svg>`), IconUnsafe},
		{"icon.svg", []byte(`<svg><a><set attributeName="href" to="https://x"/></a></svg>`), IconUnsafe},
		{"icon.svg", []byte(`<svg><use><animate attributeName="href" values="https://x"/></use></svg>`), IconUnsafe},
		{"icon.svg", []byte(`<svg xmlns:xlink="http://www.w3.org/1999/xlink"><use xlink:href="https://x/a.svg#b"/></svg>`), IconUnsafe},
		{"icon.svg", []byte(`<svg xmlns:xlink="http://www.w3.org/1999/xlink"><defs><path id="p" d="M0 0"/></defs><use xlink:href="#p"/></svg>`), ""},
		{"icon.svg", []byte(`<svg><rect clip-path="url(#c)" fill="url( https://x )"/></svg>`), IconUnsafe},
		{"icon.svg", []byte(`<!DOCTYPE svg [<!ENTITY x "y">]><svg>&x;</svg>`), IconUnsafe},
		{"icon.svg", []byte(`<svg><rect`), IconUnsafe},
		{"icon.svg", append([]byte("<svg>"), bytes.Repeat([]byte(" "), MaxIconPicture)...), IconTooLarge},
	}
	for _, c := range cases {
		pic, why := CheckIconPicture(c.name, c.data)
		if why != c.why {
			t.Errorf("%s %.40q: %q, want %q", c.name, c.data, why, c.why)
		}
		if why == "" && (pic.Type == "" || !bytes.Equal(pic.Data, c.data)) {
			t.Errorf("%s: picture %q", c.name, pic.Type)
		}
		if why == "" && strings.HasSuffix(strings.ToLower(c.name), ".png") != (pic.Type == "image/png") {
			t.Errorf("%s: type %s", c.name, pic.Type)
		}
	}
}
