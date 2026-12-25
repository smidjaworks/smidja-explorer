package app

import (
	"context"
	"slices"

	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// What becomes of the pictures of the asks that have no job: a new file
// waits for its claim (ADR 0043); a file moved outside the app is a row
// that was there before, which takes the new one's place in its asks; a
// file no longer in the library leaves them; one described or failed is
// done; and one whose job went without an answer has it made once more.

// Claiming keeps settleAsks from looking while a new file's claim settles
// and its jobs are made; the func returned ends it.
func (d *Describe) Claiming() func() {
	d.asks.claims.RLock()
	return d.asks.claims.RUnlock
}

// movedInAsks has the row a found file took (kept) stand in the asks, and
// among the picked files, where the found file's row stood: that one is
// gone.
func (d *Describe) movedInAsks(ctx context.Context, found, kept c.FileID) {
	d.mu.Lock()
	if d.picked.files[found] {
		delete(d.picked.files, found)
		d.picked.files[kept] = true
	}
	d.mu.Unlock()
	changed := false
	d.asks.mu.Lock()
	for _, a := range d.asks.all {
		i := slices.Index(a.Left, found)
		if i < 0 {
			continue
		}
		changed = true
		if slices.Contains(a.Left, kept) {
			a.Left, a.Total = slices.Delete(a.Left, i, i+1), a.Total-1
		} else {
			a.Left[i] = kept
		}
	}
	d.asks.mu.Unlock()
	if changed {
		d.saveAsks(ctx)
	}
}

// claimedInAsks gives files whose new-file claim just settled the jobs the
// asks they are in could not make. A file that took back a row the model
// described before is done, but in an ask that describes again.
func (d *Describe) claimedInAsks(ctx context.Context, files []c.FileID) error {
	model := ""
	var described []c.FileID
	if role, ok := d.roles().Captioner(); ok && d.inAsks(files) {
		var err error
		model = role.Info().ID
		if described, err = d.lib.FilesWithEvidence(ctx, c.ProducerCaptioner, model, files); err != nil {
			return err
		}
	}
	jobs, found, done := d.claimedJobs(model, conv.Set(files), conv.Set(described))
	if !found {
		return nil
	}
	defer d.jobLoop.Kick()
	d.Jobs.Changed()
	if done {
		d.asksChanged(ctx)
	}
	for priority, fs := range jobs {
		if err := d.ensureCaptions(ctx, fs, priority); err != nil {
			d.unfeed(conv.Set(files))
			return err
		}
		described = slices.DeleteFunc(described, func(f c.FileID) bool { return slices.Contains(fs, f) })
	}
	d.unpick(described...)
	return nil
}

// inAsks says whether an open ask has one of the files left.
func (d *Describe) inAsks(files []c.FileID) bool {
	d.asks.mu.Lock()
	defer d.asks.mu.Unlock()
	return slices.ContainsFunc(d.asks.all, func(a *ask) bool {
		return a.open() && slices.ContainsFunc(files, func(f c.FileID) bool { return slices.Contains(a.Left, f) })
	})
}

// claimedJobs are the jobs the settled files need in the asks in the line
// with the model's jobs ("" for no model), by priority; found says an ask
// had one of them, done that a described one was taken off an ask.
func (d *Describe) claimedJobs(model string, settled, described map[c.FileID]bool) (jobs map[c.Priority][]c.FileID, found, done bool) {
	jobs = map[c.Priority][]c.FileID{}
	d.asks.mu.Lock()
	defer d.asks.mu.Unlock()
	for _, a := range d.asks.all {
		if !a.open() || !slices.ContainsFunc(a.Left, func(f c.FileID) bool { return settled[f] }) {
			continue
		}
		a.stalled, found = false, true
		if !a.Scope.Again && takeOff(a, described, false) {
			done = true
		}
		if model == "" || a.fedFor != model {
			continue
		}
		for _, f := range a.Left {
			if settled[f] {
				jobs[a.priority()] = append(jobs[a.priority()], f)
			}
		}
	}
	return jobs, found, done
}

// askLook is what became of the pictures left in the asks in the line.
type askLook struct {
	left      []c.FileID
	waiting   map[c.FileID]bool // with a job waiting or running
	unsettled map[c.FileID]bool // their new-file claim has not settled
	failed    []c.FileID        // their job failed for good
	gone      []c.FileID        // no longer stored, missing or deleted
	outside   []c.FileID        // not settled, in a folder no longer in the library: never read
	done      []c.FileID        // described by the model
	lost      []c.FileID        // none of these: the job went without an answer
}

// settleAsks takes off the asks in the line the files that have no
// pending or running job of the model left: described, failed for good,
// or gone. Those without one because their new-file claim has not settled
// stay, and one whose job went without an answer has it made once more.
// None of the others is waited for as picked any more. Called when the
// jobs ran out.
func (d *Describe) settleAsks(ctx context.Context) {
	role, ok := d.roles().Captioner()
	if !ok {
		return
	}
	model := role.Info().ID
	look, err := d.lookAtAsks(ctx, model)
	if err != nil {
		describeLog.Error("the asks' pictures", "err", err)
		return
	}
	if len(look.left) == 0 {
		return
	}
	if held, err := d.holdsRole(ctx, role.Name, model); err != nil || !held {
		return // its jobs went with the role: RolesChanged has the asks fed again
	}
	again, twice := d.lostOnce(look.lost)
	d.dropFromAsks(ctx, look)
	d.asksDescribed(look.failed, true)
	d.asksDescribed(append(look.done, twice...), false)
	d.makeAgain(ctx, again)
	stay := conv.Set(again)
	d.unpick(slices.DeleteFunc(look.left, func(f c.FileID) bool { return look.waiting[f] || stay[f] })...)
	d.stallAsks(ctx, model, look.unsettled)
}

// lookAtAsks reads what became of the pictures left in the asks, while no
// claim settles.
func (d *Describe) lookAtAsks(ctx context.Context, model string) (askLook, error) {
	d.asks.claims.Lock()
	defer d.asks.claims.Unlock()
	look := askLook{left: d.leftInLine(model)}
	if len(look.left) == 0 {
		return look, nil
	}
	unsettled, err := d.lib.Unsettled(ctx, look.left)
	if err != nil {
		return look, err
	}
	look.unsettled = conv.Set(unsettled)
	if look.waiting, look.failed, err = d.captionJobs(ctx, model, look.left); err != nil {
		return look, err
	}
	failed := conv.Set(look.failed)
	jobless := slices.DeleteFunc(slices.Clone(look.left), func(f c.FileID) bool { return look.waiting[f] || failed[f] })
	return look, d.sortJobless(ctx, model, jobless, &look)
}

// sortJobless puts each file without a job where it belongs in the look.
func (d *Describe) sortJobless(ctx context.Context, model string, files []c.FileID, look *askLook) error {
	if len(files) == 0 {
		return nil
	}
	rows, err := d.lib.Files(ctx, files)
	if err != nil {
		return err
	}
	described, err := d.lib.FilesWithEvidence(ctx, c.ProducerCaptioner, model, files)
	if err != nil {
		return err
	}
	byID, have := keyed(rows, func(f c.File) c.FileID { return f.ID }), conv.Set(described)
	inLibrary := map[c.DirID]bool{}
	for _, id := range files {
		f, stored := byID[id]
		switch {
		case !stored || f.Missing || !f.DeletedAt.IsZero():
			look.gone = append(look.gone, id)
		case look.unsettled[id]:
			in, known := inLibrary[f.Dir]
			if !known {
				dir, err := d.lib.Dir(ctx, f.Dir)
				if err != nil {
					return err
				}
				in = dir.Library
				inLibrary[f.Dir] = in
			}
			if !in {
				look.outside = append(look.outside, id)
			}
		case have[id]:
			look.done = append(look.done, id)
		default:
			look.lost = append(look.lost, id)
		}
	}
	return nil
}

// leftInLine are the files left of the asks in the line with the model's
// jobs and of those that stand aside, each once. An ask whose jobs are
// being made is passed over.
func (d *Describe) leftInLine(model string) []c.FileID {
	d.asks.mu.Lock()
	defer d.asks.mu.Unlock()
	var out []c.FileID
	for _, a := range d.asks.all {
		if a.open() && a.feeding == 0 && (a.stalled || a.fedFor == model) {
			out = append(out, a.Left...)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// lostOnce parts the files whose job went without an answer into those it
// is made again for, and those it was made again for before: a file the
// model has no answer for never keeps its ask open.
func (d *Describe) lostOnce(files []c.FileID) (again, twice []c.FileID) {
	d.asks.mu.Lock()
	defer d.asks.mu.Unlock()
	for _, f := range files {
		if d.asks.remade[f] {
			twice = append(twice, f)
			continue
		}
		if d.asks.remade == nil {
			d.asks.remade = map[c.FileID]bool{}
		}
		d.asks.remade[f] = true
		again = append(again, f)
	}
	return again, twice
}

// makeAgain makes the jobs of files that lost theirs, at the priority of
// the asks they are in.
func (d *Describe) makeAgain(ctx context.Context, files []c.FileID) {
	if len(files) == 0 {
		return
	}
	lost := conv.Set(files)
	jobs := map[c.Priority][]c.FileID{}
	d.asks.mu.Lock()
	for _, a := range d.asks.all {
		if !a.open() {
			continue
		}
		for _, f := range a.Left {
			if lost[f] {
				a.stalled = false
				jobs[a.priority()] = append(jobs[a.priority()], f)
			}
		}
	}
	d.asks.mu.Unlock()
	for priority, fs := range jobs {
		if err := d.ensureCaptions(ctx, fs, priority); err != nil {
			describeLog.Error("the pictures asked for", "err", err)
			d.unfeed(lost)
		}
	}
	d.jobLoop.Kick()
}

// dropFromAsks takes the files that are gone off the asks, not counted as
// done: there is nothing to describe. A new file outside the library
// leaves only the asks of a folder or a tag; one picked while browsing is
// read, and settles, as it is shown.
func (d *Describe) dropFromAsks(ctx context.Context, look askLook) {
	if len(look.gone)+len(look.outside) == 0 {
		return
	}
	gone, outside := conv.Set(look.gone), conv.Set(look.outside)
	changed := false
	d.asks.mu.Lock()
	for _, a := range d.asks.all {
		n := len(a.Left)
		a.Left = slices.DeleteFunc(a.Left, func(f c.FileID) bool { return gone[f] || (outside[f] && !a.picked()) })
		if len(a.Left) == n {
			continue
		}
		changed = true
		a.Total -= n - len(a.Left)
		if len(a.Left) == 0 {
			a.stalled, a.Ended = false, !a.Scope.Follow
		}
	}
	d.asks.mu.Unlock()
	if changed {
		d.asksChanged(ctx)
	}
}
