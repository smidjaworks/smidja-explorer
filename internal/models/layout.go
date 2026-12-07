package models

import (
	"context"
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"slices"

	c "reflib/internal/contracts"
	"reflib/internal/platform/program"
)

// The models folder's layout (ADR 0047 §4, 0071 §2): where the owner's
// choice of it is read, the folders of the models, the packs and
// llama-server in it, an entry's folder and files, and the names of the
// files the app writes there. What reads the folder, the registry, the
// uninstaller and the model manager, all take its names from here.

// settingFolder is the owner's choice; empty or not written means the
// default, so a program folder copied elsewhere takes its models with it.
const settingFolder = "models.folder"

// writeProbe is the name of the file that tells whether a folder can be
// written; it is made as a part and abandoned at once.
const writeProbe = ".reflib-write-test"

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
const WriteProbe = writeProbe + PartSuffix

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

// ProgramThere says a program is at path, a file: llama-server before the
// app starts it.
func ProgramThere(path string) bool {
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// ownFile is a file the app put in an entry's folder: a download, a file
// taken out of an archive, a licence text or a check image, with the
// SHA-256 it must have; or a file the app wrote itself (the manifest, the
// pack's record), which has none to check by.
type ownFile struct {
	path   string
	sha256 string // "" for a file the app wrote
}

// ownFiles lists an entry's files in dir.
func ownFiles(e CatalogueEntry, dir string) []ownFile {
	var out []ownFile
	at := func(name string) string { return filepath.Join(dir, filepath.FromSlash(name)) }
	for _, f := range e.Files {
		if len(f.Extract) == 0 {
			out = append(out, ownFile{path: at(f.Name), sha256: f.SHA256})
		}
		for _, x := range f.Extract {
			out = append(out, ownFile{path: at(x.To), sha256: x.SHA256})
		}
	}
	for _, l := range e.Licences {
		if l.Embedded != "" {
			out = append(out, ownFile{path: at(l.Text), sha256: l.SHA256})
		}
	}
	out = append(out, ownFile{path: at(manifestName)})
	if e.Kind == KindRuntime {
		return append(out, ownFile{path: at(packRecord)})
	}
	if sums, err := knownImageSums(); err == nil {
		for name, sum := range sums {
			out = append(out, ownFile{path: at("check/" + name), sha256: sum[1]})
		}
	}
	if name, _, sum, err := knownFaceSum(); err == nil && e.Faces != nil {
		out = append(out, ownFile{path: at("check/" + name), sha256: sum})
	}
	return out
}

// manifestName is the entry as installed, kept beside the model's files.
const manifestName = "manifest.json"

// fileExists says something is at path.
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// archiveDir holds the archives' parts while they come.
const archiveDir = "download"

// packRecord is the pack's files as checked: their size and time, so a
// check before load_runtime hashes again only a file that changed.
const packRecord = "pack.json"

// handDir is the folder an entry's files go in by hand: a model's own, or
// the pack's folder for its archives.
func handDir(root string, e CatalogueEntry) string {
	if e.Kind == KindRuntime {
		return filepath.Join(entryDir(root, e), archiveDir)
	}
	return entryDir(root, e)
}

// PartSuffix ends the temporary names.
const PartSuffix = ".part"
