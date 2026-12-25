package extensions

import (
	"context"
	"encoding/json"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/extensions"
	"reflib/internal/extensions/call"

	c "reflib/internal/contracts"
)

// The handshake (smidja-extensions, core/protocol.md §4): on add, on Reach
// (Try again), when switched on, at the start and every ten minutes while
// an extension is on. The answer is compared with what the app holds:
// another id or app is refused; a new version of a tool added by address is
// kept, while a folder's or an archive's is its manifest file's, whatever
// the tool says, as its updates and the revocations go by it; a hook point,
// place or command gone is dropped at once (the served manifest is what the
// app uses); a permission asked beyond what the owner agreed to is not
// granted until Agree; a manifest file whose hash changed turns the
// extension off until the owner agrees again.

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
	if e, err = x.store.Extension(ctx, id); err != nil { // its version may have been swapped meanwhile
		return storeError(err)
	}
	client, err := x.client(id, address, e.CallKey)
	if err != nil {
		return err
	}
	start := x.now()
	hello, err := client.Handshake(ctx)
	x.logCall(x.handshakeCall(id, start, hello, err))
	if err != nil {
		x.handshakeFailed(ctx, id, err)
		return errUnreachable(err)
	}
	return x.compare(ctx, e, hello)
}

// handshakeCall is the call log's line of a handshake with id begun at
// start, which hello or err ended now.
func (x *Extensions) handshakeCall(id string, start time.Time, hello call.Hello, err error) Call {
	return Call{
		At: start, Extension: id, Hook: extensions.Handshake, Result: result(err),
		Ms: x.now().Sub(start).Milliseconds(), Got: int64(len(hello.Raw)),
	}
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
// (Agree), and the handshake is not made.
func (x *Extensions) checkFile(ctx context.Context, e c.Extension) error {
	raw, err := extensions.ReadManifest(folderFiles{ctx: ctx, files: x.b.Files, dir: e.Path})
	if ctx.Err() != nil {
		return ctx.Err() // given up: nothing is known of the file
	}
	if err != nil {
		x.with(e.ID, func(h *held) { h.reach, h.failure, h.code = api.ExtensionNotReachable, extensions.CodeFileMissing, "" })
		x.changed(nil)
		return apierr.ExtensionRefused(extensions.CodeFileMissing, e.Path, err.Error())
	}
	changed := sum(raw) != e.ManifestSHA256
	x.with(e.ID, func(h *held) { h.changed = changed })
	if !changed {
		return nil
	}
	if err := x.turnOff(ctx, e.ID); err != nil {
		return storeError(err)
	}
	x.changed(nil)
	return errChanged(e.ID)
}

// compare compares the manifest served with the one the app holds, and
// keeps what it may.
func (x *Extensions) compare(ctx context.Context, e c.Extension, hello call.Hello) error {
	kept, err := agreedManifest(e)
	if err != nil {
		return storeError(err)
	}
	served := hello.Manifest
	if e.Form != c.ExtensionAddress {
		served.Version = kept.Version
	}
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
		return apierr.ExtensionRefused(refusal.Code, refusal.Path, refusal.Detail)
	}
	x.with(e.ID, func(h *held) {
		h.served, h.servedRaw = &served, hello.Raw
		h.reach, h.failure, h.code, h.needs, h.asksMore = api.ExtensionReachable, "", "", nil, asksMore
	})
	if err := x.store.SetExtensionSeen(ctx, e.ID, x.now()); err != nil {
		return storeError(err)
	}
	err = x.keepServed(ctx, e, served, hello.Raw, len(asksMore) > 0)
	x.changed(nil)
	return err
}

// servedFindings sorts the served manifest's findings: for a tool added
// by address, the permissions asked beyond the agreed manifest, which wait
// for Agree; anything else refuses it (for a folder or an archive, asking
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

// keepServed keeps what a matching handshake changed: a version other than
// the row's; and for a tool added by address, the manifest as served, raw
// (a hook point gone stays gone), unless it asks for more than the owner
// agreed to, which waits for Agree. Only those columns are written, so a switch or a scope
// changed meanwhile stays; a manifest the same as JSON is not changed.
func (x *Extensions) keepServed(ctx context.Context, e c.Extension, served extensions.Manifest, raw []byte, asksMore bool) error {
	var manifest json.RawMessage
	if e.Form == c.ExtensionAddress && !asksMore && !extensions.SameJSON(raw, e.Manifest) {
		manifest = json.RawMessage(raw)
	}
	if served.Version == e.Version && manifest == nil {
		return nil
	}
	return storeError(x.store.SetExtensionServed(ctx, e.ID, served.Version, manifest, english(served.Name)))
}

// english is a text's English words.
func english(l extensions.Localised) string { return l.Text[extensions.English] }
