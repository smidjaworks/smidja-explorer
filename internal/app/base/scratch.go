package base

import (
	"io"
	"os"
	"path/filepath"

	"reflib/internal/datafiles"
	"reflib/internal/transfer"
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
//   - A picture dragged from a web browser (board 136) is written to a
//     file for the transfer to copy into the folder it was dropped on, and
//     removed once the transfer has ended: the transfer's clash question
//     and its step of undo then hold for it as for any copy. After a
//     failure it stays for "Try these again", until that has worked or the next
//     start.
//   - A package downloaded from a market source (ADR 0076) is written to
//     a file for the package check and the review a file has, and removed
//     once it is installed or forgotten.
//   - A stand-in, the picture an adapter makes of a file the worker does
//     not decode (ADR 0056), is written to standins\ for the worker to read,
//     and removed a minute after its last use (standins.go). The pieces of a
//     video's preview are there only while it is made (ADR 0082 §3).
//
// The data folder may be one the owner chose, with files of theirs in it:
// a file left from an earlier run is removed only when datafiles names it,
// by the app's own prefix and the digits os.CreateTemp gives it, and a
// file of anyone else's under standins\ is left and logged.

// The names of the scratch files: an export's, a pasted image's.
const (
	ScratchPattern = datafiles.ExportPattern
	PastedPattern  = datafiles.PastedPattern
)

// ScratchDir is where the scratch files go: the data folder, or the
// system's temporary folder when there is none.
func (k *Base) ScratchDir() string {
	if k.DataDir == "" {
		return os.TempDir()
	}
	return k.DataDir
}

// NewScratch makes the scratch of one export.
func (k *Base) NewScratch() (*os.File, error) {
	return os.CreateTemp(k.ScratchDir(), ScratchPattern)
}

// DropScratch closes and removes a scratch from NewScratch.
func DropScratch(f *os.File) {
	_ = f.Close()
	_ = os.Remove(f.Name())
}

// CopyScratch appends what a scratch holds, from its start, to w.
func CopyScratch(w io.Writer, f *os.File) error {
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return err
	}
	_, err := io.Copy(w, f)
	return err
}

// WriteScratch writes bytes to a new scratch file of its own, named by
// pattern, and returns its path: a pasted image for the worker, a picture
// from a browser for the transfer.
func (k *Base) WriteScratch(pattern string, data []byte) (string, error) {
	f, err := os.CreateTemp(k.ScratchDir(), pattern)
	if err != nil {
		return "", err
	}
	_, err = f.Write(data)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		DropScratchFile(f.Name())
		return "", err
	}
	return f.Name(), nil
}

// DropScratchFile removes a scratch file of writeScratch; one already
// gone is no matter.
func DropScratchFile(path string) {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		logger.Error("a scratch file in the data folder", "err", err)
	}
}

// StandInsFolder is the data folder's folder of stand-ins (ADR 0056): the
// pictures adapters made of files the worker does not decode, for the
// worker to read.
const StandInsFolder = datafiles.StandInsFolder

// WriteStandIn writes a stand-in's bytes to a new file name in dir, made
// when missing, and returns its path.
func WriteStandIn(dir, name string, data []byte) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, name)
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return "", err
	}
	_, err = f.Write(data)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		DropStandIn(path)
		return "", err
	}
	return path, nil
}

// MakeStandIn has write make the stand-in name in dir, for a program that
// writes the file itself, and gives its path and size. One that failed
// leaves nothing.
func MakeStandIn(dir, name string, write func(path string) error) (string, int64, error) {
	path, err := StandInPlace(dir, name)
	if err != nil {
		return "", 0, err
	}
	err = write(path)
	if err == nil {
		var info os.FileInfo
		if info, err = os.Stat(path); err == nil {
			return path, info.Size(), nil
		}
	}
	DropStandIn(path)
	return "", 0, err
}

// StandInPlace is the path of name in dir, the folder made when missing.
func StandInPlace(dir, name string) (string, error) {
	return filepath.Join(dir, name), os.MkdirAll(dir, 0o755)
}

// ReadStandIn is what a program wrote beside the stand-ins, refused over most
// bytes.
func ReadStandIn(path string, most int64) (data []byte, fits bool, err error) {
	info, err := os.Stat(path)
	if err != nil || info.Size() > most {
		return nil, false, err
	}
	data, err = os.ReadFile(path)
	return data, err == nil, err
}

// DropStandIn removes a stand-in's file.
func DropStandIn(path string) {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		logger.Error("stand-ins", "err", err)
	}
}

// DropStandIns removes every stand-in in dir: at shutdown, and at the
// start for those an app that ended early left. A file the app did not
// name is not a stand-in: it stays, and the log says so.
func DropStandIns(dir string) {
	left, err := filepath.Glob(filepath.Join(dir, "*"))
	if err != nil {
		return
	}
	for _, p := range left {
		if datafiles.In(StandInsFolder, filepath.Base(p)) != datafiles.StandIn {
			logger.Warn("stand-ins: not the app's; it stays", "path", p)
			continue
		}
		DropStandIn(p)
	}
}

// DropStaleScratch removes the scratch files an app that ended early left
// in the data folder: an export's, a pasted image's, a browser's picture, a
// market's package, the stand-ins. Nothing uses one yet when it is called,
// at the start.
func DropStaleScratch(dataDir string) {
	dropStale(dataDir, ScratchPattern, "an export's scratch")
	dropStale(dataDir, PastedPattern, "a pasted image's file")
	dropStale(dataDir, datafiles.WebPattern, "a picture dragged from a browser")
	dropStale(dataDir, datafiles.MarketPattern, "a package downloaded from a market source")
	if dataDir != "" {
		DropStandIns(filepath.Join(dataDir, StandInsFolder))
	}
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
		if !datafiles.ScratchFile(filepath.Base(p)) {
			continue // a name like the app's, not one it gave
		}
		if err := os.Remove(p); err != nil {
			logger.Warn("scratch: a file left from an earlier run", "what", what, "path", p, "err", err)
			continue
		}
		logger.Info("scratch: removed a file left from an earlier run", "what", what, "file", filepath.Base(p))
	}
}

// WebEnded removes the scratch files of a transfer of a picture from a
// browser once nothing needs them: it was copied, skipped or cancelled.
func (k *Base) WebEnded(r transfer.Request) {
	for _, p := range r.Sources {
		if filepath.Dir(p) == filepath.Clean(k.ScratchDir()) && datafiles.ScratchFile(filepath.Base(p)) {
			DropScratchFile(p)
		}
	}
}
