package app

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/feature/extensionmarket"
	"reflib/internal/extensions/market"
	"reflib/internal/extensions/market/markettest"
)

// heldSource serves inner and holds the request of path until the test lets
// it go; asked is closed when it came.
type heldSource struct {
	base  string
	asked chan struct{}
	free  func()
}

func holdSource(t *testing.T, inner, path string) heldSource {
	t.Helper()
	asked, freed := make(chan struct{}), make(chan struct{})
	var once sync.Once
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		if q.URL.Path == path {
			once.Do(func() { close(asked) })
			<-freed
		}
		passOn(t, w, inner+strings.TrimPrefix(q.URL.Path, "/"))
	}))
	t.Cleanup(srv.Close)
	free := sync.OnceFunc(func() { close(freed) })
	t.Cleanup(free) // before the server closes, which waits for its requests
	return heldSource{base: srv.URL + "/", asked: asked, free: free}
}

// within waits for ch, or fails saying what did not come.
func within[T any](t *testing.T, ch <-chan T, what string) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(marketSlow):
		t.Fatalf("%s did not come", what)
	}
	panic("unreachable")
}

// Cancel ends a download that waits for another source's read, without
// waiting for that read.
func TestCancelEndsAWaitingDownload(t *testing.T) {
	t.Parallel()
	src, own := servedSource(t, "own", market.KindStatic)
	src.Add(markettest.Item, "0.1.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.1.0", markettest.KeyA))
	_, slow := servedSource(t, "slow", market.KindStatic)
	held := holdSource(t, slow.Base, markettest.CatalogPath)
	slow.Base = held.base
	r := newMarketRig(t, marketNow.Add(time.Minute), own, slow)
	_, err := r.m.Refresh(tctx, "own")
	must(t, err)
	read := make(chan error, 1)
	go func() { _, err := r.m.Refresh(tctx, "slow"); read <- err }()
	within(t, held.asked, "the slow source's read")
	reviewed := make(chan error, 1)
	go func() { _, err := r.m.Review(tctx, "own", markettest.Item, ""); reviewed <- err }()
	for done := false; !done; { // until the review began, a Cancel finds nothing to stop
		must(t, r.m.Cancel(tctx, "own", markettest.Item))
		select {
		case err := <-reviewed:
			done = true
			if reason(err) != api.ReasonMarketCanceled {
				t.Errorf("a waiting download cancelled: %v", err)
			}
		case <-time.After(20 * time.Millisecond):
		}
	}
	select {
	case <-read:
		t.Error("the slow source was read before it was let go")
	default:
	}
	held.free()
	must(t, within(t, read, "the slow source's read"))
}

// A source removed while it is read leaves nothing: no mark, no read, and
// the extension it revokes stays on.
func TestASourceRemovedWhileReadLeavesNothing(t *testing.T) {
	t.Parallel()
	r, _ := revokedRig(t)
	mine := markettest.New(t, marketNow)
	mine.Add(markettest.Item, "0.1.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.1.0", markettest.KeyA))
	mine.RevokeKey(markettest.Fingerprint(markettest.KeyA), "Stolen")
	held := holdSource(t, mine.Serve(t).URL+"/", markettest.IndexPath+".sig") // its last request
	check, err := extensionmarket.CheckSource(held.base, mine.Public())
	must(t, err)
	added, err := r.m.AddSource(tctx, "Mine", held.base, mine.Public(), check.Fingerprint)
	must(t, err)
	type result struct {
		read api.MarketRead
		err  error
	}
	read := make(chan result, 1)
	go func() { got, err := r.m.Refresh(tctx, added.ID); read <- result{got, err} }()
	within(t, held.asked, "the read")
	must(t, r.m.RemoveSource(tctx, added.ID))
	held.free()
	got := within(t, read, "the read's end")
	if got.err != nil || len(got.read.Sources) != 0 || len(got.read.Revoked) != 0 {
		t.Errorf("the read of a source gone: %+v, %v", got.read, got.err)
	}
	if ms := r.marks(t); len(ms) != 0 {
		t.Errorf("marks left %+v", ms)
	}
	if v := r.view(t); !v.On || v.Revoked != "" {
		t.Errorf("the extension: on %v, revoked %q", v.On, v.Revoked)
	}
}

// A mark an owner's source left behind when it was removed says nothing:
// nobody could take it back.
func TestAMarkOfARemovedSourceSaysNothing(t *testing.T) {
	t.Parallel()
	r, _ := revokedRig(t)
	must(t, r.lib.PutSetting(tctx, settingMarketRevoked, `{"versions":[{"source":"owner-0123456789ab","version":"0.1.0","reason":"Bad","atMs":5}]}`))
	if v := r.view(t); v.Revoked != "" {
		t.Errorf("revoked %q", v.Revoked)
	}
	if err := r.x.Switch(tctx, "versions", true); reason(err) == api.ReasonMarketRevoked {
		t.Errorf("refused as revoked: %v", err)
	}
}

// A source whose revocation could not be applied is told, and leaves the
// sources after it theirs.
func TestAFailedSwitchOffLeavesTheOtherSourcesRead(t *testing.T) {
	t.Parallel()
	second, at := servedSource(t, "second", market.KindStatic)
	second.Add(markettest.OtherItem, "0.1.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyB), markettest.OtherPackage(t, "0.1.0", markettest.KeyB))
	r, src := revokedRig(t, at)
	src.RevokeVersion(markettest.Item, "0.1.0", "Bad")
	src.SetSerial(101)
	r.store.off = true
	read, err := r.m.Refresh(tctx, "")
	if err == nil {
		t.Error("the failed switch-off was not told")
	}
	if len(read.Sources) != 2 || !slices.ContainsFunc(read.Sources, func(s api.MarketSource) bool { return s.ID == "second" && s.Items == 1 && s.CheckedMs > 0 }) {
		t.Errorf("read %+v", read.Sources)
	}
}
