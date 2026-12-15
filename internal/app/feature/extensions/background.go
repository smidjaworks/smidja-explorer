package extensions

import (
	"context"
	"slices"
	"strconv"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/setting"
	"reflib/internal/extensions"

	c "reflib/internal/contracts"
)

// The background lines of source.find (step 3.4; docs/design/extensions/
// hooks.md §5): an extension whose manifest offers source.find in the
// background is asked about the files of its scope with no settled site,
// one a call, while the owner has its line on (off by default), it is on,
// the switch for all is, and it is granted sources.claim. One line of the
// Queue each (api.JobExtensionFind), on the extensions' job, started and
// stopped by the lines' manager (lines.go) and woken when files may have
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

// finders are the background lines of source.find.
type finders struct {
	lines
	times findTimes
	// idle is told of each look of a line that found nothing due: the
	// tests wait on it. nil is told nothing. Set before the job starts.
	idle func()
}

// UseFindHold has the background lines held while held says so: the pause
// and the governor's light hold.
func (x *Extensions) UseFindHold(held func() bool) { x.find.useHold(held) }

// kickLines has the managers of the background lines look at the
// extensions again. It never blocks.
func (x *Extensions) kickLines() {
	wakeUp(x.find.wake)
	wakeUp(x.previews.wake)
}

// WakeFinders has the background lines look for files due at once: the
// sources were read, so files may have settled no site. It never blocks.
func (x *Extensions) WakeFinders() { wakeUp(x.find.due) }

// wantedFinders are the extensions whose line should run now, by ID.
func (x *Extensions) wantedFinders(ctx context.Context) (map[string]linePlan, error) {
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
	out := map[string]linePlan{}
	for _, e := range rows {
		m := x.manifestOf(e)
		if e.On && slices.Contains(ids, e.ID) && offersBackground(m) && extensions.Allowed(grantOf(e.Granted), extensions.PermClaim) {
			// its version, scope, grant and rate
			key := m.Version + "|" + string(e.Scope) + "|" + string(e.Granted) + "|" + strconv.Itoa(perMinuteOf(m))
			out[e.ID] = linePlan{e: e, m: m, key: key}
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
