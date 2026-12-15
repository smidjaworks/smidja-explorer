package extensions

import (
	"context"
	"slices"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/setting"
)

// The daily check of updates (board 210; as the app's own updates, ADR
// 0058): off until the owner switches it on, and it asks only while the
// switch for reaching the marketplace is on. Once a day while the app
// runs, never at the start (the first waits a while), it reads the sources
// the installed extensions came from as Updates does, every request in
// Privacy › Sent, then tells the UI (api.EvMarketChecked) with how many of
// the updates the last check had not found: one toast, nothing more.

// The settings of the daily check.
const (
	// keyMarketDaily is the daily check; off when never written.
	keyMarketDaily = "extensionsMarketDaily"
	// keyMarketDailyMs is when it last read the sources, in Unix ms.
	keyMarketDailyMs = "extensionsMarketDailyMs"
)

// The times of the daily check: a day after the last, and never sooner
// than a while after the start, so the start is never a request's reason.
var (
	dailyEvery = 24 * time.Hour
	dailyFirst = 2 * time.Minute
)

// dailyOn says whether the owner switched the daily check on.
func (x *Extensions) dailyOn(ctx context.Context) bool {
	on, err := setting.Read[bool](ctx, x.store, keyMarketDaily)
	return err == nil && on
}

// SetDailyCheck switches the daily check of updates on or off.
func (x *Extensions) SetDailyCheck(ctx context.Context, on bool) error {
	if err := setting.Write(ctx, x.store, keyMarketDaily, on); err != nil {
		return storeError(err)
	}
	logger.Info("the daily check of extension updates was switched", "on", on)
	x.scheduleDaily(ctx)
	x.changed(nil)
	return nil
}

// startDaily sets the daily check's timer at the job's start.
func (x *Extensions) startDaily() {
	x.market.mu.Lock()
	x.market.closed = false
	x.market.mu.Unlock()
	x.scheduleDaily(context.Background())
}

// stopDaily stops the daily check's timer at the job's stop, and ends a
// check under way, waiting for it.
func (x *Extensions) stopDaily() {
	m := &x.market
	m.mu.Lock()
	m.closed = true
	if m.daily != nil {
		m.daily.Stop()
		m.daily = nil
	}
	stop := m.stop
	m.mu.Unlock()
	if stop != nil {
		stop()
	}
	m.checks.Wait()
}

// run runs check in the background under a context the stop ends; none
// after the stop.
func (m *marketRun) run(check func(context.Context)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return
	}
	ctx, stop := context.WithCancel(context.Background())
	m.stop = stop
	m.checks.Go(func() {
		defer stop()
		check(ctx)
	})
}

// scheduleDaily sets the timer a day after the last check, never sooner
// than dailyFirst from now; none while the check is off or after the stop.
func (x *Extensions) scheduleDaily(ctx context.Context) {
	on := x.dailyOn(ctx)
	last, _ := setting.Read[int64](ctx, x.store, keyMarketDailyMs)
	m := &x.market
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.daily != nil {
		m.daily.Stop()
		m.daily = nil
	}
	if m.closed || !on || m.client == nil {
		return
	}
	wait := max(time.UnixMilli(last).Add(dailyEvery).Sub(x.now()), dailyFirst)
	m.daily = time.AfterFunc(wait, func() { m.run(x.dailyCheck) })
}

// dailyCheck reads the sources as Updates does while the marketplace is
// on, and tells the UI; then sets the next.
func (x *Extensions) dailyCheck(ctx context.Context) {
	defer x.scheduleDaily(ctx)
	if on, err := x.marketOn(ctx); err != nil || !on || !x.dailyOn(ctx) {
		return
	}
	u, err := x.MarketUpdates(ctx)
	if ctx.Err() != nil {
		return // the app quits: no check was made
	}
	if err := setting.Write(ctx, x.store, keyMarketDailyMs, x.now().UnixMilli()); err != nil {
		logger.Warn("keep the daily check's time", "err", err)
	}
	if err != nil {
		logger.Warn("the daily check of extension updates failed", "err", err)
		return
	}
	n := x.newUpdates(u.Updates)
	logger.Info("the daily check of extension updates read the sources", "updates", len(u.Updates), "new", n)
	x.b.Send(api.EvMarketChecked, api.MarketChecked{MarketUpdates: u, New: n})
}

// newUpdates counts the updates offered that the last check had not
// found, and keeps them as found.
func (x *Extensions) newUpdates(updates []api.MarketUpdate) int {
	var found []string
	for _, u := range updates {
		if u.Waits == "" {
			found = append(found, u.ID+"@"+u.Version)
		}
	}
	m := &x.market
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, f := range found {
		if !slices.Contains(m.told, f) {
			n++
		}
	}
	m.told = found
	return n
}
