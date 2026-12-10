package extensions

import (
	"context"
	"encoding/json"
	"slices"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/extensions"
	"reflib/internal/extensions/blocks"
	"reflib/internal/extensions/call"

	c "reflib/internal/contracts"
)

// A place shown (step 4.7; core hooks §2, views §2; profile §4; boards 196
// to 198): a part of the viewer's panel, a tool tab or the extension's
// settings asks the tool for its view (view) while it is shown, with the
// last view's state, the place's width and theme, and for the viewer the
// file shown, given as the grant lets the app send it (the preview only
// for a place that wants it). A file the never-send rules hold back, or
// one outside the extension's folders, is not given: the tool is not
// called. What a call gave goes into Sent. The view is checked for its
// place and kept as a dialog's is (dialogs.go), one a place and a tab's
// aim, so its presses go through Act; a later ask for the same place drops
// one under way. An action's run, source.find, asks about the viewer's
// file as Find source online does, then the place is asked again.

// asking is an ask for a place's view under way.
type asking struct {
	cancel context.CancelFunc
}

// placeKey names a place shown: one view a place, and a tab's aim.
func placeKey(id, place, aim string) string { return "place:" + id + "/" + place + "\x00" + aim }

// placePermission is the permission a place of the kind in needs: a
// dialog is a command's (ui.command), any other ui.<kind>.
func placePermission(in string) string {
	if in == extensions.PlaceDialog {
		return extensions.PermCommand
	}
	return "ui." + in
}

// ask notes an ask for key's view, ending one under way: its context, the
// ask, and done, which lets it go.
func (ds *dialogs) ask(ctx context.Context, key string) (context.Context, *asking, func()) {
	ctx, cancel := context.WithCancel(ctx)
	a := &asking{cancel: cancel}
	ds.mu.Lock()
	defer ds.mu.Unlock()
	if ds.asked == nil {
		ds.asked = map[string]*asking{}
	}
	if prev := ds.asked[key]; prev != nil {
		prev.cancel()
	}
	ds.asked[key] = a
	return ctx, a, func() {
		cancel()
		ds.mu.Lock()
		defer ds.mu.Unlock()
		if ds.asked[key] == a {
			delete(ds.asked, key)
		}
	}
}

// keepAsked keeps d when a is still the newest ask of its place; false
// when a later one took its place.
func (ds *dialogs) keepAsked(d *dialog, a *asking) bool {
	ds.mu.Lock()
	newest := ds.asked[d.key] == a
	ds.mu.Unlock()
	if newest {
		ds.keep(d)
	}
	return newest
}

// stateOf is the state of the view kept for the place key, "" for none.
func (ds *dialogs) stateOf(key string) string {
	ds.mu.Lock()
	i := slices.IndexFunc(ds.open, func(d *dialog) bool { return d.key == key })
	var d *dialog
	if i >= 0 {
		d = ds.open[i]
	}
	ds.mu.Unlock()
	if d == nil {
		return ""
	}
	return d.current().State
}

// ShowPlace asks the tool for a place's view and keeps it for the place's
// presses.
func (x *Extensions) ShowPlace(ctx context.Context, ask api.ExtensionShowPlace) (api.ExtensionShown, error) {
	var out api.ExtensionShown
	e, p, err := x.placeOf(ctx, ask.Extension, ask.Place)
	if err != nil {
		return out, err
	}
	d := &dialog{
		id: call.NewID(), key: placeKey(e.ID, p.ID, ask.Aim), ext: e.ID, in: p.In, place: p, aim: ask.Aim,
		file: c.FileID(ask.File), width: max(ask.Width, 0), theme: themeOf(ask.Theme), scope: ScopeOf(e.Scope).Folders,
	}
	actx, a, done := x.dialogs.ask(ctx, d.key)
	defer done()
	raw, err := x.callView(actx, d, e, whyOf(ask.Why), x.dialogs.stateOf(d.key), &out)
	if err != nil || raw == nil {
		return out, shownFailed(&out, err)
	}
	d.ctx, d.cancel = context.WithCancel(context.Background())
	b, err := x.checkedView(actx, d, raw)
	if err != nil {
		logger.Warn("an extension's view is not drawn", "extension", e.ID, "place", p.ID, "err", err)
		d.cancel()
		out.Misfit = true
		return out, nil
	}
	if !x.dialogs.keepAsked(d, a) {
		d.cancel()
		out.Failure = string(call.KindCancelled)
		return out, nil
	}
	out.Shown, out.View = d.id, b
	return out, nil
}

// placeOf is the extension id and its place of that id, when it may be
// shown: callable, the place among those its manifest serves now, view
// served, ui.<kind> granted.
func (x *Extensions) placeOf(ctx context.Context, id, place string) (c.Extension, extensions.Place, error) {
	e, err := x.callable(ctx, id)
	if err != nil {
		return c.Extension{}, extensions.Place{}, err
	}
	m := x.manifestOf(e)
	i := slices.IndexFunc(m.Places, func(p extensions.Place) bool { return p.ID == place })
	if i < 0 || !slices.Contains(m.Hooks, extensions.HookView) {
		return c.Extension{}, extensions.Place{}, errNoPlace(id, place)
	}
	p := m.Places[i]
	if need := placePermission(p.In); !extensions.Allowed(grantOf(e.Granted), need) {
		return c.Extension{}, extensions.Place{}, errDenied(id, need)
	}
	return e, p, nil
}

// callView asks the tool for d's view, why and with the last view's
// state: the view as the tool sent it, or nil when the viewer's file is
// not given (out says why). What the call gave goes into Sent.
func (x *Extensions) callView(ctx context.Context, d *dialog, e c.Extension, why, state string, out *api.ExtensionShown) (json.RawMessage, error) {
	req := extensions.ViewRequest{Place: d.place.ID, Aim: d.aim, State: state, Width: d.width, Theme: d.theme, Why: why}
	var given []extensions.GivenFile
	if d.in == blocks.PlaceViewer {
		var err error
		if given, err = x.giveShown(ctx, d, e); err != nil {
			return nil, err
		}
		if len(given) == 0 || given[0].Held {
			out.Outside, out.Held = len(given) == 0, len(given) > 0
			return nil, nil
		}
		req.File = &given[0]
	}
	in := call.Call[extensions.ViewRequest]{Hook: extensions.HookView, Data: req}
	raw, err := Do[extensions.ViewRequest, json.RawMessage](ctx, x, e.ID, in, len(given))
	if sent(err) {
		x.recordGiven(ctx, e.ID, given)
	}
	return raw, err
}

// giveShown is the viewer's file as the grant lets the app give it, the
// preview only to a place that wants it; none when it lies outside the
// extension's folders. The file is then the place's: an action names it,
// a reply may write to it.
func (x *Extensions) giveShown(ctx context.Context, d *dialog, e c.Extension) ([]extensions.GivenFile, error) {
	if x.Give == nil || d.file == 0 {
		return nil, nil
	}
	grant := grantOf(e.Granted)
	if !d.place.WantsPreview {
		grant = slices.DeleteFunc(slices.Clone(grant), func(p string) bool { return p == extensions.PermPreview })
	}
	given, err := x.Give(ctx, d.scope, grant, []c.FileID{d.file})
	if err != nil || len(given) == 0 {
		return nil, err
	}
	if k := d.place.Kinds; len(k) > 0 && !slices.Contains(k, given[0].Kind) {
		return nil, errNoPlace(e.ID, d.place.ID)
	}
	d.refs, d.files = []int64{int64(d.file)}, []c.FileID{d.file}
	return given[:1], nil
}

// runFromPlace makes an action's run: source.find on the viewer's file,
// as Find source online asks (sources.claim needed), then the place asked
// again, its view in out.
func (x *Extensions) runFromPlace(ctx context.Context, d *dialog, e c.Extension, m extensions.Manifest, run string, out *api.ExtensionActReply) error {
	if run != extensions.HookSourceFind || d.in != blocks.PlaceViewer || !slices.Contains(m.Hooks, extensions.HookSourceFind) {
		logger.Info("an action's run is not taken", "extension", d.ext, "place", d.in, "run", run)
		return nil
	}
	r := &commandRun{
		ext: e, m: m, grant: grantOf(e.Granted), scope: d.scope, ctx: d.ctx, hook: extensions.HookSourceFind,
		find: &finding{reason: reasonAsked},
	}
	if !extensions.Allowed(r.grant, extensions.PermClaim) {
		return errDenied(e.ID, extensions.PermClaim)
	}
	err := x.findOne(r, []c.FileID{d.file})
	x.readAgain(r)
	if err != nil {
		return actFailed(out, err)
	}
	out.Written.Claims += r.find.found
	var shown api.ExtensionShown
	raw, err := x.callView(d.ctx, d, e, extensions.WhyRefresh, d.current().State, &shown)
	if err != nil || raw == nil {
		return actFailed(out, err)
	}
	if out.View, err = x.checkedView(ctx, d, raw); err != nil {
		logger.Warn("an extension's view is not drawn", "extension", d.ext, "place", d.place.ID, "err", err)
		out.Misfit, out.View = api.MisfitView, nil
	}
	return nil
}

// shownFailed puts a call's failure into out; a refusal before the call
// is the error.
func shownFailed(out *api.ExtensionShown, err error) error {
	if err == nil {
		return nil
	}
	var a api.ExtensionActReply
	if refusal := actFailed(&a, err); refusal != nil {
		return refusal
	}
	out.Failure, out.Code, out.Message = a.Failure, a.Code, a.Message
	return nil
}

// whyOf is a why the profile knows; shown for any other.
func whyOf(why string) string {
	switch why {
	case extensions.WhyRefresh, extensions.WhyAgain, extensions.WhyFile:
		return why
	}
	return extensions.WhyShown
}

// themeOf is light or dark; "" for any other.
func themeOf(theme string) string {
	if theme == extensions.ThemeLight || theme == extensions.ThemeDark {
		return theme
	}
	return ""
}

func errNoPlace(id, place string) error {
	return apierr.New(api.APINotFound, api.ReasonExtensionNoPlace, "The extension "+id+" has no place "+place,
		map[string]string{"id": id, "place": place})
}
