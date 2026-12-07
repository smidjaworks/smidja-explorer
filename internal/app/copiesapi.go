package app

import (
	"context"
	"log"
	"path/filepath"
	"slices"
	"time"

	"reflib/internal/api"
	"reflib/internal/sqlitedb/dbcopy"
)

// The restore of a copy of library.db (board 122): the owner chooses a copy
// in Settings, or with rl restore; it is written for the next start, and
// the start-up window puts it in the library's place before the library is
// opened. Nothing is changed while the app runs.

// List is every copy of library.db, of every kind, newest first.
func (u *Copies) List() ([]api.LibraryCopy, error) {
	all, err := dbcopy.List(u.path, dbcopy.Kinds...)
	if err != nil {
		return nil, err
	}
	out := make([]api.LibraryCopy, 0, len(all))
	for _, k := range slices.Backward(all) {
		out = append(out, copyOut(k))
	}
	return out, nil
}

// pending is the restore that waits; Path "" when none does, or when its
// copy is no longer there.
func (u *Copies) pending() (api.LibraryCopy, error) {
	p, err := dbcopy.ReadPending(filepath.Dir(u.path))
	if err != nil || !p.Waiting() {
		return api.LibraryCopy{}, err
	}
	k, ok := dbcopy.Of(u.path, p.Path, dbcopy.Kinds...)
	if !ok {
		return api.LibraryCopy{}, nil
	}
	return copyOut(k), nil
}

// RestoreAtNextStart writes the restore of the copy at path for the next
// start; a path that is no copy of library.db is refused.
func (u *Copies) RestoreAtNextStart(path string) (api.LibraryCopy, error) {
	k, ok := dbcopy.Of(u.path, path, dbcopy.Kinds...)
	if !ok {
		return api.LibraryCopy{}, errNoSuchCopy(path)
	}
	p := dbcopy.Pending{Path: k.Path, AskedMs: time.Now().UnixMilli()}
	if err := dbcopy.WritePending(filepath.Dir(u.path), p); err != nil {
		return api.LibraryCopy{}, withDetail(api.APIFileSystem, api.ReasonRestoreNotWritten, "Could not write the restore", err)
	}
	log.Printf("library copy: %s is restored at the next start", filepath.Base(k.Path))
	u.changed()
	return copyOut(k), nil
}

// CancelRestore clears a restore that waits.
func (u *Copies) CancelRestore() error {
	if err := dbcopy.WritePending(filepath.Dir(u.path), dbcopy.Pending{}); err != nil {
		return withDetail(api.APIFileSystem, api.ReasonRestoreNotWritten, "Could not cancel the restore", err)
	}
	log.Printf("library copy: the restore at the next start was cancelled")
	u.changed()
	return nil
}

// The Settings service answers the copies' calls too.
var _ api.CopiesAPI = (*SettingsService)(nil)

// LibraryCopies is the copies of library.db as the settings show them.
func (s *SettingsService) LibraryCopies() (api.LibraryCopies, error) {
	if s.core.Copies == nil {
		return api.LibraryCopies{}, errNotBuilt()
	}
	st, err := s.core.Copies.Status(context.Background())
	return st, storeError(err, errNotBuilt())
}

// SetLibraryCopies stores how often library.db is copied and how many
// copies are kept; an interval or a count the setting does not offer
// refuses both. A new interval takes effect at the next look; a smaller
// count at the next copy.
func (s *SettingsService) SetLibraryCopies(next api.CopySettings) error {
	ctx := context.Background()
	next, err := copySettingsIn(next)
	if err != nil {
		return err
	}
	if err := s.core.put(ctx, keyCopyEvery, next.Every); err != nil {
		return err
	}
	if err := s.core.put(ctx, keyCopyKeep, next.Keep); err != nil {
		return err
	}
	if s.core.Copies != nil {
		s.core.Copies.copyNext(ctx)
	}
	return nil
}

// CopyLibraryNow makes a copy of library.db now, in the background; its
// line of the Queue and library.copies follow it.
func (s *SettingsService) CopyLibraryNow() error {
	if s.core.Copies == nil {
		return errNotBuilt()
	}
	s.core.Copies.RunNow()
	return nil
}

// CopyList is every copy of library.db, newest first.
func (s *SettingsService) CopyList() ([]api.LibraryCopy, error) {
	if s.core.Copies == nil {
		return nil, errNotBuilt()
	}
	all, err := s.core.Copies.List()
	if err != nil {
		return nil, withDetail(api.APIFileSystem, api.ReasonCopiesUnread, "Could not list the copies", err)
	}
	return all, nil
}

// RestoreAtNextStart writes the restore of the copy at path for the next
// start; with restart the app quits and starts again now, as the tray's
// Quit and a start.
func (s *SettingsService) RestoreAtNextStart(path string, restart bool) error {
	if s.core.Copies == nil {
		return errNotBuilt()
	}
	if _, err := s.core.Copies.RestoreAtNextStart(path); err != nil {
		return err
	}
	if restart && s.core.Restart != nil {
		s.core.Restart()
	}
	return nil
}

// CancelRestore clears a restore that waits for the next start.
func (s *SettingsService) CancelRestore() error {
	if s.core.Copies == nil {
		return errNotBuilt()
	}
	return s.core.Copies.CancelRestore()
}

func errNoSuchCopy(path string) error {
	return fail(api.APINotFound, api.ReasonNoSuchCopy, "This is no copy of the library", map[string]string{api.ValuePath: path})
}
