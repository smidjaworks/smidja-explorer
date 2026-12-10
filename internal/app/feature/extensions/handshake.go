package extensions

import (
	"bytes"
	"context"
	"encoding/json"
	"reflect"

	"reflib/internal/api"
	"reflib/internal/extensions"
	"reflib/internal/extensions/call"

	c "reflib/internal/contracts"
)

// The handshake (smidja-extensions, core/protocol.md §4): on add, on Reach
// (Try again), when switched on, at the start and every ten minutes while
// an extension is on. The answer is compared with what the app holds:
// another id or app is refused; a new version is kept; a hook point, place
// or command gone is dropped at once (the served manifest is what the app
// uses); a permission asked beyond what the owner agreed to is not granted
// until Grant; a manifest file whose hash changed turns the extension off
// until the owner agrees again.

// lookAll makes the handshake of every extension that is on, while the
// switch for all is: the job's run.
func (x *Extensions) lookAll(ctx context.Context) {
	all, err := x.AllOn(ctx)
	if err != nil || !all {
		return
	}
	list, err := x.store.Extensions(ctx)
	if err != nil {
		logger.Error("list the extensions", "err", err)
		return
	}
	for _, e := range list {
		if ctx.Err() != nil {
			return
		}
		if e.On && (e.Address != "" || x.toolRunning(e.ID)) { // a tool the app starts is not started for it
			if err := x.handshake(ctx, e.ID); err != nil {
				logger.Debug("an extension's handshake", "extension", e.ID, "err", err)
			}
		}
	}
}

// handshake makes the handshake of id now and compares its answer; the
// error is why it did not match.
func (x *Extensions) handshake(ctx context.Context, id string) error {
	e, err := x.store.Extension(ctx, id)
	if err != nil {
		return storeError(err)
	}
	if e.Form != c.ExtensionAddress {
		if err := x.checkFile(ctx, e); err != nil {
			return err
		}
	}
	address, err := x.address(ctx, e)
	if err != nil {
		return err
	}
	client, err := x.client(id, address, e.CallKey)
	if err != nil {
		return err
	}
	start := x.now()
	hello, err := client.Handshake(ctx)
	x.logCall(Call{
		At: start, Extension: id, Hook: call.Handshake, Result: result(err),
		Ms: x.now().Sub(start).Milliseconds(), Got: int64(len(hello.Raw)),
	})
	if err != nil {
		x.handshakeFailed(ctx, id, err)
		return errUnreachable(err)
	}
	return x.compare(ctx, e, hello)
}

// handshakeFailed notes a handshake that failed: another app's manifest,
// versions not shared, a tool that cannot work, or a failure as any
// call's.
func (x *Extensions) handshakeFailed(ctx context.Context, id string, err error) {
	f := call.AsFailure(err)
	reach := ""
	switch {
	case f == nil:
	case f.Kind == call.KindOtherApp:
		reach = api.ExtensionOtherExtension
	case f.Kind == call.KindNeedsNewerApp:
		reach = api.ExtensionNeedsNewerApp
	case f.Kind == call.KindTooOld:
		reach = api.ExtensionTooOld
	case f.Kind == call.KindError && f.Code == extensions.CodeUnavailable:
		reach = api.ExtensionUnavailable
	}
	if reach == "" {
		x.answered(ctx, id, err)
		return
	}
	x.with(id, func(h *held) {
		h.reach, h.failure, h.code, h.needs = reach, string(f.Kind), string(f.Code), f.Needs
	})
	x.changed(nil)
}

// checkFile reads the manifest file of a folder or an archive again: one
// whose hash changed turns the extension off until the owner agrees again
// (Grant), and the handshake is not made.
func (x *Extensions) checkFile(ctx context.Context, e c.Extension) error {
	raw, err := manifestOf(folderFiles{ctx: ctx, files: x.b.Files, dir: e.Path})
	if err != nil {
		x.with(e.ID, func(h *held) { h.reach, h.failure, h.code = api.ExtensionNotReachable, extensions.CodeFileMissing, "" })
		x.changed(nil)
		return errRefused(extensions.CodeFileMissing, e.Path, err.Error())
	}
	changed := sum(raw) != e.ManifestSHA256
	x.with(e.ID, func(h *held) { h.changed = changed })
	if !changed {
		return nil
	}
	if e.On {
		if err := x.store.SetExtensionOn(ctx, e.ID, false); err != nil {
			return storeError(err)
		}
	}
	x.stopTool(e.ID)
	x.changed(nil)
	return errChanged(e.ID)
}

// compare compares the manifest served with the one the app holds, and
// keeps what it may.
func (x *Extensions) compare(ctx context.Context, e c.Extension, hello call.Hello) error {
	var kept extensions.Manifest
	if err := json.Unmarshal(e.Manifest, &kept); err != nil {
		return storeError(err)
	}
	served := hello.Manifest
	asksMore, refusal := servedFindings(e.Form, extensions.CheckServed(kept, served))
	if refusal != nil {
		reach := api.ExtensionFailing
		if refusal.Code == extensions.CodeServedDiffers {
			reach = api.ExtensionOtherExtension
		}
		x.with(e.ID, func(h *held) {
			h.served, h.servedRaw, h.reach, h.failure, h.code = nil, nil, reach, string(call.KindInvalid), refusal.Code
		})
		x.changed(nil)
		return errRefused(refusal.Code, refusal.Path, refusal.Detail)
	}
	x.with(e.ID, func(h *held) {
		h.served, h.servedRaw = &served, hello.Raw
		h.reach, h.failure, h.code, h.needs, h.asksMore = api.ExtensionReachable, "", "", nil, asksMore
	})
	if err := x.store.SetExtensionSeen(ctx, e.ID, x.now()); err != nil {
		return storeError(err)
	}
	err := x.keepServed(ctx, e, hello, len(asksMore) > 0)
	x.changed(nil)
	return err
}

// servedFindings sorts the served manifest's findings: for a tool added
// by address, the permissions asked beyond the agreed manifest, which wait
// for Grant; anything else refuses it (for a folder or an archive, asking
// beyond the file too).
func servedFindings(form c.ExtensionForm, findings []extensions.Finding) (asksMore []string, refusal *extensions.Finding) {
	for _, f := range findings {
		if f.Code == extensions.CodeServedAsksMore && form == c.ExtensionAddress {
			asksMore = append(asksMore, f.Detail)
			continue
		}
		if refusal == nil || f.Code == extensions.CodeServedDiffers {
			refusal = &f
		}
	}
	return asksMore, refusal
}

// keepServed keeps what a matching handshake changed: a new version; and
// for a tool added by address, the manifest as served (a hook point gone
// stays gone), unless it asks for more than the owner agreed to, which
// waits for Grant. Only those columns are written, so a switch or a scope
// changed meanwhile stays; a manifest the same as JSON is not changed.
func (x *Extensions) keepServed(ctx context.Context, e c.Extension, hello call.Hello, asksMore bool) error {
	var manifest json.RawMessage
	if e.Form == c.ExtensionAddress && !asksMore && !sameJSON(hello.Raw, e.Manifest) {
		manifest = json.RawMessage(hello.Raw)
	}
	if hello.Manifest.Version == e.Version && manifest == nil {
		return nil
	}
	return storeError(x.store.SetExtensionServed(ctx, e.ID, hello.Manifest.Version, manifest, english(hello.Manifest.Name)))
}

// sameJSON says whether a and b are the same JSON, whatever their spacing
// and the order of their keys.
func sameJSON(a, b []byte) bool {
	if bytes.Equal(a, b) {
		return true
	}
	var va, vb any
	if json.Unmarshal(a, &va) != nil || json.Unmarshal(b, &vb) != nil {
		return false
	}
	return reflect.DeepEqual(va, vb)
}

// english is a text's English words.
func english(l extensions.Localised) string { return l.Text[extensions.English] }
