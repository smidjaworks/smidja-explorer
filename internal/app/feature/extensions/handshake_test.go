package extensions

import (
	"path/filepath"
	"slices"
	"testing"

	"reflib/internal/app/apptest"
	"reflib/internal/extensions"
)

// A handshake that waited while the version was swapped compares the
// answer with the version now, not with the row it began with.
func TestAHandshakeComparesWithTheVersionNow(t *testing.T) {
	t.Parallel()
	r, id := newToolRig(t, exeRun())
	write := func(version string, perms []string) {
		m := manifest()
		m.Version, m.Run, m.Permissions = version, exeRun(), perms
		writeJSON(t, filepath.Join(r.dir, "extension.json"), m)
		agree(t, r.x, id, nil)
	}
	all := manifest().Permissions
	fewer := slices.DeleteFunc(slices.Clone(all), func(p string) bool { return p == extensions.PermFacts })
	write("0.0.1", fewer) // the tool serves all: more than this version asks

	release := r.x.tools.hold(id)
	r.x.with(id, func(h *held) { h.changed = true })
	errs := make(chan error, 1)
	go func() { errs <- r.x.handshake(tctx, id) }()
	apptest.EventuallyWithin(t, slow, "the row read and its file checked", func() bool {
		var changed bool
		r.x.with(id, func(h *held) { changed = h.changed })
		return !changed
	})
	write("0.0.2", all)
	release()
	if err := <-errs; err != nil {
		t.Errorf("compared with the version before: %v", err)
	}
}

// A folder's version is its manifest file's: a tool that says another does
// not change it, and a row another version was written in is put right by
// the next handshake.
func TestAFoldersVersionIsItsManifests(t *testing.T) {
	t.Parallel()
	r, id := newToolRig(t, exeRun()) // the tool serves the manifest's 1.0.0
	m := manifest()
	m.Version, m.Run = "0.9.0", exeRun()
	writeJSON(t, filepath.Join(r.dir, "extension.json"), m)
	agree(t, r.x, id, nil)
	check := func(when string) {
		t.Helper()
		must(t, r.x.handshake(tctx, id))
		e, err := r.lib.Extension(tctx, id)
		must(t, err)
		if v := r.x.View(tctx, e); e.Version != "0.9.0" || v.Version != "0.9.0" {
			t.Errorf("%s: the row %q, shown %q, want the file's 0.9.0", when, e.Version, v.Version)
		}
	}
	check("after a handshake")
	must(t, r.lib.SetExtensionServed(tctx, id, "1.0.0", nil, ""))
	check("a row with the tool's version")
}
