package extensions

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"path/filepath"
	"slices"

	"reflib/internal/conv"
	"reflib/internal/extensions"
	"reflib/internal/extensions/blocks"
	"reflib/internal/extensions/canvas"

	c "reflib/internal/contracts"
)

// An extension's own component, the canvas (stage 6, step 6.1;
// smidja-extensions' docs/core/canvas.md §1 and §2; board 199): a canvas
// block of a view the app keeps is served from the app's own route, into a
// closed frame, and from nowhere else. One of the manifest's components
// comes from the extension's folder (a folder's, or a package's version
// folder), the files beside its entry and below, each by its ending; an
// inline one, of a tool added by address, from the view itself, by a token
// made for it and gone with the view. A tool never says where a frame
// loads from: the check empties a block's src and placeCanvases writes it.
// Nothing is served unless a view kept now shows that canvas and the
// extension may be called; every answer, a refusal too, carries the
// policy of internal/extensions/canvas. The entry is handed with the
// design system's tokens and the app's lines first (canvas.Document).

// Tokens is the design system's token stylesheet, put first in every
// component's document. Set by the assembly; "" puts none.
type Tokens string

// defaultCanvasHeight is a canvas's height when neither its block nor its
// component says one (the design system's CanvasFrame).
const defaultCanvasHeight = 320

// placed is what a view of a place is checked and placed with: the env of
// its check, and the extension's row and manifest as they are now.
type placed struct {
	env blocks.Env
	e   c.Extension
	m   extensions.Manifest
}

// placeEnv is what a view of d's place is checked against, viewEnv with
// what a canvas needs: the components of the manifest the app goes by, for
// an extension with a folder to serve them from, and inline html only for
// a tool added by address. The row and the manifest are given too, for
// placeCanvases and componentsThere.
func (x *Extensions) placeEnv(ctx context.Context, d *dialog, scope []c.DirID) placed {
	p := placed{env: x.viewEnv(ctx, d.in, scope)}
	e, err := x.store.Extension(ctx, d.ext)
	if err != nil {
		return p
	}
	p.e, p.m = e, x.manifestOf(e)
	if e.Path != "" {
		p.env.Components = conv.Map(p.m.Components, func(k extensions.Component) string { return k.ID })
	}
	p.env.InlineHTML = e.Form == c.ExtensionAddress
	return p
}

// MissingComponent is a view not drawn because the entry of a component
// one of its canvases names cannot be read from the extension's folder
// (board 199, "The component cannot be served").
type MissingComponent struct{ Component, Entry string }

func (m *MissingComponent) Error() string {
	return "the component " + m.Component + " is missing: " + m.Entry
}

// componentsThere checks that the entry of every component the canvases
// among bs name can be read from the extension's folder; the first that
// cannot is a *MissingComponent, and the view is not drawn.
func (x *Extensions) componentsThere(ctx context.Context, p placed, bs []blocks.Block) error {
	seen := map[string]bool{}
	for _, b := range blocks.Canvases(bs) {
		if b.Component == "" || seen[b.Component] {
			continue
		}
		seen[b.Component] = true
		i := slices.IndexFunc(p.m.Components, func(k extensions.Component) bool { return k.ID == b.Component })
		if i < 0 {
			return &MissingComponent{Component: b.Component}
		}
		entry := p.m.Components[i].Entry
		name, ok := canvas.InFolder(entry, "")
		_, served := canvas.TypeOf(name)
		if !ok || !served {
			return &MissingComponent{Component: b.Component, Entry: entry}
		}
		ff := folderFiles{ctx: ctx, files: x.b.Files, dir: p.e.Path}
		if err := ff.read(name, func(in io.Reader) error { return nil }); err != nil {
			return &MissingComponent{Component: b.Component, Entry: entry}
		}
	}
	return nil
}

// placeCanvases says where each canvas among checked blocks is served
// from, and its height when the block gives none (the component's, else
// the default). An inline one's html is taken out of the block, so the
// window is never handed it, and given back by its token.
func placeCanvases(ext string, m extensions.Manifest, bs []blocks.Block) map[string]string {
	var inline map[string]string
	for _, b := range blocks.Canvases(bs) {
		if b.Height == 0 {
			b.Height = componentHeight(m, b.Component)
		}
		if b.Component != "" {
			b.Src = canvas.URL(ext, b.Component)
			continue
		}
		token := newToken()
		if inline == nil {
			inline = map[string]string{}
		}
		inline[token], b.HTML = b.HTML, ""
		b.Src = canvas.InlineURL(ext, token)
	}
	return inline
}

// componentHeight is the height the manifest gives the component id,
// within the block's limits; the default for none.
func componentHeight(m extensions.Manifest, id string) int {
	i := slices.IndexFunc(m.Components, func(k extensions.Component) bool { return k.ID == id })
	if id == "" || i < 0 || m.Components[i].Height <= 0 {
		return defaultCanvasHeight
	}
	return min(max(m.Components[i].Height, 40), 2000)
}

// newToken is an inline document's token: 32 hex digits no one guesses.
func newToken() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// showWhole makes v the dialog's view, a whole one: the inline documents
// of the view before are gone with it.
func (d *dialog) showWhole(v blocks.View, inline map[string]string) {
	d.mu.Lock()
	d.view, d.inline, d.grew = v, inline, false
	d.mu.Unlock()
}

// showPatched makes v the dialog's view after a patch: the inline
// documents of the blocks it brought are kept beside those the view had
// and still shows.
func (d *dialog) showPatched(v blocks.View, inline map[string]string) {
	shown := map[string]bool{}
	for _, b := range blocks.Canvases(v.Blocks) {
		shown[b.Src] = true
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	kept := map[string]string{}
	for _, docs := range []map[string]string{d.inline, inline} {
		for token, html := range docs {
			if shown[canvas.InlineURL(d.ext, token)] {
				kept[token] = html
			}
		}
	}
	d.view, d.inline = v, kept
}

// shows says whether the dialog's view now holds a canvas served at src;
// with it, an inline one's document.
func (d *dialog) shows(src, token string) (string, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !slices.ContainsFunc(blocks.Canvases(d.view.Blocks), func(b *blocks.Canvas) bool { return b.Src == src }) {
		return "", false
	}
	if token == "" {
		return "", true
	}
	html, ok := d.inline[token]
	return html, ok
}

// canvasShown says whether a view kept now of the extension ext shows a
// canvas served at src; with it, an inline one's document.
func (ds *dialogs) canvasShown(ext, src, token string) (string, bool) {
	ds.mu.Lock()
	open := slices.Clone(ds.open)
	ds.mu.Unlock()
	for _, d := range open {
		if d.ext != ext || d.closed() {
			continue
		}
		if html, ok := d.shows(src, token); ok {
			return html, true
		}
	}
	return "", false
}

// errNotServed is a path the route does not serve, whatever the reason:
// the answer never says which.
var errNotServed = errors.New("not served")

// Answer is what a route of the extensions' is answered with, as plain
// data: the feature makes no request and writes none (only
// internal/extensions/call speaks HTTP to an extension), so internal/app
// writes it. Status is the HTTP status.
type Answer struct {
	Status  int
	Headers []canvas.Header
	Body    []byte
}

// The statuses an Answer carries.
const (
	statusOK          = 200
	statusNotModified = 304
	statusNotFound    = 404
	statusNotAllowed  = 405
)

// Canvas answers the route of the extensions' components (canvas.Served)
// for a request of method to path, come to origin (its scheme and host,
// "" when it named no host): a component's entry or one of its files, or
// an inline document. Every answer carries the policy; what is not served
// is not found, with no word of why.
func (x *Extensions) Canvas(ctx context.Context, method, path, origin string) Answer {
	t, ok := canvas.Parse(path)
	folder := ""
	if ok {
		folder = t.Folder()
	}
	ans := Answer{Status: statusOK, Headers: canvas.Headers(origin, folder)}
	if method != "GET" && method != "HEAD" {
		ans.Status = statusNotAllowed
		return ans
	}
	body, kind, err := x.canvasBody(ctx, t, ok)
	if err != nil {
		if !errors.Is(err, errNotServed) {
			logger.Warn("an extension's component is not served", "extension", t.Extension, "component", t.Component, "err", err)
		}
		ans.Status = statusNotFound
		return ans
	}
	ans.Headers = append(ans.Headers, canvas.Header{Name: "Content-Type", Value: kind})
	if method == "GET" {
		ans.Body = body
	}
	return ans
}

// canvasBody is what a target is answered with and its type: an inline
// document, a component's entry (each with the tokens and the app's lines
// first) or one of its files. errNotServed unless the extension may be
// called and a view kept now shows that canvas.
func (x *Extensions) canvasBody(ctx context.Context, t canvas.Target, ok bool) ([]byte, string, error) {
	if !ok {
		return nil, "", errNotServed
	}
	e, err := x.callable(ctx, t.Extension)
	if err != nil {
		return nil, "", errNotServed
	}
	html, shown := x.dialogs.canvasShown(t.Extension, t.Folder(), t.Token)
	if !shown {
		return nil, "", errNotServed
	}
	if t.Token != "" {
		return canvas.Document([]byte(html), string(x.CanvasTokens)), canvas.TypeHTML, nil
	}
	return x.componentFile(ctx, e, t)
}

// componentFile reads a file of a component from the extension's folder:
// its entry, or a file beside the entry or below, of a type the route
// serves and at most canvas.MaxFile.
func (x *Extensions) componentFile(ctx context.Context, e c.Extension, t canvas.Target) ([]byte, string, error) {
	m := x.manifestOf(e)
	i := slices.IndexFunc(m.Components, func(k extensions.Component) bool { return k.ID == t.Component })
	if i < 0 || e.Path == "" {
		return nil, "", errNotServed
	}
	name, ok := canvas.InFolder(m.Components[i].Entry, t.File)
	kind, served := canvas.TypeOf(name)
	if !ok || !served || !filepath.IsLocal(filepath.FromSlash(name)) {
		return nil, "", errNotServed
	}
	var data []byte
	ff := folderFiles{ctx: ctx, files: x.b.Files, dir: e.Path}
	err := ff.read(name, func(in io.Reader) error {
		var err error
		data, err = io.ReadAll(io.LimitReader(in, canvas.MaxFile+1))
		return err
	})
	if err != nil {
		return nil, "", err
	}
	if len(data) > canvas.MaxFile {
		return nil, "", errTooLarge
	}
	if entry, _ := canvas.InFolder(m.Components[i].Entry, ""); name == entry {
		return canvas.Document(data, string(x.CanvasTokens)), canvas.TypeHTML, nil
	}
	return data, kind, nil
}
