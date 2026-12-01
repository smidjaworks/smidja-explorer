package app

import (
	"io"
	"os"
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
	return os.CreateTemp(dir, "export-*.scratch")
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
