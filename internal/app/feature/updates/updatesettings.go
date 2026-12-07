package updates

import (
	"context"
	"log"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/job"
	"reflib/internal/app/setting"
)

// The owner's choices of the updates (board 120): Look for updates, the
// skipped version, and the daily check they schedule; and the sent list
// every request is recorded in (D14).

// SetEvery is Look for updates: api.UpdateWhenAsked or api.UpdateDaily.
func (u *Updates) SetEvery(ctx context.Context, every string) error {
	if u == nil || u.cfg.Source == nil {
		return errUpdatesOff()
	}
	if every != api.UpdateWhenAsked && every != api.UpdateDaily {
		return apierr.New(api.APIInvalid, "", "Look for updates is "+api.UpdateWhenAsked+" or "+api.UpdateDaily, nil)
	}
	if err := setting.Write(ctx, u.cfg.Store, keyUpdateEvery, every); err != nil {
		return err
	}
	u.mu.Lock()
	u.st.Every = every
	u.mu.Unlock()
	u.schedule()
	u.changed()
	return nil
}

// Skip is Skip this version: the found version is not offered again until
// a newer one comes (D7).
func (u *Updates) Skip(ctx context.Context) error {
	if u == nil {
		return errUpdatesOff()
	}
	u.mu.Lock()
	found := u.st.Found
	u.mu.Unlock()
	if found == nil {
		return errNoUpdate()
	}
	return u.skip(ctx, found.Version)
}

// Unskip is Show the version again.
func (u *Updates) Unskip(ctx context.Context) error {
	if u == nil {
		return errUpdatesOff()
	}
	return u.skip(ctx, "")
}

func (u *Updates) skip(ctx context.Context, version string) error {
	if err := setting.Write(ctx, u.cfg.Store, keyUpdateSkipped, version); err != nil {
		return err
	}
	u.mu.Lock()
	u.st.Skipped = version
	u.mu.Unlock()
	u.changed()
	return nil
}

// updatesJob is the updates as a Job. They roll their own life, a timer
// set again after each check and the download the owner starts, so they
// stand behind this instead of a loop; and Updates.Stop is the owner's
// stop of a download, so the job's stop is Close. nil updates do nothing.
// Job is the updates' job of the runner: the daily look while the
// setting says so, closed at the app's end.
func (u *Updates) Job() job.Job { return updatesJob{u} }

type updatesJob struct{ u *Updates }

func (updatesJob) Kind() string { return job.KindUpdateLook }

// Start schedules the daily check while the setting says so.
func (j updatesJob) Start() { j.u.Start() }

// Stop stops the daily check and a download, and waits for both.
func (j updatesJob) Stop() { j.u.Close() }

// Kick does nothing: the check keeps its own timer, and the owner asks
// for one with Check.
func (updatesJob) Kick() {}

// Start schedules the daily check while the setting says so.
func (u *Updates) Start() {
	if u != nil {
		u.schedule()
	}
}

// Close stops the daily check and the download, and waits for both to
// end; the part stays.
func (u *Updates) Close() {
	if u == nil {
		return
	}
	u.mu.Lock()
	u.closed = true
	if u.timer != nil {
		u.timer.Stop()
		u.timer = nil
	}
	if u.cancel != nil {
		u.cancel(errAppEnds)
	}
	u.mu.Unlock()
	u.work.Stop()
}

// schedule sets the daily check's timer: a day after the last check, and
// never sooner than a while after the start; none while the setting is
// When I ask.
func (u *Updates) schedule() {
	if u.cfg.Source == nil {
		return
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.timer != nil {
		u.timer.Stop()
		u.timer = nil
	}
	if u.closed || u.st.Every != api.UpdateDaily {
		return
	}
	wait := max(u.tried.Add(u.cfg.Every).Sub(u.cfg.Now()), updateFirstAfter)
	u.timer = time.AfterFunc(wait, u.daily)
}

// daily is the daily check: its failure is not shown, and the next day
// tries again.
func (u *Updates) daily() {
	u.work.Do(func(ctx context.Context) {
		if _, err := u.Check(ctx, false); err != nil {
			log.Printf("updates: the daily check: %v", err)
		}
	})
}

// recordSent adds a request to the sent list: the address asked, the one
// the answer came from after redirects ("" when none came), and what it
// got (board 131).
func (u *Updates) recordSent(what, address, answered, got string) {
	u.cfg.Sent.Record(what, address, answered, got)
}

// Sent is the requests of the sent list since a time, newest first.
func (u *Updates) Sent(since time.Time) []api.SentRequest {
	if u == nil {
		return []api.SentRequest{}
	}
	return u.cfg.Sent.Since(since)
}
