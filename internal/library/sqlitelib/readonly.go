package sqlitelib

import (
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/sqlitedb"
)

// OpenReadOnly opens a library file that must be there, for reading only:
// its schema is not brought up to date and nothing in it can change. The
// start reads the version that last opened it (app.lastVersion) before it
// decides whether to check the file (ADR 0046); a read of a table the
// schema does not hold yet fails.
func OpenReadOnly(path string) (*Library, error) {
	db, err := sqlitedb.ConnectReadOnly(path)
	if err != nil {
		return nil, err
	}
	return &Library{db: db, clock: time.Now, visible: map[c.FileID]int{}}, nil
}
