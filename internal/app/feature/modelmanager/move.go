package modelmanager

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/setting"
	c "reflib/internal/contracts"
	"reflib/internal/conv"
	"reflib/internal/models"
	"reflib/internal/models/fetch"
)

// Moving the models folder (ADR 0047 §4): the worker stops first, since
// Windows will not move a file it holds open. On the same drive the two
// folders are renamed; to another drive every file of ours, the parts of
// paused downloads among them, is copied while the worker runs from the old
// folder, each checked by its SHA-256, then the worker stops, the setting
// changes, and only then do the old copies go to the recycle bin, while
// deleting is on; otherwise they stay and are listed. A copy that fails
// leaves the old folder in use, and what was copied where it is: the folder
// is remembered (settingMoveTarget), so choosing it again goes on with the
// files not copied yet.

// subfolders are what the app keeps in the models folder: one list with
// the uninstaller's, so a move refuses, carries and leaves the same ones.
var subfolders = models.OwnFolders

// settingMoveTarget is the folder on another drive the last copy of the
// models went to, as a JSON string, until all of it is there: it held no
// models before, so what it holds of them is that copy's.
const settingMoveTarget = "models.moveTarget"

// MoveFolder makes to the models folder, taking what is installed along.
func (m *Manager) MoveFolder(ctx context.Context, to string) (api.ModelsMove, error) {
	to = filepath.Clean(to)
	from := m.rootPath(ctx)
	if err := m.moveTarget(ctx, from, to); err != nil {
		return api.ModelsMove{}, err
	}
	if !m.startMove() {
		return api.ModelsMove{}, errBusy("")
	}
	defer m.endMove()
	switch {
	case !holdsModels(from):
		if err := m.switchTo(ctx, to); err != nil {
			return api.ModelsMove{}, err
		}
		return api.ModelsMove{Path: to, Left: []string{}}, nil
	case m.sameDrive(from, to):
		return m.moveByRename(ctx, from, to)
	}
	return m.moveByCopy(ctx, from, to)
}

// CheckMove refuses a folder the models cannot move to, before the move
// is asked about (board 160); nothing is moved or made.
func (m *Manager) CheckMove(ctx context.Context, to string) error {
	return m.refuseTarget(ctx, m.rootPath(ctx), filepath.Clean(to))
}

// moveTarget refuses what refuseTarget does, and one that cannot be
// written.
func (m *Manager) moveTarget(ctx context.Context, from, to string) error {
	if err := m.refuseTarget(ctx, from, to); err != nil {
		return err
	}
	if err := os.MkdirAll(to, 0o755); err != nil || !canWrite(to) {
		return errFolder(FolderReadOnly, to)
	}
	return nil
}

// refuseTarget refuses the folder itself, a folder inside it, one that
// holds models already (but those of a copy that stopped there), and one
// inside a library folder or above one.
func (m *Manager) refuseTarget(ctx context.Context, from, to string) error {
	switch {
	case !filepath.IsAbs(to):
		return errFolder(FolderMissing, to)
	case c.Within(to, from):
		return errMoveSame(to)
	case holdsModels(to) && !m.copyStopped(ctx, from, to):
		return errMoveTaken(to)
	}
	if m.Libraries == nil {
		return nil
	}
	libraries, err := m.Libraries(ctx)
	if err != nil {
		return err
	}
	return apierr.MoveMeetsLibrary(to, libraries)
}

// copyStopped says whether to holds what a copy of the models there left
// when it stopped before its end.
func (m *Manager) copyStopped(ctx context.Context, from, to string) bool {
	last, err := setting.Read[string](ctx, m.store, settingMoveTarget)
	return err == nil && last != "" && c.PathKey(last) == c.PathKey(to) && !m.sameDrive(from, to)
}

// startMove marks a move under way, unless a download or a check runs.
func (m *Manager) startMove() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.moving || len(m.jobs) > 0 {
		return false
	}
	m.moving = true
	return true
}

func (m *Manager) endMove() {
	m.mu.Lock()
	m.moving = false
	m.mu.Unlock()
	m.changed("")
	m.videosMoved()
	m.pump(m.baseCtx)
}

func (m *Manager) isMoving() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.moving
}

// moveByRename stops the worker, renames the app's folders and switches to
// the new folder; when one of them fails, those renamed are renamed back.
func (m *Manager) moveByRename(ctx context.Context, from, to string) (api.ModelsMove, error) {
	ctx = m.appRun.Acting(ctx, c.ByModels, "")
	if err := m.stopWorker(ctx); err != nil {
		return api.ModelsMove{}, err
	}
	var moved []string
	for _, sub := range subfolders {
		if !models.FileExists(filepath.Join(from, sub)) {
			continue
		}
		if err := m.files.Rename(ctx, filepath.Join(from, sub), filepath.Join(to, sub)); err != nil {
			m.renameBack(ctx, moved, from, to)
			return api.ModelsMove{}, errMoveFailed(sub, err)
		}
		moved = append(moved, sub)
	}
	if err := m.switchTo(ctx, to); err != nil {
		m.renameBack(ctx, moved, from, to)
		return api.ModelsMove{}, err
	}
	return api.ModelsMove{Path: to, Left: []string{}}, nil
}

// renameBack takes the folders moved from from to to back, also when the
// move was stopped; one that stays is named in the log.
func (m *Manager) renameBack(ctx context.Context, moved []string, from, to string) {
	ctx = context.WithoutCancel(ctx)
	for _, sub := range moved {
		if err := m.files.Rename(ctx, filepath.Join(to, sub), filepath.Join(from, sub)); err != nil {
			logger.Error("a models folder stays where a failed move took it", "folder", filepath.Join(to, sub), "err", err)
		}
	}
}

// moveByCopy copies and checks every file of ours, stops the worker,
// switches to the new folder, and only then deals with the old copies.
func (m *Manager) moveByCopy(ctx context.Context, from, to string) (api.ModelsMove, error) {
	files, err := m.allOwnFiles(ctx, from)
	if err != nil {
		return api.ModelsMove{}, err
	}
	if err := m.copyAll(ctx, files, from, to); err != nil {
		return api.ModelsMove{}, err
	}
	if err := m.stopWorker(ctx); err != nil {
		return api.ModelsMove{}, err
	}
	if err := m.switchTo(ctx, to); err != nil {
		return api.ModelsMove{}, err
	}
	if err := setting.Write(ctx, m.store, settingMoveTarget, ""); err != nil {
		logger.Error("forgetting the folder of the models' copy", "err", err)
	}
	out := api.ModelsMove{Path: to, Left: []string{}}
	if !m.deleteAllowed(ctx) {
		out.Left = existingSubfolders(from)
		return out, nil
	}
	for _, sub := range subfolders {
		n, left := m.sendToBin(files, filepath.Join(from, sub))
		out.Trashed += n
		out.Left = append(out.Left, left...)
	}
	return out, nil
}

// copyAll copies and checks the files below to, once there is room for
// those not there yet, remembering to until the move is done.
func (m *Manager) copyAll(ctx context.Context, files []models.OwnFile, from, to string) error {
	if need, free, ok := fetch.Room(m.plat.FreeSpace, to, leftToCopy(files, from, to)); !ok {
		return errMoveNoRoom(to, need, free)
	}
	if err := setting.Write(ctx, m.store, settingMoveTarget, to); err != nil {
		return err
	}
	for _, f := range files {
		if err := m.copyModelFile(ctx, f, from, to); err != nil {
			return err
		}
	}
	return nil
}

// leftToCopy is the bytes of the files that are not below to at their size.
func leftToCopy(files []models.OwnFile, from, to string) int64 {
	var n int64
	for _, f := range files {
		info, err := os.Stat(f.Path)
		if err != nil {
			continue // the copy says so
		}
		there, err := os.Stat(movedTo(f, from, to))
		if err != nil || there.Size() != info.Size() {
			n += info.Size()
		}
	}
	return n
}

// movedTo is a file's place under to.
func movedTo(f models.OwnFile, from, to string) string {
	return filepath.Join(to, filepath.FromSlash(relTo(from, f.Path)))
}

// allOwnFiles lists the files of every installed model and pack in root,
// and the parts of the downloads that wait, which go on in the new folder.
func (m *Manager) allOwnFiles(ctx context.Context, root string) ([]models.OwnFile, error) {
	rows, err := m.store.Models(ctx)
	if err != nil {
		return nil, err
	}
	var out []models.OwnFile
	for _, row := range rows {
		if _, e, err := m.installed(ctx, row.ID); err == nil {
			out = append(out, present(models.OwnFiles(e, models.EntryDir(root, e)))...)
			out = append(out, present(partsOf(e, models.HandDir(root, e)))...)
		}
	}
	return out, nil
}

// partsOf are the parts of an entry's files in dir, where its downloads
// come in. No SHA-256 is known of a part: its copy is checked against it,
// and the whole when the download ends.
func partsOf(e models.CatalogueEntry, dir string) []models.OwnFile {
	return conv.Map(e.Files, func(f models.File) models.OwnFile {
		return models.OwnFile{Path: fetch.PartName(filepath.Join(dir, filepath.FromSlash(f.Name)))}
	})
}

// copyModelFile copies one file to its place under to and checks the copy:
// by its SHA-256, or, for a file the app wrote, against the original. A
// file there already is what an earlier copy to the folder left: it is
// taken when it is right, and written over otherwise.
func (m *Manager) copyModelFile(ctx context.Context, f models.OwnFile, from, to string) error {
	rel := relTo(from, f.Path)
	target := movedTo(f, from, to)
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return errMoveFailed(rel, err)
	}
	want := f.SHA256
	if want == "" {
		sum, _, err := fetch.HashFile(f.Path)
		if err != nil {
			return errMoveFailed(rel, err)
		}
		want = sum
	}
	if models.FileExists(target) {
		return copyOver(ctx, f.Path, rel, want, target)
	}
	if err := m.files.CopyFile(m.acting(), f.Path, target, nil); err != nil {
		return errMoveFailed(rel, err)
	}
	if sum, _, err := fetch.HashFile(target); err != nil || sum != want {
		return errMoveFailed(rel, fmt.Errorf("the copy is not the same: %w", errors.Join(err, errCopyDiffers)))
	}
	return nil
}

// copyOver makes the file an earlier copy left at target the one at from,
// whose SHA-256 is want, unless it is already.
func copyOver(ctx context.Context, from, rel, want, target string) error {
	if sum, _, err := fetch.HashFile(target); err == nil && sum == want {
		return nil
	}
	info, err := os.Stat(from)
	if err == nil {
		err = copyThroughPart(ctx, from, models.File{Name: rel, Size: info.Size(), SHA256: want}, target, fetch.NewPartOver)
	}
	if err != nil {
		return errMoveFailed(rel, err)
	}
	return nil
}

var errCopyDiffers = errors.New("its SHA-256 differs")

// stopWorker restarts the worker without the runtime, so it holds no file
// of the folder; the restart is not counted as a crash. The video pack's
// ffmpeg is let go too, until the move has ended.
func (m *Manager) stopWorker(ctx context.Context) error {
	if err := m.letVideosGo(ctx); err != nil {
		return err
	}
	if rt := m.runtime(); rt != nil {
		return rt.RestartWithoutRuntime(ctx)
	}
	return nil
}

// switchTo stores the new folder and points the worker's kept runtime at
// the pack there.
func (m *Manager) switchTo(ctx context.Context, to string) error {
	if err := m.setFolder(ctx, to); err != nil {
		return err
	}
	if rt := m.runtime(); rt != nil {
		if p, ok := m.RuntimeParams(ctx); ok {
			rt.SetPack(p)
		}
	}
	return nil
}

// holdsModels says whether dir holds one of the app's folders.
func holdsModels(dir string) bool {
	return len(existingSubfolders(dir)) > 0
}

func existingSubfolders(dir string) []string {
	out := []string{}
	for _, sub := range subfolders {
		if p := filepath.Join(dir, sub); models.FileExists(p) {
			out = append(out, p)
		}
	}
	return out
}

// sameVolume says whether two folders are on one drive, where a rename
// moves a folder in one step. A volume name is Windows' notion (C:, a
// share), compared without case as Windows does; not a file name.
func sameVolume(a, b string) bool {
	return strings.EqualFold(filepath.VolumeName(a), filepath.VolumeName(b))
}
