package modelmanager

import (
	"context"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"reflib/internal/api"
	c "reflib/internal/contracts"
	"reflib/internal/conv"
	"reflib/internal/models"
	"reflib/internal/models/fetch"
)

// The video pack (ADR 0082 §1, board 255): the ffmpeg the app fetches when
// the owner asks for it. Its download, queue, checks and removal are the
// other runtimes'; it is shown on Settings, Thumbnails and not among the
// models, as no model runs on it.

// A release of the app may pin a newer pack than the one installed. It is
// offered as an update (VideoDownload.Update) and downloaded beside the old
// one, which goes on serving; once the new one is ready, the old one is
// removed as Remove does it (retireVideoPacks).

// packRow is a video pack's row and its entry as installed.
type packRow struct {
	row   c.InstalledModel
	entry models.CatalogueEntry
}

func (p packRow) ready() bool { return p.row.State == c.ModelReady }

// videoPacks are the video packs installed or on their way, the newest
// version first.
func (m *Manager) videoPacks(ctx context.Context) ([]packRow, error) {
	rows, err := m.store.Models(ctx)
	if err != nil {
		return nil, err
	}
	var out []packRow
	for _, row := range rows {
		if row.Role != c.RoleVideoRuntime {
			continue
		}
		if _, e, err := m.installed(ctx, row.ID); err == nil {
			out = append(out, packRow{row: row, entry: e})
		}
	}
	slices.SortStableFunc(out, func(a, b packRow) int { return compareVersions(b.entry.Version, a.entry.Version) })
	return out, nil
}

// packInUse is the pack the videos are read with: the newest one ready, else
// the newest there is; not ok for none.
func packInUse(packs []packRow) (packRow, bool) {
	if i := slices.IndexFunc(packs, packRow.ready); i >= 0 {
		return packs[i], true
	}
	if len(packs) == 0 {
		return packRow{}, false
	}
	return packs[0], true
}

// compareVersions orders two versions of a pack by their numbers:
// "8.1.3-20261130" is before "8.1.3-20261231" and "8.2".
func compareVersions(a, b string) int {
	numbers := func(v string) []int {
		return conv.Map(strings.FieldsFunc(v, func(r rune) bool { return r < '0' || r > '9' }), func(s string) int {
			n, _ := strconv.Atoi(s) // digits only
			return n
		})
	}
	return slices.Compare(numbers(a), numbers(b))
}

// VideoPack is the pack in use or on its way, with the update of one ready;
// else the one the catalogue offers; without an ID where there is none for
// this system.
func (m *Manager) VideoPack(ctx context.Context) (api.VideoDownload, error) {
	packs, err := m.videoPacks(ctx)
	if err != nil {
		return api.VideoDownload{}, err
	}
	offered, isOffered := m.Catalogue().VideoPack()
	used, ok := packInUse(packs)
	switch {
	case !ok && !isOffered:
		return api.VideoDownload{}, nil
	case !ok:
		return videoPackOf(offered), nil
	}
	out := m.packView(ctx, used)
	if !used.ready() {
		return out, nil
	}
	newer := func(e models.CatalogueEntry) bool { return compareVersions(e.Version, used.entry.Version) > 0 }
	if newer(packs[0].entry) { // on its way, or stopped
		u := m.packView(ctx, packs[0])
		out.Update = &u
	} else if isOffered && newer(offered) {
		u := videoPackOf(offered)
		out.Update = &u
	}
	return out, nil
}

// packView is a pack installed or on its way as the settings show it.
func (m *Manager) packView(ctx context.Context, p packRow) api.VideoDownload {
	out := videoPackOf(p.entry)
	out.State, out.Detail, out.Done, out.Total = string(p.row.State), p.row.StateDetail, p.row.BytesDone, p.row.BytesTotal
	out.Dir = models.EntryDir(m.rootPath(ctx), p.entry)
	return out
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
	packs, _ := m.videoPacks(ctx)
	used, ok := packInUse(packs)
	if !ok || !used.ready() || m.isMoving() {
		return ""
	}
	row, e := used.row, used.entry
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
// that was ready before is left as it is. The download of an update is given
// up alone: the pack it was to replace goes on serving, unless the new one
// became ready first and took its place.
func (m *Manager) CancelVideoPack(ctx context.Context) error {
	p, err := m.VideoPack(ctx)
	if err == nil && p.Update != nil {
		return m.giveUpVideoUpdate(ctx, *p.Update)
	}
	if err != nil || p.State == "" || p.State == string(c.ModelReady) {
		return err
	}
	return m.giveUpVideoPack(ctx, p.ID)
}

// giveUpVideoUpdate stops the download of an update and drops what came of
// it; one only offered, or ready by the time it stopped, is left.
func (m *Manager) giveUpVideoUpdate(ctx context.Context, u api.VideoDownload) error {
	if u.State == "" {
		return nil
	}
	m.halt(u.ID)
	if row, err := m.store.Model(ctx, u.ID); err != nil || row.State == c.ModelReady {
		return err
	}
	return m.giveUpVideoPack(ctx, u.ID)
}

// retireVideoPacks removes the packs older than the one in use, once that is
// ready, as Remove does: no video is read with them any more, their files go
// to the recycle bin while deleting is on and stay otherwise. It reports
// whether any went, which told VideosChanged. The new pack is there already,
// so a cancelled ctx does not stop it halfway.
func (m *Manager) retireVideoPacks(ctx context.Context) bool {
	ctx = context.WithoutCancel(ctx)
	packs, err := m.videoPacks(ctx)
	used, ok := packInUse(packs)
	if err != nil || !ok || !used.ready() {
		return false
	}
	went := false
	for _, old := range packs {
		if compareVersions(old.entry.Version, used.entry.Version) >= 0 {
			continue
		}
		if _, err := m.Remove(ctx, old.row.ID); err != nil {
			logger.Warn("the video pack before is not removed yet", "pack", old.row.ID, "err", err)
			continue
		}
		went = true
	}
	return went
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
