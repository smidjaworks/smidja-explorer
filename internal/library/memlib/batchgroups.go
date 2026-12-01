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
		if l.groupable(id) && inSpan(l.files[id].CreatedAt) && l.inBatch[id] != 0 {
			touched[l.inBatch[id]] = true
		}
	}
	out := []c.BatchItem{}
	for id, r := range l.reads {
		if l.groupable(id) && (inSpan(l.files[id].CreatedAt) || touched[l.inBatch[id]]) {
			out = append(out, l.batchItem(id, r.Site))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].Created.Equal(out[j].Created) {
			return out[i].Created.Before(out[j].Created)
		}
		return out[i].File < out[j].File
	})
	return out, nil
}

// groupable says whether a file read is grouped: stored, not deleted, in a
// library folder. The caller holds mu.
func (l *Library) groupable(id c.FileID) bool {
	f := l.files[id]
	return f != nil && f.DeletedAt.IsZero() && l.isLibrary(f.Dir)
}

// batchItem is a file as the grouping sees it. The caller holds mu.
func (l *Library) batchItem(id c.FileID, site string) c.BatchItem {
	f, b := l.files[id], l.inBatch[id]
	return c.BatchItem{File: id, Dir: f.Dir, Created: f.CreatedAt, Site: site, Batch: b, Labelled: b != 0 && l.batches[b].Label != ""}
}

func (l *Library) SaveBatches(_ context.Context, scope []c.BatchID, groups []c.BatchGroup) (err error) {
	defer l.changes.Told(c.AreaBatches, &err)
	l.mu.Lock()
	defer l.mu.Unlock()
	open := map[c.BatchID]bool{}
	for _, id := range scope {
		if b, ok := l.batches[id]; ok && b.Label == "" {
			open[id] = true
		}
	}
	for f, b := range l.inBatch {
		if open[b] && l.inLibrary(f) { // a file outside keeps its batch, hidden
			delete(l.inBatch, f)
		}
	}
	others := map[c.BatchID]bool{}
	for _, g := range groups {
		for _, f := range g.Files {
			if b, in := l.inBatch[f]; in && l.batches[b].Label == "" {
				others[b] = true
			}
		}
	}
	for _, g := range groups {
		if id := l.saveGroup(g, open); id != 0 {
			delete(open, id)
		}
	}
	for id := range open {
		l.dropEmptied(id)
	}
	for id := range others {
		l.dropEmptied(id)
	}
	return nil
}

// inLibrary says whether a file is in a library folder today. The caller
// holds mu.
func (l *Library) inLibrary(id c.FileID) bool {
	f := l.files[id]
	return f != nil && l.isLibrary(f.Dir)
}

// libraryBatch is a batch counted as the UI sees it: its files on disk in
// a library folder. The caller holds mu.
func (l *Library) libraryBatch(id c.BatchID) c.Batch {
	b := l.batches[id]
	b.FileCount = 0
	for f, in := range l.inBatch {
		if fl := l.files[f]; in == id && l.inLibrary(f) && !fl.Missing && fl.DeletedAt.IsZero() {
			b.FileCount++
		}
	}
	return b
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

func (l *Library) BatchPage(_ context.Context, offset, limit int) ([]c.Batch, int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	all := []c.Batch{}
	for id := range l.batches {
		if b := l.libraryBatch(id); b.FileCount > 0 {
			all = append(all, b)
		}
	}
	sort.Slice(all, func(i, j int) bool {
		if !all[i].StartedAt.Equal(all[j].StartedAt) {
			return all[i].StartedAt.After(all[j].StartedAt)
		}
		return all[i].ID > all[j].ID
	})
	start := min(max(offset, 0), len(all))
	end := len(all)
	if limit >= 0 {
		end = min(start+limit, len(all))
	}
	return all[start:end], len(all), nil
}

func (l *Library) Batch(_ context.Context, id c.BatchID) (c.Batch, bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.batches[id]; !ok {
		return c.Batch{}, false, nil
	}
	b := l.libraryBatch(id)
	return b, b.FileCount > 0, nil
}

func (l *Library) BatchOf(_ context.Context, file c.FileID) (c.Batch, bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	id, ok := l.inBatch[file]
	if !ok || !l.inLibrary(file) {
		return c.Batch{}, false, nil
	}
	b := l.libraryBatch(id)
	return b, b.FileCount > 0, nil
}
