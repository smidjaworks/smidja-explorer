package memlib

import (
	"context"
	"slices"

	c "reflib/internal/contracts"
)

// File identity (ADR 0043): a file moved outside the app takes the row it
// had when it went missing.

func (l *Library) ClaimNew(_ context.Context, id c.FileID) (_ []c.File, err error) {
	defer l.changes.Told(c.AreaFiles, &err)
	l.mu.Lock()
	defer l.mu.Unlock()
	f := l.files[id]
	if f == nil {
		return nil, c.ErrNoRow
	}
	twins := []c.File{}
	if !l.fresh[id] || f.MD5 == "" { // a file with no MD5 stays new until it has one
		return twins, nil
	}
	delete(l.fresh, id)
	for _, o := range l.files {
		if o.ID != id && o.Missing && o.DeletedAt.IsZero() && o.MD5 == f.MD5 && o.Size == f.Size {
			twins = append(twins, *o)
		}
	}
	slices.SortFunc(twins, func(a, b c.File) int { return int(a.ID - b.ID) })
	return twins, nil
}

func (l *Library) AttachFile(_ context.Context, found, missing c.FileID) (err error) {
	defer l.changes.Told(c.AreaFiles, &err)
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.attach(found, missing)
}

// attach folds the found file's row into the missing one's, which then
// stands where the found file is. The lock is held.
func (l *Library) attach(found, missing c.FileID) error {
	from, into := l.files[found], l.files[missing]
	if from == nil || into == nil || found == missing {
		return c.ErrNoRow
	}
	if !into.Missing || !into.DeletedAt.IsZero() { // a row deleted in the app stays deleted
		return c.ErrNotMissing
	}
	if l.nsfwBy(into.Dir) != 0 && l.dirs[into.Dir].Missing && l.nsfwBy(from.Dir) == 0 {
		l.giveNsfw(missing)
	}
	l.foldOwned(found, missing)
	l.foldJobs(found, missing)
	l.moveAnswers(found, missing)
	l.moveGroups(found, missing)
	was := *from
	l.dropFile(found)
	l.takePlace(was, into)
	l.leaveForeignBatch(missing)
	l.markDue(false, missing)
	l.syncPins()
	return nil
}

// moveAnswers gives into the duplicate answers of from; a pair into has
// an answer for already keeps it, and a pair of into with itself is
// dropped. The lock is held.
func (l *Library) moveAnswers(from, into c.FileID) {
	for p, a := range l.answers {
		other := p.A
		if other == from {
			other = p.B
		} else if p.B != from {
			continue
		}
		if moved := c.PairOf(into, other); other != into {
			if _, has := l.answers[moved]; !has {
				l.answers[moved] = a
			}
		}
	}
}

// leaveForeignBatch takes a file out of an unlabelled batch of a folder
// other than its own (ADR 0043); a batch left with no file goes. A
// labelled batch keeps it. The lock is held.
func (l *Library) leaveForeignBatch(id c.FileID) {
	b, in := l.inBatch[id]
	batch := l.batches[b]
	if !in || batch.Label != "" || batch.Dir == 0 || batch.Dir == l.files[id].Dir {
		return
	}
	delete(l.inBatch, id)
	l.dropEmptied(b)
}

// dropEmptied recounts a batch and deletes it when it has no file left.
// The lock is held.
func (l *Library) dropEmptied(id c.BatchID) {
	n := l.members(id)
	if n == 0 {
		delete(l.batches, id)
		return
	}
	b := l.batches[id]
	b.FileCount = n
	l.batches[id] = b
}

// foldOwned gives into what is stored for from, but for its jobs; into's
// wins a clash. Attaching a file and removing a duplicate share it.
func (l *Library) foldOwned(from, into c.FileID) {
	l.foldTags(from, into)
	l.foldTagFaces(from, into)
	l.foldTagPictures(from, into)
	l.foldFacesApart(from, into)
	l.foldFacesHidden(from, into)
	l.foldFaceMarks(from, into)
	l.foldExtResults(from, into)
	l.foldEvidence(from, into)
	l.foldSources(from, into)
	l.moveRest(from, into)
}

// foldTags moves the tags of from to into; where both have a tag, the
// stronger state stays, into's on a tie.
func (l *Library) foldTags(from, into c.FileID) {
	moved := l.assigned[from]
	delete(l.assigned, from)
	if len(moved) == 0 {
		return
	}
	kept := l.assigned[into]
	if kept == nil {
		kept = map[c.TagID]c.TagAssignment{}
		l.assigned[into] = kept
	}
	for tag, a := range moved {
		if b, both := kept[tag]; both && rank(a.State) <= rank(b.State) {
			continue
		}
		a.File = into
		kept[tag] = a
	}
}

// foldEvidence moves the evidence of from to into, but for rows into has
// already.
func (l *Library) foldEvidence(from, into c.FileID) {
	var have []c.Evidence
	for _, e := range l.evidence {
		if e.File == into {
			have = append(have, e)
		}
	}
	for i, e := range l.evidence {
		if e.File != from {
			continue
		}
		e.File = into
		if !slices.ContainsFunc(have, func(h c.Evidence) bool { return sameIdentity(h, e) }) {
			l.evidence[i] = e
		}
	}
}

// foldSources gives into the sources of from it lacks, and from's origin
// and batch when it has none.
func (l *Library) foldSources(from, into c.FileID) {
	for _, s := range l.links[from] {
		if l.given.links[givenLink{from, s}] {
			l.given.links[givenLink{into, s}] = true
		}
		if !slices.Contains(l.links[into], s) {
			l.links[into] = append(l.links[into], s)
		}
	}
	if o, ok := l.origins[from]; ok {
		if _, has := l.origins[into]; !has {
			l.origins[into] = o
			if l.given.origins[from] {
				l.given.origins[into] = true
			}
		}
	}
	if b, ok := l.inBatch[from]; ok {
		if _, has := l.inBatch[into]; !has {
			l.inBatch[into] = b
		}
	}
}

// foldJobs gives the jobs of from to into: they are the ones that run now,
// so a job of into for the same work goes.
func (l *Library) foldJobs(from, into c.FileID) {
	same := func(a, b *c.Job) bool {
		return a.Kind == b.Kind && a.Producer == b.Producer && a.Model == b.Model && a.Arg == b.Arg
	}
	for _, j := range l.jobs {
		if j.File != from {
			continue
		}
		for id, k := range l.jobs {
			if k.File == into && same(j, k) {
				delete(l.jobs, id)
			}
		}
		j.File = into
	}
}

// moveRest gives into the review items, sent records, pins and
// collections of from; into keeps its place in a collection it is in.
func (l *Library) moveRest(from, into c.FileID) {
	for k, r := range l.inColl {
		if k.file != from {
			continue
		}
		delete(l.inColl, k)
		if _, in := l.inColl[member{k.coll, into}]; !in {
			l.inColl[member{k.coll, into}] = r
		}
	}
	for id, r := range l.reviews {
		if r.File == from {
			r.File = into
			l.reviews[id] = r
		}
	}
	for i := range l.sent {
		if l.sent[i].File == from {
			l.sent[i].File = into
		}
	}
	for i := range l.pins {
		if l.pins[i].File == from {
			l.pins[i].File = into
		}
	}
}

// takePlace gives the row into the place, the listing and the probe of the
// file was, whose row is gone, and the note and turn of both.
func (l *Library) takePlace(was c.File, into *c.File) {
	if k := (fileKey{into.Dir, c.NameKey(into.Name)}); l.fileByKey[k] == into.ID {
		delete(l.fileByKey, k)
	}
	id, note, turn := into.ID, c.JoinNotes(into.Note, was.Note), into.Turn
	if turn == 0 {
		turn = was.Turn
	}
	*into = was
	into.ID, into.Note, into.Turn = id, note, turn
	l.fileByKey[fileKey{was.Dir, c.NameKey(was.Name)}] = id
	delete(l.fresh, id)
}

func (l *Library) AddIdentityChoice(_ context.Context, found c.FileID, candidates []c.FileID) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.files[found] == nil {
		return c.ErrNoRow
	}
	for _, id := range candidates {
		if l.files[id] == nil {
			return c.ErrNoRow
		}
	}
	l.choices[found] = slices.Clone(candidates)
	return nil
}

func (l *Library) IdentityChoices(context.Context) ([]c.IdentityChoice, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.IdentityChoice{}
	for file, all := range l.choices {
		left := filter(all, func(id c.FileID) bool {
			f := l.files[id]
			return f != nil && f.Missing && f.DeletedAt.IsZero()
		})
		if len(left) == 0 {
			continue
		}
		slices.Sort(left)
		out = append(out, c.IdentityChoice{File: file, Candidates: slices.Compact(left)})
	}
	slices.SortFunc(out, func(a, b c.IdentityChoice) int { return int(a.File - b.File) })
	return out, nil
}

func (l *Library) ResolveIdentityChoice(_ context.Context, found, chosen c.FileID) (err error) {
	var areas c.Area // the files, when a candidate takes the found file, as AttachFile
	defer l.changes.ToldAs(&areas, &err)
	if chosen != 0 {
		areas = c.AreaFiles
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	all, ok := l.choices[found]
	if !ok || (chosen != 0 && (!slices.Contains(all, chosen) || l.files[chosen] == nil)) {
		return c.ErrNoRow
	}
	if chosen == 0 {
		delete(l.choices, found)
		return nil
	}
	if err := l.attach(found, chosen); err != nil {
		return err
	}
	delete(l.choices, found)
	return nil
}
