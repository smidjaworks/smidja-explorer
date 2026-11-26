package memlib

import (
	"context"
	"sort"
	"time"

	c "reflib/internal/contracts"
)

// ---- the batches as the grouping makes them (ADR 0043) ----

func (l *Library) BatchItems(_ context.Context, from, to time.Time) ([]c.BatchItem, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	inSpan := func(t time.Time) bool { return !t.Before(from) && (to.IsZero() || !t.After(to)) }
	touched := map[c.BatchID]bool{}
	for id := range l.reads {
		if f := l.files[id]; f != nil && f.DeletedAt.IsZero() && inSpan(f.CreatedAt) && l.inBatch[id] != 0 {
			touched[l.inBatch[id]] = true
		}
	}
	out := []c.BatchItem{}
	for id, r := range l.reads {
		f := l.files[id]
		if f == nil || !f.DeletedAt.IsZero() || (!inSpan(f.CreatedAt) && !touched[l.inBatch[id]]) {
			continue
		}
		b := l.inBatch[id]
		out = append(out, c.BatchItem{
			File: id, Dir: f.Dir, Created: f.CreatedAt, Site: r.Site, Batch: b, Labelled: b != 0 && l.batches[b].Label != "",
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].Created.Equal(out[j].Created) {
			return out[i].Created.Before(out[j].Created)
		}
		return out[i].File < out[j].File
	})
	return out, nil
}

func (l *Library) SaveBatches(_ context.Context, scope []c.BatchID, groups []c.BatchGroup) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	open := map[c.BatchID]bool{}
	for _, id := range scope {
		if b, ok := l.batches[id]; ok && b.Label == "" {
			open[id] = true
		}
	}
	for f, b := range l.inBatch {
		if open[b] {
			delete(l.inBatch, f)
		}
	}
	for _, g := range groups {
		if id := l.saveGroup(g, open); id != 0 {
			delete(open, id)
		}
	}
	for id := range open {
		delete(l.batches, id)
	}
	return nil
}

// saveGroup writes one group as the open batch it names, or as a new one;
// files in a labelled batch stay there. It returns the batch's ID, or 0
// when no file was left for it. The caller holds mu.
func (l *Library) saveGroup(g c.BatchGroup, open map[c.BatchID]bool) c.BatchID {
	files := filter(g.Files, func(f c.FileID) bool {
		b, in := l.inBatch[f]
		return l.files[f] != nil && (!in || l.batches[b].Label == "")
	})
	if len(files) == 0 {
		return 0
	}
	id := g.ID
	if !open[id] {
		l.nextBat++
		id = l.nextBat
	}
	for _, f := range files {
		if old, in := l.inBatch[f]; in && old != id {
			b := l.batches[old]
			b.FileCount--
			l.batches[old] = b
		}
		l.inBatch[f] = id
	}
	l.batches[id] = c.Batch{ID: id, Site: g.Site, Dir: g.Dir, StartedAt: g.StartedAt, EndedAt: g.EndedAt, FileCount: l.members(id)}
	return id
}

// members counts the files of a batch. The caller holds mu.
func (l *Library) members(id c.BatchID) int {
	n := 0
	for _, b := range l.inBatch {
		if b == id {
			n++
		}
	}
	return n
}

func (l *Library) BatchPage(ctx context.Context, offset, limit int) ([]c.Batch, int, error) {
	all, err := l.Batches(ctx)
	if err != nil {
		return nil, 0, err
	}
	start := min(max(offset, 0), len(all))
	end := len(all)
	if limit >= 0 {
		end = min(start+limit, len(all))
	}
	return all[start:end], len(all), nil
}

func (l *Library) BatchOf(_ context.Context, file c.FileID) (c.Batch, bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	id, ok := l.inBatch[file]
	if !ok {
		return c.Batch{}, false, nil
	}
	b, ok := l.batches[id]
	return b, ok, nil
}
