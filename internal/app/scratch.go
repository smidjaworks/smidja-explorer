package app

import (
	"io"
	"log"
	"os"
	"path/filepath"
)

// The app's own scratch files (ADR 0050 §6), in the data folder: they never
// reach a folder of the owner's, and any an app that ended early left is
// removed at the next start.
//
//   - The export writes its file lines to a scratch first, since the header
//     before them counts what they name; only the export itself goes into
//     the folder the owner chose, through Files.CreateNew.
//   - A pasted image is written to a file for the worker to read, and
//     removed once it has (ADR 0055, board 72): the worker reads files, not
//     bytes.

// The names of the scratch files: an export's, a pasted image's.
const (
	scratchPattern = "export-*.scratch"
	pastedPattern  = "pasted-*.png"
)

// scratchDir is where the scratch files go: the data folder, or the
// system's temporary folder when there is none.
func (k *Core) scratchDir() string {
	if k.DataDir == "" {
		return os.TempDir()
	}
	return k.DataDir
}

// newScratch makes the scratch of one export.
func (k *Core) newScratch() (*os.File, error) {
	return os.CreateTemp(k.scratchDir(), scratchPattern)
}

// dropScratch closes and removes a scratch from newScratch.
func dropScratch(f *os.File) {
	_ = f.Close()
	_ = os.Remove(f.Name())
}

// copyScratch appends what a scratch holds, from its start, to w.
func copyScratch(w io.Writer, f *os.File) error {
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return err
	}
	_, err := io.Copy(w, f)
	return err
}

// newPasted writes a pasted image to a new file of its own and returns its
// path.
func (k *Core) newPasted(png []byte) (string, error) {
	f, err := os.CreateTemp(k.scratchDir(), pastedPattern)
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

// DropStaleScratch removes the scratch files an app that ended early left
// in the data folder: an export's, a pasted image's. Nothing uses one yet
// when it is called, at the start.
func DropStaleScratch(dataDir string) {
	dropStale(dataDir, scratchPattern, "an export's scratch")
	dropStale(dataDir, pastedPattern, "a pasted image's file")
}

// dropStale removes the files of the data folder that match pattern; what
// names them in the log.
func dropStale(dataDir, pattern, what string) {
	if dataDir == "" {
		return
	}
	stale, err := filepath.Glob(filepath.Join(dataDir, pattern))
	if err != nil {
		return
	}
	for _, p := range stale {
		if err := os.Remove(p); err != nil {
			log.Printf("scratch: %s left from an earlier run, %s: %v", what, p, err)
			continue
		}
		log.Printf("scratch: removed %s left from an earlier run, %s", what, filepath.Base(p))
	}
}
