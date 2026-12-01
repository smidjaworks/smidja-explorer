package memlib

import (
	"context"
	"slices"
	"time"

	c "reflib/internal/contracts"
)

// Duplicates (ADR 0043) and the purge of deleted rows (ADR 0024).

func (l *Library) DuplicateHashes(ctx context.Context) ([]c.FileHash, error) {
	roots, err := l.LibraryDirs(ctx)
	if err != nil || len(roots) == 0 {
		return []c.FileHash{}, err
	}
	dirs := make([]c.DirID, len(roots))
	for i, d := range roots {
		dirs[i] = d.ID
	}
	ids, err := l.QueryIDs(ctx, c.Query{Dirs: dirs, Recursive: true, InLibrary: true, ShowHidden: true})
	if err != nil {
		return nil, err
	}
	slices.Sort(ids)
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.FileHash{}
	for _, id := range ids {
		f := l.files[id]
		if f != nil && (f.MD5 != "" || f.PHash != 0) {
			out = append(out, c.FileHash{ID: id, Size: f.Size, MD5: f.MD5, PHash: f.PHash})
		}
	}
	return out, nil
}

func (l *Library) answerDuplicates(files []c.FileID, answer c.DuplicateAnswer) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, id := range files {
		if l.files[id] == nil {
			return ErrNotFound
		}
	}
	for i, a := range files {
		for _, b := range files[i+1:] {
			if a != b {
				l.answers[c.PairOf(a, b)] = answer
			}
		}
	}
	return nil
}

func (l *Library) answerCopy(file c.FileID, others []c.FileID, answer c.DuplicateAnswer) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, id := range append([]c.FileID{file}, others...) {
		if l.files[id] == nil {
			return ErrNotFound
		}
	}
	for _, o := range others {
		switch {
		case o == file:
		case answer == "":
			delete(l.answers, c.PairOf(file, o))
		default:
			l.answers[c.PairOf(file, o)] = answer
		}
	}
	return nil
}

func (l *Library) DuplicateAnswers(context.Context) (map[c.DuplicatePair]c.DuplicateAnswer, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make(map[c.DuplicatePair]c.DuplicateAnswer, len(l.answers))
	for p, a := range l.answers {
		out[p] = a
	}
	return out, nil
}

// dropAnswers forgets the answers of a file whose row goes. The lock is
// held.
func (l *Library) dropAnswers(id c.FileID) {
	for p := range l.answers {
		if p.A == id || p.B == id {
			delete(l.answers, p)
		}
	}
}

func (l *Library) mergeDuplicate(removed, kept c.FileID) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	from, into := l.files[removed], l.files[kept]
	if from == nil || into == nil || removed == kept {
		return ErrNotFound
	}
	l.foldOwned(removed, kept)
	l.clearOwned(removed)
	into.Note = c.JoinNotes(into.Note, from.Note)
	from.Note = ""
	l.mergeReads(removed, kept)
	l.markDue(false, kept)
	l.syncPins()
	return nil
}

// mergeReads has the kept file's sources read again and drops the removed
// copy's read; the kept file leaves a batch of another folder it took from
// the copy. The lock is held.
func (l *Library) mergeReads(removed, kept c.FileID) {
	if r, ok := l.reads[kept]; ok {
		r.Version = ""
		l.reads[kept] = r
	}
	delete(l.reads, removed)
	l.leaveForeignBatch(kept)
}

// clearOwned drops what foldOwned left on a file because the file kept had
// its own, and the file's jobs. The lock is held.
func (l *Library) clearOwned(id c.FileID) {
	delete(l.links, id)
	delete(l.origins, id)
	delete(l.inBatch, id)
	l.evidence = filter(l.evidence, func(e c.Evidence) bool { return e.File != id })
	for jid, j := range l.jobs {
		if j.File == id {
			delete(l.jobs, jid)
		}
	}
}

func (l *Library) PurgeDeleted(_ context.Context, before time.Time) (_ []c.FileID, err error) {
	defer l.changes.Told(c.AreaFiles, &err)
	l.mu.Lock()
	defer l.mu.Unlock()
	gone := []c.FileID{}
	for id, f := range l.files {
		if !f.DeletedAt.IsZero() && f.DeletedAt.Before(before) {
			gone = append(gone, id)
		}
	}
	slices.Sort(gone)
	for _, id := range gone {
		l.dropFile(id)
	}
	return gone, nil
}
