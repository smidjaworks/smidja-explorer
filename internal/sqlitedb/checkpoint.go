package sqlitedb

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/uptrace/bun"
)

// CheckpointEvery is how often the write-ahead log of a file a store has
// open is copied into the file.
//
// SQLite does it by itself in the transaction that fills the log past a
// thousand pages, and that transaction then waits for the copy and for
// the disk to flush the whole file: an answer in the review screen that
// changed a few thousand rows took over a second, nearly all of it the
// copy. Open turns that off (wal_autocheckpoint 0) and copies in the
// background instead, without holding up a writer. Closing the last
// connection copies what is left.
const CheckpointEvery = 5 * time.Second

// checkpointer copies a file's log until it is stopped.
type checkpointer struct {
	stop chan struct{}
	done chan struct{}
}

// running are the checkpointers of the files open, by their database.
var running sync.Map // *bun.DB -> *checkpointer

// startCheckpoints copies the log of db every interval until Close of
// the store's db, which may be db with more hooks: the checkpoints go
// through db, so the metrics count only the store's own queries.
func startCheckpoints(store, db *bun.DB, every time.Duration) {
	cp := &checkpointer{stop: make(chan struct{}), done: make(chan struct{})}
	running.Store(store, cp)
	go cp.run(db, every)
}

func (cp *checkpointer) run(db *bun.DB, every time.Duration) {
	defer close(cp.done)
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		select {
		case <-cp.stop:
			return
		case <-tick.C:
			if !checkpoint(db) {
				return
			}
		}
	}
}

// checkpoint copies what it can of the log without waiting for readers
// or writers. It says false once the database is closed; a failure, such
// as a busy file, is left to the next turn.
func checkpoint(db *bun.DB) bool {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	_, err := db.ExecContext(ctx, "PRAGMA wal_checkpoint(PASSIVE)")
	return err == nil || !strings.Contains(err.Error(), "sql: database is closed")
}

// Close stops the copying of a file Open opened, waiting for a copy under
// way, and closes it; the last connection copies what is left of the log.
// A store closes its file with it, so the file is closed when it returns.
func Close(db *bun.DB) error {
	if v, ok := running.LoadAndDelete(db); ok {
		cp, _ := v.(*checkpointer)
		close(cp.stop)
		<-cp.done
	}
	return db.Close()
}
