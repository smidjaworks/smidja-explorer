package app

import (
	"context"
	"crypto/ed25519"
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/feature/extensionmarket"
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
func revokedRig(t *testing.T, more ...market.Source) (*marketRig, *markettest.Source) {
	t.Helper()
	src, at := servedSource(t, "own", market.KindStatic)
	src.Add(markettest.Item, "0.1.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.1.0", markettest.KeyA))
	r := newMarketRig(t, marketNow.Add(time.Minute), append([]market.Source{at}, more...)...)
	r.installFrom(t, "own", "")
	must(t, r.lib.SetExtensionOn(tctx, "versions", true))
	return r, src
}

// fileOf writes the market's package of version beside the tests' files.
func fileOf(t *testing.T, version string, key ed25519.PrivateKey) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "versions.smidja-extension")
	must(t, os.WriteFile(path, markettest.Package(t, version, key), 0o644))
	return path
}

// Go back never brings back a version a source revoked.
func TestGoBackToARevokedVersionIsRefused(t *testing.T) {
	t.Parallel()
	r, src := revokedRig(t)
	src.RevokeVersion(markettest.Item, "0.1.0", "Bad")
	src.Add(markettest.Item, "0.2.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.2.0", markettest.KeyA))
	src.SetSerial(101)
	r.installFrom(t, "own", "")
	if err := r.x.GoBack(tctx, "versions"); reason(err) != api.ReasonMarketRevoked {
		t.Errorf("Go back: %v", err)
	}
	if v := r.view(t); v.Version != "0.2.0" {
		t.Errorf("version %s", v.Version)
	}
}

// restarted is the market as a new run of the app finds it: no source read
// yet, the settings as they are.
func (r *marketRig) restarted() { r.m.Use(r.client, []market.Source{}) }

// updated installs version 0.2.0 from the source own and switches it on;
// serial numbers its documents.
func (r *marketRig) updated(t *testing.T, src *markettest.Source, serial int64) {
	t.Helper()
	src.Add(markettest.Item, "0.2.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.2.0", markettest.KeyA))
	src.SetSerial(serial)
	r.installFrom(t, "own", "")
	must(t, r.lib.SetExtensionOn(tctx, "versions", true))
}

// A version kept for Go back that is revoked once it is no longer in use
// stays refused after a restart, and the version in use stays on.
func TestTheVersionKeptForGoBackIsMarkedRevoked(t *testing.T) {
	t.Parallel()
	r, src := revokedRig(t)
	r.updated(t, src, 101)
	src.RevokeVersion(markettest.Item, "0.1.0", "Bad")
	src.SetSerial(102)
	read, err := r.m.Refresh(tctx, "own")
	must(t, err)
	if v := r.view(t); len(read.Revoked) != 0 || !v.On || v.Revoked != "" {
		t.Errorf("told %+v; the version in use: on %v, revoked %q", read.Revoked, v.On, v.Revoked)
	}
	r.restarted()
	if err := r.x.GoBack(tctx, "versions"); reason(err) != api.ReasonMarketRevoked {
		t.Errorf("Go back after a restart: %v", err)
	}
}

// A source's mark of a later version leaves its mark of the earlier one.
func TestBothVersionsRevokedKeepTheirMarks(t *testing.T) {
	t.Parallel()
	r, src := revokedRig(t)
	src.RevokeVersion(markettest.Item, "0.1.0", "Bad")
	src.SetSerial(101)
	_, err := r.m.Refresh(tctx, "own")
	must(t, err)
	r.updated(t, src, 102)
	src.RevokeVersion(markettest.Item, "0.2.0", "Worse")
	src.SetSerial(103)
	_, err = r.m.Refresh(tctx, "own")
	must(t, err)
	if v := r.view(t); v.On || v.Revoked != "Worse" || len(r.marks(t)["versions"]) != 2 {
		t.Errorf("on %v, revoked %q, the marks %+v", v.On, v.Revoked, r.marks(t))
	}
	r.restarted()
	if err := r.x.GoBack(tctx, "versions"); reason(err) != api.ReasonMarketRevoked {
		t.Errorf("Go back after a restart: %v", err)
	}
}

// One found on though its mark holds is switched off at the next read.
func TestARevokedExtensionFoundOnIsSwitchedOff(t *testing.T) {
	t.Parallel()
	r, src := revokedRig(t)
	src.RevokeVersion(markettest.Item, "0.1.0", "Bad")
	src.SetSerial(101)
	_, err := r.m.Refresh(tctx, "own")
	must(t, err)
	must(t, r.lib.SetExtensionOn(tctx, "versions", true))
	_, err = r.m.Refresh(tctx, "own")
	must(t, err)
	if r.view(t).On {
		t.Error("still on")
	}
}

// A version a source read in this run revoked is not added from a file.
func TestARevokedPackageIsNotAdded(t *testing.T) {
	t.Parallel()
	src, at := servedSource(t, "own", market.KindStatic)
	src.RevokeVersion(markettest.Item, "0.1.0", "Bad")
	r := newMarketRig(t, marketNow.Add(time.Minute), at)
	_, err := r.m.Refresh(tctx, "own")
	must(t, err)
	path := fileOf(t, "0.1.0", markettest.KeyA)
	if _, err := r.x.ReviewFile(tctx, path); reason(err) != api.ReasonMarketRevoked {
		t.Errorf("the review: %v", err)
	}
	if _, err := r.x.AddPackage(tctx, path); reason(err) != api.ReasonMarketRevoked {
		t.Errorf("the add: %v", err)
	}
}

// A version of one publisher's extension revoked leaves another's with the
// same ID and version, added once the first is removed.
func TestARevocationLeavesAnotherPublishersExtension(t *testing.T) {
	t.Parallel()
	r, src := revokedRig(t)
	src.RevokeVersion(markettest.Item, "0.1.0", "Bad")
	src.SetSerial(101)
	_, err := r.m.Refresh(tctx, "own")
	must(t, err)
	must(t, r.x.Remove(tctx, "versions", true))
	path := filepath.Join(t.TempDir(), "other.smidja-extension")
	must(t, os.WriteFile(path, markettest.OtherPackage(t, "0.1.0", markettest.KeyB), 0o644))
	_, err = r.x.AddPackage(tctx, path)
	must(t, err)
	if v := r.view(t); v.Revoked != "" {
		t.Errorf("the other's is revoked: %q", v.Revoked)
	}
	must(t, r.x.Remove(tctx, "versions", true))
	if _, err := r.x.AddPackage(tctx, fileOf(t, "0.1.0", markettest.KeyA)); reason(err) != api.ReasonMarketRevoked {
		t.Errorf("the one revoked, added again: %v", err)
	}
}

// Go back is judged by the key of the version it brings back: refused when
// that key is revoked, also after a restart, and let through, holding that
// key again, when the later one is.
func TestGoBackIsJudgedByTheVersionsOwnKey(t *testing.T) {
	t.Parallel()
	keyA, keyB := markettest.Fingerprint(markettest.KeyA), markettest.Fingerprint(markettest.KeyB)
	for _, revoked := range []string{keyA, keyB} {
		src, at := servedSource(t, "own", market.KindMarketplace)
		src.Add(markettest.Item, "0.1.0", market.LevelSigned, keyA, markettest.Package(t, "0.1.0", markettest.KeyA))
		r := newMarketRig(t, marketNow.Add(time.Minute), at)
		r.installFrom(t, "own", "")
		src.Add(markettest.Item, "0.2.0", market.LevelSigned, keyB, markettest.Package(t, "0.2.0", markettest.KeyB))
		src.SetSerial(101)
		r.installFrom(t, "own", "")
		src.RevokeKey(revoked, "Stolen")
		src.SetSerial(102)
		_, err := r.m.Refresh(tctx, "own")
		must(t, err)
		r.restarted()
		err = r.x.GoBack(tctx, "versions")
		v := r.view(t)
		if revoked == keyA {
			if reason(err) != api.ReasonMarketRevoked || v.Version != "0.2.0" || v.Revoked != "" {
				t.Errorf("Go back to the revoked key: %v, in use %s, revoked %q", err, v.Version, v.Revoked)
			}
			continue
		}
		if err != nil || v.Version != "0.1.0" || v.Signer != keyA || v.Revoked != "" {
			t.Errorf("Go back from the revoked key: %v, in use %s of %s, revoked %q", err, v.Version, v.Signer, v.Revoked)
		}
	}
}

// Two sources that revoke one extension each keep their own mark: one
// removed leaves the other's.
func TestTwoSourcesMarksAreKeptApart(t *testing.T) {
	t.Parallel()
	r, src := revokedRig(t)
	mine, _ := servedSource(t, "mine", market.KindStatic)
	srv := mine.Serve(t)
	mine.Add(markettest.Item, "0.1.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.1.0", markettest.KeyA))
	check, err := extensionmarket.CheckSource(srv.URL, mine.Public())
	must(t, err)
	added, err := r.m.AddSource(tctx, "Mine", srv.URL, mine.Public(), check.Fingerprint)
	must(t, err)
	src.RevokeVersion(markettest.Item, "0.1.0", "Bad")
	src.SetSerial(101)
	mine.RevokeKey(markettest.Fingerprint(markettest.KeyA), "Stolen")
	_, err = r.m.Refresh(tctx, "")
	must(t, err)
	must(t, r.m.RemoveSource(tctx, added.ID))
	if v := r.view(t); v.On || v.Revoked != "Bad" {
		t.Errorf("after one source went: on %v, revoked %q", v.On, v.Revoked)
	}
}

// A mark stored by an earlier version of the app, one an extension, reads
// still.
func TestAnEarlierMarkIsRead(t *testing.T) {
	t.Parallel()
	r, _ := revokedRig(t)
	must(t, r.lib.PutSetting(tctx, settingMarketRevoked, `{"versions":{"source":"own","version":"0.1.0","reason":"Bad","atMs":5,"wasOn":true}}`))
	if v := r.view(t); v.Revoked != "Bad" {
		t.Errorf("revoked %q", v.Revoked)
	}
}

// A switch-off that fails leaves the mark, so the next read knows it was
// on.
func TestAMarkIsKeptBeforeTheSwitchOff(t *testing.T) {
	t.Parallel()
	r, src := revokedRig(t)
	src.RevokeVersion(markettest.Item, "0.1.0", "Bad")
	src.SetSerial(101)
	r.store.off = true
	if _, err := r.m.Refresh(tctx, "own"); err == nil {
		t.Error("the failed switch-off was not told")
	}
	if v := r.view(t); v.Revoked != "Bad" {
		t.Errorf("revoked %q", v.Revoked)
	}
	r.store.off = false
	_, err := r.m.Refresh(tctx, "own")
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
	r.store.read = settingMarketRevoked
	if err := r.x.Switch(tctx, "versions", true); reason(err) == "" && err == nil {
		t.Error("switched on with the marks unread")
	}
	r.store.read = settingMarketSerials
	if _, err := r.m.Refresh(tctx, "own"); err == nil {
		t.Error("read with the serials unread")
	}
	r.store.read = settingMinLevel
	if _, err := r.x.AddPackage(tctx, fileOf(t, "0.3.0", markettest.KeyA)); err == nil || reason(err) == api.ReasonExtensionExists {
		t.Errorf("added with the least level unread: %v", err)
	}
}

// Install installs the update reviewed from its source, not a file's
// opened since.
func TestInstallTakesTheUpdateItReviewed(t *testing.T) {
	t.Parallel()
	r, src := revokedRig(t)
	src.Add(markettest.Item, "0.2.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.2.0", markettest.KeyA))
	src.SetSerial(101)
	_, err := r.m.Refresh(tctx, "own")
	must(t, err)
	_, err = r.m.Review(tctx, "own", markettest.Item, "")
	must(t, err)
	_, err = r.x.ReviewFile(tctx, fileOf(t, "0.3.0", markettest.KeyA))
	must(t, err)
	if _, err := r.m.Install(tctx, "own", markettest.Item, nil); reason(err) != api.ReasonExtensionNoUpdate {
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
	src.Add(markettest.Item, "0.1.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.1.0", markettest.KeyA))
	r := newMarketRig(t, marketNow.Add(time.Minute), at)
	_, err := r.m.Refresh(tctx, "own")
	must(t, err)
	r.client.Now = func() time.Time { return marketNow.Add(30 * 24 * time.Hour) }
	if _, err := r.m.Review(tctx, "own", markettest.Item, ""); reason(err) != api.ReasonMarketRefused {
		t.Errorf("the review: %v", err)
	}
}

// A version signed by a key its source may not vouch for is not offered,
// and is refused before its download.
func TestAnotherKeysVersionIsNotOffered(t *testing.T) {
	t.Parallel()
	r, src := revokedRig(t)
	v := src.Add(markettest.Item, "0.2.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyB), markettest.Package(t, "0.2.0", markettest.KeyB))
	src.SetSerial(101)
	u, err := r.m.Updates(tctx)
	must(t, err)
	if len(u.Updates) != 0 {
		t.Errorf("offered %+v", u.Updates)
	}
	src.Replace(v, []byte("not asked for"))
	if _, err := r.m.Review(tctx, "own", markettest.Item, "0.2.0"); reason(err) != api.ReasonExtensionSigner {
		t.Errorf("the review: %v", err)
	}
}
