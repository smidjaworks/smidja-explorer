package datafolder

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sync"

	"reflib/internal/api"
	"reflib/internal/app/base"
)

// SessionFile is the name of the record in the data folder of how the app
// last ran (ADR 0046 §6): the running marker, which says whether it ended
// properly, and what the start-up window decided about a damaged library.db.
// The app deletes no file, so a clean end clears the marker in the file
// rather than taking the file away.
const SessionFile = "session.json"

// Session is what the record holds.
type Session struct {
	// PID is the copy of the app that runs, the running marker: set at
	// start, 0 after a clean end. One left behind by a copy that no longer
	// runs is an unclean end.
	PID int `json:"pid"`
	// Damaged says the last check of library.db failed: the next start
	// checks it in the start-up window.
	Damaged bool   `json:"damaged"`
	Problem string `json:"problem"` // the first problem found
	// OpenAnyway says the owner chose to open the damaged file: the next
	// start opens it without the window, with the background work paused,
	// and the start after that shows the window again.
	OpenAnyway bool `json:"openAnyway"`
	// RestoredMs is when the copy that took the damaged file's place was
	// made, until the first start after says so.
	RestoredMs int64 `json:"restoredMs"`
	// RestoreDroppedMs is when the copy of a restore the owner chose was
	// made, when the restore was dropped at the start because the copy was
	// gone, until the first start after says so (board 122).
	RestoreDroppedMs int64 `json:"restoreDroppedMs,omitempty"`
	// The last check that ended: when, its kind, and whether it passed.
	CheckedMs int64  `json:"checkedMs"`
	CheckKind string `json:"checkKind"`
	CheckOK   bool   `json:"checkOk"`
	// ImportPath is the export a new library is to be filled from: the
	// start-up window set the damaged file aside for it, and the app
	// offers its import once (ADR 0046 §6).
	ImportPath string `json:"importPath,omitempty"`
}

// sessionPath is the record's path in the data folder dir.
func sessionPath(dir string) string { return filepath.Join(dir, SessionFile) }

// ReadSession reads the record of the data folder dir; a folder without
// one holds an empty record. A record that does not parse is an error: a
// write cut short, so the end was not clean.
func ReadSession(dir string) (Session, error) {
	data, err := os.ReadFile(sessionPath(dir))
	if errors.Is(err, fs.ErrNotExist) {
		return Session{}, nil
	}
	if err != nil {
		return Session{}, err
	}
	var s Session
	err = json.Unmarshal(data, &s)
	return s, err
}

// save writes the record.
func (s Session) save(dir string) error {
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return base.WriteReplace(dir, sessionPath(dir), data)
}

// Running reports whether the copy of the app that set the running marker
// still runs: that copy has the data folder's databases open, and a start
// beside it checks, moves, updates and restores nothing.
func (s Session) Running(running func(pid int) bool) bool {
	return s.PID != 0 && running(s.PID)
}

// CheckReason says why library.db is checked in the start-up window, as an
// api.Check reason, or "" for no check there. running says whether a
// process runs; lastVersion is the version that last opened the library,
// read from it (empty when it could not be read); updateDue says the
// schema needs an update.
func (s Session) CheckReason(running func(pid int) bool, lastVersion, version string, updateDue bool) string {
	switch {
	case s.Running(running):
		return "" // that copy takes this start over
	case s.OpenAnyway && !updateDue:
		return ""
	case s.Damaged || s.OpenAnyway:
		return api.CheckDamaged
	case s.PID != 0:
		return api.CheckUnclean
	case updateDue || lastVersion != version:
		return api.CheckUpdated
	}
	return ""
}

// Sessions keeps the record of one data folder while the app runs; its
// changes are written at once.
type Sessions struct {
	dir string
	mu  sync.Mutex
	now Session
}

// OpenSessions reads the record of the data folder dir. One that does not
// parse starts empty.
func OpenSessions(dir string) *Sessions {
	s, _ := ReadSession(dir) // a record cut short is replaced
	return &Sessions{dir: dir, now: s}
}

// Now is the record as it stands.
func (k *Sessions) Now() Session {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.now
}

// Change changes the record and writes it.
func (k *Sessions) Change(change func(*Session)) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	change(&k.now)
	return k.now.save(k.dir)
}

// Begin sets the running marker for the process pid.
func (k *Sessions) Begin(pid int) error {
	return k.Change(func(s *Session) { s.PID = pid })
}

// noProcess is the running marker of a copy that no longer runs, whose
// process ID another program has now.
const noProcess = -1

// Orphaned corrects the running marker once this copy holds the single
// instance although the marked process runs: that process is no copy of the
// app, and the last one did not end properly. It reads the record again,
// since that copy may have ended meanwhile and cleared it.
func (k *Sessions) Orphaned() error {
	k.mu.Lock()
	defer k.mu.Unlock()
	marked := k.now.PID
	now, err := ReadSession(k.dir)
	if err == nil {
		k.now = now
	}
	if k.now.PID != marked {
		return nil
	}
	k.now.PID = noProcess
	return k.now.save(k.dir)
}

// End clears the running marker: the app ended properly.
func (k *Sessions) End() error {
	return k.Change(func(s *Session) { s.PID = 0 })
}
