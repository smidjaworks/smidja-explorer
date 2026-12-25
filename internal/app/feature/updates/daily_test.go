package updates

import (
	"context"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/setting"
	"reflib/internal/library/memlib"
	"reflib/internal/testkit"
	"reflib/internal/update"
)

// clockSource notes when it was asked for the newest release, since start.
type clockSource struct {
	start time.Time
	asked []time.Duration
}

func (s *clockSource) Latest(context.Context) (update.Release, string, error) {
	s.asked = append(s.asked, time.Since(s.start))
	return update.Release{}, "", update.ErrNoRelease
}

func (s *clockSource) Get(context.Context, string, int64) ([]byte, string, error) {
	return nil, "", update.ErrUnreachable
}

// The daily check asks a day after the last one, never sooner than two
// minutes after the start, and nothing at all while the setting is When I
// ask or once the app ends. Three days pass on the clock of a bubble
// (testing/synctest).
func TestTheDailyCheckAsksWhenItIsDue(t *testing.T) {
	const day = 24 * time.Hour
	set := func(every string) func(*testing.T, *Updates) {
		return func(t *testing.T, u *Updates) { testkit.Must(t, u.SetEvery(context.Background(), every)) }
	}
	cases := []struct {
		name  string
		every string
		last  time.Duration // before the start; 0 for never
		then  func(*testing.T, *Updates)
		want  []time.Duration
	}{
		{"never checked", api.UpdateDaily, 0, nil, []time.Duration{updateFirstAfter, day + updateFirstAfter, 2*day + updateFirstAfter}},
		{"checked within the day", api.UpdateDaily, 5 * time.Hour, nil, []time.Duration{day - 5*time.Hour, 2*day - 5*time.Hour, 3*day - 5*time.Hour}},
		{"due as the app starts", api.UpdateDaily, day, nil, []time.Duration{updateFirstAfter, day + updateFirstAfter, 2*day + updateFirstAfter}},
		{"when I ask", api.UpdateWhenAsked, 0, nil, nil},
		{"changed to when I ask", api.UpdateDaily, 0, set(api.UpdateWhenAsked), nil},
		{"changed to once a day", api.UpdateWhenAsked, 2 * day, set(api.UpdateDaily), []time.Duration{updateFirstAfter, day + updateFirstAfter, 2*day + updateFirstAfter}},
		{"the app ends", api.UpdateDaily, 0, func(_ *testing.T, u *Updates) { u.Close() }, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, lib, src := context.Background(), memlib.New(), &clockSource{start: time.Now()}
				testkit.Must(t, setting.Write(ctx, lib, keyUpdateEvery, tc.every))
				if tc.last > 0 {
					testkit.Must(t, setting.Write(ctx, lib, keyUpdateTried, src.start.Add(-tc.last).UnixMilli()))
				}
				u := NewUpdates(UpdatesConfig{Source: src, Version: "0.1.0", Store: lib})
				testkit.Must(t, u.Load(ctx))
				u.Start()
				if tc.then != nil {
					tc.then(t, u)
				}
				time.Sleep(3 * day)
				u.Close()
				if !slices.Equal(src.asked, tc.want) {
					t.Errorf("asked %v after the start, want %v", src.asked, tc.want)
				}
			})
		})
	}
}

// How the last install went is told until it was seen.
func TestTheOutcomeSeenIsNotShownAgain(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	testkit.Must(t, writePending(dir, pendingUpdate{From: "0.1.0", To: "0.2.0"}))
	u := NewUpdates(UpdatesConfig{Version: "0.2.0", DataDir: dir, Store: memlib.New()})
	testkit.Must(t, u.Load(context.Background()))
	if got := u.Status().Outcome; got.State != api.UpdateInstalled {
		t.Fatalf("before it was seen: %+v", got)
	}
	testkit.Must(t, u.Seen())
	if got := u.Status().Outcome; got != (api.UpdateOutcome{}) {
		t.Fatalf("after it was seen: %+v", got)
	}
}
