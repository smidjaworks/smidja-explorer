package models

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"reflib/internal/api"
	"reflib/internal/exchange"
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
	chosen, err := m.chosenFolder(ctx)
	if err != nil || chosen == "" {
		return filepath.Join(m.ProgramDir, "models")
	}
	return chosen
}

func (m *Manager) chosenFolder(ctx context.Context) (string, error) {
	text, ok, err := m.store.Setting(ctx, settingFolder)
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
	p, err := exchange.NewPart(filepath.Join(dir, writeProbe))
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

// modelDir and packDir are where a model's and a pack's files go.
func modelDir(root, id string) string { return filepath.Join(root, "models", id) }

func packDir(root, version string) string { return filepath.Join(root, "runtime", version) }

// entryDir is where an entry's files go under root.
func entryDir(root string, e CatalogueEntry) string {
	if e.Kind == KindRuntime {
		return packDir(root, e.Version)
	}
	return modelDir(root, e.ID)
}
