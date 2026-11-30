package sqlitedb

import (
	"context"
	"fmt"
	"strings"

	"github.com/uptrace/bun"
)

// autoVacuumIncremental is what PRAGMA auto_vacuum reads for INCREMENTAL.
const autoVacuumIncremental = 2

// applyLayout gives the file the schema's page size and vacuum mode when it
// has others. A page size cannot change while the file is in WAL mode, so the
// file goes to DELETE mode, takes the settings, is rebuilt by VACUUM and goes
// back to WAL, all on one connection: the only one open, as Open calls this
// first. On a new file the rebuild costs nothing; on a full one it copies
// the file once (ADR 0031).
func (s Schema) applyLayout(ctx context.Context, db *bun.DB) error {
	if s.PageSize == 0 && !s.IncrementalVacuum {
		return nil
	}
	if !validPageSize(s.PageSize) {
		return fmt.Errorf("page size %d: not a power of two from 512 to 65536", s.PageSize)
	}
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if ok, err := s.hasLayout(ctx, conn); err != nil || ok {
		return err
	}
	return s.relayout(ctx, conn)
}

// validPageSize reports whether SQLite takes n as a page size; 0 keeps the
// file's.
func validPageSize(n int) bool {
	return n == 0 || (n >= 512 && n <= 65536 && n&(n-1) == 0)
}

// hasLayout reports whether the file already has the schema's settings.
func (s Schema) hasLayout(ctx context.Context, conn bun.Conn) (bool, error) {
	var size, vacuum int
	if err := conn.QueryRowContext(ctx, "PRAGMA page_size").Scan(&size); err != nil {
		return false, err
	}
	if err := conn.QueryRowContext(ctx, "PRAGMA auto_vacuum").Scan(&vacuum); err != nil {
		return false, err
	}
	sizeOK := s.PageSize == 0 || size == s.PageSize
	vacuumOK := !s.IncrementalVacuum || vacuum == autoVacuumIncremental
	return sizeOK && vacuumOK, nil
}

// relayout rebuilds the file with the schema's settings, and leaves it in
// WAL mode even when a step fails.
func (s Schema) relayout(ctx context.Context, conn bun.Conn) (err error) {
	if err := setJournal(ctx, conn, journalDelete); err != nil {
		return fmt.Errorf("leave WAL mode to change the page size: %w", err)
	}
	defer func() {
		if werr := setJournal(ctx, conn, journalWAL); err == nil {
			err = werr
		}
	}()
	steps := []string{}
	if s.PageSize != 0 {
		steps = append(steps, fmt.Sprintf("PRAGMA page_size = %d", s.PageSize))
	}
	if s.IncrementalVacuum {
		steps = append(steps, "PRAGMA auto_vacuum = INCREMENTAL")
	}
	for _, step := range append(steps, "VACUUM") {
		if _, err := conn.ExecContext(ctx, step); err != nil {
			return fmt.Errorf("%s: %w", step, err)
		}
	}
	return nil
}

// The journal modes the layout switches between.
const (
	journalDelete = "delete"
	journalWAL    = "wal"
)

// setJournal sets the connection's journal mode and checks SQLite took it.
func setJournal(ctx context.Context, conn bun.Conn, mode string) error {
	query := "PRAGMA journal_mode = DELETE"
	if mode == journalWAL {
		query = "PRAGMA journal_mode = WAL"
	}
	var got string
	if err := conn.QueryRowContext(ctx, query).Scan(&got); err != nil {
		return err
	}
	if !strings.EqualFold(got, mode) {
		return fmt.Errorf("the journal mode stayed %s", got)
	}
	return nil
}
