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

// SettingFolder is the owner's choice; empty or not written means the
// default, so a program folder copied elsewhere takes its models with it.
const SettingFolder = "models.folder"

// ProbeName is the name of the file that tells whether a folder can be
// written; it is made as a part and abandoned at once.
const ProbeName = ".reflib-write-test"

// Settings reads the library's settings: the one models.folder is in.
type Settings interface {
	Setting(ctx context.Context, key string) (string, bool, error)
}

// FolderFrom is the models folder the settings name, whatever its state,
// or the default one in programDir: the uninstaller's helper reads it from
// library.db, opened for reading only (ADR 0058).
func FolderFrom(ctx context.Context, s Settings, programDir string) string {
	chosen, err := ChosenIn(ctx, s)
	if err != nil || chosen == "" {
		return filepath.Join(programDir, "models")
	}
	return chosen
}

func ChosenIn(ctx context.Context, s Settings) (string, error) {
	text, ok, err := s.Setting(ctx, SettingFolder)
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
// holding one folder per model, or per version of a runtime: what the
// uninstaller takes away when the owner ticks the models (ADR 0058).
// Nothing else in the models folder is the app's but the write probe.
var OwnFolders = []string{modelsDir, runtimeDir, llamaDir, ffmpegDir}

// WriteProbe is the part file the write test leaves when it cannot take
// it out.
const WriteProbe = ProbeName + partSuffix

// ModelDir and PackDir are where a model's and a pack's files go.
func ModelDir(root, id string) string { return filepath.Join(root, modelsDir, id) }

func PackDir(root, version string) string { return filepath.Join(root, runtimeDir, version) }

// EntryDir is where an entry's files go under root.
func EntryDir(root string, e CatalogueEntry) string {
	return filepath.Join(root, filepath.FromSlash(e.Folder()))
}

// Folder is the entry's folder in the models folder, with forward
// slashes: models/<ID> for a model, runtime/<version> for the GPU pack,
// llama-server/<version> for llama-server's download, ffmpeg/<version> for
// the video pack.
func (e CatalogueEntry) Folder() string {
	switch {
	case e.Kind != KindRuntime:
		return path.Join(modelsDir, e.ID)
	case slices.Contains(e.Roles, c.RoleServerRuntime):
		return path.Join(llamaDir, e.Version)
	case e.ForVideos():
		return path.Join(ffmpegDir, e.Version)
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
		return path.Join(e.Folder(), ArchiveDir, f.Name)
	}
	return path.Join(e.Folder(), f.Name)
}

// Where llama-server is kept: its download's folder in the models folder,
// llama-server\<version>\ (ADR 0059 §2).
const llamaDir = "llama-server"

// ffmpegDir is the video pack's folder in the models folder,
// ffmpeg\<version>\, which holds both programs and their libraries.
const ffmpegDir = "ffmpeg"

// ForVideos says the entry is the video pack.
func (e CatalogueEntry) ForVideos() bool { return slices.Contains(e.Roles, c.RoleVideoRuntime) }

// LlamaFile is llama-server's program in its download (the CUDA build for
// Windows: llama-server.exe).
var LlamaFile = program.File(llamaDir)

// ProgramThere says a program is at path, a file: llama-server before the
// app starts it.
func ProgramThere(path string) bool {
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// OwnFile is a file the app put in an entry's folder: a download, a file
// taken out of an archive, a licence text or a check image, with the
// SHA-256 it must have; or a file the app wrote itself (the manifest, the
// pack's record), which has none to check by.
type OwnFile struct {
	Path   string
	SHA256 string // "" for a file the app wrote
}

// OwnFiles lists an entry's files in dir.
func OwnFiles(e CatalogueEntry, dir string) []OwnFile {
	var out []OwnFile
	at := func(name string) string { return filepath.Join(dir, filepath.FromSlash(name)) }
	for _, f := range e.Files {
		if len(f.Extract) == 0 {
			out = append(out, OwnFile{Path: at(f.Name), SHA256: f.SHA256})
		}
		for _, x := range f.Extract {
			out = append(out, OwnFile{Path: at(x.To), SHA256: x.SHA256})
		}
	}
	for _, l := range e.Licences {
		if l.Embedded != "" {
			out = append(out, OwnFile{Path: at(l.Text), SHA256: l.SHA256})
		}
	}
	out = append(out, OwnFile{Path: at(ManifestName)})
	if e.Kind == KindRuntime {
		return append(out, OwnFile{Path: at(PackRecord)})
	}
	if sums, err := knownImageSums(); err == nil {
		for name, sum := range sums {
			out = append(out, OwnFile{Path: at("check/" + name), SHA256: sum[1]})
		}
	}
	if name, _, sum, err := knownFaceSum(); err == nil && e.Faces != nil {
		out = append(out, OwnFile{Path: at("check/" + name), SHA256: sum})
	}
	return out
}

// ManifestName is the entry as installed, kept beside the model's files.
const ManifestName = "manifest.json"

// FileExists says something is at path.
func FileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// ArchiveDir holds the archives' parts while they come.
const ArchiveDir = "download"

// PackRecord is the pack's files as checked: their size and time, so a
// check before load_runtime hashes again only a file that changed.
const PackRecord = "pack.json"

// HandDir is the folder an entry's files go in by hand: a model's own, or
// the pack's folder for its archives.
func HandDir(root string, e CatalogueEntry) string {
	if e.Kind == KindRuntime {
		return filepath.Join(EntryDir(root, e), ArchiveDir)
	}
	return EntryDir(root, e)
}

// partSuffix ends the temporary names.
const partSuffix = ".part"
