package app

import (
	"log"
	"os"
	"path/filepath"
)

// A pasted image is written to a file of the app's own in the data folder,
// for the worker to read, and removed once it has (ADR 0055, board 72):
// the worker reads files, not bytes. Like the export's scratch (ADR 0050
// §6), it never reaches a folder of the owner's, and any left by an app
// that ended while reading is removed at the next start.

// pastedPattern names the files newPasted makes.
const pastedPattern = "pasted-*.png"

// newPasted writes a pasted image to a new file of its own in the data
// folder, or in the system's temporary folder when there is none, and
// returns its path.
func (k *Core) newPasted(png []byte) (string, error) {
	dir := k.DataDir
	if dir == "" {
		dir = os.TempDir()
	}
	f, err := os.CreateTemp(dir, pastedPattern)
	if err != nil {
		return "", err
	}
	_, err = f.Write(png)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		dropPasted(f.Name())
		return "", err
	}
	return f.Name(), nil
}

// dropPasted removes a file from newPasted.
func dropPasted(path string) {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		log.Printf("find similar: the pasted image's file in the data folder: %v", err)
	}
}

// DropStalePasted removes the pasted images' files an app that ended while
// reading one left in the data folder; nothing reads one yet at the start.
func DropStalePasted(dataDir string) {
	if dataDir == "" {
		return
	}
	stale, err := filepath.Glob(filepath.Join(dataDir, pastedPattern))
	if err != nil {
		return
	}
	for _, p := range stale {
		dropPasted(p)
	}
	if len(stale) > 0 {
		log.Printf("find similar: removed %d pasted images' files left from an earlier run", len(stale))
	}
}
