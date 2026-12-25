package sqlitedb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

// The lock of the migrations is a row Bun writes in the file and takes out
// when it is done. It does not go with the process: a start killed during
// an update left it behind, and so did every copy made before a schema
// change by a build that copied the row with the rest. Such a file could
// never be opened again. So a row whose writer is gone is cleared, and a
// copy is written without it.

// locksTable is where Bun writes the lock of the migrations.
const locksTable = "bun_migration_locks"

// lockMigrations takes the lock of the migrations. A lock already there is
// cleared first when nothing else has the file open.
func lockMigrations(ctx context.Context, db *bun.DB, m *migrate.Migrator) error {
	taken := m.Lock(ctx)
	if taken == nil {
		return nil
	}
	cleared, err := clearStaleLock(ctx, db)
	if err != nil {
		return errors.Join(taken, err)
	}
	if !cleared {
		return taken // it failed for another reason than a lock there
	}
	logger.Warn("a migration lock left by a start that was cut short is cleared")
	return m.Lock(ctx)
}

// clearStaleLock removes the lock of the migrations when no other
// connection, of this process or another, has the file open, and says
// whether there was one. Whoever holds the lock has the file open in WAL
// mode, and such a connection keeps a shared lock of the system on it,
// which goes with its process and which SQLite needs gone to leave WAL
// mode. db must hold no other connection than the one it uses here.
func clearStaleLock(ctx context.Context, db *bun.DB) (cleared bool, err error) {
	conn, err := db.Conn(ctx)
	if err != nil {
		return false, err
	}
	defer conn.Close()
	var rows int
	if err := conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+locksTable).Scan(&rows); err != nil || rows == 0 {
		return false, err
	}
	if err := setJournal(ctx, conn, journalDelete); err != nil {
		return false, fmt.Errorf("the file is open elsewhere: %w", err)
	}
	defer func() {
		if werr := setJournal(context.WithoutCancel(ctx), conn, journalWAL); err == nil {
			err = werr
		}
	}()
	return true, deleteLockAlone(ctx, conn)
}

// deleteLockAlone removes the lock in a transaction no other connection can
// read or write beside. One that opened the file since it left WAL mode has
// put it back in that mode, where a transaction does not keep readers out:
// the lock may then be its own, and stays.
func deleteLockAlone(ctx context.Context, conn bun.Conn) (err error) {
	if _, err := conn.ExecContext(ctx, "BEGIN EXCLUSIVE"); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_, _ = conn.ExecContext(context.WithoutCancel(ctx), "ROLLBACK")
		}
	}()
	var mode string
	if err := conn.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&mode); err != nil {
		return err
	}
	if !strings.EqualFold(mode, journalDelete) {
		return errors.New("the file was opened elsewhere meanwhile")
	}
	if _, err := conn.ExecContext(ctx, "DELETE FROM "+locksTable); err != nil {
		return err
	}
	_, err = conn.ExecContext(ctx, "COMMIT")
	return err
}

// unlockCopy removes the lock of the migrations from the copy at path,
// which was made while the file it copies was locked. It leaves nothing
// beside the copy: the copy is not in WAL mode.
func unlockCopy(ctx context.Context, path string) error {
	sqldb, err := sql.Open("sqlite", fileURI(path, url.Values{"mode": {"rw"}}))
	if err != nil {
		return err
	}
	_, err = sqldb.ExecContext(ctx, "DELETE FROM "+locksTable)
	return errors.Join(err, sqldb.Close())
}
