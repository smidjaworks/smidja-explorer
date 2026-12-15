package extensions

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/extensions/market"
	"reflib/internal/extensions/market/markettest"
	"reflib/internal/library/memlib"
)

// settingStore fails the reads, or the switch-offs, a test names.
type settingStore struct {
	*memlib.Library
	read string // the setting whose read fails
	off  bool   // SetExtensionOn fails
}

func (s *settingStore) Setting(ctx context.Context, key string) (string, bool, error) {
	if key == s.read {
		return "", false, errDisk
	}
	return s.Library.Setting(ctx, key)
}

func (s *settingStore) SetExtensionOn(ctx context.Context, id string, on bool) error {
	if s.off {
		return errDisk
	}
	return s.Library.SetExtensionOn(ctx, id, on)
}

// revokedRig is the rig with "versions" 0.1.0 installed from the source
// own and on.
func revokedRig(t *testing.T, more ...market.Source) (*rig, *markettest.Source) {
	t.Helper()
	src, at := servedSource(t, "own", market.KindStatic)
	src.Add(item, "0.1.0", market.LevelSigned, fingerprint(keyA), packageBytes(t, "0.1.0", keyA))
	r := marketRig(t, marketNow.Add(time.Minute), append([]market.Source{at}, more...)...)
	r.installFrom(t, "own", "")
	must(t, r.lib.SetExtensionOn(tctx, "versions", true))
	return r, src
}

// fileOf writes the market's package of version beside the tests' files.
func fileOf(t *testing.T, version string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "versions.smidja-extension")
	must(t, os.WriteFile(path, packageBytes(t, version, keyA), 0o644))
	return path
}

// Go back never brings back a version a source revoked.
func TestGoBackToARevokedVersionIsRefused(t *testing.T) {
	t.Parallel()
	r, src := revokedRig(t)
	src.RevokeVersion(item, "0.1.0", "Bad")
	src.Add(item, "0.2.0", market.LevelSigned, fingerprint(keyA), packageBytes(t, "0.2.0", keyA))
	src.SetSerial(101)
	r.installFrom(t, "own", "")
	if err := r.x.GoBack(tctx, "versions"); reason(err) != api.ReasonMarketRevoked {
		t.Errorf("Go back: %v", err)
	}
	if v := r.view(t); v.Version != "0.2.0" {
		t.Errorf("version %s", v.Version)
	}
}

// One found on though its mark holds is switched off at the next read.
func TestARevokedExtensionFoundOnIsSwitchedOff(t *testing.T) {
	t.Parallel()
	r, src := revokedRig(t)
	src.RevokeVersion(item, "0.1.0", "Bad")
	src.SetSerial(101)
	_, err := r.x.Refresh(tctx, "own")
	must(t, err)
	must(t, r.lib.SetExtensionOn(tctx, "versions", true))
	_, err = r.x.Refresh(tctx, "own")
	must(t, err)
	if r.view(t).On {
		t.Error("still on")
	}
}

// A version a source read in this run revoked is not added from a file.
func TestARevokedPackageIsNotAdded(t *testing.T) {
	t.Parallel()
	src, at := servedSource(t, "own", market.KindStatic)
	src.RevokeVersion(item, "0.1.0", "Bad")
	r := marketRig(t, marketNow.Add(time.Minute), at)
	_, err := r.x.Refresh(tctx, "own")
	must(t, err)
	path := fileOf(t, "0.1.0")
	if _, err := r.x.ReviewFile(tctx, path); reason(err) != api.ReasonMarketRevoked {
		t.Errorf("the review: %v", err)
	}
	if _, err := r.x.AddPackage(tctx, path); reason(err) != api.ReasonMarketRevoked {
		t.Errorf("the add: %v", err)
	}
}

// Two sources that revoke one extension each keep their own mark: one
// removed leaves the other's.
func TestTwoSourcesMarksAreKeptApart(t *testing.T) {
	t.Parallel()
	r, src := revokedRig(t)
	mine, _ := servedSource(t, "mine", market.KindStatic)
	srv := mine.Serve(t)
	mine.Add(item, "0.1.0", market.LevelSigned, fingerprint(keyA), packageBytes(t, "0.1.0", keyA))
	check, err := CheckSource(srv.URL, mine.Public())
	must(t, err)
	added, err := r.x.AddSource(tctx, "Mine", srv.URL, mine.Public(), check.Fingerprint)
	must(t, err)
	src.RevokeVersion(item, "0.1.0", "Bad")
	src.SetSerial(101)
	mine.RevokeKey(fingerprint(keyA), "Stolen")
	_, err = r.x.Refresh(tctx, "")
	must(t, err)
	must(t, r.x.RemoveSource(tctx, added.ID))
	if v := r.view(t); v.On || v.Revoked != "Bad" {
		t.Errorf("after one source went: on %v, revoked %q", v.On, v.Revoked)
	}
}

// A mark stored by an earlier version of the app, one an extension, reads
// still.
func TestAnEarlierMarkIsRead(t *testing.T) {
	t.Parallel()
	r, _ := revokedRig(t)
	must(t, r.lib.PutSetting(tctx, keyMarketRevoked, `{"versions":{"source":"own","version":"0.1.0","reason":"Bad","atMs":5,"wasOn":true}}`))
	if v := r.view(t); v.Revoked != "Bad" {
		t.Errorf("revoked %q", v.Revoked)
	}
}

// A switch-off that fails leaves the mark, so the next read knows it was
// on.
func TestAMarkIsKeptBeforeTheSwitchOff(t *testing.T) {
	t.Parallel()
	r, src := revokedRig(t)
	src.RevokeVersion(item, "0.1.0", "Bad")
	src.SetSerial(101)
	store := &settingStore{Library: r.lib, off: true}
	r.x.store = store
	if _, err := r.x.Refresh(tctx, "own"); err == nil {
		t.Error("the failed switch-off was not told")
	}
	if v := r.view(t); v.Revoked != "Bad" {
		t.Errorf("revoked %q", v.Revoked)
	}
	store.off = false
	_, err := r.x.Refresh(tctx, "own")
	must(t, err)
	if v := r.view(t); v.On {
		t.Error("still on")
	}
}

// What cannot be read is never taken as nothing: not the marks, the
// serials or the least level.
func TestAnUnreadSettingRefuses(t *testing.T) {
	t.Parallel()
	r, _ := revokedRig(t)
	store := &settingStore{Library: r.lib}
	r.x.store = store
	store.read = keyMarketRevoked
	if err := r.x.Switch(tctx, "versions", true); reason(err) == "" && err == nil {
		t.Error("switched on with the marks unread")
	}
	store.read = keyMarketSerials
	if _, err := r.x.Refresh(tctx, "own"); err == nil {
		t.Error("read with the serials unread")
	}
	store.read = keyMinLevel
	if _, err := r.x.AddPackage(tctx, packageFile(t, "0.3.0", keyA)); err == nil || reason(err) == api.ReasonExtensionExists {
		t.Errorf("added with the least level unread: %v", err)
	}
}

// Install installs the update reviewed from its source, not a file's
// opened since.
func TestInstallTakesTheUpdateItReviewed(t *testing.T) {
	t.Parallel()
	r, src := revokedRig(t)
	src.Add(item, "0.2.0", market.LevelSigned, fingerprint(keyA), packageBytes(t, "0.2.0", keyA))
	src.SetSerial(101)
	_, err := r.x.Refresh(tctx, "own")
	must(t, err)
	_, err = r.x.Review(tctx, "own", item, "")
	must(t, err)
	_, err = r.x.ReviewFile(tctx, fileOf(t, "0.3.0"))
	must(t, err)
	if _, err := r.x.Install(tctx, "own", item, nil); reason(err) != api.ReasonExtensionNoUpdate {
		t.Errorf("the install: %v", err)
	}
	if v := r.view(t); v.Version != "0.1.0" {
		t.Errorf("version %s", v.Version)
	}
}

// An index past its expiry is read again before anything is installed
// from it.
func TestAnExpiredIndexIsReadAgain(t *testing.T) {
	t.Parallel()
	src, at := servedSource(t, "own", market.KindStatic)
	src.Add(item, "0.1.0", market.LevelSigned, fingerprint(keyA), packageBytes(t, "0.1.0", keyA))
	r := marketRig(t, marketNow.Add(time.Minute), at)
	_, err := r.x.Refresh(tctx, "own")
	must(t, err)
	r.x.market.client.Now = func() time.Time { return marketNow.Add(30 * 24 * time.Hour) }
	if _, err := r.x.Review(tctx, "own", item, ""); reason(err) != api.ReasonMarketRefused {
		t.Errorf("the review: %v", err)
	}
}

// A version signed by a key its source may not vouch for is not offered,
// and is refused before its download.
func TestAnotherKeysVersionIsNotOffered(t *testing.T) {
	t.Parallel()
	r, src := revokedRig(t)
	v := src.Add(item, "0.2.0", market.LevelSigned, fingerprint(keyB), packageBytes(t, "0.2.0", keyB))
	src.SetSerial(101)
	u, err := r.x.MarketUpdates(tctx)
	must(t, err)
	if len(u.Updates) != 0 {
		t.Errorf("offered %+v", u.Updates)
	}
	src.Replace(v, []byte("not asked for"))
	if _, err := r.x.Review(tctx, "own", item, "0.2.0"); reason(err) != api.ReasonExtensionSigner {
		t.Errorf("the review: %v", err)
	}
}

// The quit waits for a daily check under way.
func TestTheQuitEndsTheDailyCheck(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	started, ended := make(chan struct{}), make(chan struct{})
	r.x.market.run(func(ctx context.Context) {
		close(started)
		<-ctx.Done()
		close(ended)
	})
	<-started
	r.x.stopDaily()
	select {
	case <-ended:
	default:
		t.Error("the quit did not wait")
	}
	r.x.market.run(func(context.Context) { t.Error("a check began after the quit") })
	apptest.EventuallyWithin(t, slow, "closed", func() bool { r.x.market.mu.Lock(); defer r.x.market.mu.Unlock(); return r.x.market.closed })
}
