package extensions

import (
	"encoding/json"
	"strings"

	"reflib/internal/api"
	"reflib/internal/extensions"
	"reflib/internal/extensions/blocks"
	"reflib/internal/extensions/canvas"
)

// An image block's bytes (step 5.1; design §10.1, ADR 0019): the view a
// dialog or a place keeps holds them, the view handed to the UI names
// /ext/<id>/image/<token> instead, and the route answers from the view
// kept. The token is the dialog's or the place's ID and the picture's sum
// (blocks.Image.Sum), so an address is good only while that view is kept
// and holds that picture: gone with the view. Nothing is fetched from
// anywhere: the bytes are the ones the tool sent, sniffed by the check.

// imagePart is the part of a picture's address between the extension's ID
// and the token.
const imagePart = "/image/"

// pictureSrc is where the app serves the pictures of d's view from, by
// their sums.
func pictureSrc(d *dialog) func(sum string) string {
	return func(sum string) string { return api.RouteExtension + d.ext + imagePart + d.id + "." + sum }
}

// served is d's view v as the UI takes it, as JSON: its images by their
// addresses, without their bytes. whole is v as JSON, used as it is when
// the view holds no image.
func served(d *dialog, v blocks.View, whole []byte) ([]byte, error) {
	out := blocks.Served(v, pictureSrc(d))
	if len(v.Blocks) == 0 || len(out.Blocks) > 0 && &out.Blocks[0] == &v.Blocks[0] {
		return whole, nil
	}
	return json.Marshal(out)
}

// Picture answers /ext/<id>/image/<token>: a picture of a view the app
// keeps for the extension, as the check sniffed it; ifNoneMatch is the
// request's header of that name. An SVG is drawn in an <img>, where it
// runs nothing and loads nothing; the answer is sandboxed all the same, so
// one opened as a page could do no more.
func (x *Extensions) Picture(path, ifNoneMatch string) Answer {
	mime, sum, data, ok := x.pictureOf(path)
	if !ok {
		return Answer{Status: statusNotFound}
	}
	// Asked again each time it is drawn, so it is gone when its view is;
	// while the view is kept, the same bytes are not sent twice.
	ans := Answer{Status: statusOK, Body: data, Headers: []canvas.Header{
		{Name: "Content-Type", Value: mime},
		{Name: "X-Content-Type-Options", Value: "nosniff"},
		{Name: "Content-Security-Policy", Value: "sandbox; default-src 'none'; style-src 'unsafe-inline'"},
		{Name: "Cache-Control", Value: "no-cache"},
		{Name: "ETag", Value: `"` + sum + `"`},
	}}
	if ifNoneMatch == `"`+sum+`"` {
		ans.Status, ans.Body = statusNotModified, nil
	}
	return ans
}

// pictureOf finds the picture a path names: /ext/<id>/image/<shown>.<sum>,
// of a view kept for that extension.
func (x *Extensions) pictureOf(path string) (mime, sum string, data []byte, ok bool) {
	rest, isExt := strings.CutPrefix(path, api.RouteExtension)
	id, token, isImage := strings.Cut(rest, imagePart)
	shown, sum, isToken := strings.Cut(token, ".")
	if !isExt || !isImage || !isToken {
		return "", "", nil, false
	}
	d, kept := x.dialogs.get(shown)
	if !kept || d.ext != id {
		return "", "", nil, false
	}
	mime, data, ok = blocks.Picture(d.current(), sum)
	return mime, sum, data, ok
}

// pointIn is the point a press gave, for the action request: only of a
// press whose action is the clickable of an image among bs (also inside a
// section or a card), and inside that picture; nil otherwise, so a tool is
// never sent a point the view did not ask for.
func pointIn(bs []blocks.Block, req api.ExtensionAct) *extensions.Point {
	if req.Point == nil {
		return nil
	}
	for _, b := range bs {
		var found *extensions.Point
		switch b := b.(type) {
		case *blocks.Image:
			found = pointOn(b, req)
		case *blocks.Section:
			found = pointIn(b.Blocks, req)
		case *blocks.Card:
			found = pointIn(b.Blocks, req)
		}
		if found != nil {
			return found
		}
	}
	return nil
}

// pointOn is the press's point when img is clickable with its action and
// the point lies inside it.
func pointOn(img *blocks.Image, req api.ExtensionAct) *extensions.Point {
	x, y := req.Point.X, req.Point.Y
	inside := x >= 0 && y >= 0 && x <= float64(img.Width) && y <= float64(img.Height)
	if img.Clickable == "" || img.Clickable != req.Action || !inside {
		return nil
	}
	return &extensions.Point{X: x, Y: y}
}
