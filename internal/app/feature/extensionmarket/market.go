package extensionmarket

import (
	"context"
	"errors"
	"slices"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/app/setting"
	"reflib/internal/extensions"
	"reflib/internal/extensions/market"
	"reflib/internal/extensions/market/reach"

	c "reflib/internal/contracts"
)

// The marketplace's sources as the extensions hold them (ADR 0076): the
// switch for reaching them at all, off until the owner switches it on;
// each source on or off, the owner's added; what each read gave in this
// run; the serials kept per source; the packages downloaded for a review.

// The settings of the marketplace.
const (
	// KeyMarketOn is the switch for reaching the marketplace at all; off
	// when never written.
	KeyMarketOn = "extensionsMarketOn"
	// keyMarketSources is the sources switched off and those the owner
	// added (marketSettings).
	keyMarketSources = "extensionsMarketSources"
	// keyMarketSerials is the last serials kept, by source.
	keyMarketSerials = "extensionsMarketSerials"
	// keyMarketRevoked is what the sources revoked of the extensions, by
	// ID (revokedMarks).
	keyMarketRevoked = "extensionsMarketRevoked"
)

// The values of the market's refusals, by name.
const (
	valSource = "source"
	valName   = "name"
	valCode   = "code"
)

// marketSettings is the sources as the owner set them.
type marketSettings struct {
	Off   []string        `json:"off"`   // the sources switched off, by ID
	Added []market.Source `json:"added"` // the owner's, after the built-in ones
}

// stores are what the market reads and writes: the extensions' rows and
// its settings.
type stores interface {
	c.ExtensionStore
	c.SettingsStore
}

// Registry is what the market asks of the extensions' registry, handed in
// by the assembly (ADR 0069): the registry adds, updates and switches, and
// the market only says what a source lists.
type Registry struct {
	// Review reviews the package at path as a file is, vouched a new key
	// its source vouches for ("" none), at the level listed.
	Review func(ctx context.Context, path, vouched, level string) (api.ExtensionReview, error)
	// Add adds the package at path, off, from source at the level listed.
	Add func(ctx context.Context, path, source, level string) (c.Extension, error)
	// Update installs the update of id reviewed from path, and no other.
	Update func(ctx context.Context, id, path string, ticked []string) error
	// ForgetUpdate drops the update of id reviewed from path, if it waits.
	ForgetUpdate func(ctx context.Context, id, path string) error
	// Switch switches id on or off.
	Switch func(ctx context.Context, id string, on bool) error
	// HoldInstalls keeps every add, update and removal waiting until the
	// func it gives is called.
	HoldInstalls func() (release func())
	// Previous is e as Go back would leave it; false when no version is
	// kept for it.
	Previous func(ctx context.Context, e c.Extension) (c.Extension, bool)
	// MinLevel is the least level to install, and AtLeast refuses a
	// version of id below it.
	MinLevel func(ctx context.Context) (string, error)
	AtLeast  func(ctx context.Context, id, version, level string) error
	// View is e as the UI shows it; Changed tells the UI the extensions
	// changed, and Rev is the last such change.
	View    func(ctx context.Context, e c.Extension) api.Extension
	Changed func()
	Rev     func() api.Rev
}

// Market is the marketplace's sources in this run of the app. Safe for
// concurrent use.
type Market struct {
	b     *base.Base // the events, the scratch folder, the sent list, the version
	store stores
	reg   Registry

	// client reaches the sources; nil before Use, when none is reached.
	client  *reach.Client
	builtin []market.Source
	// reading holds one read or download at a time (hold): a channel of
	// one, as waiting for it ends with its caller's context.
	reading chan struct{}
	// applying holds what a source's read writes (its serials, the read, its
	// marks) and a source's removal apart, so nothing is written of a
	// source that is gone. It is taken before HoldInstalls, never under it.
	applying sync.Mutex
	// settings guards the market's settings read, changed and written
	// (changeMarket).
	settings sync.Mutex

	mu      sync.Mutex
	reads   map[string]reach.Read     // each source's last read that passed
	checked map[string]time.Time      // when
	failed  map[string]string         // the code of a read that failed since
	pending map[string]*marketPending // what Review downloaded, by source and name
	// downloads stop the downloads under way, by source and name.
	downloads map[string]context.CancelCauseFunc
	// cut is what the last download its source stopped answering got, for
	// Try again to go on from; nil for none.
	cut *cutDownload
	// readmes are the READMEs read in this run, by their SHA-256.
	readmes map[string]string
	// icons are the pictures asked for in this run, by their SHA-256; one
	// refused without its data.
	icons map[string]extensions.IconPicture
	// daily is the daily check of updates' timer, nil while none is set;
	// closed after the job's stop.
	daily  *time.Timer
	closed bool
	// checks are the daily checks under way, which stop ends.
	checks sync.WaitGroup
	stop   context.CancelFunc
}

// marketPending is a package Review downloaded and reviewed, kept in the
// data folder until Install or Cancel.
type marketPending struct {
	source, name, version string
	level                 string // the level the source lists for it
	id                    string // the manifest's ID, the item's name
	path                  string // the scratch file
	isNew                 bool   // no extension had its ID: Install adds it
}

// New is the marketplace over the base and store, installing through reg.
func New(b *base.Base, store stores, reg Registry) *Market {
	return &Market{b: b, store: store, reg: reg, reading: make(chan struct{}, 1)}
}

// hold waits for the one read or download at a time and gives its release,
// or why ctx ended first: a Cancel or the quit does not wait for a source.
func (m *Market) hold(ctx context.Context) (release func(), err error) {
	select {
	case m.reading <- struct{}{}:
		return func() { <-m.reading }, nil
	case <-ctx.Done():
		return nil, context.Cause(ctx)
	}
}

// Use gives the market the client of its sources;
// builtin replaces the built-in list (tests), nil keeps it. Each request
// goes into Privacy › Sent with its source's name unless the client
// records them itself.
func (m *Market) Use(client *reach.Client, builtin []market.Source) {
	if builtin == nil {
		builtin = market.Builtin()
	}
	if client != nil && client.Record == nil {
		client.Record = func(r reach.Request) { m.b.Sent.RecordFrom(r.What, r.Source, r.Asked, r.Answered, r.Got) }
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.client, m.builtin = client, builtin
	m.reads, m.checked, m.failed, m.pending = map[string]reach.Read{}, map[string]time.Time{}, map[string]string{}, map[string]*marketPending{}
	m.downloads, m.readmes = map[string]context.CancelCauseFunc{}, map[string]string{}
	m.icons = map[string]extensions.IconPicture{}
}

// marketOn says whether the owner switched reaching the marketplace on.
func (m *Market) marketOn(ctx context.Context) (bool, error) {
	return setting.Read[bool](ctx, m.store, KeyMarketOn)
}

// marketSettings is the sources as the owner set them.
func (m *Market) marketSettings(ctx context.Context) (marketSettings, error) {
	return setting.Read[marketSettings](ctx, m.store, keyMarketSources)
}

// sources is every source: the built-in ones, then the owner's.
func (m *Market) sources(set marketSettings) []market.Source {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append(slices.Clone(m.builtin), set.Added...)
}

// sourceOf is the source id of all; not ok for none.
func sourceOf(all []market.Source, id string) (market.Source, bool) {
	i := slices.IndexFunc(all, func(s market.Source) bool { return s.ID == id })
	if i < 0 {
		return market.Source{}, false
	}
	return all[i], true
}

// changeMarket reads the market's setting key, has change change it, and
// writes it unless change says nothing did; one at a time, so no change is
// lost. A setting that cannot be read is the error, never taken as empty.
func changeMarket[T any](ctx context.Context, m *Market, key string, change func(*T) (changed bool, err error)) (T, error) {
	m.settings.Lock()
	defer m.settings.Unlock()
	v, err := setting.Read[T](ctx, m.store, key)
	if err != nil {
		return v, storeError(err)
	}
	changed, err := change(&v)
	if err != nil || !changed {
		return v, err
	}
	if err := setting.Write(ctx, m.store, key, v); err != nil {
		return v, storeError(err)
	}
	return v, nil
}

// serials are the last serials kept of every source.
func (m *Market) serials(ctx context.Context) (map[string]reach.Serials, error) {
	return setting.Read[map[string]reach.Serials](ctx, m.store, keyMarketSerials)
}

// keepSerials keeps a source's serials, never lower than those kept.
func (m *Market) keepSerials(ctx context.Context, id string, s reach.Serials) error {
	_, err := changeMarket(ctx, m, keyMarketSerials, func(all *map[string]reach.Serials) (bool, error) {
		if *all == nil {
			*all = map[string]reach.Serials{}
		}
		was := (*all)[id]
		(*all)[id] = reach.Serials{Catalog: max(was.Catalog, s.Catalog), Index: max(was.Index, s.Index)}
		return (*all)[id] != was, nil
	})
	return err
}

// expired says whether r's index is past its time: what it lists is shown
// still, and nothing is installed by it.
func (m *Market) expired(r reach.Read) bool {
	now := time.Now
	if c := m.client; c != nil && c.Now != nil {
		now = c.Now
	}
	return !now().Before(r.Index.Expires)
}

// readOf is the last read of source that passed in this run.
func (m *Market) readOf(source string) (reach.Read, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.reads[source]
	return r, ok
}

// apiReason is the reason of the UI's error, "" for another error.
func apiReason(err error) string {
	if e, ok := errors.AsType[*api.APIError](err); ok {
		return e.Reason
	}
	return ""
}

// minLevel is the least level to install.
func (m *Market) minLevel(ctx context.Context) (market.Level, error) {
	l, err := m.reg.MinLevel(ctx)
	return market.Level(l), err
}

// manifestOf is the manifest the owner agreed to, as e's row keeps it; the
// store keeps what was checked.
func manifestOf(e c.Extension) extensions.Manifest {
	m, _ := extensions.KeptManifest(e.Manifest)
	return m
}

// storeError is a store's error as the UI gets it; no row is an unknown
// extension.
func storeError(err error) error { return apierr.Store(err, apierr.ExtensionUnknown()) }
