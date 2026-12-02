package sqlitedb

import (
	"context"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
)

// Store is what a store over one database file shares with the others: its
// closing, and the space and compaction of the sweep (contracts.Swept). A
// store embeds it, opened by Open.
type Store struct {
	DB *bun.DB
}

// Close checkpoints and closes the file.
func (s Store) Close() error { return Close(s.DB) }

// Space is the size of the file and the room deleted rows left in it.
func (s Store) Space(ctx context.Context) (c.StoreSpace, error) {
	size, free, err := Space(ctx, s.DB)
	return c.StoreSpace{Bytes: size, Free: free}, err
}

// Compact gives up to step bytes of the free room back to the disk and
// returns how much is still free.
func (s Store) Compact(ctx context.Context, step int64) (int64, error) {
	return Shrink(ctx, s.DB, step)
}
