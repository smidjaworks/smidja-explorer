package extensions

import (
	"context"
	"errors"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/datafiles"
	"reflib/internal/extensions"
	"reflib/internal/extensions/market"
	"reflib/internal/extensions/market/reach"
	"reflib/internal/extensions/pack"

	c "reflib/internal/contracts"
)

// Install from a source (formats.md §4 step 3, ADR 0076): the package
// downloaded and checked against the index (size, SHA-256, the key it
// lists), written to a scratch file of the data folder, then the same
// package check and review as a file (ReviewFile); Install adds it as
// AddFile does, or updates it as Update does, and records its source. An
// extension is updated only from the source it came from.

// Review downloads the version of name ("" the one offered) from source
// and reviews it as a file.
func (x *Extensions) Review(ctx context.Context, source, name, version string) (api.ExtensionReview, error) {
	s, err := x.reachable(ctx, source)
	if err != nil {
		return api.ExtensionReview{}, err
	}
	r, err := x.readNow(ctx, s)
	if err != nil {
		return api.ExtensionReview{}, err
	}
	it, v, err := x.versionToReview(r.Index, source, name, version)
	if err != nil {
		return api.ExtensionReview{}, err
	}
	id := market.IDOf(it)
	e, installed, err := x.installedFrom(ctx, id, source) // refused before the package is asked
	if err != nil {
		return api.ExtensionReview{}, err
	}
	if installed && !mayUpdate(s, e, v) {
		return api.ExtensionReview{}, errSigner(e.ID, e.Signer, v.Key)
	}
	if err := x.atLeast(ctx, id, v.Version, string(v.Level)); err != nil {
		return api.ExtensionReview{}, err
	}
	data, err := x.downloading(ctx, source, r.IndexURL, name, v)
	if err != nil {
		return api.ExtensionReview{}, err
	}
	vouched := ""
	if installed && e.Signer != "" && e.Signer != v.Key {
		vouched = v.Key // a new key of the same publisher, as the source lists it (Q3)
	}
	p := marketPending{source: source, name: name, version: v.Version, level: string(v.Level), id: id, isNew: !installed}
	rev, err := x.reviewDownload(ctx, p, data, vouched)
	if err != nil {
		return rev, err
	}
	rev.Source = source
	rev.Checks = checksView(v.Checks)
	if vouched != "" {
		rev.NewKeyOf = it.Publisher.Name
	}
	return rev, nil
}

// vouchesForKeys says whether s may vouch for a new key of e's publisher
// (Q3): only the smidja marketplace, not one the owner added, and never
// for an extension whose updates it took over (ADR 0076). Any other
// source offers an update signed by another key as signed by someone else.
func vouchesForKeys(s market.Source, e c.Extension) bool {
	return s.Kind == market.KindMarketplace && !s.Owner && !e.TakenOver
}

// mayUpdate says whether s may update e to v: signed by the key e was, or
// by a new one s vouches for.
func mayUpdate(s market.Source, e c.Extension, v market.Version) bool {
	return e.Signer == "" || v.Key == e.Signer || vouchesForKeys(s, e)
}

// readNow is the last read of s in this run, read now when there is none
// or its index expired.
func (x *Extensions) readNow(ctx context.Context, s market.Source) (reach.Read, error) {
	if r, ok := x.readOf(s.ID); ok && !x.expired(r) {
		return r, nil
	}
	if _, err := x.readSource(ctx, s); err != nil {
		return reach.Read{}, err
	}
	if r, ok := x.readOf(s.ID); ok && !x.expired(r) {
		return r, nil
	}
	x.market.mu.Lock()
	code := x.market.failed[s.ID]
	x.market.mu.Unlock()
	return reach.Read{}, errRead(s.ID, code)
}

// versionToReview is the item name of idx at version, "" the one offered.
func (x *Extensions) versionToReview(idx market.Index, source, name, version string) (market.Item, market.Version, error) {
	it, ok := market.Find(idx, name)
	if !ok {
		return it, market.Version{}, errItemUnknown(source, name, version)
	}
	v, ok := market.VersionOf(it, version)
	if version == "" {
		v, ok = market.Offered(it, x.b.Version)
	}
	if !ok {
		return it, v, errItemUnknown(source, name, version)
	}
	return it, v, nil
}

// installedFrom is the extension of id when one is installed: refused when
// it came from anywhere but source.
func (x *Extensions) installedFrom(ctx context.Context, id, source string) (c.Extension, bool, error) {
	e, err := x.store.Extension(ctx, id)
	switch {
	case errors.Is(err, c.ErrNoRow):
		return e, false, nil
	case err != nil:
		return e, false, storeError(err)
	case e.Source != source:
		return e, true, apierr.New(api.APIInvalid, api.ReasonMarketOtherSource, "The extension "+id+" is updated only from where it came",
			map[string]string{"id": id, valSource: e.Source})
	}
	return e, true, nil
}

// download fetches the package of v and checks it is signed by the key
// the index lists and is the item named.
func (x *Extensions) download(ctx context.Context, source, indexURL, name string, v market.Version) ([]byte, error) {
	m := &x.market
	m.reading.Lock()
	data, err := m.client.Package(ctx, source, indexURL, v, x.takeCut(source, name, v), x.toldDownload(source, name, v.Size))
	m.reading.Unlock()
	if err != nil {
		if errors.Is(context.Cause(ctx), errDownloadCanceled) {
			return nil, errCanceled(source, name)
		}
		x.keepCut(source, name, v, err)
		code := reach.FailureCode(err)
		if code == reach.FailedUnreachable || code == reach.FailedStatus {
			return nil, errRead(source, code)
		}
		return nil, errPackage(source, name, code)
	}
	verdict := pack.Read(data, pack.DefaultLimits)
	switch {
	case !verdict.Accepted:
		return nil, errRefused(string(verdict.Reason), "", errText(verdict.Err))
	case verdict.Key != v.Key:
		return nil, errPackage(source, name, "signer")
	case fullNameOf(verdict.Manifest.Manifest) != name:
		return nil, errPackage(source, name, "name")
	case verdict.Manifest.Manifest.Version != v.Version:
		return nil, errPackage(source, name, "version")
	}
	return data, nil
}

// fullNameOf is the name an index lists the extension of m by.
func fullNameOf(m extensions.Manifest) string {
	if m.Publisher == nil {
		return m.ID
	}
	return market.FullName(m.Publisher.ID, m.ID)
}

// reviewDownload writes data to a scratch file, reviews it as a file and
// keeps it for Install, in place of what was kept for the item before.
func (x *Extensions) reviewDownload(ctx context.Context, p marketPending, data []byte, vouched string) (api.ExtensionReview, error) {
	path, err := x.b.WriteScratch(datafiles.MarketPattern, data)
	if err != nil {
		return api.ExtensionReview{}, apierr.Disk(x.b.ScratchDir(), err)
	}
	rev, err := x.reviewPath(ctx, path, vouched, p.level)
	if err != nil {
		base.DropScratchFile(path)
		return rev, err
	}
	p.path = path
	x.dropPending(p.source, p.name)
	x.market.mu.Lock()
	x.market.pending[pendingKey(p.source, p.name)] = &p
	x.market.mu.Unlock()
	return rev, nil
}

// pendingKey is a review's key: its source and item.
func pendingKey(source, name string) string { return source + "\x00" + name }

// dropPending forgets what Review kept of the item and removes its file.
func (x *Extensions) dropPending(source, name string) *marketPending {
	m := &x.market
	m.mu.Lock()
	p := m.pending[pendingKey(source, name)]
	delete(m.pending, pendingKey(source, name))
	m.mu.Unlock()
	if p != nil {
		base.DropScratchFile(p.path)
	}
	return p
}

// Install installs what Review read of name from source: a new extension
// added off, as AddFile does, or the update with the permissions ticked,
// as Update does and only while it is the update waiting; its source
// recorded.
func (x *Extensions) Install(ctx context.Context, source, name string, ticked []string) (c.Extension, error) {
	x.market.mu.Lock()
	p := x.market.pending[pendingKey(source, name)]
	x.market.mu.Unlock()
	if p == nil {
		return c.Extension{}, apierr.New(api.APINotFound, api.ReasonMarketNotReviewed, "Review "+name+" first",
			map[string]string{valSource: source, valName: name})
	}
	defer x.dropPending(source, name)
	if p.isNew {
		e, err := x.addPackage(ctx, p.path, source, p.level)
		if err != nil {
			return e, err
		}
		logger.Info("an extension was installed from a market source", "extension", e.ID, "source", source, "version", e.Version)
		return e, nil
	}
	if err := x.update(ctx, p.id, p.path, ticked); err != nil {
		return c.Extension{}, err
	}
	return x.store.Extension(ctx, p.id)
}

// Cancel drops what Review read of name from source, and the update it
// held.
func (x *Extensions) Cancel(ctx context.Context, source, name string) error {
	x.stopDownload(source, name)
	p := x.dropPending(source, name)
	if p == nil || p.isNew {
		return nil
	}
	var w *waiting
	x.with(p.id, func(h *held) { w = h.waiting })
	if w == nil || w.path != p.path {
		return nil // forgotten already, or another file's update
	}
	return x.Forget(ctx, p.id)
}

func errRead(source, code string) error {
	reason := api.ReasonMarketRefused
	if isRequestCode(code) {
		reason = api.ReasonMarketUnreachable
	}
	return apierr.New(api.APIUnavailable, reason, "The source "+source+" was not read: "+code, map[string]string{valSource: source, valCode: code})
}

// isRequestCode says whether code is a request's failure, not a document's
// refusal.
func isRequestCode(code string) bool {
	switch code {
	case reach.FailedUnreachable, reach.FailedStatus, reach.FailedTooLarge, reach.FailedCheck, "":
		return true
	}
	return false
}

func errPackage(source, name, code string) error {
	return apierr.New(api.APIInvalid, api.ReasonMarketPackage, "The package of "+name+" is not the one the source lists: "+code,
		map[string]string{valSource: source, valName: name, valCode: code})
}
