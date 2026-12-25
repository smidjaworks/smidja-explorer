package app

import (
	"context"
	"slices"
	"sync"

	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// The files a scorer is told of, waiting for it: the classifier's, the
// match by face's and the tags' from descriptions. A batch whose work fails
// waits again, before the others. The queue itself is in memory only; what
// outlives the app is the lowest file that waited (a setting), from which
// the scorer scores the files with a vector again at its next start: a
// score written twice changes nothing, one never written is missed for
// good.

// scoreQueue is one scorer's queue, safe for concurrent use. The zero value
// is not usable; call newScoreQueue.
type scoreQueue struct {
	lib c.SettingsStore
	key string // the setting of the lowest file waiting

	mu      sync.Mutex
	waiting conv.Queue[c.FileID]
	read    bool     // the setting was read
	lowest  c.FileID // the setting as it stands; 0 while nothing waits
	left    c.FileID // the lowest file the last run of the app left; 0 for none, or once scored from
}

func newScoreQueue(lib c.SettingsStore, key string) *scoreQueue {
	return &scoreQueue{lib: lib, key: key}
}

// Push has the files scored soon.
func (q *scoreQueue) Push(files []c.FileID) {
	if len(files) == 0 {
		return
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	q.waiting.Push(files...)
	ctx := context.Background()
	err := q.load(ctx)
	if low := slices.Min(files); err == nil && (q.lowest == 0 || low < q.lowest) {
		err = q.store(ctx, low)
	}
	logError("scoring: the files waiting were not noted for the next start", err)
}

// Next hands work up to n files from the front and says how many; when it
// fails they wait again, before the others.
func (q *scoreQueue) Next(ctx context.Context, n int, work func(files []c.FileID) error) (int, error) {
	q.mu.Lock()
	files := q.waiting.Take(n)
	q.mu.Unlock()
	if len(files) == 0 {
		return 0, nil
	}
	err := work(files)
	q.mu.Lock()
	defer q.mu.Unlock()
	if err != nil {
		q.waiting.PutBack(files...)
		return 0, err
	}
	return len(files), q.settle(ctx)
}

// Resume has from, once in a run of the app, start the scoring again at the
// lowest file the last run left unscored; with none it does nothing.
func (q *scoreQueue) Resume(ctx context.Context, from func(first c.FileID) error) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if err := q.load(ctx); err != nil || q.left == 0 {
		return err
	}
	if err := from(q.left); err != nil {
		return err
	}
	q.left = 0
	return q.settle(ctx)
}

// load reads what the last run left, once. The lock is held.
func (q *scoreQueue) load(ctx context.Context) error {
	if q.read {
		return nil
	}
	low, err := readSetting[c.FileID](ctx, q.lib, q.key)
	if err != nil {
		return err
	}
	q.read, q.lowest, q.left = true, low, low
	return nil
}

// settle notes that nothing waits any more, once that is so. The lock is
// held.
func (q *scoreQueue) settle(ctx context.Context) error {
	if q.waiting.Len() > 0 || q.lowest == 0 || q.left != 0 {
		return nil
	}
	return q.store(ctx, 0)
}

// store writes the lowest file waiting. The lock is held.
func (q *scoreQueue) store(ctx context.Context, low c.FileID) error {
	if err := writeSetting(ctx, q.lib, q.key, low); err != nil {
		return err
	}
	q.lowest = low
	return nil
}

// scoreFrom moves a scorer's cursor back before first, so the files from it
// on are scored again; a cursor already before it stays.
func scoreFrom(ctx context.Context, lib c.SettingsStore, key string, first c.FileID) error {
	cur, err := readSetting[classifyCursor](ctx, lib, key)
	if err != nil || cur.After < first {
		return err
	}
	cur.After = first - 1
	return writeSetting(ctx, lib, key, cur)
}
