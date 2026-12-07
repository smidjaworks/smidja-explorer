package app

import (
	"context"
	"errors"
	"time"

	"reflib/internal/models"
	"reflib/internal/models/serve"
	"reflib/internal/worker"

	c "reflib/internal/contracts"
)

// What the models' batches tell the work log (board 95): the files handed
// to a model and for what, each file's own answer on a server, and what
// came of each.

// workTaskOf is the task of a batch of the kind for the role's model,
// with what asked for it: the files picked by "Describe now" for the
// description model, the checks' asker for tag checks.
func (d *Describe) workTaskOf(role models.Role, kind c.JobKind) workTask {
	info := role.Info()
	t := workTask{Lane: info.ID, Kind: string(kind), Role: string(role.Name), Model: info.ID}
	switch {
	case kind == c.JobDescribe && role.Captioner != nil:
		if now, ok := d.pickedNow(); ok {
			t.Asked = now
		}
	case kind == c.JobMatch:
		d.mu.Lock()
		t.Asked = d.checkNow
		d.mu.Unlock()
	}
	return t
}

// handed tells the log of the files handed to the role's model for the
// kind of work, and is ctx with each file's own answer told as it comes;
// fileAt names the file of an input by its place.
func (d *Describe) handed(ctx context.Context, role models.Role, kind c.JobKind, ids []c.FileID, fileAt func(i int) c.FileID) (context.Context, workTask) {
	t := d.workTaskOf(role, kind)
	if d.Work == nil {
		return ctx, t
	}
	d.Work.TookIDs(ctx, t, ids)
	return serve.OnAnswer(ctx, func(i int, took time.Duration) { d.Work.Answered(t.Lane, fileAt(i), took) }), t
}

// batchLost tells the log of a batch that failed whole: back to the line
// with no row when it came with a hold or the app's end, else a row
// failed for each file, kept as Lost when the worker went away.
func (d *Describe) batchLost(ctx context.Context, lane string, ids []c.FileID, err error) {
	if ctx.Err() != nil || !d.mayRun() {
		d.Work.Dropped(lane, ids)
		return
	}
	if errors.Is(err, worker.ErrStopped) || errors.Is(err, worker.ErrHung) {
		d.Work.Lost(lane, ids)
	}
	for _, id := range ids {
		d.Work.Gave(lane, id, failedFor(retryReason(err)))
	}
}

// gaveResults tells the log what came of each file of a batch: its
// error's code, or done with what of tells it counted.
func gaveResults[R any](w *WorkLog, lane string, res []R, of func(R) (c.FileID, workOut, error)) {
	for _, r := range res {
		file, out, err := of(r)
		if err != nil {
			out = failedFor(retryReason(err))
		}
		w.Gave(lane, file, out)
	}
}

// tagsOut is what a tagger's answers for a file counted: its tags.
func tagsOut(got []answer) workOut {
	n := 0
	for _, a := range got {
		n += len(a.tags)
	}
	return done(n, 0)
}

// matchOut is what a check of a file counted: the tags that fit, of
// those asked about.
func matchOut(r c.MatchResult, asked int) workOut { return done(len(r.Applies), asked) }

// resolveOut is what new names a file answered: those given a tag.
func resolveOut(r c.ResolveResult) workOut {
	n := 0
	for _, a := range r.Answers {
		if a.Tag != 0 {
			n++
		}
	}
	return done(n, 0)
}
