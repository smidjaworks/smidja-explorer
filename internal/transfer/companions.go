package transfer

import (
	"context"
	"errors"
	"io/fs"
	"path/filepath"

	"reflib/internal/formats"

	c "reflib/internal/contracts"
)

// What goes where a file goes (ADR 0061 §5.4, ADR 0083 §3): its
// travellers (c.Travellers), the JSON sidecar, the XMP file and a picture's
// or a video's source files, whatever the groups say, and the parts of the
// group it leads, each under its name there: "x (2).png.reflib.json",
// "x (2).png.json" and "x (2).srt" when the file took "x (2)", so no file
// ever belongs to another by mistake. None is ever written over: when its name is taken
// there it stays where it is, listed as failed. One the owner picked too
// goes with its file, once.

// follower is a file that goes with another.
type follower struct {
	from string
	size int64
	// counted says it is one of the files the transfer counts: a part of a
	// group the owner sees, not a traveller.
	counted bool
}

// attachFollowers gives each file step what goes with it: the files planned
// as steps of their own (picked too, or met in a folder walked) are taken
// out of the plan; those beside a file the request names are found by
// listing its folder once. parts are the groups' parts by the key of their
// lead's path.
func (p *plan) attachFollowers(parts map[string][]string) {
	byFrom := map[string]int{}
	for i, st := range p.steps {
		if st.kind == stepFile {
			byFrom[c.PathKey(st.from)] = i
		}
	}
	taken := map[int]bool{}
	for i, st := range p.steps {
		lead, _, ok := c.TravellerOf(st.from, formats.App().KindOf)
		if j, there := byFrom[c.PathKey(lead)]; st.kind == stepFile && ok && there {
			p.steps[j].follow(follower{from: st.from, size: st.size})
			taken[i] = true
		}
	}
	dirs := map[string]map[string]c.Entry{}
	p.besideTop(byFrom, dirs)
	p.attachParts(byFrom, dirs, parts, taken)
	p.dropSteps(taken)
	p.countFollowers()
}

// follow adds a file to those that go with the step's, once; a part is
// counted though it was found as a traveller first.
func (st *step) follow(f follower) {
	for i := range st.followers {
		if c.PathKey(st.followers[i].from) == c.PathKey(f.from) {
			st.followers[i].counted = st.followers[i].counted || f.counted
			return
		}
	}
	st.followers = append(st.followers, f)
}

// besideTop finds the travellers beside each file the request names that
// are not planned already.
func (p *plan) besideTop(planned map[string]int, dirs map[string]map[string]c.Entry) {
	for i := range p.steps {
		st := &p.steps[i]
		if st.kind == stepFile && st.top {
			p.companionsBeside(st, st.from, planned, dirs)
		}
	}
}

// companionsBeside gives a step the travellers on disk of the file at
// path, each spelled as its folder lists it.
func (p *plan) companionsBeside(st *step, path string, planned map[string]int, dirs map[string]map[string]c.Entry) {
	for _, t := range c.Travellers(path, formats.App().KindOf(path)) {
		if _, ok := planned[c.PathKey(t)]; ok {
			continue
		}
		if e, ok := p.entryIn(dirs, t); ok && !e.Dir && !e.Link {
			st.follow(follower{from: filepath.Join(filepath.Dir(t), e.Name), size: e.Size})
		}
	}
}

// attachParts gives each lead of a group its parts, with their travellers:
// the steps of those planned, and the files on disk of those that are not,
// beside a lead the request names. A plan the owner was shown (named) takes
// no file it left out.
func (p *plan) attachParts(planned map[string]int, dirs map[string]map[string]c.Entry, parts map[string][]string, taken map[int]bool) {
	for i := range p.steps {
		st := &p.steps[i]
		if st.kind != stepFile || taken[i] {
			continue
		}
		for _, part := range parts[c.PathKey(st.from)] {
			counted := !c.IsAppMetaFile(part)
			if j, ok := planned[c.PathKey(part)]; ok && j != i {
				st.follow(follower{from: p.steps[j].from, size: p.steps[j].size, counted: counted})
				for _, f := range p.steps[j].followers {
					st.follow(f)
				}
				taken[j] = true
				continue
			}
			if e, ok := p.entryIn(dirs, part); ok && st.top && !p.named && !e.Dir && !e.Link {
				st.follow(follower{from: e.Path, size: e.Size, counted: counted})
				p.companionsBeside(st, e.Path, planned, dirs)
			}
		}
	}
}

// countFollowers adds the groups' parts to the files the plan counts, and
// the bytes of all that go with a file: a source file may be the largest.
func (p *plan) countFollowers() {
	for _, st := range p.steps {
		n, bytes := st.followersCounted()
		p.files += n
		p.bytes += bytes
	}
}

// followersCounted is how many of the files that go with a step's are
// counted, and the bytes of them all.
func (st step) followersCounted() (n int, bytes int64) {
	for _, f := range st.followers {
		if f.counted {
			n++
		}
		bytes += f.size
	}
	return n, bytes
}

// entryIn is the entry at path, its folder listed the first time.
func (p *plan) entryIn(dirs map[string]map[string]c.Entry, path string) (c.Entry, bool) {
	dir := filepath.Dir(path)
	entries, ok := dirs[c.PathKey(dir)]
	if !ok {
		entries = map[string]c.Entry{}
		if list, err := p.disk.List(p.ctx, dir); err == nil {
			for _, e := range list {
				entries[c.NameKey(e.Name)] = e
			}
		}
		dirs[c.PathKey(dir)] = entries
	}
	e, ok := entries[c.NameKey(filepath.Base(path))]
	if ok && e.Path == "" {
		e.Path = path
	}
	return e, ok
}

// dropSteps takes the steps at the indexes out of the plan, with what they
// counted.
func (p *plan) dropSteps(gone map[int]bool) {
	if len(gone) == 0 {
		return
	}
	kept := p.steps[:0]
	for i, st := range p.steps {
		if !gone[i] {
			kept = append(kept, st)
			continue
		}
		p.files--
		p.bytes -= st.size
		if st.asked {
			p.clashes--
		}
	}
	p.steps = kept
}

// carry takes the files that go with one that landed at to after it, and
// notes each as done; one that cannot go stays, listed as failed, and one
// the transfer was stopped at stays as the files after it do.
func (e *Engine) carry(ctx context.Context, j *job, st step, to string) {
	for _, f := range st.followers {
		dest := filepath.Join(filepath.Dir(to), c.PartName(filepath.Base(st.from), filepath.Base(to), filepath.Base(f.from)))
		var err error
		if st.auto && c.PathKey(dest) == c.PathKey(f.from) { // a copy beside it, of a part with a name of its own
			dest, err = e.look(ctx).freeName(dest)
		}
		if err == nil {
			err = e.carryOne(ctx, j, f, dest)
		}
		if errors.Is(err, c.ErrCancelled) {
			continue
		}
		e.carried(j, f, dest, err)
		if err != nil {
			logger.Warn("stays, though its file went", "op", j.Op, "path", f.from, "file", filepath.Base(to), "err", err)
			continue
		}
		d := Done{From: f.from, To: dest}
		j.done = append(j.done, d)
		if j.Op == Move {
			e.followMove(ctx, f.from, dest)
		}
		if f.counted {
			e.lib.Arrived(ctx, j.Request, d)
		}
	}
}

// carried counts a file that went with another, or lists it as failed.
func (e *Engine) carried(j *job, f follower, dest string, err error) {
	e.update(j, func(s *State) {
		if err != nil {
			s.Failed = append(s.Failed, Failure{Path: f.from, To: dest, Code: codeOf(err)})
		}
		s.BytesDone += f.size
		if !f.counted {
			return
		}
		s.FilesDone++
		if err == nil {
			s.Done++
		}
	})
}

// skipped counts as skipped the files that go with one the owner skipped,
// as it is there already. Of a copy, a part that is not there yet goes all
// the same: a copy made again brings the subtitles added since. A move
// leaves them with their lead.
func (e *Engine) skipped(ctx context.Context, j *job, st step) {
	var fresh, stay []follower
	for _, f := range st.followers {
		dest := filepath.Join(filepath.Dir(st.to), c.PartName(filepath.Base(st.from), filepath.Base(st.to), filepath.Base(f.from)))
		if _, err := e.look(ctx).stat(dest); f.counted && j.Op == Copy && errors.Is(err, fs.ErrNotExist) {
			fresh = append(fresh, f)
		} else {
			stay = append(stay, f)
		}
	}
	st.followers = stay
	n, _ := st.followersCounted()
	e.update(j, func(s *State) { s.Skipped += n })
	e.staysBehind(j, st)
	st.followers = fresh
	e.carry(ctx, j, st, st.to)
}

// staysBehind counts as past the files that would have gone with one that
// did not go.
func (e *Engine) staysBehind(j *job, st step) {
	n, bytes := st.followersCounted()
	e.update(j, func(s *State) {
		s.FilesDone += n
		s.BytesDone += bytes
	})
}

// carryOne moves or copies one such file to a free name, as land does its
// lead: by one rename on one drive, else under a part name first, with the
// transfer's progress. A name taken is never replaced (ErrNameTaken).
// Once the transfer is stopped it is ErrCancelled, but for a file one
// rename takes and the app's own metadata file, which is small: they still
// go where their lead went.
func (e *Engine) carryOne(ctx context.Context, j *job, f follower, to string) error {
	if j.Op == Move {
		if err := e.disk.Rename(ctx, f.from, to); !errors.Is(err, c.ErrOtherDrive) {
			return err
		}
	}
	small := c.IsAppMetaFile(f.from)
	if j.stopped() && !small {
		return c.ErrCancelled
	}
	if e.look(ctx).exists(to) {
		return c.ErrNameTaken
	}
	var base int64
	e.update(j, func(s *State) { base = s.BytesDone })
	progress := func(done int64) bool {
		e.update(j, func(s *State) { s.BytesDone = base + done })
		return small || !j.stopped()
	}
	part, stayed, err := e.writePart(ctx, j, f.from, to, progress)
	progress(0) // carried counts it
	if err != nil {
		return err
	}
	if err := e.disk.Rename(ctx, part, to); err != nil {
		e.takeBack(ctx, j, step{from: f.from, to: to, stayed: stayed != nil}, part)
		return err
	}
	if stayed != nil {
		e.lib.CopyStayed(ctx, f.from, to)
	}
	return stayed
}
