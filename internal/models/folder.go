package models

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path"
	"path/filepath"
	"slices"

	"reflib/internal/api"
	c "reflib/internal/contracts"
	"reflib/internal/platform/program"
)

// The models folder (ADR 0047 §4): models in the program folder by
// default, beside reflib.exe, or where the owner chose. It holds
// models\<model ID>\ and runtime\<pack version>\.

// settingFolder is the owner's choice; empty or not written means the
// default, so a program folder copied elsewhere takes its models with it.
const settingFolder = "models.folder"

// The states of the folder, as api.ModelsFolder.State.
const (
	FolderMissing  = "missing"   // a drive unplugged, a folder renamed
	FolderReadOnly = "read_only" // it cannot be written
	FolderChoose   = "choose"    // the program folder cannot be written: there is no default
)

// writeProbe is the name of the file that tells whether a folder can be
// written; it is made as a part and abandoned at once.
const writeProbe = ".reflib-write-test"

// Folder is the models folder now, with its state and free space.
func (m *Manager) Folder(ctx context.Context) (api.ModelsFolder, error) {
	chosen, err := m.chosenFolder(ctx)
	if err != nil {
		return api.ModelsFolder{}, err
	}
	f := api.ModelsFolder{Path: chosen, FreeBytes: -1}
	if chosen == "" {
		f.Path, f.Default = filepath.Join(m.ProgramDir, "models"), true
	}
	f.State = folderState(f.Path, f.Default)
	if f.State == FolderChoose {
		f.Path = ""
	}
	if f.State == "" {
		if free, err := m.plat.FreeSpace(existing(f.Path)); err == nil {
			f.FreeBytes = free
		}
	}
	return f, nil
}

// root is the folder to write to, or why there is none.
func (m *Manager) root(ctx context.Context) (string, error) {
	f, err := m.Folder(ctx)
	if err != nil {
		return "", err
	}
	if f.State != "" {
		return "", errFolder(f.State, f.Path)
	}
	return f.Path, nil
}

// FolderPath is the models folder as set, whatever its state: the file
// log leaves what happens inside it out (ADR 0050 §6).
func (m *Manager) FolderPath(ctx context.Context) string { return m.rootPath(ctx) }

// rootPath is the folder as set, whatever its state: where the installed
// files are looked for.
func (m *Manager) rootPath(ctx context.Context) string {
	return FolderFrom(ctx, m.store, m.ProgramDir)
}

func (m *Manager) chosenFolder(ctx context.Context) (string, error) {
	return chosenIn(ctx, m.store)
}

// Settings reads the library's settings: the one models.folder is in.
type Settings interface {
	Setting(ctx context.Context, key string) (string, bool, error)
}

// FolderFrom is the models folder the settings name, whatever its state,
// or the default one in programDir: the uninstaller's helper reads it from
// library.db, opened for reading only (ADR 0058).
func FolderFrom(ctx context.Context, s Settings, programDir string) string {
	chosen, err := chosenIn(ctx, s)
	if err != nil || chosen == "" {
		return filepath.Join(programDir, "models")
	}
	return chosen
}

func chosenIn(ctx context.Context, s Settings) (string, error) {
	text, ok, err := s.Setting(ctx, settingFolder)
	if err != nil || !ok {
		return "", err
	}
	return decodePath(text), nil
}

// decodePath is the folder a setting holds; "" for a damaged one, which
// is the default.
func decodePath(text string) string {
	var path string
	if json.Unmarshal([]byte(text), &path) != nil {
		return ""
	}
	return path
}

func (m *Manager) setFolder(ctx context.Context, path string) error {
	text, err := json.Marshal(path)
	if err != nil {
		return err
	}
	return m.store.PutSetting(ctx, settingFolder, string(text))
}

// folderState is "" for a folder that can be used. The default needs no
// folder yet, only a program folder that can be written.
func folderState(path string, isDefault bool) string {
	info, err := os.Stat(path)
	switch {
	case err == nil && !info.IsDir():
		return stateFor(isDefault, FolderMissing)
	case errors.Is(err, os.ErrNotExist) && isDefault:
		if !canWrite(filepath.Dir(path)) {
			return FolderChoose
		}
		return ""
	case err != nil:
		return stateFor(isDefault, FolderMissing)
	case !canWrite(path):
		return stateFor(isDefault, FolderReadOnly)
	}
	return ""
}

// stateFor is the default's state for any problem: the owner picks a
// folder.
func stateFor(isDefault bool, state string) string {
	if isDefault {
		return FolderChoose
	}
	return state
}

// canWrite makes a file in dir and abandons it: a drive that is read only,
// or refuses the file, cannot hold models.
func canWrite(dir string) bool {
	p, err := newPart(filepath.Join(dir, writeProbe))
	if err != nil {
		return false
	}
	p.Abandon()
	return true
}

// existing is path, or the nearest folder above it that exists: where
// free space is asked for a folder not made yet.
func existing(path string) string {
	for {
		if _, err := os.Stat(path); err == nil {
			return path
		}
		up := filepath.Dir(path)
		if up == path {
			return path
		}
		path = up
	}
}

// The folders of the models and the packs in the models folder.
const (
	modelsDir  = "models"
	runtimeDir = "runtime"
)

// OwnFolders are the folders the app makes in the models folder, each
// holding one folder per model, pack or llama-server version: what the
// uninstaller takes away when the owner ticks the models (ADR 0058).
// Nothing else in the models folder is the app's but the write probe.
var OwnFolders = []string{modelsDir, runtimeDir, llamaDir}

// WriteProbe is the part file the write test leaves when it cannot take
// it out.
const WriteProbe = writeProbe + partSuffix

// modelDir and packDir are where a model's and a pack's files go.
func modelDir(root, id string) string { return filepath.Join(root, modelsDir, id) }

func packDir(root, version string) string { return filepath.Join(root, runtimeDir, version) }

// entryDir is where an entry's files go under root.
func entryDir(root string, e CatalogueEntry) string {
	return filepath.Join(root, filepath.FromSlash(e.Folder()))
}

// Folder is the entry's folder in the models folder, with forward
// slashes: models/<ID> for a model, runtime/<version> for the GPU pack,
// llama-server/<version> for llama-server's download.
func (e CatalogueEntry) Folder() string {
	switch {
	case e.Kind != KindRuntime:
		return path.Join(modelsDir, e.ID)
	case slices.Contains(e.Roles, c.RoleServerRuntime):
		return path.Join(llamaDir, e.Version)
	}
	return path.Join(runtimeDir, e.Version)
}

// Place is where a download is put in the models folder, with forward
// slashes, for it to be found whole instead of fetched: a model's file
// under its name in the entry's folder; every download of a runtime (an
// archive, a licence's text) whole in the folder its parts come into, from
// which the app takes its files.
func (e CatalogueEntry) Place(f File) string {
	if e.Kind == KindRuntime {
		return path.Join(e.Folder(), archiveDir, f.Name)
	}
	return path.Join(e.Folder(), f.Name)
}

// Where llama-server is kept: its download's folder in the models folder,
// llama-server\<version>\ (ADR 0059 §2).
const llamaDir = "llama-server"

// llamaFile is llama-server's program in its download (the CUDA build for
// Windows: llama-server.exe).
var llamaFile = program.File(llamaDir)

// LlamaProgram is llama-server's program as installed and ready, and the
// folders it loads its libraries from: the GPU pack's, for cuBLAS. exe is
// "" while either is not ready, or a file of llama-server's download is
// not the one its entry names (it is then failed: Download again).
func (m *Manager) LlamaProgram(ctx context.Context) (exe string, libs []string) {
	gpu, ok := m.RuntimeParams(ctx)
	if !ok {
		return "", nil
	}
	row, e, ok := m.readyRuntime(ctx, c.RoleServerRuntime)
	if !ok {
		return "", nil
	}
	dir := entryDir(m.rootPath(ctx), e)
	m.packMu.Lock()
	bad, err := verifyPackFiles(e, dir)
	m.packMu.Unlock()
	if err != nil {
		m.setState(ctx, row.ID, c.ModelFailed, DetailPackFile+bad)
		return "", nil
	}
	return filepath.Join(dir, llamaFile), []string{gpu.Dir}
}

// ProgramThere says a program is at path, a file: llama-server before the
// app starts it.
func ProgramThere(path string) bool {
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
