package updates

import (
	"context"
	"crypto/ed25519"
	"errors"
	"net/http"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/app/event"
	"reflib/internal/app/job"
	"reflib/internal/app/setting"
	"reflib/internal/update"

	c "reflib/internal/contracts"
)

// Updates finds, downloads and installs a newer release of the app (ADR
// 0058, board 120). It asks GitHub only when the owner presses Check for
// updates, or at most once a day while Look for updates says so; never
// while the build names no address. A found release is installed only
// after two agreements: Install, which downloads and checks it, and
// Restart and install, which quits and runs the release's own installer
// silently. Every method may be called on nil, which does nothing.
type Updates struct {
	cfg UpdatesConfig
	// work runs the download and the daily check; Close waits for them, so
	// neither writes to the library once it closes.
	work job.Group
	// revs numbers the statuses sent, so the UI drops an older one.
	revs event.Sequence

	mu       sync.Mutex
	st       api.UpdateStatus
	rel      update.Release // the release Found stands for
	tried    time.Time      // the last check, whatever came of it
	cancel   context.CancelCauseFunc
	ready    string // the checked installer's path
	sum      string // its SHA-256, from the signed list
	run      bool   // Restart and install was agreed: run it at the end
	held     []string
	timer    *time.Timer
	closed   bool
	lastSent time.Time // of the download's progress
}

// UpdatesConfig is what the shell hands the updates.
type UpdatesConfig struct {
	Source  update.Source // nil is off
	Key     ed25519.PublicKey
	Address string // the releases' address, named in the sent list
	Version string
	// Portable says the app runs from a folder of its own, not installed
	// (no uninstall.exe beside it): it only opens the release page.
	Portable bool
	DataDir  string
	Store    c.SettingsStore
	Plat     c.Platform
	// Client downloads the installer, through the system's proxy.
	Client *http.Client
	// Board has the Queue's line of a download.
	Board *job.JobBoard
	// Busy are the kinds of running work an install waits for.
	Busy func() []string
	// Quit ends the app as the tray's Quit does, after agreed: both wait
	// while the owner is asked about a text not saved, and neither runs when
	// they stay.
	Quit func(agreed func())
	Emit event.Emit
	// Sent is the core's sent list; NewUpdates makes one over Store when nil.
	Sent *base.SentList
	Now  func() time.Time
	// Every is how long the daily check waits; a day when zero.
	Every time.Duration
}

// The settings of the updates (board 120, Go side 6).
const (
	keyUpdateEvery   = "updates.every"
	keyUpdateSkipped = "updates.skipped"
	keyUpdateChecked = "updates.checkedMs"
	keyUpdateTried   = "updates.triedMs"
	keyUpdateFound   = "updates.found" // the newer release the last check found
)

// The times of the daily check: the first one waits after the start, so
// the start is never the reason for a request (rule 2).
const (
	updateEvery      = 24 * time.Hour
	updateFirstAfter = 2 * time.Minute
)

// NewUpdates makes the updates; Load reads their settings.
func NewUpdates(cfg UpdatesConfig) *Updates {
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Every <= 0 {
		cfg.Every = updateEvery
	}
	if cfg.Sent == nil {
		cfg.Sent = base.NewSentList(cfg.Store, cfg.Now)
	}
	u := &Updates{cfg: cfg}
	u.st = api.UpdateStatus{
		On: cfg.Source != nil, Portable: cfg.Portable, Version: cfg.Version, Every: api.UpdateWhenAsked, Holds: []string{},
	}
	return u
}

// errUpdatesOff refuses a call while the build names no address.
func errUpdatesOff() error {
	return apierr.New(api.APIUnavailable, api.ReasonUpdatesOff, "Updates are off in this build", nil)
}

// errNoUpdate refuses a call that needs a found release or a ready file.
func errNoUpdate() error {
	return apierr.New(api.APIInvalid, "", "There is no update to do this with", nil)
}

// Load reads the settings and how the last install went, and throws away
// the files an earlier download left.
func (u *Updates) Load(ctx context.Context) error {
	if u == nil {
		return nil
	}
	every, err := setting.ReadOr(ctx, u.cfg.Store, keyUpdateEvery, api.UpdateWhenAsked)
	if err != nil {
		return err
	}
	skipped, _ := setting.Read[string](ctx, u.cfg.Store, keyUpdateSkipped)
	checked, _ := setting.Read[int64](ctx, u.cfg.Store, keyUpdateChecked)
	tried, _ := setting.Read[int64](ctx, u.cfg.Store, keyUpdateTried)
	outcome := readOutcome(u.cfg.DataDir, u.cfg.Version)
	clearUpdateFiles(u.cfg.DataDir)
	u.mu.Lock()
	defer u.mu.Unlock()
	if every == api.UpdateDaily {
		u.st.Every = api.UpdateDaily
	}
	u.st.Skipped, u.st.CheckedMs, u.st.Outcome = skipped, checked, outcome
	if tried > 0 {
		u.tried = time.UnixMilli(tried)
	}
	if found, _ := setting.Read[update.Release](ctx, u.cfg.Store, keyUpdateFound); update.Newer(found.Version, u.cfg.Version) {
		u.found(found, true) // the last check's find, until the next check
	}
	return nil
}

// Status is the updates as the UI shows them, with the revision of the
// last status sent.
func (u *Updates) Status() api.UpdateStatus {
	if u == nil {
		return api.UpdateStatus{Every: api.UpdateWhenAsked, Holds: []string{}}
	}
	return u.status(u.revs.Last())
}

// status is Status with its revision.
func (u *Updates) status(rev api.Rev) api.UpdateStatus {
	holds := []string{}
	if u.cfg.Busy != nil {
		holds = append(holds, u.cfg.Busy()...)
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	st := u.st
	st.Rev, st.Holds = rev, holds
	if st.Found != nil {
		found := *st.Found
		st.Found = &found
	}
	return st
}

// changed sends the status to the UI.
func (u *Updates) changed() {
	u.revs.Send(u.cfg.Emit, api.EvUpdatesChanged, func(rev api.Rev) (any, bool) { return u.status(rev), true })
}

// Check asks for the newest release. asked says the owner pressed Check
// for updates: a failure is then said under the row; the daily check's
// failure is not shown (board 120, 13).
func (u *Updates) Check(ctx context.Context, asked bool) (api.UpdateStatus, error) {
	if u == nil || u.cfg.Source == nil {
		return api.UpdateStatus{}, errUpdatesOff()
	}
	u.mu.Lock()
	if u.st.Checking {
		u.mu.Unlock()
		return u.Status(), nil
	}
	u.st.Checking = true
	u.mu.Unlock()
	u.changed()
	rel, answered, err := u.cfg.Source.Latest(ctx)
	u.checked(ctx, rel, answered, err, asked)
	u.changed()
	u.schedule()
	return u.Status(), nil
}

// checked records what a check found, in the state, the settings and the
// sent list.
func (u *Updates) checked(ctx context.Context, rel update.Release, answered string, err error, asked bool) {
	now := u.cfg.Now()
	got := rel.Version
	failed := err != nil && !errors.Is(err, update.ErrNoRelease)
	if failed {
		got = sentFailCode(ctx, err)
		logger.Warn("the check failed", "err", err)
	}
	u.recordSent(api.SentUpdateCheck, u.cfg.Address, answered, got)
	u.keep(ctx, keyUpdateTried, now.UnixMilli())
	if failed {
		u.mu.Lock()
		u.st.Checking, u.tried = false, now
		u.st.Failed, u.st.WaitMs = "", 0
		if asked {
			u.st.Failed, u.st.WaitMs = failCode(err), waitMs(err)
		}
		u.mu.Unlock()
		return
	}
	newer := err == nil && update.Newer(rel.Version, u.cfg.Version)
	u.mu.Lock()
	u.st.Checking, u.tried = false, now
	u.st.Failed, u.st.WaitMs = "", 0
	u.st.CheckedMs = now.UnixMilli()
	u.found(rel, newer)
	u.mu.Unlock()
	if !newer {
		rel = update.Release{}
	}
	u.keep(ctx, keyUpdateChecked, now.UnixMilli()) // written outside the lock the status reads take
	u.keep(ctx, keyUpdateFound, rel)
}

// keep writes a setting of the updates; a failure is logged, and the
// check runs again sooner after the next start.
func (u *Updates) keep(ctx context.Context, key string, v any) {
	if err := setting.Write(ctx, u.cfg.Store, key, v); err != nil {
		logger.Error("keeping a setting", "key", key, "err", err)
	}
}

// found keeps a newer release, or forgets the one kept when there is
// none. A download of another version is let go.
func (u *Updates) found(rel update.Release, newer bool) {
	if !newer {
		if u.st.Download.State == "" {
			u.st.Found, u.rel = nil, update.Release{}
		}
		return
	}
	if u.st.Found != nil && u.st.Found.Version == rel.Version {
		return
	}
	if u.st.Download.State != "" {
		return // a download of the version found before goes on
	}
	u.rel = rel
	u.st.Found = &api.UpdateRelease{
		Version: rel.Version, Name: rel.Name, Notes: rel.Notes, PageURL: rel.PageURL,
		PublishedMs: rel.PublishedMs, Size: rel.Installer.Size, File: rel.Installer.Name,
	}
}

// failCode is a failure's code for the UI.
func failCode(err error) string {
	var wait *update.WaitError
	switch {
	case errors.As(err, &wait):
		return api.UpdateWait
	case errors.Is(err, update.ErrBadReply):
		return api.UpdateBadReply
	}
	return api.UpdateUnreachable
}

// sentFailCode is a failed request's code for the sent list: one cut by the
// owner or the app's end is api.SentStopped, not a server out of reach.
func sentFailCode(ctx context.Context, err error) string {
	if ctx.Err() != nil {
		return api.SentStopped
	}
	return failCode(err)
}

// waitMs is until when GitHub asked to wait; 0 for another failure.
func waitMs(err error) int64 {
	if wait, ok := errors.AsType[*update.WaitError](err); ok {
		return wait.Until.UnixMilli()
	}
	return 0
}
