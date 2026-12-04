package dbcopy

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"reflib/internal/smallfile"
)

// PendingFile is the record in the data folder of the restore the owner
// chose: the start-up window puts that copy in the file's place at the next
// start, before the file is opened (board 122). The app deletes no file, so
// a restore done or cancelled leaves an empty record.
const PendingFile = "restore.json"

// Pending is a restore waiting for the next start.
type Pending struct {
	// Path is the copy to put in the file's place; "" when none waits.
	Path string `json:"path"`
	// AskedMs is when the owner chose it, in Unix milliseconds.
	AskedMs int64 `json:"askedMs,omitempty"`
}

// Waiting says whether a restore waits.
func (p Pending) Waiting() bool { return p.Path != "" }

// ReadPending reads the record of the data folder dir; a folder without
// one, or a record that does not parse, holds none.
func ReadPending(dir string) (Pending, error) {
	data, err := os.ReadFile(filepath.Join(dir, PendingFile))
	if errors.Is(err, fs.ErrNotExist) {
		return Pending{}, nil
	}
	if err != nil {
		return Pending{}, err
	}
	var p Pending
	if json.Unmarshal(data, &p) != nil {
		p = Pending{} // a write cut short: no restore
	}
	return p, nil
}

// WritePending writes the record of the data folder dir whole, through
// smallfile, the one writer of the data folder's small files (ADR 0050 §6). The zero Pending cancels a restore.
func WritePending(dir string, p Pending) error {
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return smallfile.Write(dir, filepath.Join(dir, PendingFile), data)
}
