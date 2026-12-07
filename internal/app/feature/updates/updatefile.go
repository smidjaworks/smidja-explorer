package updates

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"

	"reflib/internal/api"
	"reflib/internal/app/base"
	"reflib/internal/datafiles"
	"reflib/internal/models/fetch"
	"reflib/internal/platform/program"
	"reflib/internal/uninstall"
)

// The app's own files of an update (ADR 0058), in the data folder: the
// installer downloaded into updates\, and update.json, written before the
// installer runs and read at the next start to say how it went. Both are
// the app's; at each start the installers left in updates\ are removed,
// by their names, and the folder too when that leaves it empty. A file of
// anyone else's there stays, and the log says so.

const (
	updateDirName     = datafiles.UpdatesFolder
	updatePendingName = datafiles.UpdatePending
	// installerResultName is what the installer writes (ADR 0058).
	installerResultName = uninstall.ResultName
)

// uninstallerName is what the installer writes beside the app (ADR 0058),
// uninstall.exe on Windows: a copy without it runs from a folder of its own
// (portable).
var uninstallerName = program.File("uninstall")

// pendingUpdate is update.json: the versions from and to, the installer
// run, its notes for What's new, and when it was started.
type pendingUpdate struct {
	From      string `json:"from"`
	To        string `json:"to"`
	File      string `json:"file"`
	Notes     string `json:"notes"`
	StartedMs int64  `json:"startedMs"`
}

// InstalledCopy says whether the app beside exeDir was installed by its
// installer, which can update it; false for a portable folder.
func InstalledCopy(exeDir string) bool {
	_, err := os.Stat(filepath.Join(exeDir, uninstallerName))
	return err == nil
}

// updateFilePath is where a release's installer is downloaded to.
func updateFilePath(dataDir, name string) string {
	return filepath.Join(dataDir, updateDirName, filepath.Base(name))
}

// partSize is how many bytes a download of path has in its part.
func partSize(path string) int64 {
	if info, err := os.Stat(fetch.PartName(path)); err == nil {
		return info.Size()
	}
	return 0
}

// dropUpdatePart throws away a download of path, whole or in part.
func dropUpdatePart(path string) {
	for _, p := range []string{path, fetch.PartName(path)} {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			log.Printf("updates: removing %s: %v", p, err)
		}
	}
}

// clearUpdateFiles removes from updates\ the installers an earlier run
// left, whole or in part, and the folder when nothing else is in it.
func clearUpdateFiles(dataDir string) {
	if dataDir == "" {
		return
	}
	dir := filepath.Join(dataDir, updateDirName)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() || datafiles.In(updateDirName, e.Name()) != datafiles.Installer {
			log.Printf("updates: %s is not the app's; it stays", filepath.Join(dir, e.Name()))
			continue
		}
		if err := os.Remove(filepath.Join(dir, e.Name())); err != nil {
			log.Printf("updates: removing %s: %v", e.Name(), err)
		}
	}
	if left, err := os.ReadDir(dir); err == nil && len(left) == 0 {
		_ = os.Remove(dir) // empty: only a folder with nothing in it goes
	}
}

// writePending writes update.json before the installer runs.
func writePending(dataDir string, p pendingUpdate) error {
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return base.WriteReplace(dataDir, filepath.Join(dataDir, updatePendingName), data)
}

// checkInstaller hashes the installer again right before it runs: the
// file sat in the data folder since its download was checked, maybe for
// hours, and is run only when it still has the SHA-256 want.
func checkInstaller(path, want string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	if got := hex.EncodeToString(h.Sum(nil)); !strings.EqualFold(got, want) {
		return &checkError{expected: want, got: got}
	}
	return nil
}

// installerResult is installer-result.json, which the installer writes in
// the data folder after the app's own update (ADR 0058).
type installerResult struct {
	Code    int    `json:"code"`
	Version string `json:"version"`
	AtMs    int64  `json:"atMs"`
}

// installerReasons are the installer's exit codes for an update that did
// not go in.
var installerReasons = map[int]string{
	1: api.UpdateCancelled,
	2: api.UpdateAppOpen,
	3: api.UpdateNewerThere,
	4: api.UpdateNoFiles,
}

// takeJSON reads a JSON file of the data folder into v and removes it;
// false when there is none or it does not read.
func takeJSON(path string, v any) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	if err := os.Remove(path); err != nil {
		log.Printf("updates: removing %s: %v", path, err)
	}
	return json.Unmarshal(data, v) == nil
}

// readOutcome reads update.json and the installer's result, when there
// are, and removes them (board 120, 8, 16). The install went when this is
// the version it went to and the installer did not say otherwise; else
// the installer's exit code says why not, when it wrote one.
func readOutcome(dataDir, version string) api.UpdateOutcome {
	if dataDir == "" {
		return api.UpdateOutcome{}
	}
	var p pendingUpdate
	pending := takeJSON(filepath.Join(dataDir, updatePendingName), &p)
	var res installerResult
	told := takeJSON(filepath.Join(dataDir, installerResultName), &res)
	if !pending || p.To == "" {
		return api.UpdateOutcome{} // the owner ran an installer: not the app's update
	}
	out := api.UpdateOutcome{State: api.UpdateNotInstall, From: p.From, To: p.To, Notes: p.Notes}
	switch {
	case told && res.Code != 0:
		out.Reason = installerReasons[res.Code]
	case p.To == version:
		out.State = api.UpdateInstalled
	}
	return out
}
