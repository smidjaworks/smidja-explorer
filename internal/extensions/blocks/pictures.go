package blocks

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"slices"

	"reflib/internal/extensions"
)

// The limits of the pictures.
const (
	maxSide      = 4096
	maxHotspots  = 500
	maxSeries    = 10
	maxPoints    = 5000
	maxCanvas    = 1 << 20
	sniffWindow  = 4096
	minCanvasTop = 40
	maxCanvasTop = 2000
)

func checkImage(c *checker, p string, raw json.RawMessage, _ int) Block {
	b, ok := decode[Image](c, p, raw)
	if !ok {
		return nil
	}
	b.Src = "" // the app's: a tool never says where a picture loads from
	c.apart += len(b.Data)
	b.Alt = c.text(p+".alt", b.Alt, MaxText, false)
	b.Caption = c.text(p+".caption", b.Caption, MaxText, false)
	if b.Alt == "" {
		c.problem(p+".alt", "no words for the picture; drawn without them")
	}
	if why := c.imageBytes(b); why != "" {
		c.problem(p, "%s; its alt drawn as a notice", why)
		n := appNotice(CodeImage, "image")
		n.Text = b.Alt
		return n
	}
	b.Clickable = c.optID(p+".clickable", b.Clickable)
	b.Hotspots = cut(c, p+".hotspots", b.Hotspots, maxHotspots)
	kept := 0
	b.Hotspots = keep(b.Hotspots, func(i int, h *Hotspot) bool {
		if !c.hotspot(at(p+".hotspots", i), h, b.Width, b.Height) {
			return false
		}
		h.Spot = nil // the app's alone
		if i != kept {
			h.Spot = &i
		}
		kept++
		return true
	})
	b.sum = sumOf(b.Data)
	return &b
}

// imageBytes checks an image's size and bytes; a reason when it fails.
func (c *checker) imageBytes(b Image) string {
	if b.Width < 1 || b.Width > maxSide || b.Height < 1 || b.Height > maxSide {
		return "its size is outside 1 to 4096 pixels"
	}
	data, err := base64.StdEncoding.DecodeString(b.Data)
	switch {
	case err != nil:
		return "its data is not base64"
	case len(data) > MaxImageBytes:
		return "past the 4 MiB of an image"
	case c.images+len(data) > MaxImagesBytes:
		return "past the 16 MiB of a view's images"
	case sniff(data) != b.Mime:
		return "its bytes are not " + b.Mime
	case b.Mime == "image/svg+xml" && extensions.CheckSVG(data) != "":
		return "its SVG holds more than shapes, paint and text"
	}
	c.images += len(data)
	return ""
}

// sniff names a picture's type by its bytes, "" for none the app draws.
func sniff(b []byte) string {
	switch {
	case bytes.HasPrefix(b, []byte("\x89PNG\r\n\x1a\n")):
		return "image/png"
	case bytes.HasPrefix(b, []byte{0xff, 0xd8, 0xff}):
		return "image/jpeg"
	case len(b) >= 12 && bytes.Equal(b[:4], []byte("RIFF")) && bytes.Equal(b[8:12], []byte("WEBP")):
		return "image/webp"
	case isSVG(b):
		return "image/svg+xml"
	}
	return ""
}

// isSVG reports XML whose start holds an svg element.
func isSVG(b []byte) bool {
	b = bytes.TrimLeft(bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")), " \t\r\n")
	if !bytes.HasPrefix(b, []byte("<")) {
		return false
	}
	return bytes.Contains(b[:min(len(b), sniffWindow)], []byte("<svg"))
}

// hotspot checks a hotspot's shape inside the picture; false leaves it out.
func (c *checker) hotspot(p string, h *Hotspot, w, ht int) bool {
	h.Label = c.text(p+".label", h.Label, MaxText, false)
	if h.Label == "" {
		c.problem(p+".label", "no label; drawn without it")
	}
	h.Action = c.optID(p+".action", h.Action)
	h.Ref = c.optRef(p+".ref", h.Ref)
	n := len(h.Coords)
	switch {
	case h.Shape == "rect" && n == 4 && h.Coords[0] < h.Coords[2] && h.Coords[1] < h.Coords[3]:
	case h.Shape == "poly" && n >= 6 && n <= 64 && n%2 == 0:
	default:
		c.problem(p, "not a rect of 4 coordinates or a poly of 3 to 32 points; left out")
		return false
	}
	for i := 0; i < n; i += 2 {
		if h.Coords[i] < 0 || h.Coords[i] > float64(w) || h.Coords[i+1] < 0 || h.Coords[i+1] > float64(ht) {
			c.problem(at(p+".coords", i), "outside the picture; left out")
			return false
		}
	}
	return true
}

func checkChart(c *checker, p string, raw json.RawMessage, _ int) Block {
	b, ok := decode[Chart](c, p, raw)
	if !ok {
		return nil
	}
	if !slices.Contains([]string{kindBar, "line", "scatter", "heatmap"}, b.Kind) {
		c.problem(p+".kind", "no chart kind %q; left out", b.Kind)
		return nil
	}
	b.Title = c.text(p+".title", b.Title, MaxText, false)
	xType := c.axis(p+".x", b.X, b.Kind)
	c.axis(p+".y", b.Y, b.Kind)
	if b.Stacked && b.Kind != kindBar {
		c.problem(p+".stacked", "only a bar chart stacks; dropped")
		b.Stacked = false
	}
	b.Series = cut(c, p+".series", b.Series, maxSeries)
	budget := maxPoints
	b.Series = keep(b.Series, func(i int, s *Series) bool {
		return c.series(at(p+".series", i), s, xType, &budget)
	})
	if len(b.Series) == 0 {
		c.problem(p+".series", "nothing left; left out")
		return nil
	}
	return &b
}

// axis checks an axis and gives its type, the kind's default when unset.
func (c *checker) axis(p string, a *Axis, kind string) string {
	t := kindNumber
	if kind == kindBar {
		t = "category"
	}
	if a == nil {
		return t
	}
	a.Label = c.text(p+".label", a.Label, MaxText, false)
	a.Type = c.enum(p+".type", a.Type, kindNumber, "time", "category")
	if a.Type != "" {
		t = a.Type
	}
	return t
}

// series checks a series' points against the x axis' type, within the
// chart's budget of points.
func (c *checker) series(p string, s *Series, xType string, budget *int) bool {
	s.Name = c.text(p+".name", s.Name, 60, false)
	if !c.need(p+".name", s.Name) {
		return false
	}
	if len(s.Points) > *budget {
		c.problem(p+".points", "past the %d points of a chart; the rest left out", maxPoints)
		s.Points = s.Points[:*budget]
	}
	*budget -= len(s.Points)
	s.Points = keep(s.Points, func(i int, pt *Point) bool {
		pp := at(p+".points", i)
		pt.Action = c.optID(pp+".action", pt.Action)
		pt.Ref = c.optRef(pp+".ref", pt.Ref)
		if pt.Y == nil {
			c.problem(pp+".y", "missing; the point left out")
			return false
		}
		return c.pointX(pp+".x", pt, xType)
	})
	return true
}

// pointX checks a point's x: a category is a text, else a number.
func (c *checker) pointX(p string, pt *Point, xType string) bool {
	if xType == "category" {
		var s string
		if json.Unmarshal(pt.X, &s) == nil {
			pt.X, _ = json.Marshal(c.text(p, s, MaxText, false))
			return true
		}
	} else {
		var n float64
		if string(pt.X) != jsonNull && json.Unmarshal(pt.X, &n) == nil {
			return true
		}
	}
	c.problem(p, "not a value of a %s axis; the point left out", xType)
	return false
}

// htmlText is the length of a canvas's inline html as sent, its escapes
// counted (a tool may write < as \u003c): what the view does not count.
func htmlText(raw json.RawMessage) int {
	var w struct {
		HTML json.RawMessage `json:"html"`
	}
	_ = json.Unmarshal(raw, &w) // it was read already
	return len(w.HTML)
}

func checkCanvas(c *checker, p string, raw json.RawMessage, _ int) Block {
	b, ok := decode[Canvas](c, p, raw)
	if !ok {
		return nil
	}
	b.Src = "" // the app's: a tool never says where a frame loads from
	c.apart += htmlText(raw)
	if b.Height != 0 {
		b.Height = clamp(c, p+".height", b.Height, minCanvasTop, maxCanvasTop)
	}
	switch {
	case (b.Component == "") == (b.HTML == ""):
		c.problem(p, "needs a component or html, one of them; left out")
	case b.Component != "" && !slices.Contains(c.env.Components, b.Component):
		c.problem(p+".component", "no component %q in the manifest; left out", b.Component)
	case b.HTML != "" && !c.env.InlineHTML:
		c.problem(p+".html", "inline html only for a tool added by address; left out")
	case len(b.HTML) > maxCanvas:
		c.problem(p+".html", "past the 1 MiB of inline html; left out")
	default:
		return &b
	}
	return nil
}
