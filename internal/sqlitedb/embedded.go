package sqlitedb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Embedded is a SQLite database that a file of the owner's carries inside
// it, opened from its bytes in memory and read only: Clip Studio Paint's
// .clip keeps its canvas preview in one (ADR 0056). It is not one of the
// app's database files: nothing is written to disk, it has no schema of
// ours and is never migrated. Its bytes are untrusted, so the connection
// is in SQLite's defensive mode, trusts no function its schema names,
// checks the size of every cell it reads and runs only queries; a query
// stops when its context ends.
type Embedded struct {
	db   *sql.DB
	conn *sql.Conn
}

// embeddedDSN is an empty database in memory, opened defensively; the
// bytes replace it.
const embeddedDSN = "file::memory:?_defensive=1&_pragma=trusted_schema(0)&_pragma=cell_size_check(1)"

// deserializer is what modernc's connection offers to load a database's
// bytes.
type deserializer interface{ Deserialize(buf []byte) error }

// OpenEmbedded opens data, the bytes of a whole SQLite database, in memory.
// SQLite copies them; data is not kept.
func OpenEmbedded(ctx context.Context, data []byte) (*Embedded, error) {
	if len(data) == 0 {
		return nil, errors.New("an empty database")
	}
	db, err := sql.Open("sqlite", embeddedDSN)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // each connection to :memory: is a database of its own
	e := &Embedded{db: db}
	if err := e.load(ctx, data); err != nil {
		_ = e.Close()
		return nil, err
	}
	return e, nil
}

// load puts data in place of the connection's empty database and allows
// it queries only.
func (e *Embedded) load(ctx context.Context, data []byte) error {
	conn, err := e.db.Conn(ctx)
	if err != nil {
		return err
	}
	e.conn = conn
	err = conn.Raw(func(dc any) error {
		d, ok := dc.(deserializer)
		if !ok {
			return errors.New("the SQLite driver cannot load a database from memory")
		}
		return d.Deserialize(data)
	})
	if err != nil {
		return fmt.Errorf("load the embedded database: %w", err)
	}
	_, err = conn.ExecContext(ctx, "PRAGMA query_only = 1")
	return err
}

// QueryContext runs a query that returns rows.
func (e *Embedded) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return e.conn.QueryContext(ctx, query, args...)
}

// QueryRowContext runs a query that returns at most one row.
func (e *Embedded) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return e.conn.QueryRowContext(ctx, query, args...)
}

// Close frees the database.
func (e *Embedded) Close() error {
	var err error
	if e.conn != nil {
		err = e.conn.Close()
	}
	return errors.Join(err, e.db.Close())
}
