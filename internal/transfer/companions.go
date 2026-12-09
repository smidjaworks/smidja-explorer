package transfer

import (
	"context"
	"errors"
	"path/filepath"

	c "reflib/internal/contracts"
)

// A picture's companions, its JSON sidecar and its XMP file
// (c.Companions), go where it goes (ADR 0061 §5.4): under its name there,
// "x (2).png.reflib.json" when the picture took "x (2).png", so no file
// ever describes another picture. A companion is never written over: when
// its name is taken there it stays where it is, listed as failed. One the
// owner picked too goes with its picture, once.

// attachCompanions gives each file step its companions: those planned as
// steps of their own (picked too, or met in a folder walked) are taken out
// of the plan; those beside a file the request names are found by listing
// its folder once.
func (p *plan) attachCompanions() {
	byFrom := map[string]int{}
	for i, st := range p.steps {
		if st.kind == stepFile {
			byFrom[c.PathKey(st.from)] = i
		}
	}
	taken := map[int]bool{}
	for i, st := range p.steps {
		picture, _, ok := c.CompanionOf(st.from)
		if j, there := byFrom[c.PathKey(picture)]; st.kind == stepFile && ok && there {
			p.steps[j].companions = append(p.steps[j].companions, st.from)
			taken[i] = true
		}
	}
	p.besideTop(byFrom)
	p.dropSteps(taken)
}

// besideTop finds the companions beside each file the request names that
// are not planned already.
func (p *plan) besideTop(planned map[string]int) {
	dirs := map[string]map[string]c.Entry{}
	for i := range p.steps {
		st := &p.steps[i]
		if st.kind != stepFile || !st.top {
			continue
		}
		for _, comp := range c.Companions(st.from) {
			if _, ok := planned[c.PathKey(comp)]; ok {
				continue
			}
			if e, ok := p.entryIn(dirs, comp); ok && !e.Dir && !e.Link {
				st.companions = append(st.companions, e.Path)
			}
		}
	}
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

// carry takes the companions of a file that landed at to after it, and
// notes each as done; one that cannot go stays, listed as failed.
func (e *Engine) carry(ctx context.Context, j *job, st step, to string) {
	for _, from := range st.companions {
		_, suffix, _ := c.CompanionOf(from)
		dest := to + suffix
		if err := e.carryOne(ctx, j, from, dest); err != nil {
			logger.Warn("a companion stays beside no file", "op", j.Op, "path", from, "file", filepath.Base(to), "err", err)
			e.update(j, func(s *State) { s.Failed = append(s.Failed, Failure{Path: from, To: dest, Code: codeOf(err)}) })
			continue
		}
		j.done = append(j.done, Done{From: from, To: dest})
		if j.Op == Move {
			e.followMove(ctx, from, dest)
		}
	}
}

// carryOne moves or copies one companion to a free name; a name taken is
// never replaced (ErrNameTaken).
func (e *Engine) carryOne(ctx context.Context, j *job, from, to string) error {
	if j.Op == Copy {
		return e.disk.CopyFile(ctx, from, to, nil)
	}
	err := e.disk.Rename(ctx, from, to)
	if errors.Is(err, c.ErrOtherDrive) {
		return e.disk.MoveFile(ctx, from, to, nil)
	}
	return err
}
