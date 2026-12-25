package modelmanager

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"reflib/internal/api"
	c "reflib/internal/contracts"
	"reflib/internal/models"
	"reflib/internal/models/fetch"
)

// Downloads: the licence first, then the row, then the files (ADR 0047
// §4, §10, §11). The row is written when a download starts: it holds the
// acceptance and the progress, which the manager shows after a restart.

// Download accepts an entry's licences, by the key the owner was shown
// with them, stores the acceptance with the model's row, and queues the
// download. Nothing is fetched without it.
func (m *Manager) Download(ctx context.Context, id, licenceKey string) error {
	e, ok := m.Catalogue().Entry(id)
	if !ok {
		return errUnknown(id)
	}
	if err := m.canDownload(ctx, e); err != nil {
		return err
	}
	if licenceKey == "" || licenceKey != e.LicenceKey() {
		return errNotAccepted(id)
	}
	root, err := m.root(ctx)
	if err != nil {
		return err
	}
	if err := m.roomFor(e, models.EntryDir(root, e)); err != nil && !m.servedElsewhere(e) {
		return err
	}
	manifest, err := json.Marshal(e)
	if err != nil {
		return err
	}
	if err := m.store.PutModel(ctx, m.newRow(e, manifest)); err != nil {
		return err
	}
	if err := m.store.AcceptLicence(ctx, id, licenceKey, m.clock()); err != nil {
		return err
	}
	m.enqueue(ctx, id)
	return nil
}

// newRow is the row of an entry whose download is queued: its first role,
// its manifest, its size; none for one the owner's own server runs.
func (m *Manager) newRow(e models.CatalogueEntry, manifest []byte) c.InstalledModel {
	size := e.Size()
	if m.servedElsewhere(e) {
		size = 0
	}
	return c.InstalledModel{ID: e.ID, Role: e.Roles[0], Manifest: manifest, State: c.ModelQueued, BytesTotal: size}
}

// canDownload refuses an entry this app cannot run, one that runs or is
// installed, and any model while the features are off, but one the
// owner's own server runs.
func (m *Manager) canDownload(ctx context.Context, e models.CatalogueEntry) error {
	if !e.Supported() {
		return errUnsupported(e.ID)
	}
	if err := m.featuresFor(e); err != nil {
		return err
	}
	if m.running(e.ID) || m.isMoving() {
		return errBusy(e.ID)
	}
	row, err := m.store.Model(ctx, e.ID)
	switch {
	case errors.Is(err, c.ErrNoRow):
		return nil
	case err != nil:
		return err
	case row.State != c.ModelPaused && row.State != c.ModelFailed:
		return errState(e.ID, string(row.State))
	}
	return nil
}

// Pause stops a download, keeping its parts, or takes it out of the
// queue; Resume queues it again, to go on from its parts. One that reached
// its end while it was being stopped stays as it ended.
func (m *Manager) Pause(ctx context.Context, id string) error {
	if _, err := m.store.Model(ctx, id); err != nil {
		return errUnknown(id)
	}
	halted := m.halt(id)
	// Read after the halt: the work may have reached its end meanwhile.
	row, err := m.store.Model(context.WithoutCancel(ctx), id)
	if err != nil {
		return err
	}
	if pausable(row.State, halted) {
		m.setState(ctx, id, c.ModelPaused, "")
	}
	return nil
}

// pausable says whether a model in state is stored as paused: one not
// downloaded yet, or one whose check was halted. One that ended, ready or
// failed, stays as it ended.
func pausable(state c.ModelState, halted bool) bool {
	switch state {
	case c.ModelDownloading, c.ModelQueued:
		return true
	case c.ModelChecking:
		return halted
	}
	return false
}

// Resume goes on with a paused or failed download, while its acceptance
// holds for the licences as installed.
func (m *Manager) Resume(ctx context.Context, id string) error {
	row, e, err := m.installed(ctx, id)
	if err != nil {
		return errUnknown(id)
	}
	switch {
	case row.State != c.ModelPaused && row.State != c.ModelFailed:
		return errState(id, string(row.State))
	case row.LicenceAccepted.IsZero() || row.LicenceSHA256 != e.LicenceKey():
		return errNotAccepted(id)
	case m.running(id) || m.isMoving():
		return errBusy(id)
	}
	if err := m.featuresFor(e); err != nil {
		return err
	}
	if _, err := m.root(ctx); err != nil {
		return err
	}
	m.enqueue(ctx, id)
	return nil
}

// install fetches every file of a model, then checks it; or every archive
// of the pack, takes its files out, and records them. A model the owner's
// own server runs fetches nothing: it is checked there (board 175). Once
// ctx has ended, no failure is stored (endWith).
func (m *Manager) install(ctx context.Context, id string) error {
	_, e, err := m.installed(ctx, id)
	if err != nil {
		return m.endWith(ctx, id, c.ModelFailed, models.DetailManifest, err)
	}
	root, err := m.root(ctx)
	if err != nil {
		return m.endWith(ctx, id, c.ModelPaused, models.DetailFolder, err)
	}
	dir := models.EntryDir(root, e)
	if m.servedElsewhere(e) {
		return m.installServed(ctx, id, e, dir)
	}
	if err := m.prepare(e, dir); err != nil {
		m.stopWith(ctx, id, e, dir, err)
		return err
	}
	if allInPlace(e, models.HandDir(root, e)) {
		// Files got by hand: each is hashed and taken, nothing is fetched.
		m.setState(ctx, id, c.ModelDownloading, models.DetailInPlace)
	}
	if err := m.fetchAll(ctx, id, e, dir); err != nil {
		m.stopWith(ctx, id, e, dir, err)
		return err
	}
	return m.finish(ctx, id, e, dir)
}

// endWith stores why a download could not go on and returns err. Once ctx
// has ended, by a pause, a removal or the app's end, err may only say so:
// nothing is stored, and ctx's error is returned. Pause stores paused
// itself; after the app's end the download goes on at the next start.
func (m *Manager) endWith(ctx context.Context, id string, state c.ModelState, detail string, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	m.setState(ctx, id, state, detail)
	return err
}

// prepare makes the folder, checks the room and that no file is in the way
// of an archive's, and writes the manifest and the licence texts the app
// holds itself.
func (m *Manager) prepare(e models.CatalogueEntry, dir string) error {
	if err := m.roomFor(e, dir); err != nil {
		return err
	}
	if err := placesFree(e, dir); err != nil {
		return err
	}
	return writeEntry(e, dir)
}

// writeEntry makes the folder and writes the manifest and the licence
// texts the app holds itself.
func writeEntry(e models.CatalogueEntry, dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	manifest, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, models.ManifestName), manifest, 0o644); err != nil {
		return err
	}
	return writeLicences(e, dir)
}

// finish ends a download: the pack is recorded and ready, a model's
// labels are stored and its check runs.
func (m *Manager) finish(ctx context.Context, id string, e models.CatalogueEntry, dir string) error {
	if e.Kind == models.KindRuntime {
		if err := recordPack(e, dir); err != nil {
			return m.endWith(ctx, id, c.ModelFailed, models.DetailRecord, err)
		}
		m.setState(ctx, id, c.ModelReady, "")
		if e.ForVideos() {
			if !m.retireVideoPacks(ctx) {
				m.videosMoved()
			}
			return nil // no model runs on it
		}
		m.recheckAfter(ctx, e)
		return nil
	}
	if err := m.storeLabels(ctx, id, e, dir); err != nil {
		return m.endWith(ctx, id, c.ModelFailed, models.DetailLabels, err)
	}
	m.setState(ctx, id, c.ModelChecking, "")
	return m.check(ctx, id)
}

// stopWith stores why a download stopped: paused by the owner or by the
// app's end, failed for a hash that stays wrong, or paused with the reason
// to resume later (a full drive, the network).
func (m *Manager) stopWith(ctx context.Context, id string, e models.CatalogueEntry, dir string, err error) {
	var bad *fetch.HashError
	switch {
	case ctx.Err() != nil || errors.Is(err, context.Canceled):
		// As endWith says: nothing is stored.
	case errors.As(err, &bad) && bad.InTheWay != "":
		m.setState(ctx, id, c.ModelFailed, models.DetailInTheWay+":"+inEntry(dir, bad.InTheWay))
	case errors.As(err, &bad):
		m.setState(ctx, id, c.ModelFailed, models.DetailHash+bad.Name)
	case isDiskFull(err) || m.roomFor(e, dir) != nil:
		m.setState(ctx, id, c.ModelPaused, models.DetailDiskFull)
	case fetch.FileError(err): // the models folder's files, not the network
		m.setState(ctx, id, c.ModelPaused, models.DetailFolder)
	default:
		m.setState(ctx, id, c.ModelPaused, models.DetailNetwork)
	}
}

// inEntry is path as the entry's folder dir names it, with slashes: an
// archive's is below download/.
func inEntry(dir, path string) string {
	rel, err := filepath.Rel(dir, path)
	if err != nil || !filepath.IsLocal(rel) {
		return filepath.Base(path)
	}
	return filepath.ToSlash(rel)
}

// isDiskFull is the error of a drive without the room.
func isDiskFull(err error) bool {
	var apiErr *api.APIError
	return errors.As(err, &apiErr) && apiErr.Reason == api.ReasonModelsDiskFull
}

// fetchAll fetches the entry's files in order, storing the progress every
// few seconds.
func (m *Manager) fetchAll(ctx context.Context, id string, e models.CatalogueEntry, dir string) error {
	prog := m.newProgress(ctx, id, e.Size())
	defer prog.flush()
	for _, f := range e.Files {
		d := &fetch.Fetcher{Client: m.http, Progress: func(n int64) { prog.at(n, n >= f.Size) }, StallTimer: m.stallTimer, Sent: m.sentDownload}
		var err error
		switch {
		case len(f.Extract) > 0:
			err = fetchArchive(ctx, d, f, dir)
		case e.Kind == models.KindRuntime:
			err = fetchCopied(ctx, d, f, dir)
		default:
			err = d.Fetch(ctx, fetchable(f), filepath.Join(dir, filepath.FromSlash(f.Name)))
		}
		if err != nil {
			return err
		}
		prog.fileDone(f.Size)
	}
	return nil
}

// storeLabels reads a tagger's labels into its row.
func (m *Manager) storeLabels(ctx context.Context, id string, e models.CatalogueEntry, dir string) error {
	if e.Load.LabelsFile == "" {
		return nil
	}
	labels, err := models.ReadLabels(filepath.Join(dir, filepath.FromSlash(e.Load.LabelsFile)),
		strings.HasSuffix(strings.ToLower(e.Load.LabelsFile), ".csv"))
	if err != nil {
		return err
	}
	row, err := m.store.Model(ctx, id)
	if err != nil {
		return err
	}
	row.Labels = labels
	return m.store.PutModel(ctx, row)
}

// roomFor checks the drive has the bytes still to come and a tenth more.
func (m *Manager) roomFor(e models.CatalogueEntry, dir string) error {
	if need, free, ok := fetch.Room(m.plat.FreeSpace, existing(dir), remaining(e, dir)); !ok {
		return errDiskFull(dir, need, free)
	}
	return nil
}

// remaining is the bytes an entry's download still writes into dir: each
// file not whole less its part, an archive's files too.
func remaining(e models.CatalogueEntry, dir string) int64 {
	var n int64
	for _, f := range e.Files {
		if len(f.Extract) > 0 {
			if !extracted(f, dir) {
				n += f.Size - fetch.PartSize(filepath.Join(dir, models.ArchiveDir, f.Name)) + extractSize(f)
			}
			continue
		}
		path := filepath.Join(dir, filepath.FromSlash(f.Name))
		if !models.FileExists(path) {
			n += f.Size - fetch.PartSize(path)
		}
	}
	return n
}

// progress stores and sends a download's bytes so far, at most every few
// seconds.
type progress struct {
	m           *Manager
	ctx         context.Context
	id          string
	total       int64
	mu          sync.Mutex
	base, now   int64
	saved, sent time.Time
}

func (m *Manager) newProgress(ctx context.Context, id string, total int64) *progress {
	return &progress{m: m, ctx: context.WithoutCancel(ctx), id: id, total: total}
}

// at is the bytes of the file being fetched; with its last one, whole, they
// are stored and sent at once, as unpacking and checking it can take longer
// than fetching it did.
func (p *progress) at(n int64, whole bool) {
	p.mu.Lock()
	p.now = p.base + n
	now := p.m.clock()
	save, send := whole || now.Sub(p.saved) >= p.m.saveEvery, whole || now.Sub(p.sent) >= p.m.emitEvery
	if save {
		p.saved = now
	}
	if send {
		p.sent = now
	}
	done := p.now
	p.mu.Unlock()
	if save {
		p.save(done)
	}
	if send {
		p.m.changed(p.id)
	}
}

// fileDone counts a whole file.
func (p *progress) fileDone(size int64) {
	p.mu.Lock()
	p.base += size
	p.now = p.base
	p.mu.Unlock()
}

// flush stores the bytes so far.
func (p *progress) flush() {
	p.mu.Lock()
	done := p.now
	p.mu.Unlock()
	p.save(done)
}

func (p *progress) save(done int64) {
	if err := p.m.store.SetDownload(p.ctx, p.id, done, p.total); err != nil {
		logger.Error("storing the download progress", "model", p.id, "err", err)
	}
}

// checkJob is the check run on its own: after a restart that interrupted
// it, or after a new pack.
func (m *Manager) checkJob(ctx context.Context, id string) error {
	return m.check(ctx, id)
}

// recheckAfter runs the checks a new runtime calls for: after the GPU
// pack every model's again, since another runtime could compute
// differently (ADR 0047 §16); after llama-server's, those of the models it
// runs that wait for it. The runtime is ready, so they are due also when
// its download was being stopped as it ended.
func (m *Manager) recheckAfter(ctx context.Context, e models.CatalogueEntry) {
	ctx = context.WithoutCancel(ctx)
	rows, err := m.store.Models(ctx)
	if err != nil {
		logger.Error("reading the models to check again", "err", err)
		return
	}
	server := slices.Contains(e.Roles, c.RoleServerRuntime)
	for _, row := range rows {
		if c.IsRuntime(row.Role) || !recheckable(row, server) {
			continue
		}
		m.setState(ctx, row.ID, c.ModelChecking, "")
		m.begin(row.ID, m.checkJob)
	}
}

// recheckable says whether a model's check runs again after a new
// runtime: any checked or checking after the GPU pack, only one waiting
// for the server after llama-server's.
func recheckable(row c.InstalledModel, server bool) bool {
	if server {
		return row.State == c.ModelChecking && row.StateDetail == models.DetailWaitingServer
	}
	switch row.State {
	case c.ModelReady, c.ModelFailedCheck, c.ModelChecking:
		return true
	}
	return false
}

// fetchable is a catalogue's file as the downloader takes it.
func fetchable(f models.File) fetch.File {
	return fetch.File{Name: f.Name, URL: f.URL, Size: f.Size, SHA256: f.SHA256}
}

// featuresFor refuses an entry while the model features are off on this
// computer, unless the owner's own server runs it: a model llama-server
// runs needs no card here then (board 175). The video pack never needs one.
func (m *Manager) featuresFor(e models.CatalogueEntry) error {
	f := m.Features()
	if f.On || e.ForVideos() || (e.Served() && m.ownServer()) {
		return nil
	}
	return errFeaturesOff(f)
}

// ownServer says whether the owner's own model server is set.
func (m *Manager) ownServer() bool {
	return m.OwnServer != nil && m.OwnServer()
}
