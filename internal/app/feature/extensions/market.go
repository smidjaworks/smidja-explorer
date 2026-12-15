package extensions

import (
	"context"
	"errors"
	"slices"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/setting"
	"reflib/internal/extensions/market"
	"reflib/internal/extensions/market/reach"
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

// marketRun is what the app holds of the marketplace in this run.
type marketRun struct {
	client  *reach.Client
	builtin []market.Source
	// reading holds one read or download at a time.
	reading sync.Mutex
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
	// daily is the daily check of updates' timer, nil while none is set;
	// closed after the job's stop; told the updates the last check found.
	daily  *time.Timer
	closed bool
	told   []string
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

// UseMarket gives the extensions the client of the market sources;
// builtin replaces the built-in list (tests), nil keeps it. Each request
// goes into Privacy › Sent with its source's name unless the client
// records them itself.
func (x *Extensions) UseMarket(client *reach.Client, builtin []market.Source) {
	if builtin == nil {
		builtin = market.Builtin()
	}
	if client != nil && client.Record == nil {
		client.Record = func(r reach.Request) { x.b.Sent.RecordFrom(r.What, r.Source, r.Asked, r.Answered, r.Got) }
	}
	m := &x.market
	m.mu.Lock()
	defer m.mu.Unlock()
	m.client, m.builtin = client, builtin
	m.reads, m.checked, m.failed, m.pending = map[string]reach.Read{}, map[string]time.Time{}, map[string]string{}, map[string]*marketPending{}
	m.downloads, m.readmes = map[string]context.CancelCauseFunc{}, map[string]string{}
}

// marketOn says whether the owner switched reaching the marketplace on.
func (x *Extensions) marketOn(ctx context.Context) (bool, error) {
	return setting.Read[bool](ctx, x.store, KeyMarketOn)
}

// marketSettings is the sources as the owner set them.
func (x *Extensions) marketSettings(ctx context.Context) (marketSettings, error) {
	return setting.Read[marketSettings](ctx, x.store, keyMarketSources)
}

// sources is every source: the built-in ones, then the owner's.
func (x *Extensions) sources(set marketSettings) []market.Source {
	x.market.mu.Lock()
	defer x.market.mu.Unlock()
	return append(slices.Clone(x.market.builtin), set.Added...)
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
func changeMarket[T any](ctx context.Context, x *Extensions, key string, change func(*T) (changed bool, err error)) (T, error) {
	x.market.settings.Lock()
	defer x.market.settings.Unlock()
	v, err := setting.Read[T](ctx, x.store, key)
	if err != nil {
		return v, storeError(err)
	}
	changed, err := change(&v)
	if err != nil || !changed {
		return v, err
	}
	if err := setting.Write(ctx, x.store, key, v); err != nil {
		return v, storeError(err)
	}
	return v, nil
}

// serials are the last serials kept of every source.
func (x *Extensions) serials(ctx context.Context) (map[string]reach.Serials, error) {
	return setting.Read[map[string]reach.Serials](ctx, x.store, keyMarketSerials)
}

// keepSerials keeps a source's serials, never lower than those kept.
func (x *Extensions) keepSerials(ctx context.Context, id string, s reach.Serials) error {
	_, err := changeMarket(ctx, x, keyMarketSerials, func(all *map[string]reach.Serials) (bool, error) {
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
func (x *Extensions) expired(r reach.Read) bool {
	now := time.Now
	if c := x.market.client; c != nil && c.Now != nil {
		now = c.Now
	}
	return !now().Before(r.Index.Expires)
}

// readOf is the last read of source that passed in this run.
func (x *Extensions) readOf(source string) (reach.Read, bool) {
	x.market.mu.Lock()
	defer x.market.mu.Unlock()
	r, ok := x.market.reads[source]
	return r, ok
}

// apiReason is the reason of the UI's error, "" for another error.
func apiReason(err error) string {
	var e *api.APIError
	if errors.As(err, &e) {
		return e.Reason
	}
	return ""
}
