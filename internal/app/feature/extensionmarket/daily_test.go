package extensionmarket

import (
	"context"
	"net/http"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/app/base"
	"reflib/internal/extensions/market"
	"reflib/internal/extensions/market/markettest"
	"reflib/internal/extensions/market/reach"
	"reflib/internal/library/memlib"

	c "reflib/internal/contracts"
)

var (
	tctx = apptest.Ctx
	must = apptest.Must
)

// slow is the time a wait may take: generous, for a machine whose loopback
// traffic is inspected.
const slow = 30 * time.Second

// marketNow is the test's source's clock.
var marketNow = time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)

// dailyMarket is a market switched on that reads the source at, over a
// registry that installs nothing. What it does with the registry is tested
// with the assembly, which ties the two (internal/app).
func dailyMarket(t *testing.T, at market.Source) (*Market, *memlib.Library, *apptest.Events) {
	t.Helper()
	lib, events := memlib.New(), &apptest.Events{}
	m := marketOver(lib, events, at)
	must(t, m.SwitchMarket(tctx, true))
	return m, lib, events
}

// marketOver is a run of the app's market over lib.
func marketOver(lib *memlib.Library, events *apptest.Events, at market.Source) *Market {
	b := apptest.NewBase(lib, nil, nil)
	b.Version, b.Emit, b.Sent = "0.1.0", events.Add, base.NewSentList(lib, nil)
	m := New(b, lib, Registry{
		MinLevel:     func(context.Context) (string, error) { return api.ExtensionLevelAny, nil },
		HoldInstalls: func() func() { return func() {} },
		Previous:     func(context.Context, c.Extension) (c.Extension, bool) { return c.Extension{}, false },
		Changed:      func() {},
		Rev:          func() api.Rev { return api.Rev{} },
	})
	m.Use(&reach.Client{HTTP: &http.Client{Timeout: 6 * slow}, Now: func() time.Time { return marketNow.Add(time.Minute) }}, []market.Source{at})
	return m
}

// The daily check is off by default; on, it reads the sources while the
// marketplace is on and tells the UI once of what is new.
func TestTheDailyCheckTellsWhatIsNew(t *testing.T) {
	t.Parallel()
	src := markettest.New(t, marketNow)
	at := src.Market("own", market.KindStatic, src.Serve(t).URL)
	src.Add(markettest.Item, "0.1.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.1.0", markettest.KeyA))
	m, lib, events := dailyMarket(t, at)
	must(t, lib.InsertExtension(tctx, c.Extension{
		ID: "versions", Version: "0.1.0", Form: c.ExtensionArchive, Granted: []byte("[]"), Scope: []byte("{}"), Manifest: []byte(markettest.Manifest("0.1.0")), Signer: markettest.Fingerprint(markettest.KeyA), Source: "own",
	}))
	if st, _ := m.State(tctx); st.Daily {
		t.Fatal("the daily check is on by default")
	}
	src.Add(markettest.Item, "0.2.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.2.0", markettest.KeyA))
	src.SetSerial(101)
	m.dailyCheck(tctx)
	if n := events.Count(api.EvMarketChecked); n != 0 {
		t.Fatalf("checked while off: %d", n)
	}
	must(t, m.SetDailyCheck(tctx, true))
	m.dailyCheck(tctx)
	got, ok := events.Last(api.EvMarketChecked).(api.MarketChecked)
	if !ok || got.New != 1 || len(got.Updates) != 1 {
		t.Fatalf("checked %+v", got)
	}
	m.dailyCheck(tctx)
	if again, _ := events.Last(api.EvMarketChecked).(api.MarketChecked); again.New != 0 {
		t.Errorf("told again: %+v", again)
	}
	must(t, m.SwitchMarket(tctx, false))
	asked := len(src.Requests())
	m.dailyCheck(tctx)
	if len(src.Requests()) != asked {
		t.Error("the daily check asked with the marketplace off")
	}
}

// What was told stays told in the next run of the app, also when its source
// was not reached meanwhile; a later version is told.
func TestAnUpdateIsToldOnceAcrossRuns(t *testing.T) {
	t.Parallel()
	src := markettest.New(t, marketNow)
	at := src.Market("own", market.KindStatic, src.Serve(t).URL)
	key := markettest.Fingerprint(markettest.KeyA)
	src.Add(markettest.Item, "0.2.0", market.LevelSigned, key, markettest.Package(t, "0.2.0", markettest.KeyA))
	first, lib, events := dailyMarket(t, at)
	must(t, lib.InsertExtension(tctx, c.Extension{
		ID: "versions", Version: "0.1.0", Form: c.ExtensionArchive, Granted: []byte("[]"), Scope: []byte("{}"), Manifest: []byte(markettest.Manifest("0.1.0")), Signer: key, Source: "own",
	}))
	must(t, first.SetDailyCheck(tctx, true))
	t.Cleanup(first.Stop)
	told := func(m *Market) int {
		t.Helper()
		m.dailyCheck(tctx)
		got, ok := events.Last(api.EvMarketChecked).(api.MarketChecked)
		if !ok {
			t.Fatal("the check told nothing")
		}
		return got.New
	}
	if n := told(first); n != 1 {
		t.Fatalf("new in the first run: %d", n)
	}
	away := at
	away.Base = "http://127.0.0.1:1/"
	for name, from := range map[string]market.Source{"unreached": away, "reached": at} {
		m := marketOver(lib, events, from)
		t.Cleanup(m.Stop)
		if n := told(m); n != 0 {
			t.Errorf("%s in another run: %d told again", name, n)
		}
	}
	src.Add(markettest.Item, "0.3.0", market.LevelSigned, key, markettest.Package(t, "0.3.0", markettest.KeyA))
	src.SetSerial(101)
	last := marketOver(lib, events, at)
	t.Cleanup(last.Stop)
	if n := told(last); n != 1 {
		t.Errorf("a later version: %d told", n)
	}
}

// The quit does not wait for a read that waits for another one, and says
// nothing against its source.
func TestAWaitingReadEndsWithItsContext(t *testing.T) {
	t.Parallel()
	src := markettest.New(t, marketNow)
	at := src.Market("own", market.KindStatic, src.Serve(t).URL)
	m, _, _ := dailyMarket(t, at)
	release, err := m.hold(tctx)
	must(t, err)
	ctx, cancel := context.WithCancel(tctx)
	done := make(chan error, 1)
	go func() { _, err := m.readSource(ctx, at); done <- err }()
	cancel()
	select {
	case err := <-done:
		if err == nil {
			t.Error("a read ended by the quit gave no error")
		}
	case <-time.After(slow):
		t.Fatal("the read waits on")
	}
	release()
	if len(m.failed) != 0 || len(src.Requests()) != 0 {
		t.Errorf("failed %v, asked %v", m.failed, src.Requests())
	}
}

// The quit waits for a daily check under way.
func TestTheQuitEndsTheDailyCheck(t *testing.T) {
	t.Parallel()
	m := New(apptest.NewBase(memlib.New(), nil, nil), memlib.New(), Registry{})
	started, ended := make(chan struct{}), make(chan struct{})
	m.run(func(ctx context.Context) {
		close(started)
		<-ctx.Done()
		close(ended)
	})
	<-started
	m.Stop()
	select {
	case <-ended:
	default:
		t.Error("the quit did not wait")
	}
	m.run(func(context.Context) { t.Error("a check began after the quit") })
	apptest.EventuallyWithin(t, slow, "closed", func() bool { m.mu.Lock(); defer m.mu.Unlock(); return m.closed })
}
