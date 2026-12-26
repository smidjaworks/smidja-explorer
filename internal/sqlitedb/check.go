package sqlitedb

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/uptrace/bun"
	"modernc.org/sqlite"
)

// ErrDamaged means a check of a database file found it damaged (ADR 0046).
var ErrDamaged = errors.New("the database file is damaged")

// DamagedError is ErrDamaged with the file and the first problem found, as
// SQLite words it.
type DamagedError struct {
	Path  string
	First string
}

func (e *DamagedError) Error() string { return fmt.Sprintf("check %s: %s", e.Path, e.First) }

func (e *DamagedError) Is(target error) bool { return target == ErrDamaged }

// FirstProblem is the first problem a failed check found: SQLite's words
// for a damaged file, or the error itself for a check that could not run.
func FirstProblem(err error) string {
	if d, ok := errors.AsType[*DamagedError](err); ok {
		return d.First
	}
	if err == nil {
		return ""
	}
	return err.Error()
}

// IsCorrupt reports whether SQLite said a file is damaged or not a database
// at all.
func IsCorrupt(err error) bool {
	var e *sqlite.Error
	if !errors.As(err, &e) {
		return errors.Is(err, ErrDamaged)
	}
	switch e.Code() & 0xff {
	case codeCorrupt, codeNotADB:
		return true
	}
	return false
}

// QuickCheck opens a database file that must exist and runs SQLite's quick
// check on it. It is how a copy of a database is proved whole before the app
// uses it (moving the data folder, ADR 0017). The check does not change the
// schema; opening a copy with its journal may fold the journal in. A file
// found damaged is a *DamagedError.
func QuickCheck(ctx context.Context, path string) error {
	if err := mustBeFile(path); err != nil {
		return err
	}
	db, err := Connect(path)
	if err != nil {
		return err
	}
	defer db.Close()
	return checkRows(ctx, db, path, "PRAGMA quick_check")
}

// QuickCheckReadOnly is QuickCheck on a read connection: nothing in the
// file is changed. It is the check of library.db at start and in the
// background (ADR 0046).
func QuickCheckReadOnly(ctx context.Context, path string) error {
	db, err := ConnectReadOnly(path)
	if err != nil {
		return err
	}
	defer db.Close()
	return checkRows(ctx, db, path, "PRAGMA quick_check")
}

// quickCheckCopy is the quick check of a copy made before a migration,
// which is never written: it leaves nothing beside the copy.
func quickCheckCopy(ctx context.Context, path string) error {
	db, err := connectImmutable(path)
	if err != nil {
		return err
	}
	defer db.Close()
	return checkRows(ctx, db, path, "PRAGMA quick_check")
}

// ForeignKeyCheck fails with a *DamagedError when a row points at a row
// that is not there: the check of the links between rows after a migration.
func ForeignKeyCheck(ctx context.Context, path string) error {
	db, err := ConnectReadOnly(path)
	if err != nil {
		return err
	}
	defer db.Close()
	rows, err := db.QueryContext(ctx, "PRAGMA foreign_key_check")
	if err != nil {
		return checkFailed(path, err)
	}
	defer rows.Close()
	if rows.Next() {
		var table, parent string
		var rowid, fk any
		if err := rows.Scan(&table, &rowid, &parent, &fk); err != nil {
			return checkFailed(path, err)
		}
		return &DamagedError{Path: path, First: fmt.Sprintf("row %v of %s points at no row of %s", rowid, table, parent)}
	}
	return rows.Err()
}

// mustBeFile fails unless path is a regular file.
func mustBeFile(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s is not a file", path)
	}
	return nil
}

// checkRows runs a check pragma, which answers "ok" alone or the problems
// it found, one to a row.
func checkRows(ctx context.Context, db *bun.DB, path, pragma string, args ...any) error {
	rows, err := db.QueryContext(ctx, pragma, args...)
	if err != nil {
		return checkFailed(path, err)
	}
	defer rows.Close()
	var said []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			return checkFailed(path, err)
		}
		said = append(said, line)
	}
	if err := rows.Err(); err != nil {
		return checkFailed(path, err)
	}
	if len(said) != 1 || said[0] != "ok" {
		return &DamagedError{Path: path, First: firstLine(said)}
	}
	return nil
}

// checkFailed is a check that could not run: damage when SQLite says so.
func checkFailed(path string, err error) error {
	if IsCorrupt(err) {
		return &DamagedError{Path: path, First: err.Error()}
	}
	return fmt.Errorf("check %s: %w", path, err)
}

// firstLine is the first problem a check listed.
func firstLine(said []string) string {
	if len(said) == 0 {
		return "no answer"
	}
	return strings.TrimSpace(said[0])
}
