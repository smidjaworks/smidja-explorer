package extensionmarket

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
func (m *Market) Review(ctx context.Context, source, name, version string) (api.ExtensionReview, error) {
	s, err := m.reachable(ctx, source)
	if err != nil {
		return api.ExtensionReview{}, err
	}
	got, err := m.downloading(ctx, s, name, version)
	if err != nil {
		return api.ExtensionReview{}, err
	}
	it, v := got.item, got.version
	e, updating := got.installed.of(it)
	vouched := ""
	if updating && e.Signer != "" && e.Signer != v.Key {
		vouched = v.Key // a new key of the same publisher, as the source lists it (Q3)
	}
	p := marketPending{source: source, name: name, version: v.Version, level: string(v.Level), id: market.IDOf(it), isNew: !updating}
	rev, err := m.reviewDownload(ctx, p, got.data, vouched)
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

// downloaded is a package Review reads: the item and the version chosen,
// what was installed then, and the package's bytes, checked as listed.
type downloaded struct {
	item      market.Item
	version   market.Version
	installed installed
	data      []byte
}

// listedPackage reads s when its last read is none or expired, chooses the
// version of name to review and downloads it: refused before the package is
// asked when it may not be installed.
func (m *Market) listedPackage(ctx context.Context, s market.Source, name, version string) (downloaded, error) {
	r, err := m.readNow(ctx, s)
	if err != nil {
		return downloaded{}, err
	}
	it, v, in, err := m.versionToReview(ctx, s, r.Index, name, version)
	if err != nil {
		return downloaded{}, err
	}
	if err := m.reg.AtLeast(ctx, market.IDOf(it), v.Version, string(v.Level)); err != nil {
		return downloaded{}, err
	}
	data, err := m.download(ctx, s.ID, r.IndexURL, name, v)
	return downloaded{item: it, version: v, installed: in, data: data}, err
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
func (m *Market) readNow(ctx context.Context, s market.Source) (reach.Read, error) {
	if r, ok := m.readOf(s.ID); ok && !m.expired(r) {
		return r, nil
	}
	if _, err := m.readSource(ctx, s); err != nil {
		return reach.Read{}, err
	}
	if r, ok := m.readOf(s.ID); ok && !m.expired(r) {
		return r, nil
	}
	m.mu.Lock()
	code := m.failed[s.ID]
	m.mu.Unlock()
	return reach.Read{}, errRead(s.ID, code)
}

// versionToReview is the item name of idx, of s, at version, "" the one
// offered, and what is installed: refused when another publisher's stands
// under its ID, when it came from elsewhere than s, and when a key that may
// not update it signed the version.
func (m *Market) versionToReview(ctx context.Context, s market.Source, idx market.Index, name, version string) (market.Item, market.Version, installed, error) {
	it, ok := market.Find(idx, name)
	if !ok {
		return it, market.Version{}, nil, errItemUnknown(s.ID, name, version)
	}
	in, err := m.installedNow(ctx)
	if err != nil {
		return it, market.Version{}, nil, err
	}
	if by := in.inPlaceOf(it); by != "" {
		return it, market.Version{}, nil, apierr.ExtensionPublisher(market.IDOf(it), by, name)
	}
	v, ok := market.VersionOf(it, version)
	if version == "" {
		v, ok = in.offered(s, it, m.b.Version)
	}
	if !ok {
		return it, v, nil, errItemUnknown(s.ID, name, version)
	}
	e, standing := in.of(it)
	switch {
	case standing && e.Source != s.ID:
		return it, v, nil, errOtherSource(e)
	case standing && !mayUpdate(s, e, v):
		return it, v, nil, apierr.ExtensionSigner(e.ID, e.Signer, v.Key)
	}
	return it, v, in, nil
}

// errOtherSource refuses an update of e from elsewhere than it came from.
func errOtherSource(e c.Extension) error {
	return apierr.New(api.APIInvalid, api.ReasonMarketOtherSource, "The extension "+e.ID+" is updated only from where it came",
		map[string]string{"id": e.ID, valSource: e.Source})
}

// download fetches the package of v and checks it is signed by the key
// the index lists and is the item named.
func (m *Market) download(ctx context.Context, source, indexURL, name string, v market.Version) ([]byte, error) {
	data, err := m.fetchPackage(ctx, source, indexURL, name, v)
	if err != nil {
		if errors.Is(context.Cause(ctx), errDownloadCanceled) {
			return nil, err // Cancel dropped what it got; downloading says so
		}
		m.keepCut(source, name, v, err)
		code := reach.FailureCode(err)
		if code == reach.FailedUnreachable || code == reach.FailedStatus {
			return nil, errRead(source, code)
		}
		return nil, errPackage(source, name, code)
	}
	return data, sameListed(source, name, v, pack.Read(data, pack.DefaultLimits))
}

// fetchPackage downloads the package of v once no other read or download
// runs, going on from what an earlier try got.
func (m *Market) fetchPackage(ctx context.Context, source, indexURL, name string, v market.Version) ([]byte, error) {
	release, err := m.hold(ctx)
	if err != nil {
		return nil, err
	}
	defer release()
	return m.client.Package(ctx, source, indexURL, v, m.takeCut(source, name, v), m.toldDownload(source, name, v.Size))
}

// sameListed refuses the package read as verdict unless it passes the
// check, is signed by the key the index lists for v and is the item named.
func sameListed(source, name string, v market.Version, verdict pack.Verdict) error {
	switch {
	case !verdict.Accepted:
		detail := ""
		if verdict.Err != nil {
			detail = verdict.Err.Error()
		}
		return apierr.ExtensionRefused(string(verdict.Reason), "", detail)
	case verdict.Key != v.Key:
		return errPackage(source, name, "signer")
	case fullNameOf(verdict.Manifest.Manifest) != name:
		return errPackage(source, name, "name")
	case verdict.Manifest.Manifest.Version != v.Version:
		return errPackage(source, name, "version")
	}
	return nil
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
func (m *Market) reviewDownload(ctx context.Context, p marketPending, data []byte, vouched string) (api.ExtensionReview, error) {
	path, err := m.b.WriteScratch(datafiles.MarketPattern, data)
	if err != nil {
		return api.ExtensionReview{}, apierr.Disk(m.b.ScratchDir(), err)
	}
	rev, err := m.reg.Review(ctx, path, vouched, p.level)
	if err != nil {
		base.DropScratchFile(path)
		return rev, err
	}
	p.path = path
	m.dropPending(p.source, p.name)
	m.mu.Lock()
	m.pending[pendingKey(p.source, p.name)] = &p
	m.mu.Unlock()
	return rev, nil
}

// pendingKey is a review's key: its source and item.
func pendingKey(source, name string) string { return source + "\x00" + name }

// dropPending forgets what Review kept of the item and removes its file.
func (m *Market) dropPending(source, name string) *marketPending {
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
func (m *Market) Install(ctx context.Context, source, name string, ticked []string) (c.Extension, error) {
	m.mu.Lock()
	p := m.pending[pendingKey(source, name)]
	m.mu.Unlock()
	if p == nil {
		return c.Extension{}, apierr.New(api.APINotFound, api.ReasonMarketNotReviewed, "Review "+name+" first",
			map[string]string{valSource: source, valName: name})
	}
	defer m.dropPending(source, name)
	if p.isNew {
		e, err := m.reg.Add(ctx, p.path, source, p.level)
		if err != nil {
			return e, err
		}
		logger.Info("an extension was installed from a market source", "extension", e.ID, "source", source, "version", e.Version)
		return e, nil
	}
	if err := m.reg.Update(ctx, p.id, p.path, ticked); err != nil {
		return c.Extension{}, err
	}
	return m.store.Extension(ctx, p.id)
}

// Cancel drops what Review read of name from source, and the update it
// held.
func (m *Market) Cancel(ctx context.Context, source, name string) error {
	m.stopDownload(source, name)
	p := m.dropPending(source, name)
	if p == nil || p.isNew {
		return nil
	}
	return m.reg.ForgetUpdate(ctx, p.id, p.path)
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
