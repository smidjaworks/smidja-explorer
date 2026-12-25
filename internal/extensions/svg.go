package extensions

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"regexp"
	"strings"
	"unicode/utf8"
)

// An SVG the app draws (an icon, a view's image) is read as XML and kept
// only when every element and attribute is on a fixed list of shapes,
// paint and text: no style, script, foreign content, animation, entity or
// reference outside the picture. A blocklist of patterns misses CSS
// escapes, character references and animations that set an href.

// svgNS is the SVG namespace; xlinkNS the old one of xlink:href.
const (
	svgNS   = "http://www.w3.org/2000/svg"
	xlinkNS = "http://www.w3.org/1999/xlink"
)

// svgElements are the elements an SVG may hold.
var svgElements = nameSet(
	"svg", "g", "defs", "symbol", "use", "title", "desc",
	"path", "rect", "circle", "ellipse", "line", "polyline", "polygon",
	"lineargradient", "radialgradient", "stop", "clippath", "mask", "text", "tspan",
)

// svgAttributes are the attributes those elements may have, by local
// name; href only to an element of the picture (#id).
var svgAttributes = nameSet(
	"id", "class", "version", "baseprofile", "viewbox", "preserveaspectratio", "width", "height", "x", "y",
	"x1", "y1", "x2", "y2", "cx", "cy", "r", "rx", "ry", "fx", "fy", "fr", "d", "points", "pathlength",
	"transform", "fill", "fill-opacity", "fill-rule", "stroke", "stroke-width", "stroke-opacity",
	"stroke-linecap", "stroke-linejoin", "stroke-miterlimit", "stroke-dasharray", "stroke-dashoffset",
	"opacity", "color", "display", "visibility", "clip-path", "clip-rule", "mask", "offset",
	"stop-color", "stop-opacity", "gradientunits", "gradienttransform", "spreadmethod",
	"clippathunits", "maskunits", "maskcontentunits", "vector-effect", "shape-rendering", "href",
	"font-family", "font-size", "font-weight", "font-style", "text-anchor", "dominant-baseline",
	"letter-spacing", "dx", "dy",
)

// localURL is the only url( an attribute may hold: one to an element of
// the picture.
var localURL = regexp.MustCompile(`(?i)url\(\s*#[a-z_][a-z0-9_.:-]*\s*\)`)

// nameSet is a lookup of names.
func nameSet(names ...string) map[string]bool {
	m := make(map[string]bool, len(names))
	for _, n := range names {
		m[n] = true
	}
	return m
}

// errUnsafe is an SVG holding what is not on the lists.
var errUnsafe = errors.New("unsafe")

// CheckSVG checks an SVG's bytes: "" when it is UTF-8 XML with an svg root
// and nothing but the allowed elements and attributes, IconNotPicture when
// it is not an SVG, IconUnsafe when it holds anything else.
func CheckSVG(b []byte) string {
	if !utf8.Valid(b) {
		return IconNotPicture
	}
	d := xml.NewDecoder(bytes.NewReader(b))
	d.Strict = true
	root := false
	for {
		tok, err := d.Token()
		switch {
		case err != nil && !root:
			return IconNotPicture
		case errors.Is(err, io.EOF):
			return ""
		case err != nil: // broken XML, or an entity not XML's own
			return IconUnsafe
		}
		if why := svgToken(tok, &root); why != "" {
			return why
		}
	}
}

// svgToken checks one token; root is set at the svg root.
func svgToken(tok xml.Token, root *bool) string {
	switch t := tok.(type) {
	case xml.StartElement:
		if !*root && t.Name.Local != "svg" {
			return IconNotPicture
		}
		*root = true
		if svgElement(t) != nil {
			return IconUnsafe
		}
	case xml.Directive: // <!DOCTYPE>, <!ENTITY>
		return IconUnsafe
	case xml.ProcInst:
		if *root || t.Target != "xml" {
			return IconUnsafe
		}
	case xml.CharData:
		if !*root && len(bytes.TrimSpace(t)) > 0 {
			return IconNotPicture
		}
	}
	return ""
}

// svgElement checks an element and its attributes against the lists.
func svgElement(t xml.StartElement) error {
	if (t.Name.Space != "" && t.Name.Space != svgNS) || !svgElements[strings.ToLower(t.Name.Local)] {
		return errUnsafe
	}
	for _, a := range t.Attr {
		if err := svgAttribute(a); err != nil {
			return err
		}
	}
	return nil
}

// svgAttribute checks one attribute: a namespace declaration, or one on
// the list in no namespace (href in xlink's too), its value with no url(
// but to the picture, an href only to the picture.
func svgAttribute(a xml.Attr) error {
	name := strings.ToLower(a.Name.Local)
	if a.Name.Space == "xmlns" || (a.Name.Space == "" && name == "xmlns") {
		return nil
	}
	inXlink := a.Name.Space == xlinkNS || a.Name.Space == "xlink"
	foreign := a.Name.Space != "" && (!inXlink || name != "href")
	if foreign || !svgAttributes[name] {
		return errUnsafe
	}
	if name == "href" {
		if !strings.HasPrefix(a.Value, "#") || strings.ContainsAny(a.Value, " \t\r\n\\()") {
			return errUnsafe
		}
		return nil
	}
	rest := strings.ToLower(localURL.ReplaceAllString(a.Value, ""))
	if strings.Contains(rest, "url") || strings.ContainsAny(rest, "\\@") || strings.Contains(rest, "image-set") {
		return errUnsafe
	}
	return nil
}
