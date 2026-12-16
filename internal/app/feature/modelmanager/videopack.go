package modelmanager

import (
	"context"
	"path/filepath"

	"reflib/internal/api"
	c "reflib/internal/contracts"
	"reflib/internal/models"
	"reflib/internal/models/fetch"
)

// The video pack (ADR 0082 §1, board 255): the ffmpeg the app fetches when
// the owner asks for it. Its download, queue, checks and removal are the
// other runtimes'; it is shown on Settings, Thumbnails and not among the
// models, as no model runs on it.

// VideoPack is the pack installed or on its way, else the one the catalogue
// offers; without an ID where there is none for this system.
func (m *Manager) VideoPack(ctx context.Context) (api.VideoDownload, error) {
	rows, err := m.store.Models(ctx)
	if err != nil {
		return api.VideoDownload{}, err
	}
	for _, row := range rows {
		if row.Role != c.RoleVideoRuntime {
			continue
		}
		if _, e, err := m.installed(ctx, row.ID); err == nil {
			p := videoPackOf(e)
			p.State, p.Detail, p.Done, p.Total = string(row.State), row.StateDetail, row.BytesDone, row.BytesTotal
			p.Dir = models.EntryDir(m.rootPath(ctx), e)
			return p, nil
		}
	}
	e, ok := m.Catalogue().VideoPack()
	if !ok {
		return api.VideoDownload{}, nil
	}
	return videoPackOf(e), nil
}

// videoPackOf is the entry as the settings show it, not installed.
func videoPackOf(e models.CatalogueEntry) api.VideoDownload {
	p := api.VideoDownload{ID: e.ID, Name: e.Name, Version: e.Version, SizeBytes: e.Size(), LicenceKey: e.LicenceKey(), Page: e.Homepage, Total: e.Size()}
	for _, f := range e.Files {
		p.DiskBytes += extractSize(f)
	}
	return p
}

// VideoDir is the folder of the video pack's programs, "" while it is not
// ready. Every file is checked first, as the GPU pack's are before they are
// loaded: one missing or changed makes the pack failed, and it is not run.
func (m *Manager) VideoDir(ctx context.Context) string {
	row, e, ok := m.readyRuntime(ctx, c.RoleVideoRuntime)
	if !ok || m.isMoving() {
		return ""
	}
	dir := models.EntryDir(m.rootPath(ctx), e)
	m.packMu.Lock()
	bad, err := verifyPackFiles(e, dir)
	m.packMu.Unlock()
	if err != nil {
		logger.Warn("the video pack is not used", "file", bad, "err", err)
		m.setState(ctx, row.ID, c.ModelFailed, models.DetailPackFile+bad)
		return ""
	}
	return dir
}

// CancelVideoPack gives up the pack's download: nothing that came of it is
// kept, and one that became ready while it was being stopped is removed. One
// that was ready before is left as it is.
func (m *Manager) CancelVideoPack(ctx context.Context) error {
	p, err := m.VideoPack(ctx)
	if err != nil || p.State == "" || p.State == string(c.ModelReady) {
		return err
	}
	return m.giveUpVideoPack(ctx, p.ID)
}

// giveUpVideoPack stops the download of id and drops what came of it.
func (m *Manager) giveUpVideoPack(ctx context.Context, id string) error {
	m.halt(id)
	row, e, err := m.installed(ctx, id)
	if err != nil {
		return err
	}
	if row.State == c.ModelReady {
		_, err := m.Remove(ctx, id)
		return err
	}
	dir := models.EntryDir(m.rootPath(ctx), e)
	for _, f := range e.Files {
		m.dropPart(filepath.Join(dir, models.ArchiveDir, f.Name))
	}
	if m.deleteAllowed(ctx) {
		m.sendToBin(models.OwnFiles(e, dir), dir)
	} else {
		m.removeEmptyBelow(dir)
	}
	if err := m.store.DeleteModel(ctx, id); err != nil {
		return err
	}
	m.changed(id)
	return nil
}

// dropPart gives up the part of the download at path, when there is one.
func (m *Manager) dropPart(path string) {
	if !models.FileExists(fetch.PartName(path)) {
		return
	}
	p, err := fetch.NewPart(path)
	if err != nil {
		logger.Warn("give up a part of the video pack", "err", err)
		return
	}
	p.Abandon()
}

// letVideosGo has the videos no longer read with the pack.
func (m *Manager) letVideosGo(ctx context.Context) error {
	if m.StopVideos == nil {
		return nil
	}
	return m.StopVideos(ctx)
}

// videosMoved says the pack is there, gone or somewhere else.
func (m *Manager) videosMoved() {
	if m.VideosChanged != nil {
		m.VideosChanged()
	}
}
