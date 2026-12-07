package app

import (
	"context"
	"log"
	"slices"
	"sync"
	"time"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// The owner's choices of the updates (board 120): Look for updates, the
// skipped version, and the daily check they schedule; and the sent list
// every request is recorded in (D14).

// keptSent is how many requests the sent list keeps at most.
const keptSent = 200

// SetEvery is Look for updates: api.UpdateWhenAsked or api.UpdateDaily.
func (u *Updates) SetEvery(ctx context.Context, every string) error {
	if u == nil || u.cfg.Source == nil {
		return errUpdatesOff()
	}
	if every != api.UpdateWhenAsked && every != api.UpdateDaily {
		return fail(api.APIInvalid, "", "Look for updates is "+api.UpdateWhenAsked+" or "+api.UpdateDaily, nil)
	}
	if err := writeSetting(ctx, u.cfg.Store, keyUpdateEvery, every); err != nil {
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
	if err := writeSetting(ctx, u.cfg.Store, keyUpdateSkipped, version); err != nil {
		return err
	}
	u.mu.Lock()
	u.st.Skipped = version
	u.mu.Unlock()
	u.changed()
	return nil
}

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

// recordSent adds a request of the updates to the sent list.
func (u *Updates) recordSent(ctx context.Context, what, address, got string) {
	noteSent(ctx, u.cfg.Store, api.SentRequest{AtMs: u.cfg.Now().UnixMilli(), What: what, Host: requestHost(address), Got: got})
}

// sentMu keeps two writers of the sent list from losing an entry.
var sentMu sync.Mutex

// noteSent adds a request that left the computer for no file of the
// library to the sent list (board 120 D14, board 136), the oldest past
// keptSent dropped.
func noteSent(ctx context.Context, store c.SettingsStore, r api.SentRequest) {
	sentMu.Lock()
	defer sentMu.Unlock()
	list, _ := readSetting[[]api.SentRequest](ctx, store, keyUpdateSent)
	list = append([]api.SentRequest{r}, list...)
	if len(list) > keptSent {
		list = list[:keptSent]
	}
	if err := writeSetting(ctx, store, keyUpdateSent, list); err != nil {
		log.Printf("the sent list: %v", err)
	}
}

// sentSince is the sent list's requests since a time, newest first.
func sentSince(ctx context.Context, store c.SettingsStore, since time.Time) []api.SentRequest {
	list, _ := readSetting[[]api.SentRequest](ctx, store, keyUpdateSent)
	return slices.DeleteFunc(append([]api.SentRequest{}, list...), func(r api.SentRequest) bool {
		return r.AtMs < since.UnixMilli()
	})
}

// Sent is the requests since a time, newest first.
func (u *Updates) Sent(since time.Time) []api.SentRequest {
	if u == nil {
		return []api.SentRequest{}
	}
	return sentSince(context.Background(), u.cfg.Store, since)
}
