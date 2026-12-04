package models

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"reflib/internal/api"
)

// The catalogue's updates (ADR 0047 §16). For now they come from this
// project's repository, a raw address of catalogue.json on its branch
// "catalogue"; a separate repository or service is planned later. The
// repository is not published yet, so the address is empty, and empty is
// off: nothing is contacted.

// CatalogueURL is the address the catalogue's updates come from, an https
// address of a catalogue.json; "" is off. A build sets it with
//
//	-ldflags "-X reflib/internal/models.CatalogueURL=https://..."
//
// and the owner's advanced setting (SetCatalogueAddress) overrides it.
var CatalogueURL = ""

const (
	// settingCatalogueURL is the owner's address, as a JSON string; empty
	// or not written means CatalogueURL.
	settingCatalogueURL = "models.catalogueUrl"
	// checkEvery is how often the catalogue is fetched at most.
	checkEvery = 24 * time.Hour
	// maxCatalogue is the most a catalogue can be: the built-in one is 20 KB.
	maxCatalogue = 4 << 20
	// cacheName is the fetched catalogue's copy in the data folder.
	cacheName = "models-catalogue.json"
	// userAgent names no one: no version, no ID.
	userAgent = "reflib"
)

// updateState is what the manager knows of the fetches, under Manager.mu.
type updateState struct {
	url     string    // the address the times are for
	checked time.Time // the last fetch that worked
	tried   time.Time // the last fetch, whatever came of it
}

// catalogueCache is the fetched catalogue as kept in the data folder, so
// the manager works offline.
type catalogueCache struct {
	URL       string          `json:"url"`
	FetchedMs int64           `json:"fetchedMs"`
	Catalogue json.RawMessage `json:"catalogue"`
}

// UseDataFolder makes dir where the fetched catalogue is kept, and uses the
// copy there when it came from the address in use.
func (m *Manager) UseDataFolder(ctx context.Context, dir string) {
	m.mu.Lock()
	m.dataDir = dir
	m.mu.Unlock()
	addr, _, err := m.source(ctx)
	if err != nil || addr == "" {
		return
	}
	data, err := os.ReadFile(filepath.Join(dir, cacheName))
	if err != nil {
		return
	}
	var cache catalogueCache
	if err := json.Unmarshal(data, &cache); err != nil || cache.URL != addr {
		return
	}
	if err := m.apply(addr, cache.Catalogue, time.UnixMilli(cache.FetchedMs)); err != nil && !errors.Is(err, errNotNewer) {
		log.Printf("models: the catalogue kept in the data folder: %v", err)
	}
}

// source is the address in use, and whether it is the owner's.
func (m *Manager) source(ctx context.Context) (string, bool, error) {
	text, ok, err := m.store.Setting(ctx, settingCatalogueURL)
	if err != nil {
		return "", false, err
	}
	var addr string
	if ok {
		_ = json.Unmarshal([]byte(text), &addr)
	}
	if addr != "" {
		return addr, true, nil
	}
	return CatalogueURL, false, nil
}

// SetCatalogueAddress stores the owner's address; "" goes back to the
// app's. The catalogue goes back to the built-in one until the next check.
func (m *Manager) SetCatalogueAddress(ctx context.Context, addr string) error {
	addr = strings.TrimSpace(addr)
	if addr != "" && !httpsAddress(addr) {
		return fail(api.APIInvalid, api.ReasonCatalogueAddress, "Not an https address: "+addr, map[string]string{"url": addr})
	}
	text, err := json.Marshal(addr)
	if err != nil {
		return err
	}
	if err := m.store.PutSetting(ctx, settingCatalogueURL, string(text)); err != nil {
		return err
	}
	m.mu.Lock()
	m.cat, m.upd = m.builtIn, updateState{}
	m.mu.Unlock()
	m.changed("")
	return nil
}

// httpsAddress says whether addr is an https address with a host.
func httpsAddress(addr string) bool {
	u, err := url.Parse(addr)
	return err == nil && u.Scheme == schemeHTTPS && u.Host != ""
}

// Updates is where the catalogue's updates come from, for the screen.
func (m *Manager) Updates(ctx context.Context) api.CatalogueUpdates {
	addr, custom, err := m.source(ctx)
	if err != nil || addr == "" {
		return api.CatalogueUpdates{}
	}
	out := api.CatalogueUpdates{On: true, URL: addr, Custom: custom}
	m.mu.Lock()
	if m.upd.url == addr && !m.upd.checked.IsZero() {
		out.CheckedMs = m.upd.checked.UnixMilli()
	}
	m.mu.Unlock()
	return out
}

// CheckForModels is "Check for new models": it fetches the catalogue
// unless a fetch worked within the day.
func (m *Manager) CheckForModels(ctx context.Context) (api.CatalogueCheck, error) {
	return m.lookForModels(ctx, false)
}

// CheckIfDue is the look when the manager opens: in the background, and
// at most one try a day, whatever came of it.
func (m *Manager) CheckIfDue() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.stopped {
		return
	}
	m.wg.Add(1)
	go func() {
		defer m.wg.Done()
		if out, err := m.lookForModels(m.baseCtx, true); err != nil || out.Status == api.CatalogueFailed {
			log.Printf("models: the catalogue's update: %s %s %v", out.Reason, out.Detail, err)
		}
	}()
}

// lookForModels fetches the catalogue when due: auto counts every try, the
// owner's button only the fetches that worked.
func (m *Manager) lookForModels(ctx context.Context, auto bool) (api.CatalogueCheck, error) {
	addr, _, err := m.source(ctx)
	if err != nil {
		return api.CatalogueCheck{}, err
	}
	if addr == "" {
		return api.CatalogueCheck{Status: api.CatalogueOff}, nil
	}
	m.checkMu.Lock()
	defer m.checkMu.Unlock()
	now := m.clock()
	if out, recent := m.recent(addr, now, auto); recent {
		return out, nil
	}
	out := m.fetchAndApply(ctx, addr, now)
	m.changed("")
	return out, nil
}

// recent is the outcome of a fetch within the day, when there was one,
// and otherwise marks this try.
func (m *Manager) recent(addr string, now time.Time, auto bool) (api.CatalogueCheck, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.upd.url != addr {
		m.upd = updateState{url: addr}
	}
	last := m.upd.checked
	if auto && m.upd.tried.After(last) {
		last = m.upd.tried
	}
	if !last.IsZero() && now.Sub(last) < checkEvery {
		return api.CatalogueCheck{Status: api.CatalogueDone, Version: m.cat.Version, CheckedMs: m.upd.checked.UnixMilli()}, true
	}
	m.upd.tried = now
	return api.CatalogueCheck{}, false
}

// fetchAndApply fetches the catalogue, keeps it in the data folder and
// offers it.
func (m *Manager) fetchAndApply(ctx context.Context, addr string, now time.Time) api.CatalogueCheck {
	data, reason, detail := m.fetchCatalogue(ctx, addr)
	if reason != "" {
		return m.failed(reason, detail)
	}
	if err := m.apply(addr, data, now); err != nil && !errors.Is(err, errNotNewer) {
		return m.failed(api.ReasonCatalogueFormat, err.Error())
	}
	m.keep(addr, data, now)
	m.mu.Lock()
	defer m.mu.Unlock()
	return api.CatalogueCheck{Status: api.CatalogueDone, Fetched: true, Version: m.cat.Version, CheckedMs: now.UnixMilli()}
}

// failed is a check that failed for reason.
func (m *Manager) failed(reason, detail string) api.CatalogueCheck {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := api.CatalogueCheck{Status: api.CatalogueFailed, Reason: reason, Detail: detail, Version: m.cat.Version}
	if !m.upd.checked.IsZero() {
		out.CheckedMs = m.upd.checked.UnixMilli()
	}
	return out
}

// catalogueTime is the longest a fetch of the catalogue may take, all of
// it: the catalogue is a few hundred kilobytes at most.
const catalogueTime = 30 * time.Second

// fetchCatalogue is a plain GET through the system's proxy, with nothing
// about the owner: no cookies, no ID, a generic user agent. It returns the
// body, or a reason and its detail.
func (m *Manager) fetchCatalogue(ctx context.Context, addr string) (body []byte, reason, detail string) {
	if !httpsAddress(addr) {
		return nil, api.ReasonCatalogueAddress, addr
	}
	// A server that trickles its reply would hold the check, and every
	// check after it, for good.
	ctx, cancel := context.WithTimeout(ctx, cmp.Or(m.catalogueFor, catalogueTime))
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, addr, nil)
	if err != nil {
		return nil, api.ReasonCatalogueAddress, err.Error()
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := m.http.Do(req)
	if err != nil {
		m.tellSent(api.SentCatalogue, addr, "", api.UpdateUnreachable)
		return nil, api.ReasonCatalogueNetwork, err.Error()
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		m.tellSent(api.SentCatalogue, addr, resp.Request.URL.String(), api.UpdateBadReply)
		return nil, api.ReasonCatalogueStatus, strconv.Itoa(resp.StatusCode)
	}
	m.tellSent(api.SentCatalogue, addr, resp.Request.URL.String(), "")
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxCatalogue+1))
	switch {
	case err != nil:
		return nil, api.ReasonCatalogueNetwork, err.Error()
	case len(data) > maxCatalogue:
		return nil, api.ReasonCatalogueTooLarge, strconv.Itoa(maxCatalogue)
	}
	return data, "", ""
}

// apply reads a fetched catalogue and offers it merged with the built-in
// one; the fetch counts as having worked from at.
func (m *Manager) apply(addr string, data []byte, at time.Time) error {
	fetched, refused, err := ParseFetched(data)
	if err != nil {
		return err
	}
	for _, why := range refused {
		log.Printf("models: the fetched catalogue's entry is left out: %s", why)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	cat, err := merged(m.builtIn, fetched)
	m.cat = cat
	if m.upd.url != addr {
		m.upd = updateState{url: addr}
	}
	m.upd.checked = at
	return err
}

// keep writes the fetched catalogue into the data folder, replacing the
// copy there; a failure is logged, the catalogue in use stays.
func (m *Manager) keep(addr string, data []byte, at time.Time) {
	m.mu.Lock()
	dir := m.dataDir
	m.mu.Unlock()
	if dir == "" {
		return
	}
	text, err := json.Marshal(catalogueCache{URL: addr, FetchedMs: at.UnixMilli(), Catalogue: data})
	if err == nil {
		err = replaceFile(filepath.Join(dir, cacheName), text)
	}
	if err != nil {
		log.Printf("models: keeping the fetched catalogue: %v", err)
	}
}

// replaceFile writes a file of the app's own beside its name and renames
// it over the old one.
func replaceFile(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("replacing %s: %w", path, err)
	}
	return nil
}
