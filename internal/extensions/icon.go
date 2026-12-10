package extensions

import (
	"bytes"
	"encoding/binary"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Icon pictures are checked as smidja-marketplace checks them
// (internal/kinds/icon.go there, ported; both MIT), so the app and the
// catalogue agree on a picture.

// MaxIconPicture is the most an icon's picture may weigh.
const MaxIconPicture = 64 << 10

// MinIconPNG is the least side of a PNG icon, in pixels.
const MinIconPNG = 128

// IconPicture is an extension's own icon, read from its files and checked:
// what the app serves at /ext/<id>/icon.
type IconPicture struct {
	Type string // image/svg+xml or image/png
	Data []byte
}

// Why an icon's picture fails, a Finding's Detail with CodeIconPicture.
const (
	IconNotPicture = "not-svg-or-png"
	IconTooLarge   = "too-large"
	IconNotSquare  = "not-square"
	IconTooSmall   = "too-small"
	IconUnsafe     = "unsafe-svg"
)

// checkIcon reads m's own icon from files: nil and no finding when it names
// none; a missing file refuses the manifest; a picture failing its checks is
// a warning, and the app shows the fallback.
func checkIcon(m Manifest, files Files) (*IconPicture, []Finding) {
	if m.Icon == nil || m.Icon.File == "" {
		return nil, nil
	}
	data, err := files.ReadFile(m.Icon.File)
	if err != nil {
		return nil, []Finding{{Code: CodeIconMissing, Path: "icon.file", Detail: m.Icon.File}}
	}
	pic, why := CheckIconPicture(m.Icon.File, data)
	if why != "" {
		return nil, []Finding{{Code: CodeIconPicture, Path: "icon.file", Detail: why, Warning: true}}
	}
	return &pic, nil
}

// CheckIconPicture checks the picture data named name: SVG or PNG, at most
// 64 KiB, a square PNG of at least 128 px, an SVG with no script, event
// attribute, foreign content, entity or outside reference. why is ""
// when it passes, else one of the Icon… reasons.
func CheckIconPicture(name string, data []byte) (pic IconPicture, why string) {
	if len(data) > MaxIconPicture {
		return IconPicture{}, IconTooLarge
	}
	switch lower := strings.ToLower(name); {
	case strings.HasSuffix(lower, ".png"):
		return IconPicture{Type: "image/png", Data: data}, checkPNG(data)
	case strings.HasSuffix(lower, ".svg"):
		return IconPicture{Type: "image/svg+xml", Data: data}, checkSVG(data)
	}
	return IconPicture{}, IconNotPicture
}

var pngMagic = []byte("\x89PNG\r\n\x1a\n")

// checkPNG: a PNG by its header, square, at least MinIconPNG px.
func checkPNG(b []byte) string {
	if len(b) < 24 || !bytes.Equal(b[:8], pngMagic) || string(b[12:16]) != "IHDR" {
		return IconNotPicture
	}
	w, h := binary.BigEndian.Uint32(b[16:20]), binary.BigEndian.Uint32(b[20:24])
	switch {
	case w != h:
		return IconNotSquare
	case w < MinIconPNG:
		return IconTooSmall
	}
	return ""
}

var (
	svgRoot   = regexp.MustCompile(`(?is)^\s*(<\?xml[^>]*\?>\s*)?(<!--.*?-->\s*)*<svg[\s>]`)
	svgUnsafe = regexp.MustCompile(`(?i)<script|<foreignobject|<!entity|<!doctype|\son[a-z]+\s*=|(href|src)\s*=\s*["']\s*[^#"'\s]|url\(\s*["']?\s*[^#"'\s)]|@import`)
)

// checkSVG: UTF-8 text with an <svg> root, nothing unsafe in it.
func checkSVG(b []byte) string {
	if !utf8.Valid(b) || !svgRoot.Match(b) {
		return IconNotPicture
	}
	if svgUnsafe.Match(b) {
		return IconUnsafe
	}
	return ""
}
