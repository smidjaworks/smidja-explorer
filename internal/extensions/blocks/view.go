package blocks

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"reflib/internal/extensions"
)

// The limits of a view (components §11, §13).
const (
	MaxViewBytes   = 256 << 10 // a view's JSON, images and inline html apart
	MaxBlocks      = 200       // blocks in a view, nested counted
	MaxText        = 500       // a text unless its field says more
	MaxLongText    = 20000     // a text block's, a snippet's
	MaxState       = 8 << 10   // the view's state
	MinRefresh     = 5         // seconds
	MaxTags        = 50        // the tags of a tag field
	MaxNotices     = 3         // the rest drawn as one, "and N more"
	MaxImageBytes  = 4 << 20   // an image, decoded
	MaxImagesBytes = 16 << 20  // a view's images, decoded
	// MaxWireBytes is the most any view may be, whole: its JSON, its images
	// in base64 and its inline html.
	MaxWireBytes = MaxViewBytes + MaxImagesBytes/3*4 + 4<<10
)

// The codes of the app's own notices; the interface has the words.
const (
	CodeNewer = "newer" // a block type this app does not know
	CodePlace = "place" // a block this place does not draw
	CodeImage = "image" // an image left out; Text is its alt
)

// Names more than one block, field, column or axis shares.
const (
	kindText     = "text"
	kindNumber   = "number"
	kindStatus   = "status"
	kindNotice   = "notice"
	kindSection  = "section"
	kindBar      = "bar"
	kindTextarea = "textarea"
	toneInfo     = "info"
	jsonNull     = "null"
)

// The place kinds.
const (
	PlaceViewer   = "viewer"
	PlaceTab      = "tab"
	PlaceDialog   = extensions.PlaceDialog
	PlaceSettings = "settings"
)

// ErrRefused is a view the app does not draw at all (the frame's Failed).
var ErrRefused = errors.New("the view is refused")

// Env is what a view is checked against, handed in by the caller. A nil
// func answers no: no ref shown, no tag known.
type Env struct {
	// Place is the place kind the view is for (Place*).
	Place string
	// Library answers which refs the library has and shows the owner.
	Library func(refs []int64) map[int64]bool
	// Scope answers which refs lie inside the extension's folders.
	Scope func(refs []int64) map[int64]bool
	// Tags answers which tag names the library's vocabulary has.
	Tags func(names []string) map[string]bool
	// Components are the manifest's canvas components.
	Components []string
	// InlineHTML: the tool was added by address, so a canvas may carry html.
	InlineHTML bool
}

// View is a view checked: what is left is drawn. KnownTags (the app's) are
// the names of its tags, cells and tag fields the library has, sorted.
type View struct {
	ID        string   `json:"id"`
	Title     string   `json:"title,omitempty"`
	State     string   `json:"state,omitempty"`
	Refresh   int      `json:"refresh,omitempty"`
	Blocks    []Block  `json:"blocks"`
	KnownTags []string `json:"knownTags,omitempty"`

	wire wireSize // of the view as the tool sent it, its patches among it
}

// wireView is a view as the tool sends it, its blocks unread.
type wireView struct {
	ID      string            `json:"id"`
	Title   string            `json:"title"`
	State   *string           `json:"state"`
	Refresh int               `json:"refresh"`
	Blocks  []json.RawMessage `json:"blocks"`
}

// Check reads a view and checks it against env. What fails is left out or
// mended and named in the problems, by path (blocks[3].items[2].label), for
// the extension's log; the caller logs them. An error (ErrRefused) is a view
// not drawn at all: not JSON, too big, without an id or blocks.
func Check(b []byte, env Env) (View, []extensions.Problem, error) {
	if len(b) > MaxWireBytes {
		return View{}, nil, fmt.Errorf("%w: %d bytes", ErrRefused, len(b))
	}
	w, err := readView(b)
	if err != nil {
		return View{}, nil, err
	}
	// The first pass gathers the refs and tag names, so the library is asked
	// once; the second checks with the answers.
	first := newChecker(env, nil)
	first.view(w)
	c := newChecker(env, first.resolve())
	v := c.view(w)
	v.wire = wireSize{all: len(b), apart: c.apart}
	if err := v.wire.fits(); err != nil {
		return View{}, nil, err
	}
	return v, c.problems, nil
}

// wireSize is how many bytes the tool sent of a view or a block: all of
// it, and what of it is counted apart (an image's data, a canvas's inline
// html), which have limits of their own.
type wireSize struct{ all, apart int }

// swapped is s with a part of it, was, replaced by now.
func (s wireSize) swapped(was, now wireSize) wireSize {
	return wireSize{all: s.all - was.all + now.all, apart: s.apart - was.apart + now.apart}
}

// fits refuses (ErrRefused) a view past what one may weigh.
func (s wireSize) fits() error {
	if s.all > MaxWireBytes {
		return fmt.Errorf("%w: %d bytes, at most %d", ErrRefused, s.all, MaxWireBytes)
	}
	if n := s.all - s.apart; n > MaxViewBytes {
		return fmt.Errorf("%w: %d bytes past its images and inline html, at most %d", ErrRefused, n, MaxViewBytes)
	}
	return nil
}

// readView reads the view's own fields; a fault in them refuses it.
func readView(b []byte) (wireView, error) {
	var w struct {
		wireView
		Blocks *[]json.RawMessage `json:"blocks"`
	}
	d := json.NewDecoder(bytes.NewReader(b))
	if err := d.Decode(&w); err != nil {
		return wireView{}, fmt.Errorf("%w: %w", ErrRefused, err)
	}
	if d.More() {
		return wireView{}, fmt.Errorf("%w: more after the view", ErrRefused)
	}
	if !isID(w.ID) {
		return wireView{}, fmt.Errorf("%w: id %q is not an id", ErrRefused, w.ID)
	}
	if w.State != nil && len(*w.State) > MaxState {
		return wireView{}, fmt.Errorf("%w: state of %d bytes, at most %d", ErrRefused, len(*w.State), MaxState)
	}
	if w.Blocks == nil {
		return wireView{}, fmt.Errorf("%w: no blocks", ErrRefused)
	}
	w.wireView.Blocks = *w.Blocks
	return w.wireView, nil
}

// view checks the view's fields and its blocks.
func (c *checker) view(w wireView) View {
	v := View{ID: w.ID, Title: c.text("title", w.Title, MaxText, false), Refresh: w.Refresh}
	if w.State != nil {
		v.State = *w.State
	}
	if v.Refresh != 0 && v.Refresh < MinRefresh {
		c.problem("refresh", "%d s is too often; raised to %d s", v.Refresh, MinRefresh)
		v.Refresh = MinRefresh
	}
	v.Blocks = c.capNotices(c.blocks("blocks", w.Blocks, 0))
	v.KnownTags = c.knownTags()
	return v
}

// knownTags are the names asked for that the library has, sorted.
func (c *checker) knownTags() []string {
	if c.answers == nil {
		return nil
	}
	var out []string
	for name, known := range c.answers.tags {
		if known {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}
