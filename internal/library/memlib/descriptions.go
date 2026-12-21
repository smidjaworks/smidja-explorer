package memlib

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"reflib/internal/search"

	c "reflib/internal/contracts"
)

// The descriptions' list (board 96), as sqlitelib's descriptions.go
// reads it.

// described is what a file's descriptions say for the list.
type described struct {
	own, now, any, failed bool
	made                  time.Time // the description shown
	models                map[string]bool
}

// describedOf is what each file's descriptions and failed jobs say, with
// model the description model in use. The lock is held.
func (l *Library) describedOf(model string) map[c.FileID]*described {
	out := map[c.FileID]*described{}
	at := func(f c.FileID) *described {
		if out[f] == nil {
			out[f] = &described{models: map[string]bool{}}
		}
		return out[f]
	}
	for _, e := range l.evidence {
		switch {
		case e.Producer == c.ProducerManual && e.Kind == c.EvidenceOwnCaption:
			at(e.File).own = true
		case e.Producer == c.ProducerCaptioner && e.Kind == c.EvidenceCaption:
			d := at(e.File)
			d.any, d.models[e.Model] = true, true
			d.now = d.now || e.Model == model
		}
	}
	for _, j := range l.jobs {
		if j.Kind == c.JobDescribe && j.Producer == c.ProducerCaptioner && j.Model == model && j.State == c.JobFailed {
			at(j.File).failed = true
		}
	}
	for f, d := range out {
		d.made = l.madeAt(f, d, model)
	}
	return out
}

// madeAt is when the description shown was made: the owner's, else the
// model in use's, else the newest. The lock is held.
func (l *Library) madeAt(file c.FileID, d *described, model string) time.Time {
	var own, now, newest time.Time
	for _, e := range l.evidence {
		if e.File != file {
			continue
		}
		switch {
		case e.Producer == c.ProducerManual && e.Kind == c.EvidenceOwnCaption:
			own = later(own, e.CreatedAt)
		case e.Producer == c.ProducerCaptioner && e.Kind == c.EvidenceCaption:
			newest = later(newest, e.CreatedAt)
			if e.Model == model {
				now = later(now, e.CreatedAt)
			}
		}
	}
	switch {
	case d.own:
		return own
	case d.now:
		return now
	}
	return newest
}

func later(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}

// inState says whether a file is in the scan's state.
func (l *Library) inState(f *c.File, d *described, s c.DescriptionScan) bool {
	switch s.State {
	case c.DescribedNow:
		return d.own || d.now
	case c.DescribedEarlier:
		return d.any && !d.own && !d.now
	case c.DescribedFailed:
		return d.failed && !d.own && !d.now
	}
	return f.Kind == c.KindImage && slices.Contains(s.Exts, c.FileExt(f.Name)) && !d.any && !d.own && !d.failed
}

// scanKeeps says whether the scan keeps a library file. The lock is held.
func (l *Library) scanKeeps(f *c.File, d *described, s c.DescriptionScan, dirs map[c.DirID]bool) bool {
	switch {
	case !l.inState(f, d, s):
		return false
	case s.By == c.ByOwner && !d.own, s.By != "" && s.By != c.ByOwner && !d.models[s.By]:
		return false
	case !s.Since.IsZero() && (s.State == c.DescribedNow || s.State == c.DescribedEarlier) && d.made.Before(s.Since):
		return false
	case dirs != nil && !dirs[f.Dir], s.Only != nil && !slices.Contains(s.Only, f.ID):
		return false
	}
	return l.captionHas(f.ID, s.Words)
}

// captionHas says whether a file's caption column has every word not
// negated and none of the negated ones; words with nothing to search
// match nothing. The lock is held.
func (l *Library) captionHas(file c.FileID, words []c.SearchWord) bool {
	searched := false
	for _, w := range words {
		if search.Match(w) == "" {
			continue
		}
		searched = true
		doc, ok := l.search.docs[file]
		if (ok && search.Count(doc.Caption, w) > 0) == w.Negated {
			return false
		}
	}
	return searched || len(words) == 0
}

// scanDirs is the folder of the scan and every folder below it; nil for
// the whole library. The lock is held.
func (l *Library) scanDirs(dir c.DirID) map[c.DirID]bool {
	if dir == 0 {
		return nil
	}
	out := map[c.DirID]bool{}
	if d := l.dirs[dir]; d != nil {
		for _, sub := range l.subtree(d.Path) {
			out[sub.ID] = true
		}
	}
	return out
}

func (l *Library) Descriptions(_ context.Context, s c.DescriptionScan) (c.DescriptionPage, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.search.init()
	kept := l.describedScan(s)
	l.orderDescribed(kept, s)
	out := c.DescriptionPage{Files: []c.FileID{}, Total: len(kept)}
	for i := max(s.Offset, 0); i < len(kept) && (s.Limit < 0 || len(out.Files) < s.Limit); i++ {
		out.Files = append(out.Files, kept[i].id)
	}
	return out, nil
}

// keptFile is a file the scan keeps, with what it is ordered by.
type keptFile struct {
	id   c.FileID
	name string // folded, as SQLite's NOCASE
	made time.Time
	rank float64
}

// describedScan is the files the scan keeps. The lock is held.
func (l *Library) describedScan(s c.DescriptionScan) []keptFile {
	of := l.describedOf(s.Model)
	dirs := l.scanDirs(s.Dir)
	var out []keptFile
	for _, id := range l.sortedFiles() {
		d := of[id]
		if d == nil {
			d = &described{models: map[string]bool{}}
		}
		if l.countedAs(id, s.Nsfw) && l.scanKeeps(l.files[id], d, s, dirs) {
			out = append(out, keptFile{id: id, name: strings.ToLower(l.files[id].Name), made: d.made})
		}
	}
	return out
}

// orderDescribed orders as sqlitelib's describedOrder. The lock is held.
func (l *Library) orderDescribed(kept []keptFile, s c.DescriptionScan) {
	best := s.Order == c.OrderBest && slices.ContainsFunc(s.Words, func(w c.SearchWord) bool { return !w.Negated && search.Match(w) != "" })
	byName := s.Order == c.OrderName
	if best {
		scores := l.rankScores(s.Words)
		for i := range kept {
			kept[i].rank = scores[kept[i].id]
		}
	}
	byMade := s.State == c.DescribedNow || s.State == c.DescribedEarlier
	slices.SortFunc(kept, func(a, b keptFile) int {
		switch {
		case best && a.rank != b.rank:
			return cmp.Compare(b.rank, a.rank)
		case byName && a.name != b.name:
			return cmp.Compare(a.name, b.name)
		case !best && !byName && byMade && !a.made.Equal(b.made):
			return b.made.Compare(a.made)
		}
		return cmp.Compare(b.id, a.id)
	})
}

func (l *Library) CountDescriptions(_ context.Context, model string, exts []string, nsfw c.NsfwChoice) (c.DescriptionCounts, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.search.init()
	out := c.DescriptionCounts{Models: map[string]int{}}
	count := func(s c.DescriptionScan) int {
		s.Nsfw = nsfw
		return len(l.describedScan(s))
	}
	out.Described = count(c.DescriptionScan{State: c.DescribedNow, Model: model})
	out.Earlier = count(c.DescriptionScan{State: c.DescribedEarlier, Model: model})
	out.Failed = count(c.DescriptionScan{State: c.DescribedFailed, Model: model})
	out.None = count(c.DescriptionScan{State: c.DescribedNone, Model: model, Exts: exts})
	out.Edited = count(c.DescriptionScan{State: c.DescribedNow, Model: model, By: c.ByOwner})
	for id, d := range l.describedOf(model) {
		if !l.countedAs(id, nsfw) {
			continue
		}
		for m := range d.models {
			out.Models[m]++
		}
	}
	for id, f := range l.files {
		if l.countedAs(id, nsfw) && f.Kind == c.KindImage && slices.Contains(exts, c.FileExt(f.Name)) {
			out.Images++
		}
	}
	return out, nil
}

func (l *Library) CancelJobs(_ context.Context, kind c.JobKind, producer, model string, files []c.FileID) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for id, j := range l.jobs {
		if j.Kind == kind && j.Producer == producer && j.Model == model && j.State == c.JobPending && slices.Contains(files, j.File) {
			delete(l.jobs, id)
			n++
		}
	}
	return n, nil
}

func (l *Library) CancelJobsBelow(_ context.Context, kind c.JobKind, producer string, below c.Priority) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for id, j := range l.jobs {
		if j.Kind == kind && j.Producer == producer && j.Priority < below && j.State == c.JobPending {
			delete(l.jobs, id)
			n++
		}
	}
	return n, nil
}
