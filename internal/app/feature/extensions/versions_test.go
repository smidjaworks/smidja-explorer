package extensions

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/datafiles"
	"reflib/internal/extensions"
	"reflib/internal/extensions/pack"

	c "reflib/internal/contracts"
)

var (
	keyA = ed25519.NewKeyFromSeed(bytes.Repeat([]byte{1}, ed25519.SeedSize))
	keyB = ed25519.NewKeyFromSeed(bytes.Repeat([]byte{2}, ed25519.SeedSize))
)

// packageFile writes a package of the extension "versions" at version,
// asking for perms, signed by key (nil unsigned), and gives its path.
func packageFile(t *testing.T, version string, key ed25519.PrivateKey, perms ...string) string {
	t.Helper()
	asked := `"` + strings.Join(append([]string{extensions.PermCommand}, perms...), `","`) + `"`
	m := `{"protocol":[1],"app":"explorer","profile":[1],"id":"versions","version":"` + version + `",` +
		`"name":{"en":"Versions"},"about":{"en":"A test."},"hooks":["files.command"],"permissions":[` + asked + `],` +
		`"commands":[{"id":"check","scope":"folder","label":{"en":"Check"}}],"run":{"runtime":"node","entry":"server.mjs"}}`
	data, err := pack.Build(map[string][]byte{"extension.json": []byte(m), "server.mjs": []byte("// " + version + "\n")}, key)
	must(t, err)
	path := filepath.Join(t.TempDir(), "versions-"+version+".smidja-extension")
	must(t, os.WriteFile(path, data, 0o644))
	return path
}

// installed is the extension "versions" added from its package at version.
func (r *rig) installed(t *testing.T, version string, key ed25519.PrivateKey) {
	t.Helper()
	_, err := r.x.AddPackage(tctx, packageFile(t, version, key))
	must(t, err)
}

// view is the extension "versions" as the UI sees it.
func (r *rig) view(t *testing.T) api.Extension {
	t.Helper()
	e, err := r.lib.Extension(tctx, "versions")
	must(t, err)
	return r.x.View(tctx, e)
}

// An update is reviewed by what changed, installed beside the version in
// use, which is kept for Go back; Go back swaps them; the next update
// removes the one before.
func TestAnUpdateKeepsThePreviousForGoBack(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.installed(t, "0.1.0", keyA)
	rev, err := r.x.ReviewFile(tctx, packageFile(t, "0.2.0", keyA, extensions.PermFacts))
	must(t, err)
	if rev.Case != api.ExtensionCaseUpdate || rev.Installed != "0.1.0" || !slices.Equal(rev.NewPermissions, []string{extensions.PermFacts}) || rev.RunChanged {
		t.Fatalf("review %+v", rev)
	}
	if v := r.view(t); v.Waiting != "0.2.0" {
		t.Errorf("waiting %q", v.Waiting)
	}
	must(t, r.x.Update(tctx, "versions", []string{extensions.PermFacts}))
	v := r.view(t)
	if v.Version != "0.2.0" || v.Previous != "0.1.0" || v.Waiting != "" || !slices.Contains(v.Granted, extensions.PermFacts) {
		t.Fatalf("after the update %+v", v)
	}
	if filepath.Base(v.Path) != "0.2.0" {
		t.Errorf("in use %s", v.Path)
	}
	must(t, r.x.GoBack(tctx, "versions"))
	if v := r.view(t); v.Version != "0.1.0" || v.Previous != "0.2.0" {
		t.Fatalf("after Go back: %s, previous %s", v.Version, v.Previous)
	}
	_, err = r.x.ReviewFile(tctx, packageFile(t, "0.3.0", keyA))
	must(t, err)
	must(t, r.x.Update(tctx, "versions", nil))
	if got := versionFolders(r.x.b.DataDir, "versions"); len(got) != 2 {
		t.Errorf("version folders %v, want 0.3.0 and 0.1.0", got)
	}
	must(t, r.x.Remove(tctx, "versions", true))
	if _, err := os.Stat(filepath.Join(r.x.b.DataDir, datafiles.ExtensionDir("versions"))); !os.IsNotExist(err) {
		t.Errorf("the folder stays: %v", err)
	}
}

// updatable goes by the publisher the installed one names, then by the
// key: a vouched key is of the same publisher only, and one that names none
// takes an update by the key it has, or its first.
func TestAnUpdateKeepsItsPublisher(t *testing.T) {
	t.Parallel()
	manifest := func(publisher string) extensions.Manifest {
		m := extensions.Manifest{ID: "versions", Version: "0.1.0"}
		if publisher != "" {
			m.Publisher = &extensions.Publisher{ID: publisher, Name: publisher}
		}
		return m
	}
	const signer, publisher = api.ReasonExtensionSigner, api.ReasonExtensionPublisher
	for _, tc := range []struct {
		was, key, now, by, vouched, want string
	}{
		{was: "a", key: "k", now: "a", by: "k"},
		{was: "a", key: "k", now: "b", by: "k", want: publisher},
		{was: "a", key: "k", now: "b", by: "k2", vouched: "k2", want: publisher},
		{was: "a", now: "b", by: "k", want: publisher},
		{was: "a", key: "k", now: "", by: "k", want: publisher},
		{was: "a", key: "k", now: "a", by: "k2", vouched: "k2"},
		{was: "a", key: "k", now: "a", by: "k2", vouched: "k3", want: signer},
		{was: "a", key: "k", now: "a", by: "", want: signer},
		{was: "", key: "k", now: "a", by: "k"},
		{was: "", now: "a", by: "k"},
		{was: "", key: "k", now: "a", by: "k2", vouched: "k2", want: signer},
		{was: "", key: "k", now: "", by: "k2", vouched: "k2"},
	} {
		raw, err := json.Marshal(manifest(tc.was))
		must(t, err)
		e := c.Extension{ID: "versions", Form: c.ExtensionArchive, Signer: tc.key, Manifest: raw}
		v := pack.Verdict{Key: tc.by}
		v.Manifest.Manifest = manifest(tc.now)
		if err := updatable(e, v, tc.vouched); reason(err) != tc.want || (err != nil) != (tc.want != "") {
			t.Errorf("%+v: %v", tc, err)
		}
	}
}

// The key of the first install is required of every update: another key,
// or none, is refused; an unsigned install takes a signed update, whose
// key is then remembered.
func TestAnUpdateSignedBySomeoneElseIsRefused(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.installed(t, "0.1.0", keyA)
	before := r.view(t).Signer
	for name, key := range map[string]ed25519.PrivateKey{"another key": keyB, "unsigned": nil} {
		_, err := r.x.ReviewFile(tctx, packageFile(t, "0.2.0", key))
		if reason(err) != api.ReasonExtensionSigner || apptest.Value(err, "before") != before {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := r.x.PendingUpdate(tctx, "versions"); reason(err) != api.ReasonExtensionNoUpdate {
		t.Errorf("an update waits after a refusal: %v", err)
	}

	r2 := newRig(t)
	r2.installed(t, "0.1.0", nil)
	_, err := r2.x.ReviewFile(tctx, packageFile(t, "0.2.0", keyB))
	must(t, err)
	must(t, r2.x.Update(tctx, "versions", nil))
	if s := r2.view(t).Signer; s == "" {
		t.Error("the key is not remembered")
	}
	_, err = r2.x.ReviewFile(tctx, packageFile(t, "0.3.0", keyA))
	if reason(err) != api.ReasonExtensionSigner {
		t.Errorf("another key after the first: %v", err)
	}
}

// An older version is reviewed as one, and installs; the same version is
// said, and goes beside the one in use; an update forgotten waits no more.
func TestOlderSameAndForget(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.installed(t, "0.2.0", keyA)
	rev, err := r.x.ReviewFile(tctx, packageFile(t, "0.1.0", keyA))
	must(t, err)
	if rev.Case != api.ExtensionCaseOlder {
		t.Errorf("case %q", rev.Case)
	}
	must(t, r.x.Forget(tctx, "versions"))
	if err := r.x.Update(tctx, "versions", nil); reason(err) != api.ReasonExtensionNoUpdate {
		t.Errorf("update after Forget: %v", err)
	}
	rev, err = r.x.ReviewFile(tctx, packageFile(t, "0.2.0", keyA))
	must(t, err)
	if rev.Case != api.ExtensionCaseSame {
		t.Errorf("case %q", rev.Case)
	}
	must(t, r.x.Update(tctx, "versions", nil))
	if v := r.view(t); v.Version != "0.2.0" || v.Previous != "0.2.0" || filepath.Base(v.Path) == "0.2.0" {
		t.Errorf("installed again: %s in %s, previous %s", v.Version, v.Path, v.Previous)
	}
	if rev, err := r.x.ReviewFile(tctx, packageFile(t, "0.1.0", keyA)); err != nil || rev.Case != api.ExtensionCaseOlder {
		t.Errorf("review %+v, %v", rev, err)
	}
	if err := r.x.GoBack(tctx, "nobody"); reason(err) != api.ReasonExtensionUnknown {
		t.Errorf("Go back of none: %v", err)
	}
}

// A package of an ID not added is new: nothing is held.
func TestANewPackageIsSaidNew(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	rev, err := r.x.ReviewFile(tctx, packageFile(t, "0.1.0", nil))
	must(t, err)
	if rev.Case != api.ExtensionCaseNew || rev.Installed != "" {
		t.Errorf("review %+v", rev)
	}
}

// An update holds no package in memory: Update reads it again, and one
// changed since its review is refused and forgotten.
func TestAnUpdateChangedSinceItsReviewIsRefused(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.installed(t, "0.1.0", keyA)
	path := packageFile(t, "0.2.0", keyA)
	_, err := r.x.ReviewFile(tctx, path)
	must(t, err)
	var w *waiting
	r.x.with("versions", func(h *held) { w = h.waiting })
	if w == nil || w.verdict.Package != nil || w.sha256 == "" {
		t.Fatalf("held %+v", w)
	}
	other, err := os.ReadFile(packageFile(t, "0.3.0", keyA))
	must(t, err)
	must(t, os.WriteFile(path, other, 0o644))
	if err := r.x.Update(tctx, "versions", nil); reason(err) != api.ReasonExtensionChanged {
		t.Fatalf("the update: %v", err)
	}
	if v := r.view(t); v.Version != "0.1.0" || v.Waiting != "" {
		t.Errorf("version %s, waiting %q", v.Version, v.Waiting)
	}
}

// A package added twice at once is one add: the other is refused and
// never touches the files of the first.
func TestAPackageAddedTwiceAtOnceIsOneAdd(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	path := packageFile(t, "0.1.0", keyA)
	errs := make(chan error, 2)
	for range 2 {
		go func() {
			_, err := r.x.AddPackage(tctx, path)
			errs <- err
		}()
	}
	first, second := <-errs, <-errs
	if (first == nil) == (second == nil) || reason(cmpOr(first, second)) != api.ReasonExtensionExists {
		t.Fatalf("the adds: %v, %v", first, second)
	}
	if _, err := os.Stat(filepath.Join(r.view(t).Path, "extension.json")); err != nil {
		t.Errorf("the files of the add: %v", err)
	}
}

// cmpOr is the first error not nil.
func cmpOr(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

// Two updates at once are one install: the other finds none waiting, and
// the version installed keeps its folder.
func TestTwoUpdatesAtOnceAreOneInstall(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.installed(t, "0.1.0", keyA)
	_, err := r.x.ReviewFile(tctx, packageFile(t, "0.2.0", keyA))
	must(t, err)
	errs := make(chan error, 2)
	for range 2 {
		go func() { errs <- r.x.Update(tctx, "versions", nil) }()
	}
	first, second := <-errs, <-errs
	if (first == nil) == (second == nil) || reason(cmpOr(first, second)) != api.ReasonExtensionNoUpdate {
		t.Fatalf("the updates: %v, %v", first, second)
	}
	v := r.view(t)
	if v.Version != "0.2.0" || v.Previous != "0.1.0" {
		t.Fatalf("after the updates %+v", v)
	}
	e, err := r.lib.Extension(tctx, "versions")
	must(t, err)
	for _, dir := range []string{v.Path, previousFolder(r.x.b.DataDir, e)} {
		if _, err := os.Stat(filepath.Join(dir, "extension.json")); err != nil {
			t.Errorf("the files of %s: %v", dir, err)
		}
	}
}
