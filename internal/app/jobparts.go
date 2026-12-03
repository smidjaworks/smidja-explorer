package app

import (
	"context"
	"log"
	"time"
)

// jobParts are what a background job is wired with: its hold and its line
// of the Queue. A job embeds it, and Core.useJob fills it.
type jobParts struct {
	// Held says whether the work is held; nil holds never. Set it before Start.
	Held func() bool
	// Line is the job's line of the Queue. nil reports to no one.
	Line *JobLine
}

// useJob gives a job the line of its kind and its hold (useHold).
func (k *Core) useJob(kind string, p *jobParts, heavy bool) {
	p.Line = k.Jobs.Line(kind, "")
	k.useHold(kind, &p.Held, heavy)
}

// useHold sets held to the backlog's hold of the kind, when there is a
// backlog; a hold set before is kept when there is none. Heavy work, which
// runs on the card, is held by the core's governor too (heavyOr).
func (k *Core) useHold(kind string, held *func() bool, heavy bool) {
	if k.Backlog != nil {
		*held = k.Backlog.HeldFor(kind)
	}
	if heavy {
		*held = k.heavyOr(*held)
	}
}

// passes is the loop of a job that works after each kick: it waits for a
// kick, runs pass and ends line with its result. A failure is logged under
// name; once held lets the work run (nil holds never) and backlogRetry
// passed, again asks for the next pass. It returns once ctx ends.
func (l *jobLoop) passes(ctx context.Context, name string, line *JobLine, held func() bool, pass func(context.Context) error, again func()) {
	for l.wait(ctx, 0) {
		err := pass(ctx)
		line.End(err)
		if err == nil || ctx.Err() != nil {
			continue
		}
		log.Printf("%s: %v", name, err)
		if !turn(ctx, held) || !sleep(ctx, backlogRetry) {
			return
		}
		again()
	}
}

// polls is the loop of a job that also looks for work on its own: it runs
// pass, ends line with its result, then waits for poll or a kick; after a
// failure, logged under name, it waits for retry instead. It returns once
// ctx ends.
func (l *jobLoop) polls(ctx context.Context, name string, line *JobLine, poll, retry time.Duration, pass func(context.Context) error) {
	for {
		err := pass(ctx)
		line.End(err)
		wait := poll
		if err != nil && ctx.Err() == nil {
			log.Printf("%s: %v", name, err)
			wait = retry
		}
		if !l.wait(ctx, wait) {
			return
		}
	}
}
