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
