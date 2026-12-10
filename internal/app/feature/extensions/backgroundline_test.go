package extensions

import (
	"bytes"
	"context"
	"encoding/json"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/app/setting"
	"reflib/internal/extensions"
	"reflib/internal/extensions/call"
	"reflib/internal/extensions/exttest"

	c "reflib/internal/contracts"
)

// newBackgroundRig is the find rig with its three files listed for the
// background line, the waits short, held while held says so, and the job
// started.
func newBackgroundRig(t *testing.T, held *atomic.Bool) *findRig {
	t.Helper()
	r := newFindRig(t, extensions.PermCommand, extensions.PermClaim, extensions.PermMD5)
	r.x.find.times = findTimes{
		poll: slow, unreachable: 10 * time.Millisecond, unreachableLong: 10 * time.Millisecond,
		unavailable: 10 * time.Millisecond, retry: 10 * time.Millisecond, pace: time.Millisecond,
	}
	r.x.FindFiles = func(_ context.Context, _ []c.DirID) ([]c.FileID, error) { return slices.Clone(r.files), nil }
	r.x.UseFindHold(held.Load)
	r.x.Job().Start()
	return r
}

// findRequests are the source.find requests the fake got.
func findRequests(r *findRig) []exttest.Request {
	var out []exttest.Request
	for _, q := range r.fake.Requests() {
		if q.Path == "/hooks/"+extensions.HookSourceFind {
			out = append(out, q)
		}
	}
	return out
}

// kept are the files with a source.find result of the rig's extension.
func kept(t *testing.T, r *findRig) map[c.FileID]string {
	t.Helper()
	results, err := r.lib.ExtensionResultsFor(tctx, r.files)
	must(t, err)
	out := map[c.FileID]string{}
	for id, rs := range results {
		if v, ok := foundVersion(rs, r.id); ok {
			out[id] = v
		}
	}
	return out
}

// The line is off by default; switched on it asks about the files not
// held back, once each, with the reason background, keeps the answers,
// records Sent and reads the sources again; looking again asks nothing
// more, as every file is answered by this version.
func TestTheBackgroundLineAsksEachFileOnce(t *testing.T) {
	t.Parallel()
	r := newBackgroundRig(t, &atomic.Bool{})
	view := r.x.View(tctx, mustExtension(t, r))
	if !view.Background.Offered || view.Background.On || view.Background.PerMinute != 60 {
		t.Fatalf("background %+v", view.Background)
	}
	must(t, r.x.SetBackground(tctx, r.id, true))
	apptest.EventuallyWithin(t, slow, "the answers kept", func() bool { return len(kept(t, r)) == 2 })
	reqs := findRequests(r)
	if len(reqs) != 2 || !bytes.Contains(reqs[0].Body, []byte(`"reason":"background"`)) {
		t.Fatalf("requests %d, first %s", len(reqs), firstBody(reqs))
	}
	if _, ok := kept(t, r)[r.files[1]]; ok {
		t.Error("the file held back was asked about")
	}
	checkSent(t, r, r.files[0], r.files[1])
	apptest.EventuallyWithin(t, slow, "the sources read again", func() bool {
		r.mu.Lock()
		defer r.mu.Unlock()
		return len(r.reread) == 2
	})
	r.x.kickFinders()
	time.Sleep(50 * time.Millisecond)
	if n := len(findRequests(r)); n != 2 {
		t.Errorf("asked again: %d requests", n)
	}
	if !r.x.View(tctx, mustExtension(t, r)).Background.On {
		t.Error("not shown on")
	}
}

// A file answered by an older version of the extension is not asked again
// by the line: only Ask again for all asks again (design §11).
func TestTheBackgroundLinePassesOverOlderAnswers(t *testing.T) {
	t.Parallel()
	r := newBackgroundRig(t, &atomic.Bool{})
	older := c.ExtensionResult{
		File: r.files[0], Extension: r.id, Hook: extensions.HookSourceFind, Version: "0.0.1", Payload: []byte(`{"claims":[]}`), At: time.Now(),
	}
	must(t, r.lib.PutExtensionResult(tctx, older))
	must(t, r.x.SetBackground(tctx, r.id, true))
	// The files are asked in order, so the older one would have been asked first.
	apptest.EventuallyWithin(t, slow, "the new file answered", func() bool { return kept(t, r)[r.files[2]] != "" })
	reqs := findRequests(r)
	if len(reqs) != 1 || !bytes.Contains(reqs[0].Body, []byte(`"ref":`+itoa(int(r.files[2])))) {
		t.Fatalf("requests %d, first %s", len(reqs), firstBody(reqs))
	}
	if v := kept(t, r)[r.files[0]]; v != "0.0.1" {
		t.Errorf("the older answer became %q", v)
	}
}

func firstBody(reqs []exttest.Request) string {
	if len(reqs) == 0 {
		return ""
	}
	return string(reqs[0].Body)
}

func mustExtension(t *testing.T, r *findRig) c.Extension {
	t.Helper()
	e, err := r.lib.Extension(tctx, r.id)
	must(t, err)
	return e
}

// The pause holds the line: nothing is asked until it lets go.
func TestTheBackgroundLineIsHeldByThePause(t *testing.T) {
	t.Parallel()
	held := &atomic.Bool{}
	held.Store(true)
	r := newBackgroundRig(t, held)
	must(t, r.x.SetBackground(tctx, r.id, true))
	time.Sleep(100 * time.Millisecond)
	if n := len(findRequests(r)); n != 0 {
		t.Fatalf("asked %d files while paused", n)
	}
	held.Store(false)
	apptest.EventuallyWithin(t, slow, "the answers kept", func() bool { return len(kept(t, r)) == 2 })
}

// rate_limited has the line wait its retryAfter, then ask about the same
// file again; the line shows its next try meanwhile.
func TestTheBackgroundLineWaitsWhenRateLimited(t *testing.T) {
	t.Parallel()
	r := newBackgroundRig(t, &atomic.Bool{})
	limited, err := json.Marshal(exttest.Failure(extensions.CodeRateLimited, 1))
	must(t, err)
	r.fake.Script(extensions.HookSourceFind, exttest.Script{Reply: limited})
	must(t, r.x.SetBackground(tctx, r.id, true))
	line := r.x.b.Jobs.Line(api.JobExtensionFind, r.id)
	apptest.EventuallyWithin(t, slow, "the line waiting", func() bool {
		st := line.Snapshot()
		return st.State == api.JobWaiting && st.NextMs > 0
	})
	asked := len(findRequests(r))
	r.fake.Script(extensions.HookSourceFind, exttest.Script{})
	apptest.EventuallyWithin(t, slow, "the answers kept", func() bool { return len(kept(t, r)) == 2 })
	if len(kept(t, r)) != 2 || asked == 0 {
		t.Errorf("asked %d before the wait", asked)
	}
}

// The waits after a failure: retryAfter, else the defaults; a tool not
// reachable a minute apart, then ten minutes; another failure passes the
// file over.
func TestTheBackgroundLinesWaits(t *testing.T) {
	t.Parallel()
	x := &Extensions{find: finders{times: defaultFindTimes}}
	s := &findState{}
	cases := []struct {
		err   error
		wait  time.Duration
		again bool
	}{
		{&call.Failure{Kind: call.KindError, Code: extensions.CodeRateLimited, RetryAfter: 30 * time.Second}, 30 * time.Second, true},
		{&call.Failure{Kind: call.KindError, Code: extensions.CodeUnavailable}, 10 * time.Minute, true},
		{&call.Failure{Kind: call.KindTimedOut}, 0, false},
		{&call.Failure{Kind: call.KindRefused}, time.Minute, true},
	}
	for _, tc := range cases {
		if wait, again := x.findWait(s, tc.err); wait != tc.wait || again != tc.again {
			t.Errorf("%v: %v %v", tc.err, wait, again)
		}
	}
	for range unreachableTries {
		x.findWait(s, &call.Failure{Kind: call.KindRefused})
	}
	if wait, _ := x.findWait(s, &call.Failure{Kind: call.KindRefused}); wait != 10*time.Minute {
		t.Errorf("after %d tries: %v", s.unreachable, wait)
	}
}

// Switching on is refused without sources.claim; Remove switches the line
// off, so the extension added again starts off.
func TestTheBackgroundSwitch(t *testing.T) {
	t.Parallel()
	r := newFindRig(t, extensions.PermCommand)
	err := r.x.SetBackground(tctx, r.id, true)
	if reason(err) != api.ReasonExtensionDenied {
		t.Fatalf("without sources.claim: %v", err)
	}
	must(t, r.x.Grant(tctx, r.id, []string{extensions.PermCommand, extensions.PermClaim}))
	must(t, r.x.SetBackground(tctx, r.id, true))
	must(t, r.x.Remove(tctx, r.id, false))
	ids, err := settingIDs(r)
	must(t, err)
	if len(ids) != 0 {
		t.Errorf("after Remove: %v", ids)
	}
}

// settingIDs are the extensions whose line is switched on.
func settingIDs(r *findRig) ([]string, error) {
	return setting.Read[[]string](tctx, r.lib, KeyBackground)
}

// A change of the extensions that leaves a line's plan as it was does not
// have it look for files again; WakeFinders, sources read, does.
func TestTheBackgroundLineWakesOnlyWhenFilesMayBeDue(t *testing.T) {
	t.Parallel()
	r := newBackgroundRig(t, &atomic.Bool{})
	var listed atomic.Int32
	r.x.FindFiles = func(_ context.Context, _ []c.DirID) ([]c.FileID, error) {
		listed.Add(1)
		return slices.Clone(r.files), nil
	}
	must(t, r.x.SetBackground(tctx, r.id, true))
	apptest.EventuallyWithin(t, slow, "the answers kept", func() bool { return len(kept(t, r)) == 2 })
	apptest.EventuallyWithin(t, slow, "the line idle", func() bool {
		before := listed.Load()
		time.Sleep(30 * time.Millisecond)
		return listed.Load() == before
	})
	before := listed.Load()
	for range 3 {
		r.x.changed(nil)
	}
	time.Sleep(50 * time.Millisecond)
	if n := listed.Load(); n != before {
		t.Fatalf("listed %d more times after changes that kept its plan", n-before)
	}
	r.x.WakeFinders()
	apptest.EventuallyWithin(t, slow, "the line woken", func() bool { return listed.Load() > before })
}
