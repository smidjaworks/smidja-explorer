package app

import (
	"io"
	"log"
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
//     and its step of undo then hold for it as for any copy.
//   - A stand-in, the picture an adapter makes of a file the worker does
//     not decode (ADR 0056), is written to standins\ for the worker to read,
//     and removed a minute after its last use (standins.go).
//
// The data folder may be one the owner chose, with files of theirs in it:
// a file left from an earlier run is removed only when datafiles names it,
// by the app's own prefix and the digits os.CreateTemp gives it, and a
// file of anyone else's under standins\ is left and logged.

// The names of the scratch files: an export's, a pasted image's.
const (
	scratchPattern = datafiles.ExportPattern
	pastedPattern  = datafiles.PastedPattern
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

// standInsFolder is the data folder's folder of stand-ins (ADR 0056): the
// pictures adapters made of files the worker does not decode, for the
// worker to read.
const standInsFolder = datafiles.StandInsFolder

// writeStandIn writes a stand-in's bytes to a new file name in dir, made
// when missing, and returns its path.
func writeStandIn(dir, name string, data []byte) (string, error) {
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
		dropStandIn(path)
		return "", err
	}
	return path, nil
}

// dropStandIn removes a stand-in's file.
func dropStandIn(path string) {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		log.Printf("stand-ins: %v", err)
	}
}

// dropStandIns removes every stand-in in dir: at shutdown, and at the
// start for those an app that ended early left. A file the app did not
// name is not a stand-in: it stays, and the log says so.
func dropStandIns(dir string) {
	left, err := filepath.Glob(filepath.Join(dir, "*"))
	if err != nil {
		return
	}
	for _, p := range left {
		if datafiles.In(standInsFolder, filepath.Base(p)) != datafiles.StandIn {
			log.Printf("stand-ins: %s is not the app's; it stays", p)
			continue
		}
		dropStandIn(p)
	}
}

// DropStaleScratch removes the scratch files an app that ended early left
// in the data folder: an export's, a pasted image's, the stand-ins. Nothing
// uses one yet when it is called, at the start.
func DropStaleScratch(dataDir string) {
	dropStale(dataDir, scratchPattern, "an export's scratch")
	dropStale(dataDir, pastedPattern, "a pasted image's file")
	if dataDir != "" {
		dropStandIns(filepath.Join(dataDir, standInsFolder))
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
			log.Printf("scratch: %s left from an earlier run, %s: %v", what, p, err)
			continue
		}
		log.Printf("scratch: removed %s left from an earlier run, %s", what, filepath.Base(p))
	}
}

// newWebScratch writes a picture to a scratch file of its own and returns
// its path.
func (k *Core) newWebScratch(data []byte) (string, error) {
	f, err := os.CreateTemp(k.scratchDir(), datafiles.WebPattern)
	if err != nil {
		return "", err
	}
	_, err = f.Write(data)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		dropScratchFile(f.Name())
		return "", err
	}
	return f.Name(), nil
}

// webCopied removes the scratch files of a transfer of a picture from a
// browser once it has ended, copied or not.
func (k *Core) webCopied(r transfer.Request) {
	for _, p := range r.Sources {
		if filepath.Dir(p) == filepath.Clean(k.scratchDir()) && datafiles.ScratchFile(filepath.Base(p)) {
			dropScratchFile(p)
		}
	}
}

// dropScratchFile removes a scratch file; one already gone is no matter.
func dropScratchFile(path string) {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		log.Printf("a scratch file in the data folder: %v", err)
	}
}
