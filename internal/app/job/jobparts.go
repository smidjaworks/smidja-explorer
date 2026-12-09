package job

import (
	"context"
	"time"
)

// Parts are what a background job is wired with: its hold and its line
// of the Queue. A job embeds it, and the runner fills it when the job
// registers (JobRunner.Add).
type Parts struct {
	// Held says whether the work is held; nil holds never. Set it before Start.
	Held func() bool
	// Line is the job's line of the Queue. nil reports to no one.
	Line *JobLine
}

// wiring hands the runner the parts to fill.
func (p *Parts) wiring() *Parts { return p }

// Passes is the loop of a job that works after each kick: it waits for a
// kick, runs pass and ends line with its result. A failure is logged under
// name; once held lets the work run (nil holds never) and Retry
// passed, again asks for the next pass. It returns once ctx ends.
func (l *Loop) Passes(ctx context.Context, name string, line *JobLine, held func() bool, pass func(context.Context) error, again func()) {
	for l.Wait(ctx, 0) {
		err := pass(ctx)
		line.End(err)
		if err == nil || ctx.Err() != nil {
			continue
		}
		logger.Error("a pass failed", "job", name, "err", err)
		if !Turn(ctx, held) || !Sleep(ctx, Retry) {
			return
		}
		again()
	}
}

// Polls is the loop of a job that also looks for work on its own: it runs
// pass, ends line with its result, then waits for poll or a kick; after a
// failure, logged under name, it waits for retry instead. It returns once
// ctx ends.
func (l *Loop) Polls(ctx context.Context, name string, line *JobLine, poll, retry time.Duration, pass func(context.Context) error) {
	for {
		err := pass(ctx)
		line.End(err)
		wait := poll
		if err != nil && ctx.Err() == nil {
			logger.Error("a pass failed", "job", name, "err", err)
			wait = retry
		}
		if !l.Wait(ctx, wait) {
			return
		}
	}
}
