package extensions

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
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

// placeEnv is what a view of d's place is checked against, viewEnv with
// what a canvas needs: the components of the manifest the app goes by, for
// an extension with a folder to serve them from, and inline html only for
// a tool added by address. The manifest is given too, for placeCanvases.
func (x *Extensions) placeEnv(ctx context.Context, d *dialog, scope []c.DirID) (blocks.Env, extensions.Manifest) {
	env := x.viewEnv(ctx, d.in, scope)
	e, err := x.store.Extension(ctx, d.ext)
	if err != nil {
		return env, extensions.Manifest{}
	}
	m := x.manifestOf(e)
	if e.Path != "" {
		env.Components = conv.Map(m.Components, func(k extensions.Component) string { return k.ID })
	}
	env.InlineHTML = e.Form == c.ExtensionAddress
	return env, m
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
	d.view, d.inline = v, inline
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

// ServeCanvas answers the route of the extensions' components
// (canvas.Served): a component's entry or one of its files, or an inline
// document. Every answer carries the policy; what is not served is not
// found, with no word of why.
func (x *Extensions) ServeCanvas(w http.ResponseWriter, r *http.Request) {
	t, ok := canvas.Parse(r.URL.Path)
	folder := ""
	if ok {
		folder = t.Folder()
	}
	for _, h := range canvas.Headers(originOf(r), folder) {
		w.Header().Set(h.Name, h.Value)
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	body, kind, err := x.canvasBody(r, t, ok)
	if err != nil {
		if !errors.Is(err, errNotServed) {
			logger.Warn("an extension's component is not served", "extension", t.Extension, "component", t.Component, "err", err)
		}
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", kind)
	if r.Method == http.MethodGet {
		_, _ = w.Write(body)
	}
}

// originOf is the scheme and host a request came to, for the policy's
// "self" written out; "" when the request names no host.
func originOf(r *http.Request) string {
	if r.Host == "" {
		return ""
	}
	if r.TLS != nil || r.URL.Scheme == "https" {
		return "https://" + r.Host
	}
	return "http://" + r.Host
}

// canvasBody is what a target is answered with and its type: an inline
// document, a component's entry (each with the tokens and the app's lines
// first) or one of its files. errNotServed unless the extension may be
// called and a view kept now shows that canvas.
func (x *Extensions) canvasBody(r *http.Request, t canvas.Target, ok bool) ([]byte, string, error) {
	if !ok {
		return nil, "", errNotServed
	}
	e, err := x.callable(r.Context(), t.Extension)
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
	return x.componentFile(r, e, t)
}

// componentFile reads a file of a component from the extension's folder:
// its entry, or a file beside the entry or below, of a type the route
// serves and at most canvas.MaxFile.
func (x *Extensions) componentFile(r *http.Request, e c.Extension, t canvas.Target) ([]byte, string, error) {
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
	ff := folderFiles{ctx: r.Context(), files: x.b.Files, dir: e.Path}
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
