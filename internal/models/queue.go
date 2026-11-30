package models

import (
	"cmp"
	"context"
	"log"
	"slices"
	"strconv"

	c "reflib/internal/contracts"
)

// The queue of downloads (ADR 0047 §4): one download at a time. An
// accepted download is stored as queued, its state_detail the time it was
// queued, so the queue outlives a restart; the runtime pack goes first,
// then the rest in the order they were asked for. When a download ends,
// however it ends, the next one starts. A move of the folder holds the
// queue.

// queueFirst is the place of a download that was running when the app
// closed: it goes on first at the next start.
const queueFirst = "0"

// enqueue stores a model as queued, at the end of the queue, and starts
// the queue.
func (m *Manager) enqueue(ctx context.Context, id string) {
	m.setState(ctx, id, c.ModelQueued, strconv.FormatInt(m.clock().UnixNano(), 10))
	m.pump(ctx)
}

// pump starts the next queued download when none runs.
func (m *Manager) pump(ctx context.Context) {
	m.pumpMu.Lock()
	defer m.pumpMu.Unlock()
	if m.fetchingNow() || m.isMoving() || m.isStopped() {
		return
	}
	next, ok, err := m.nextQueued(ctx)
	if err != nil {
		log.Printf("models: the queue of downloads: %v", err)
		return
	}
	if !ok {
		return
	}
	m.mu.Lock()
	m.fetching = next
	m.mu.Unlock()
	m.setState(ctx, next, c.ModelDownloading, "")
	if !m.begin(next, m.installQueued) { // stopping: it goes on first at the next start
		m.mu.Lock()
		m.fetching = ""
		m.mu.Unlock()
		m.setState(ctx, next, c.ModelQueued, queueFirst)
	}
}

// installQueued is a download from the queue: when it ends, its place is
// free for the next.
func (m *Manager) installQueued(ctx context.Context, id string) error {
	defer func() {
		m.mu.Lock()
		if m.fetching == id {
			m.fetching = ""
		}
		m.mu.Unlock()
	}()
	return m.install(ctx, id)
}

// isStopped says whether the manager was stopped.
func (m *Manager) isStopped() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.stopped
}

// fetchingNow says whether a download from the queue runs.
func (m *Manager) fetchingNow() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.fetching != ""
}

// nextQueued is the model whose download goes next: the pack before any
// model, then the one queued first.
func (m *Manager) nextQueued(ctx context.Context) (string, bool, error) {
	rows, err := m.store.Models(ctx)
	if err != nil {
		return "", false, err
	}
	queued := slices.DeleteFunc(rows, func(r c.InstalledModel) bool { return r.State != c.ModelQueued })
	if len(queued) == 0 {
		return "", false, nil
	}
	slices.SortStableFunc(queued, func(a, b c.InstalledModel) int {
		if ap, bp := a.Role == c.RoleRuntime, b.Role == c.RoleRuntime; ap != bp {
			if ap {
				return -1
			}
			return 1
		}
		return cmp.Compare(queuedAt(a), queuedAt(b))
	})
	return queued[0].ID, true, nil
}

// queuedAt is a queued row's place; a detail that does not read goes last.
func queuedAt(r c.InstalledModel) int64 {
	n, err := strconv.ParseInt(r.StateDetail, 10, 64)
	if err != nil {
		return 1<<63 - 1
	}
	return n
}
