package extensions

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/conv"
	"reflib/internal/extensions"
	"reflib/internal/extensions/market"
	"reflib/internal/extensions/pack"

	c "reflib/internal/contracts"
)

// A package's versions (smidja-extensions' distribution.md §3, §4; board
// 192): a package of an installed ID read as an update and held until the
// owner installs or forgets it; the key it was first installed with
// required of every update (trust on first use); the version before kept
// for Go back.

// waiting is a package read for an update, held for this run: its
// verdict without its files, which Update reads again from path, refused
// when its size or SHA-256 changed meanwhile.
type waiting struct {
	verdict pack.Verdict // Package nil: the files are not held
	path    string       // the file read
	file    string       // its name
	size    int64
	sha256  string
	opened  time.Time
	// vouched is the key a market source lists as the publisher's for this
	// version (ADR 0076, the marketplace's Q3): a package signed by it
	// updates one signed by another key of that publisher, and it is then
	// remembered; "" for a file.
	vouched string
	// level is the level its market source lists for it, "" for a file
	// (its signature's).
	level string
}

// waitingFor is the verdict v of the package at path as held, opened at.
func waitingFor(v pack.Verdict, path string, opened time.Time) *waiting {
	w := &waiting{path: path, file: filepath.Base(path), opened: opened}
	if v.Package != nil {
		w.size, w.sha256 = v.Package.Size, v.Package.SHA256
	}
	v.Package = nil
	w.verdict = v
	return w
}

// readWaiting reads the package of the update w of id again: one that
// changed since its review is refused, and the update forgotten.
func (x *Extensions) readWaiting(ctx context.Context, id string, w *waiting) (pack.Verdict, error) {
	v, err := x.readVerdict(ctx, w.path)
	if err != nil {
		return v, err
	}
	if v.Package == nil || v.Package.SHA256 != w.sha256 || v.Package.Size != w.size {
		x.with(id, func(h *held) {
			if h.waiting == w {
				h.waiting = nil
			}
		})
		x.changed(nil)
		return pack.Verdict{}, errChanged(id)
	}
	return v, nil
}

// readVerdict reads the package at path, the owner's file, and checks it;
// a package refused is the error.
func (x *Extensions) readVerdict(ctx context.Context, path string) (pack.Verdict, error) {
	data, err := readPackage(ctx, x.b.Files, path)
	if err != nil {
		return pack.Verdict{}, apierr.Disk(path, err)
	}
	v := pack.Read(data, pack.DefaultLimits)
	if !v.Accepted {
		return v, apierr.ExtensionRefused(string(v.Reason), "", errText(v.Err))
	}
	return v, nil
}

// unpackRead unpacks v's files beside the folder in use, active, and reads
// the folder unpacked; a failure removes it.
func (x *Extensions) unpackRead(ctx context.Context, path string, v pack.Verdict, active string) (read, string, error) {
	m := v.Manifest.Manifest
	dir, err := unpack(x.b.DataDir, m.ID, m.Version, active, v.Package.Files)
	if err != nil {
		return read{}, "", apierr.Disk(path, err)
	}
	r, err := readFolder(ctx, x.b.Files, dir)
	if err == nil && r.checked.Refused() {
		err = errFindings(r.checked.Findings)
	}
	if err != nil {
		removeQuietly(x.b.DataDir, dir)
		return read{}, "", err
	}
	return r, dir, nil
}

// ReviewFile checks the package at path against the extension installed
// with its ID: a new one is said (AddPackage adds it); otherwise its key
// must be the one remembered, and the package is held as the update
// waiting.
func (x *Extensions) ReviewFile(ctx context.Context, path string) (api.ExtensionReview, error) {
	return x.ReviewListed(ctx, path, "", "")
}

// ReviewListed is ReviewFile with the key a market source vouches for
// (waiting.vouched); "" for a file.
func (x *Extensions) ReviewListed(ctx context.Context, path, vouched, listed string) (api.ExtensionReview, error) {
	v, err := x.readVerdict(ctx, path)
	if err != nil {
		return api.ExtensionReview{}, err
	}
	w := waitingFor(v, path, x.now())
	w.vouched, w.level = vouched, listed
	if err := x.packageNotRevoked(ctx, v); err != nil {
		return api.ExtensionReview{}, err
	}
	e, err := x.store.Extension(ctx, v.Manifest.Manifest.ID)
	if err != nil {
		if errors.Is(err, c.ErrNoRow) {
			rev := reviewOf(nil, w)
			return rev, x.reviewLevel(ctx, &rev, verdictLevel(v, listed))
		}
		return api.ExtensionReview{}, storeError(err)
	}
	if err := updatable(e, v, vouched); err != nil {
		return api.ExtensionReview{}, err
	}
	x.with(e.ID, func(h *held) { h.waiting = w })
	x.changed(nil)
	rev := reviewOf(&e, w)
	return rev, x.reviewLevel(ctx, &rev, verdictLevel(v, listed))
}

// updatable refuses a package that may not update e: e not a package,
// another publisher's than the one e names, or signed by another key than
// the one remembered (or vouched, a new key of the same publisher a market
// source lists), or not signed when e was. An e that names no publisher
// takes one with the key it has, or its first; never by a vouched key,
// which is vouched for a publisher.
func updatable(e c.Extension, v pack.Verdict, vouched string) error {
	if e.Form != c.ExtensionArchive {
		return errNotPackage(e)
	}
	kept, err := agreedManifest(e)
	if err != nil {
		return err
	}
	was, now := publisherIDOf(kept), publisherIDOf(v.Manifest.Manifest)
	if was != "" && now != was {
		return apierr.ExtensionPublisher(e.ID, market.FullName(was, e.ID), market.FullName(now, e.ID))
	}
	anew := vouched != "" && v.Key == vouched && now == was
	if e.Signer != "" && v.Key != e.Signer && !anew {
		return apierr.ExtensionSigner(e.ID, e.Signer, v.Key)
	}
	return nil
}

// publisherIDOf is the ID of the publisher m names, "" for none.
func publisherIDOf(m extensions.Manifest) string {
	if m.Publisher == nil {
		return ""
	}
	return m.Publisher.ID
}

// PendingUpdate is the review of the update of id waiting.
func (x *Extensions) PendingUpdate(ctx context.Context, id string) (api.ExtensionReview, error) {
	e, w, err := x.waitingOf(ctx, id)
	if err != nil {
		return api.ExtensionReview{}, err
	}
	rev := reviewOf(&e, w)
	return rev, x.reviewLevel(ctx, &rev, verdictLevel(w.verdict, w.level))
}

// waitingOf is the extension id and its update waiting.
func (x *Extensions) waitingOf(ctx context.Context, id string) (c.Extension, *waiting, error) {
	e, err := x.store.Extension(ctx, id)
	if err != nil {
		return e, nil, storeError(err)
	}
	var w *waiting
	x.with(id, func(h *held) { w = h.waiting })
	if w == nil {
		return e, nil, errNoUpdate(id)
	}
	return e, w, nil
}

// Forget drops the update of id waiting.
func (x *Extensions) Forget(ctx context.Context, id string) error {
	if _, _, err := x.waitingOf(ctx, id); err != nil {
		return err
	}
	x.with(id, func(h *held) { h.waiting = nil })
	x.changed(nil)
	return nil
}

// Update installs the update of id waiting, its package read again (one
// changed since its review is refused): its tool stopped and ended, the
// version unpacked beside the one in use, which is kept as the previous;
// the one before that goes. What was granted stays granted among what it
// asks; of the permissions new to it, those ticked are granted. Only the
// version's columns are written: a switch changed meanwhile stays. One
// install at a time (installing): a second Update finds none waiting.
func (x *Extensions) Update(ctx context.Context, id string, ticked []string) error {
	return x.UpdateListed(ctx, id, "", ticked)
}

// UpdateListed is Update of the package at path alone: another waiting is no
// update of it; "" for whichever waits.
func (x *Extensions) UpdateListed(ctx context.Context, id, path string, ticked []string) error {
	x.installing.Lock()
	defer x.installing.Unlock()
	e, w, err := x.waitingOf(ctx, id)
	if err != nil {
		return err
	}
	if path != "" && w.path != path {
		return errNoUpdate(id)
	}
	v, err := x.readWaiting(ctx, id, w)
	if err != nil {
		return err
	}
	if err := x.packageNotRevoked(ctx, v); err != nil {
		return err
	}
	if err := updatable(e, v, w.vouched); err != nil {
		return err
	}
	if err := x.AtLeast(ctx, id, v.Manifest.Manifest.Version, verdictLevel(v, w.level)); err != nil {
		return err
	}
	defer x.holdTool(e)()
	r, dir, err := x.unpackRead(ctx, w.file, v, e.Path)
	if err != nil {
		return err
	}
	next, err := x.updatedVersion(ctx, id, r, dir, v.Key, w.vouched, ticked)
	if err == nil {
		next.Level = w.level
		err = x.store.SetExtensionVersion(ctx, id, next)
	}
	if err != nil {
		removeQuietly(x.b.DataDir, dir)
		return storeError(err)
	}
	x.settled(id, e.Path, dir, r.checked.Findings, true)
	logger.Info("an extension was updated", "extension", id, "from", e.Version, "to", next.Version)
	return nil
}

// updatedVersion is the version read from dir as Update writes it: the
// grant after the update, from the row as it is now, and the package's
// key when none was remembered (trust on first use) or when it is the new
// key a market source vouched for.
func (x *Extensions) updatedVersion(ctx context.Context, id string, r read, dir, key, vouched string, ticked []string) (c.ExtensionVersion, error) {
	cur, err := x.store.Extension(ctx, id)
	if err != nil {
		return c.ExtensionVersion{}, err
	}
	next := x.versionOf(r, dir)
	next.Signer = cur.Signer
	next.Granted = grantJSON(extensions.NewGrant(r.checked.Manifest.Permissions, grantAfter(cur, ticked)))
	if cur.Signer == "" || (vouched != "" && key == vouched) {
		next.Signer = key
	}
	return next, nil
}

// grantAfter is what stays granted at an update, with those ticked among
// the permissions new to it.
func grantAfter(e c.Extension, ticked []string) []string {
	before := askedOf(e)
	out := conv.NotNil(grantOf(e.Granted))
	for _, p := range ticked {
		if !slices.Contains(before, p) {
			out = append(out, p)
		}
	}
	return out
}

// GoBack swaps the version of id in use and the previous one kept: what is
// granted stays as it is (a permission the older one asks and lacks stays
// not granted until the owner grants it). A version whose files are not
// those agreed to while it was in use goes back off, until the owner agrees
// again (Agree), as when those of the version in use change. The key held is
// the version's own from then on. A version a source revoked, by its number
// or its key, is refused. One install at a time (installing).
func (x *Extensions) GoBack(ctx context.Context, id string) error {
	x.installing.Lock()
	defer x.installing.Unlock()
	e, err := x.store.Extension(ctx, id)
	if err != nil {
		return storeError(err)
	}
	r, prev, err := x.previous(ctx, e)
	if err != nil {
		return err
	}
	next, agreed := asAgreed(x.keptVersion(e, r, prev), e.Previous)
	if err := x.notRevoked(ctx, asVersion(e, next)); err != nil {
		return err
	}
	defer x.holdTool(e)()
	if !agreed {
		if err := x.turnOff(ctx, id); err != nil { // before the swap: it never runs unagreed
			return storeError(err)
		}
	}
	if err := x.store.SetExtensionVersion(ctx, id, next); err != nil { // with no level: the one listed was the later version's
		return storeError(err)
	}
	x.settled(id, e.Path, prev, r.checked.Findings, agreed)
	logger.Info("an extension went back", "extension", id, "from", e.Version, "to", r.checked.Manifest.Version, "agreed", agreed)
	return nil
}

// asAgreed is the version next with the hashes agreed to while it was in
// use, and whether its files are still those. With others the row's checks
// (checkFile, consented) keep it off; one nothing is remembered of has none.
func asAgreed(next c.ExtensionVersion, was c.ExtensionPrevious) (c.ExtensionVersion, bool) {
	agreed := was.ManifestSHA256 != "" && next.ManifestSHA256 == was.ManifestSHA256 && next.ProgramSHA256 == was.ProgramSHA256
	next.ManifestSHA256, next.ProgramSHA256 = was.ManifestSHA256, was.ProgramSHA256
	return next, agreed
}

// previous reads the version of e kept for Go back, and gives its folder.
func (x *Extensions) previous(ctx context.Context, e c.Extension) (read, string, error) {
	prev := ""
	if e.Form == c.ExtensionArchive {
		prev = previousFolder(x.b.DataDir, e)
	}
	if prev == "" {
		return read{}, "", errNoBack(e.ID)
	}
	r, err := readFolder(ctx, x.b.Files, prev)
	if err == nil && r.checked.Refused() {
		err = errFindings(r.checked.Findings)
	}
	return r, prev, err
}

// Previous is e as Go back would leave it, for what is asked of a version
// not in use (whether a source revoked it); false when none can be gone
// back to.
func (x *Extensions) Previous(ctx context.Context, e c.Extension) (c.Extension, bool) {
	r, prev, err := x.previous(ctx, e)
	if err != nil {
		return c.Extension{}, false
	}
	return asVersion(e, x.keptVersion(e, r, prev)), true
}

// keptVersion is the version of e kept for Go back, read from dir, with the
// key that signed it: that of the version in use when none is remembered.
func (x *Extensions) keptVersion(e c.Extension, r read, dir string) c.ExtensionVersion {
	v := x.versionOf(r, dir)
	v.Signer = e.Previous.Signer
	if e.Previous.Path == "" {
		v.Signer = e.Signer
	}
	return v
}

// asVersion is e with v's version, manifest and key, its source as it is.
func asVersion(e c.Extension, v c.ExtensionVersion) c.Extension {
	e.Version, e.Manifest, e.Signer = v.Version, v.Manifest, v.Signer
	return e
}

// versionOf is the version read from dir as it goes in use: its
// manifest, hashes, name, version and folder; its key, grant, scope,
// switch and the command agreed stay. A command that differs now keeps it
// off until Agree (consent.go), as a changed folder does.
func (x *Extensions) versionOf(r read, dir string) c.ExtensionVersion {
	return c.ExtensionVersion{ExtensionRead: readOfRow(x.rowOf(r, c.ExtensionArchive, dir)), Path: dir}
}

// settled is after a swap from was to now: the versions but those two
// removed, what this run knew of the old one forgotten, and the UI told;
// agreed says the files of now are those the owner agreed to.
func (x *Extensions) settled(id, was, now string, found []extensions.Finding, agreed bool) {
	keep := []string{now}
	if slices.ContainsFunc(versionFolders(x.b.DataDir, id), func(d string) bool { return samePath(d, was) }) {
		keep = append(keep, was) // 2.1's files straight in extensions\<id>\ are no version: they go
	}
	if err := keepVersions(x.b.DataDir, id, keep...); err != nil {
		logger.Error("remove an extension's earlier versions", "extension", id, "err", err)
	}
	x.with(id, func(h *held) {
		h.waiting, h.served, h.asksMore, h.changed = nil, nil, nil, !agreed
		h.warnings = warnings(found)
	})
	x.dialogs.dropOf(id) // a view shown meanwhile is the version's before
	x.changed(nil)
}

// reviewOf is the review of w against e, installed; nil for a new one.
func reviewOf(e *c.Extension, w *waiting) api.ExtensionReview {
	m := w.verdict.Manifest.Manifest
	shown := resolved(m, w.verdict.Manifest.Locales)
	out := api.ExtensionReview{
		ID: m.ID, Name: texts(shown.Name), About: texts(shown.About), Version: m.Version, Case: api.ExtensionCaseNew,
		File: w.file, OpenedMs: base.Ms(w.opened), Signer: w.verdict.Key, IconFallback: w.verdict.IconFallback,
	}
	var was extensions.Manifest // nothing installed: all it asks is new
	if e != nil {
		was, _ = agreedManifest(*e) // the store keeps what was checked
	}
	out.NewPermissions = conv.NotNil(extensions.AsksMore(m.Permissions, was.Permissions))
	out.NewHosts = conv.NotNil(extensions.AsksMore(m.DeclaresHosts, was.DeclaresHosts))
	out.NewSourceHosts = m.DeclaresSourceHosts && !was.DeclaresSourceHosts
	out.NewCommands = conv.Map(slices.DeleteFunc(slices.Clone(m.Commands), func(cmd extensions.Command) bool {
		return slices.ContainsFunc(was.Commands, func(o extensions.Command) bool { return o.ID == cmd.ID })
	}), command)
	if e == nil {
		return out
	}
	out.Installed, out.Before, out.Case = e.Version, e.Signer, caseOf(e.Version, m.Version)
	wasRun, _ := json.Marshal(was.Run)
	nowRun, _ := json.Marshal(m.Run)
	out.RunChanged = !extensions.SameJSON(wasRun, nowRun)
	return out
}

// caseOf is how version compares with installed.
func caseOf(installed, version string) string {
	older, ok := pack.Older(version, installed)
	newer, _ := pack.Older(installed, version)
	switch {
	case !ok:
		return api.ExtensionCaseReplace
	case older:
		return api.ExtensionCaseOlder
	case newer:
		return api.ExtensionCaseUpdate
	}
	return api.ExtensionCaseSame
}

// askedOf is what e's manifest asks.
func askedOf(e c.Extension) []string {
	m, _ := agreedManifest(e) // the store keeps what was checked
	return m.Permissions
}

// versionsOf is e's previous version kept and its update waiting, for the
// view; "" for none.
func (x *Extensions) versionsOf(e c.Extension, h held) (previous, waitingVersion string) {
	if e.Form == c.ExtensionArchive {
		if dir := previousFolder(x.b.DataDir, e); dir != "" {
			previous = versionOfFolder(dir)
		}
	}
	if h.waiting != nil {
		waitingVersion = h.waiting.verdict.Manifest.Manifest.Version
	}
	return previous, waitingVersion
}

func errNoUpdate(id string) error {
	return apierr.New(api.APINotFound, api.ReasonExtensionNoUpdate, "No update of "+id+" waits", map[string]string{"id": id})
}

func errNoBack(id string) error {
	return apierr.New(api.APINotFound, api.ReasonExtensionNoBack, "No earlier version of "+id+" is kept", map[string]string{"id": id})
}

func errNotPackage(e c.Extension) error {
	return apierr.New(api.APIInvalid, api.ReasonExtensionNotPackage, "The extension "+e.ID+" is not installed from a package",
		map[string]string{"id": e.ID, "form": string(e.Form)})
}
