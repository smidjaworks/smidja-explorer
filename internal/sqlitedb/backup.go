package sqlitedb

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// The copy made before a schema change is <file>.before-migration-<when>.bak
// beside the file, <when> in UTC to the millisecond, so the names sort in
// the order the copies were made. The last KeepBackups are kept.
const (
	backupInfix  = ".before-migration-"
	backupExt    = ".bak"
	backupLayout = "20060102T150405.000Z"
	// legacyBackupSuffix is the one copy older builds made; it counts as
	// the oldest.
	legacyBackupSuffix = ".before-migration.bak"
)

// KeepBackups is how many copies made before a schema change are kept for
// each file.
const KeepBackups = 3

// BackupGlob matches every copy made before a schema change in a folder.
const BackupGlob = "*.before-migration*.bak"

// BackupName is the name of the copy of the file at path made at a time.
func BackupName(path string, at time.Time) string {
	return path + backupInfix + at.UTC().Format(backupLayout) + backupExt
}

// Backups lists the copies of the file at path made before a schema change,
// the oldest first. A missing folder holds none.
func Backups(path string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Dir(path))
	if os.IsNotExist(err) {
		return []string{}, nil
	}
	if err != nil {
		return nil, err
	}
	base := filepath.Base(path)
	legacy, stamped := []string{}, []string{}
	for _, e := range entries {
		switch name := e.Name(); {
		case !e.Type().IsRegular():
		case name == base+legacyBackupSuffix:
			legacy = append(legacy, filepath.Join(filepath.Dir(path), name))
		case isStamped(base, name):
			stamped = append(stamped, filepath.Join(filepath.Dir(path), name))
		}
	}
	slices.Sort(stamped)
	return append(legacy, stamped...), nil
}

// isStamped reports whether name is a copy of base with a time in its name.
func isStamped(base, name string) bool {
	when, ok := strings.CutPrefix(name, base+backupInfix)
	if !ok {
		return false
	}
	when, ok = strings.CutSuffix(when, backupExt)
	if !ok {
		return false
	}
	_, err := time.Parse(backupLayout, when)
	return err == nil
}

// NewestBackup is the copy of the file at path made last; empty when there
// is none.
func NewestBackup(path string) (string, error) {
	all, err := Backups(path)
	if err != nil || len(all) == 0 {
		return "", err
	}
	return all[len(all)-1], nil
}

// nextBackupName is the name for a new copy: now, or a millisecond after the
// newest copy when a clock set back or a quick second change would sort the
// new one before it.
func nextBackupName(path string, now time.Time) (string, error) {
	newest, err := NewestBackup(path)
	if err != nil {
		return "", err
	}
	if when, ok := backupTime(path, newest); ok && !now.After(when) {
		now = when.Add(time.Millisecond)
	}
	return BackupName(path, now), nil
}

// backupTime is the time in a stamped copy's name.
func backupTime(path, backup string) (time.Time, bool) {
	when, ok := strings.CutPrefix(backup, path+backupInfix)
	if !ok {
		return time.Time{}, false
	}
	t, err := time.Parse(backupLayout, strings.TrimSuffix(when, backupExt))
	return t, err == nil
}
