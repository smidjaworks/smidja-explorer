package extensionmarket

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
func (m *Market) dailyOn(ctx context.Context) bool {
	on, err := setting.Read[bool](ctx, m.store, keyMarketDaily)
	return err == nil && on
}

// SetDailyCheck switches the daily check of updates on or off.
func (m *Market) SetDailyCheck(ctx context.Context, on bool) error {
	if err := setting.Write(ctx, m.store, keyMarketDaily, on); err != nil {
		return storeError(err)
	}
	logger.Info("the daily check of extension updates was switched", "on", on)
	m.scheduleDaily(ctx)
	m.reg.Changed()
	return nil
}

// Start sets the daily check's timer when the extensions' job starts.
func (m *Market) Start() {
	m.mu.Lock()
	m.closed = false
	m.mu.Unlock()
	m.scheduleDaily(context.Background())
}

// Stop stops the daily check's timer when the job stops, and ends a
// check under way, waiting for it.
func (m *Market) Stop() {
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
func (m *Market) run(check func(context.Context)) {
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
func (m *Market) scheduleDaily(ctx context.Context) {
	on := m.dailyOn(ctx)
	last, _ := setting.Read[int64](ctx, m.store, keyMarketDailyMs)
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.daily != nil {
		m.daily.Stop()
		m.daily = nil
	}
	if m.closed || !on || m.client == nil {
		return
	}
	wait := max(time.Until(time.UnixMilli(last).Add(dailyEvery)), dailyFirst)
	m.daily = time.AfterFunc(wait, func() { m.run(m.dailyCheck) })
}

// dailyCheck reads the sources as Updates does while the marketplace is
// on, and tells the UI; then sets the next.
func (m *Market) dailyCheck(ctx context.Context) {
	defer m.scheduleDaily(ctx)
	if on, err := m.marketOn(ctx); err != nil || !on || !m.dailyOn(ctx) {
		return
	}
	u, err := m.Updates(ctx)
	if ctx.Err() != nil {
		return // the app quits: no check was made
	}
	if err := setting.Write(ctx, m.store, keyMarketDailyMs, time.Now().UnixMilli()); err != nil {
		logger.Warn("keep the daily check's time", "err", err)
	}
	if err != nil {
		logger.Warn("the daily check of extension updates failed", "err", err)
		return
	}
	n := m.newUpdates(u.Updates)
	logger.Info("the daily check of extension updates read the sources", "updates", len(u.Updates), "new", n)
	m.b.Send(api.EvMarketChecked, api.MarketChecked{MarketUpdates: u, New: n})
}

// newUpdates counts the updates offered that the last check had not
// found, and keeps them as found.
func (m *Market) newUpdates(updates []api.MarketUpdate) int {
	var found []string
	for _, u := range updates {
		if u.Waits == "" {
			found = append(found, u.ID+"@"+u.Version)
		}
	}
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
