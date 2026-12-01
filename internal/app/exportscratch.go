package app

import (
	"io"
	"log"
	"os"
	"path/filepath"
)

// The export writes its file lines to a scratch file first, since the
// header before them counts what they name. The scratch is the app's own
// file, in the data folder, made new for each export and removed when the
// export ends (ADR 0050 §6); only the export itself goes into the folder
// the owner chose, through Files.CreateNew.

// newScratch makes the scratch of one export in the data folder, or in the
// system's temporary folder when there is none.
func (k *Core) newScratch() (*os.File, error) {
	dir := k.DataDir
	if dir == "" {
		dir = os.TempDir()
	}
	return os.CreateTemp(dir, scratchPattern)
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

// scratchPattern names the scratches newScratch makes.
const scratchPattern = "export-*.scratch"

// DropStaleScratch removes the scratches an export left in the data folder
// when the app ended in the middle of it: they are the app's own (ADR 0050
// §6), and no export runs yet when it is called, at the start.
func DropStaleScratch(dataDir string) {
	if dataDir == "" {
		return
	}
	stale, err := filepath.Glob(filepath.Join(dataDir, scratchPattern))
	if err != nil {
		return
	}
	for _, p := range stale {
		if err := os.Remove(p); err != nil {
			log.Printf("export: the scratch %s left by an export that ended early: %v", p, err)
			continue
		}
		log.Printf("export: removed the scratch %s left by an export that ended early", filepath.Base(p))
	}
}
