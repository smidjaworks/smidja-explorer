package memlib

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"sort"
	"strings"
	"time"

	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// ---- origins, sources, batches ----

func (l *Library) OriginOf(_ context.Context, file c.FileID) (c.Origin, bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	o, ok := l.origins[file]
	return o, ok, nil
}

// PutSource stores a post. A post with a PostURL already stored is replaced
// and keeps its ID.
func (l *Library) PutSource(_ context.Context, s c.Source) (c.SourceID, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if s.ID == 0 && s.PostURL != "" {
		for id, old := range l.sources {
			if old.PostURL == s.PostURL && old.MediaURL == s.MediaURL {
				s.ID = id
				break
			}
		}
	}
	if s.ID == 0 {
		l.nextSrc++
		s.ID = l.nextSrc
	}
	l.nextSrc = max(l.nextSrc, s.ID) // an ID given from outside is not handed out again
	l.sources[s.ID] = s
	return s.ID, nil
}

func (l *Library) LinkSource(_ context.Context, file c.FileID, source c.SourceID) (err error) {
	defer l.changes.Told(c.AreaSites, &err)
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.files[file] == nil {
		return c.ErrNoRow
	}
	if _, ok := l.sources[source]; !ok {
		return c.ErrNoRow
	}
	l.given.links[givenLink{file, source}] = true
	if slices.Contains(l.links[file], source) {
		return nil
	}
	l.links[file] = append(l.links[file], source)
	return nil
}

func (l *Library) SourcesOf(_ context.Context, file c.FileID) ([]c.Source, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]c.Source, 0, len(l.links[file]))
	for _, id := range l.links[file] {
		out = append(out, l.sources[id])
	}
	return out, nil
}

func (l *Library) SourceAuthors(_ context.Context) ([]string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []string{}
	for _, s := range l.sources {
		for _, name := range []string{s.Author, s.AuthorHandle} {
			if name != "" {
				out = append(out, name)
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}

func (l *Library) CreateBatch(_ context.Context, b c.Batch, files []c.FileID) (_ c.BatchID, err error) {
	defer l.changes.Told(c.AreaBatches, &err)
	l.mu.Lock()
	defer l.mu.Unlock()
	l.nextBat++
	b.ID, b.FileCount = l.nextBat, 0
	for _, f := range files {
		if l.files[f] != nil && l.inBatch[f] != b.ID {
			l.inBatch[f] = b.ID
			b.FileCount++
		}
	}
	l.batches[b.ID] = b
	return b.ID, nil
}

// Batches returns the batches, newest first.
func (l *Library) Batches(context.Context) ([]c.Batch, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]c.Batch, 0, len(l.batches))
	for _, b := range l.batches {
		out = append(out, b)
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].StartedAt.Equal(out[j].StartedAt) {
			return out[i].StartedAt.After(out[j].StartedAt)
		}
		return out[i].ID > out[j].ID
	})
	return out, nil
}

func (l *Library) labelBatch(id c.BatchID, label string) error {
	return editValue(l, l.batches, id, func(b *c.Batch) { b.Label = label })
}

// ---- evidence ----

func sameIdentity(a, b c.Evidence) bool {
	return a.File == b.File && a.View == b.View && a.Producer == b.Producer &&
		a.Model == b.Model && a.Kind == b.Kind && a.Source == b.Source
}

// PutEvidence writes all the rows or, when one names an unknown file, none.
func (l *Library) PutEvidence(_ context.Context, rows []c.Evidence) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, e := range rows {
		if l.files[e.File] == nil {
			return c.ErrNoRow
		}
	}
	l.putEvidence(rows)
	return nil
}

func (l *Library) PutEvidenceIfSame(_ context.Context, rows []c.Evidence, read []c.FileVersion) ([]c.FileID, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	was := map[c.FileID]bool{}
	for _, v := range read {
		f := l.files[v.File]
		was[v.File] = f == nil || f.Size != v.Size || !f.ModifiedAt.Equal(v.ModifiedAt)
	}
	rows = slices.DeleteFunc(slices.Clone(rows), func(e c.Evidence) bool { return was[e.File] })
	for _, e := range rows {
		if l.files[e.File] == nil {
			return nil, c.ErrNoRow
		}
	}
	l.putEvidence(rows)
	maps.DeleteFunc(was, func(_ c.FileID, changed bool) bool { return !changed })
	return slices.Sorted(maps.Keys(was)), nil
}

func (l *Library) StaleVectors(_ context.Context, limit int) ([]c.FileID, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return conv.First(slices.Sorted(maps.Keys(l.staleVectors)), limit), nil
}

func (l *Library) VectorsDropped(_ context.Context, files []c.FileID) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, f := range files {
		delete(l.staleVectors, f)
	}
	return nil
}

// putEvidence writes rows of known files; the lock is held.
func (l *Library) putEvidence(rows []c.Evidence) {
next:
	for _, e := range rows {
		if e.CreatedAt.IsZero() {
			e.CreatedAt = l.Clock()
		}
		for i := range l.evidence {
			if sameIdentity(l.evidence[i], e) {
				e.ID = l.evidence[i].ID
				l.evidence[i] = e
				continue next
			}
		}
		l.nextEv++
		e.ID = l.nextEv
		l.evidence = append(l.evidence, e)
	}
	for _, e := range rows {
		if !e.Kind.Marker() { // a marker changes no tag (ADR 0047 §10)
			l.markDue(false, e.File)
		}
	}
}

func (l *Library) DeleteEvidence(_ context.Context, file c.FileID, producer, model string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.files[file] == nil {
		return c.ErrNoRow
	}
	l.evidence = slices.DeleteFunc(l.evidence, func(e c.Evidence) bool {
		return e.File == file && e.Producer == producer && e.Model == model
	})
	l.markDue(false, file)
	return nil
}

func (l *Library) DeleteEvidenceOf(_ context.Context, files []c.FileID, producer, model string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	of := map[c.FileID]bool{}
	for _, f := range files {
		of[f] = true
	}
	l.evidence = slices.DeleteFunc(l.evidence, func(e c.Evidence) bool {
		return of[e.File] && e.Producer == producer && e.Model == model
	})
	l.markDue(false, files...)
	return nil
}

func (l *Library) EvidenceFiles(_ context.Context, producer, model string, limit int) ([]c.FileID, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.FileID{}
	for _, e := range l.evidence {
		if e.Producer == producer && e.Model == model {
			out = append(out, e.File)
		}
	}
	slices.Sort(out)
	return conv.First(slices.Compact(out), max(limit, 0)), nil
}

func (l *Library) FilesWithEvidence(_ context.Context, producer, model string, files []c.FileID) ([]c.FileID, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	asked := map[c.FileID]bool{}
	for _, f := range files {
		asked[f] = true
	}
	out := []c.FileID{}
	for _, e := range l.evidence {
		if asked[e.File] && e.Producer == producer && e.Model == model {
			out = append(out, e.File)
		}
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}

func (l *Library) CountFilesWithEvidenceIn(ctx context.Context, producer, model string, q c.Query) (int, error) {
	files, err := l.matchingIDs(ctx, q)
	if err != nil {
		return 0, err
	}
	with, err := l.FilesWithEvidence(ctx, producer, model, files)
	return len(with), err
}

func (l *Library) EvidenceOf(_ context.Context, producer string, files []c.FileID) (map[c.FileID][]c.Evidence, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	asked := map[c.FileID]bool{}
	for _, f := range files {
		asked[f] = l.files[f] != nil
	}
	out := map[c.FileID][]c.Evidence{}
	for _, e := range l.evidence {
		if asked[e.File] && e.Producer == producer {
			out[e.File] = append(out[e.File], e)
		}
	}
	return out, nil
}

// RewriteEvidence drops and puts in one step, passing over unknown files.
func (l *Library) RewriteEvidence(_ context.Context, put []c.Evidence, drop []c.EvidenceDrop) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	known := func(f c.FileID) bool { return l.files[f] != nil }
	drop = slices.DeleteFunc(slices.Clone(drop), func(d c.EvidenceDrop) bool { return !known(d.File) })
	put = slices.DeleteFunc(slices.Clone(put), func(e c.Evidence) bool { return !known(e.File) })
	for _, d := range drop {
		l.evidence = slices.DeleteFunc(l.evidence, func(e c.Evidence) bool {
			return e.File == d.File && e.Producer == d.Producer && e.Model == d.Model
		})
		l.markDue(false, d.File)
	}
	l.putEvidence(put)
	return nil
}

func (l *Library) EvidenceFor(_ context.Context, file c.FileID) ([]c.Evidence, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return filter(l.evidence, func(e c.Evidence) bool { return e.File == file }), nil
}

// ---- sent log ----

func (l *Library) RecordSent(_ context.Context, r c.SentRecord) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.files[r.File] == nil {
		return c.ErrNoRow
	}
	if r.At.IsZero() {
		r.At = l.Clock()
	}
	l.sent = append(l.sent, r)
	return nil
}

func (l *Library) RecordSents(_ context.Context, rs []c.SentRecord) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, r := range rs {
		if l.files[r.File] == nil {
			continue
		}
		if r.At.IsZero() {
			r.At = l.Clock()
		}
		l.sent = append(l.sent, r)
	}
	return nil
}

func (l *Library) SentFor(_ context.Context, file c.FileID) ([]c.SentRecord, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return filter(l.sent, func(r c.SentRecord) bool { return r.File == file }), nil
}

func (l *Library) SentSummary(_ context.Context, producer string, since time.Time) ([]c.SentCount, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	files := map[string]map[c.FileID]bool{}
	for _, r := range l.sent {
		if r.Producer != producer || r.At.Before(since) {
			continue
		}
		if files[r.Host] == nil {
			files[r.Host] = map[c.FileID]bool{}
		}
		files[r.Host][r.File] = true
	}
	out := []c.SentCount{}
	for host, set := range files {
		out = append(out, c.SentCount{Host: host, Files: len(set)})
	}
	slices.SortFunc(out, func(a, b c.SentCount) int {
		return cmp.Or(cmp.Compare(b.Files, a.Files), strings.Compare(a.Host, b.Host))
	})
	return out, nil
}

func (l *Library) PruneSent(_ context.Context, before time.Time) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := len(l.sent)
	l.sent = slices.DeleteFunc(l.sent, func(r c.SentRecord) bool { return r.At.Before(before) })
	return n - len(l.sent), nil
}
