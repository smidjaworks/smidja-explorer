package models

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"reflib/internal/api"
	c "reflib/internal/contracts"
)

// Downloads: the licence first, then the row, then the files (ADR 0047
// §4, §10, §11). The row is written when a download starts: it holds the
// acceptance and the progress, which the manager shows after a restart.

// manifestName is the entry as installed, kept beside the model's files.
const manifestName = "manifest.json"

// The details of a stopped or failed download, as the model's
// state_detail.
const (
	DetailDiskFull = "disk_full"
	DetailNetwork  = "network"
	DetailInTheWay = "file_in_the_way" // a file of other bytes has the name
	DetailFolder   = "folder"          // the models folder cannot be used
)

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
	if err := m.roomFor(e, entryDir(root, e)); err != nil {
		return err
	}
	manifest, err := json.Marshal(e)
	if err != nil {
		return err
	}
	row := c.InstalledModel{ID: id, Role: e.Roles[0], Manifest: manifest, State: c.ModelQueued, BytesTotal: e.Size()}
	if err := m.store.PutModel(ctx, row); err != nil {
		return err
	}
	if err := m.store.AcceptLicence(ctx, id, licenceKey, m.clock()); err != nil {
		return err
	}
	m.enqueue(ctx, id)
	return nil
}

// canDownload refuses an entry this app cannot run, one that runs or is
// installed, and any model while the features are off.
func (m *Manager) canDownload(ctx context.Context, e CatalogueEntry) error {
	if !e.Supported() {
		return errUnsupported(e.ID)
	}
	if f := m.Features(); !f.On {
		return errFeaturesOff(f)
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
// queue; Resume queues it again, to go on from its parts.
func (m *Manager) Pause(ctx context.Context, id string) error {
	row, err := m.store.Model(ctx, id)
	if err != nil {
		return errUnknown(id)
	}
	if m.halt(id) || row.State == c.ModelDownloading || row.State == c.ModelQueued {
		m.setState(ctx, id, c.ModelPaused, "")
	}
	return nil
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
	if f := m.Features(); !f.On {
		return errFeaturesOff(f)
	}
	if _, err := m.root(ctx); err != nil {
		return err
	}
	m.enqueue(ctx, id)
	return nil
}

// install fetches every file of a model, then checks it; or every archive
// of the pack, takes its files out, and records them.
func (m *Manager) install(ctx context.Context, id string) error {
	_, e, err := m.installed(ctx, id)
	if err != nil {
		m.setState(ctx, id, c.ModelFailed, "manifest")
		return err
	}
	root, err := m.root(ctx)
	if err != nil {
		m.setState(ctx, id, c.ModelPaused, DetailFolder)
		return err
	}
	dir := entryDir(root, e)
	if err := m.prepare(e, dir); err != nil {
		m.stopWith(ctx, id, e, dir, err)
		return err
	}
	if allInPlace(e, handDir(root, e)) {
		// Files got by hand: each is hashed and taken, nothing is fetched.
		m.setState(ctx, id, c.ModelDownloading, DetailInPlace)
	}
	if err := m.fetchAll(ctx, id, e, dir); err != nil {
		m.stopWith(ctx, id, e, dir, err)
		return err
	}
	return m.finish(ctx, id, e, dir)
}

// prepare makes the folder, checks the room, and writes the manifest and
// the licence texts the app holds itself.
func (m *Manager) prepare(e CatalogueEntry, dir string) error {
	if err := m.roomFor(e, dir); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	manifest, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, manifestName), manifest, 0o644); err != nil {
		return err
	}
	return writeLicences(e, dir)
}

// finish ends a download: the pack is recorded and ready, a model's
// labels are stored and its check runs.
func (m *Manager) finish(ctx context.Context, id string, e CatalogueEntry, dir string) error {
	if e.Kind == KindRuntime {
		if err := recordPack(e, dir); err != nil {
			m.setState(ctx, id, c.ModelFailed, "record")
			return err
		}
		m.setState(ctx, id, c.ModelReady, "")
		m.recheckAfter(ctx, e)
		return nil
	}
	if err := m.storeLabels(ctx, id, e, dir); err != nil {
		m.setState(ctx, id, c.ModelFailed, "labels")
		return err
	}
	m.setState(ctx, id, c.ModelChecking, "")
	return m.check(ctx, id)
}

// stopWith stores why a download stopped: paused by the owner or by the
// app's end, failed for a hash that stays wrong, or paused with the reason
// to resume later (a full drive, the network).
func (m *Manager) stopWith(ctx context.Context, id string, e CatalogueEntry, dir string, err error) {
	var bad *hashError
	switch {
	case errors.Is(err, context.Canceled):
		// Pause stores paused itself; the app's end keeps downloading, to
		// go on at the next start.
	case errors.As(err, &bad) && bad.inTheWay != "":
		m.setState(ctx, id, c.ModelFailed, DetailInTheWay+":"+inEntry(dir, bad.inTheWay))
	case errors.As(err, &bad):
		m.setState(ctx, id, c.ModelFailed, "sha256:"+bad.name)
	case isDiskFull(err) || m.roomFor(e, dir) != nil:
		m.setState(ctx, id, c.ModelPaused, DetailDiskFull)
	case isFileError(err):
		m.setState(ctx, id, c.ModelPaused, DetailFolder)
	default:
		m.setState(ctx, id, c.ModelPaused, DetailNetwork)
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

// isFileError is an error of the models folder's files, not of the
// network: a part that cannot be made or written.
func isFileError(err error) bool {
	var pathErr *fs.PathError
	return errors.As(err, &pathErr)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// fetchAll fetches the entry's files in order, storing the progress every
// few seconds.
func (m *Manager) fetchAll(ctx context.Context, id string, e CatalogueEntry, dir string) error {
	prog := m.newProgress(ctx, id, e.Size())
	defer prog.flush()
	for _, f := range e.Files {
		d := &fetcher{client: m.http, progress: func(n int64) { prog.at(n) }, stall: m.stallAfter}
		var err error
		switch {
		case len(f.Extract) > 0:
			err = fetchArchive(ctx, d, f, dir)
		case e.Kind == KindRuntime:
			err = fetchCopied(ctx, d, f, dir)
		default:
			err = d.fetch(ctx, f, filepath.Join(dir, filepath.FromSlash(f.Name)))
		}
		if err != nil {
			return err
		}
		prog.fileDone(f.Size)
	}
	return nil
}

// storeLabels reads a tagger's labels into its row.
func (m *Manager) storeLabels(ctx context.Context, id string, e CatalogueEntry, dir string) error {
	if e.Load.LabelsFile == "" {
		return nil
	}
	labels, err := readLabels(filepath.Join(dir, filepath.FromSlash(e.Load.LabelsFile)),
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
func (m *Manager) roomFor(e CatalogueEntry, dir string) error {
	need := remaining(e, dir) * 11 / 10
	if need == 0 {
		return nil
	}
	// Free space not known: the download finds out.
	if free, err := m.plat.FreeSpace(existing(dir)); err == nil && free < need {
		return errDiskFull(dir, need, free)
	}
	return nil
}

// remaining is the bytes an entry's download still writes into dir: each
// file not whole less its part, an archive's files too.
func remaining(e CatalogueEntry, dir string) int64 {
	var n int64
	for _, f := range e.Files {
		if len(f.Extract) > 0 {
			if !extracted(f, dir) {
				n += f.Size - partSize(filepath.Join(dir, archiveDir, f.Name)) + extractSize(f)
			}
			continue
		}
		path := filepath.Join(dir, filepath.FromSlash(f.Name))
		if !fileExists(path) {
			n += f.Size - partSize(path)
		}
	}
	return n
}

func partSize(path string) int64 {
	info, err := os.Stat(path + ".part")
	if err != nil {
		return 0
	}
	return info.Size()
}

// progress stores and sends a download's bytes so far, at most every few
// seconds.
type progress struct {
	m          *Manager
	ctx        context.Context
	id         string
	total      int64
	mu         sync.Mutex
	base, now  int64
	saved, hit time.Time
}

func (m *Manager) newProgress(ctx context.Context, id string, total int64) *progress {
	return &progress{m: m, ctx: context.WithoutCancel(ctx), id: id, total: total}
}

// at is the bytes of the file being fetched.
func (p *progress) at(n int64) {
	p.mu.Lock()
	p.now = p.base + n
	now := p.m.clock()
	save, send := now.Sub(p.saved) >= p.m.saveEvery, now.Sub(p.hit) >= p.m.emitEvery
	if save {
		p.saved = now
	}
	if send {
		p.hit = now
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
		log.Printf("models: %s: storing the progress: %v", p.id, err)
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
// runs that wait for it.
func (m *Manager) recheckAfter(ctx context.Context, e CatalogueEntry) {
	rows, err := m.store.Models(ctx)
	if err != nil {
		log.Printf("models: the models to check again: %v", err)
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
		return row.State == c.ModelChecking && row.StateDetail == DetailWaitingServer
	}
	switch row.State {
	case c.ModelReady, c.ModelFailedCheck, c.ModelChecking:
		return true
	}
	return false
}
