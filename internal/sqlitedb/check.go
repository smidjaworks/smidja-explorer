package sqlitedb

import (
	"context"
	"fmt"
	"os"
)

// QuickCheck opens a database file that must exist and runs SQLite's quick
// check on it. It is how a copy of a database is proved whole before the app
// uses it (moving the data folder, ADR 0017). The check does not change the
// schema; opening a copy with its journal may fold the journal in.
func QuickCheck(ctx context.Context, path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s is not a file", path)
	}
	db, err := Connect(path)
	if err != nil {
		return err
	}
	defer db.Close()
	rows, err := db.QueryContext(ctx, "PRAGMA quick_check")
	if err != nil {
		return fmt.Errorf("check %s: %w", path, err)
	}
	defer rows.Close()
	var said []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			return fmt.Errorf("check %s: %w", path, err)
		}
		said = append(said, line)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("check %s: %w", path, err)
	}
	if len(said) != 1 || said[0] != "ok" {
		return fmt.Errorf("check %s: %v", path, said)
	}
	return nil
}
