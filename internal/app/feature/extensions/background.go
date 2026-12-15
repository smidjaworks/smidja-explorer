package extensions

import (
	"context"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/job"
	"reflib/internal/app/setting"
	"reflib/internal/extensions"

	c "reflib/internal/contracts"
)

// The background lines of source.find (step 3.4; docs/design/extensions/
// hooks.md §5): an extension whose manifest offers source.find in the
// background is asked about the files of its scope with no settled site,
// one a call, while the owner has its line on (off by default), it is on,
// the switch for all is, and it is granted sources.claim. One line of the
// Queue each (api.JobExtensionFind), on the extensions' job: a manager
// starts and stops the lines as the extensions change (a line whose plan
// is the same goes on undisturbed), and wakes them when files may have
// become due (WakeFinders); each line is held by the pause and the
// governor's light hold (UseFindHold). The line itself is
// backgroundline.go.

// KeyBackground is the setting of the extensions whose background line the
// owner switched on, by ID; none when never written.
const KeyBackground = "extensionsBackground"

// FindFiles are the files of a scope (its library folders, none for all)
// the background line asks about: the images whose sources were read and
// settled no site, newest first, in a slice the line may change. Set by
// the assembly; nil asks about none.
type FindFiles func(ctx context.Context, scope []c.DirID) ([]c.FileID, error)

// finders are the background lines running, by extension, and what wakes
// their manager: wake to look at the extensions again, due to wake the
// lines.
type finders struct {
	life  job.Group // the manager and the lines; its stop ends them all
	start sync.Once
	wake  chan struct{}
	due   chan struct{}
	held  atomic.Pointer[func() bool]
	times findTimes
	// seen is told what the manager and the lines did; the zero value
	// tells no one. Set before the job starts.
	seen findSeen
	// running are the lines by extension ID; only the manager touches it.
	running map[string]*finder
}

// findSeen is told of each look of the manager at the extensions after a
// kick, with the lines it started, and of each look of a line that found
// nothing due: the tests wait on them, not on a time. A nil func is told
// nothing.
type findSeen struct {
	looked func(started int)
	idle   func()
}

// finder is one extension's line running.
type finder struct {
	key    string // what it was started for (findPlan.key)
	cancel context.CancelFunc
	done   chan struct{}
	wake   chan struct{}
}

// findPlan is an extension whose line should run, as it runs.
type findPlan struct {
	e   c.Extension
	m   extensions.Manifest
	key string // its version, scope, grant and rate: a change starts its line again
}

// UseFindHold has the background lines held while held says so: the pause
// and the governor's light hold.
func (x *Extensions) UseFindHold(held func() bool) { x.find.held.Store(&held) }

// findHeld says whether the background lines are held now.
func (x *Extensions) findHeld() bool {
	held := x.find.held.Load()
	return held != nil && *held != nil && (*held)()
}

// kickFinders has the manager look at the extensions again. It never
// blocks.
func (x *Extensions) kickFinders() { wakeUp(x.find.wake) }

// WakeFinders has the background lines look for files due at once: the
// sources were read, so files may have settled no site. It never blocks.
func (x *Extensions) WakeFinders() { wakeUp(x.find.due) }

// startFinders starts the manager of the background lines, once.
func (x *Extensions) startFinders() {
	x.find.start.Do(func() { x.find.life.Go(x.manageFinders) })
}

// stopFinders ends every background line and waits for them: the app
// quits, before the tools stop.
func (x *Extensions) stopFinders() { x.find.life.Stop() }

// manageFinders starts and stops the lines as the extensions change, until
// ctx ends.
func (x *Extensions) manageFinders(ctx context.Context) {
	x.find.running = map[string]*finder{}
	x.reconcileFinders(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-x.find.wake:
			started := x.reconcileFinders(ctx)
			if x.find.seen.looked != nil {
				x.find.seen.looked(started)
			}
		case <-x.find.due:
			for _, f := range x.find.running {
				wakeUp(f.wake)
			}
		}
	}
}

// reconcileFinders stops the lines no longer wanted or wanted otherwise
// and starts those missing; the others go on as they were. It returns how
// many it started.
func (x *Extensions) reconcileFinders(ctx context.Context) (started int) {
	want, err := x.wantedFinders(ctx)
	if err != nil {
		if ctx.Err() == nil {
			logger.Error("read the extensions' background lines", "err", err)
		}
		return 0
	}
	for id, f := range x.find.running {
		if p, ok := want[id]; !ok || p.key != f.key {
			f.cancel()
			<-f.done
			delete(x.find.running, id)
		}
	}
	for id, p := range want {
		if _, ok := x.find.running[id]; !ok {
			x.startFinder(ctx, p)
			started++
		}
	}
	return started
}

// startFinder starts the line of p under ctx.
func (x *Extensions) startFinder(ctx context.Context, p findPlan) {
	fctx, cancel := context.WithCancel(ctx)
	f := &finder{key: p.key, cancel: cancel, done: make(chan struct{}), wake: make(chan struct{}, 1)}
	if !x.find.life.Go(func(context.Context) {
		defer close(f.done)
		x.runFinder(fctx, p, f.wake)
	}) {
		cancel()
		return
	}
	x.find.running[p.e.ID] = f
}

// wakeUp sends a wake on w unless one waits. It never blocks.
func wakeUp(w chan struct{}) {
	select {
	case w <- struct{}{}:
	default:
	}
}

// wantedFinders are the extensions whose line should run now, by ID.
func (x *Extensions) wantedFinders(ctx context.Context) (map[string]findPlan, error) {
	all, err := x.AllOn(ctx)
	if err != nil || !all {
		return nil, err
	}
	ids, err := setting.Read[[]string](ctx, x.store, KeyBackground)
	if err != nil || len(ids) == 0 {
		return nil, err
	}
	rows, err := x.store.Extensions(ctx)
	if err != nil {
		return nil, err
	}
	out := map[string]findPlan{}
	for _, e := range rows {
		m := x.manifestOf(e)
		if e.On && slices.Contains(ids, e.ID) && offersBackground(m) && extensions.Allowed(grantOf(e.Granted), extensions.PermClaim) {
			key := m.Version + "|" + string(e.Scope) + "|" + string(e.Granted) + "|" + strconv.Itoa(perMinuteOf(m))
			out[e.ID] = findPlan{e: e, m: m, key: key}
		}
	}
	return out, nil
}

// offersBackground says whether m serves source.find in the background.
func offersBackground(m extensions.Manifest) bool {
	return slices.Contains(m.Hooks, extensions.HookSourceFind) && m.SourceFind != nil && m.SourceFind.Background
}

// defaultPerMinute is the files a minute of a manifest that names none.
const defaultPerMinute = 6

// perMinuteOf is how many files a minute m's line asks about at most.
func perMinuteOf(m extensions.Manifest) int {
	if m.SourceFind == nil || m.SourceFind.PerMinute < 1 {
		return defaultPerMinute
	}
	return m.SourceFind.PerMinute
}

// SetBackground switches the background line of the extension id on or
// off. On is refused for one that does not offer it or is not granted
// sources.claim.
func (x *Extensions) SetBackground(ctx context.Context, id string, on bool) error {
	e, err := x.store.Extension(ctx, id)
	if err != nil {
		return storeError(err)
	}
	if on {
		if !offersBackground(x.manifestOf(e)) {
			return errNoBackground(id)
		}
		if !extensions.Allowed(grantOf(e.Granted), extensions.PermClaim) {
			return errDenied(id, extensions.PermClaim)
		}
	}
	if err := x.writeBackground(ctx, id, on); err != nil {
		return storeError(err)
	}
	logger.Info("an extension's background line was switched", "extension", id, "on", on)
	x.changed(nil)
	return nil
}

// writeBackground keeps id among the lines switched on, or not.
func (x *Extensions) writeBackground(ctx context.Context, id string, on bool) error {
	x.lines.Lock()
	defer x.lines.Unlock()
	ids, err := setting.Read[[]string](ctx, x.store, KeyBackground)
	if err != nil {
		return err
	}
	was := slices.Contains(ids, id)
	if was == on {
		return nil
	}
	ids = slices.DeleteFunc(ids, func(s string) bool { return s == id })
	if on {
		ids = append(ids, id)
	}
	return setting.Write(ctx, x.store, KeyBackground, ids)
}

// backgroundOn are the extensions whose background line is switched on,
// read once for a page or a list; none, logged, when they cannot be read.
func (x *Extensions) backgroundOn(ctx context.Context) []string {
	ids, err := setting.Read[[]string](ctx, x.store, KeyBackground)
	if err != nil {
		logger.Error("read the extensions' background lines", "err", err)
	}
	return ids
}

// backgroundView is e's background line as its page shows it, on the
// lines on.
func backgroundView(e c.Extension, m extensions.Manifest, on []string) api.ExtensionBackground {
	return api.ExtensionBackground{Offered: offersBackground(m), PerMinute: perMinuteOf(m), On: slices.Contains(on, e.ID)}
}

func errNoBackground(id string) error {
	return apierr.New(api.APIInvalid, api.ReasonExtensionNoBackground, "The extension "+id+" does not look for sources in the background",
		map[string]string{"id": id})
}

// findTimes are the background line's waits.
type findTimes struct {
	poll            time.Duration // a line with nothing to do looks again
	unreachable     time.Duration // a tool not reachable is tried again, at first
	unreachableLong time.Duration // and after unreachableTries
	unavailable     time.Duration // the tool's unavailable that names no retryAfter
	retry           time.Duration // after an error of the app's own
	// pace is the wait between two calls; 0 is the manifest's perMinute.
	pace time.Duration
}

// unreachableTries are the tries a minute apart before a tool not
// reachable is tried every ten minutes.
const unreachableTries = 5

// defaultFindTimes are the waits of docs/design/extensions.md §13 and
// hooks.md §5.
var defaultFindTimes = findTimes{
	poll: 10 * time.Minute, unreachable: time.Minute, unreachableLong: 10 * time.Minute,
	unavailable: 10 * time.Minute, retry: time.Minute,
}
