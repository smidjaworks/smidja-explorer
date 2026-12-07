package origins

import (
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/app/base"
	"reflib/internal/app/counts"
	"reflib/internal/app/event"
	"reflib/internal/index"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"

	c "reflib/internal/contracts"
)

var (
	tctx       = apptest.Ctx
	must       = apptest.Must
	aRun       = apptest.ARun
	reason     = apptest.Reason
	eventually = apptest.Eventually
	wantReason = apptest.WantReason
)

type events = apptest.Events

// rig is the origins over a base, as the assembly makes them: what these
// tests took of internal/app's core.
type rig struct {
	*base.Base
	Origins *Origins
}

// newRig is a base on lib with the platform and files given, and the
// origins over it.
func newRig(lib c.Library, plat c.Platform, files c.Files, run *c.Run) *rig {
	b := &base.Base{
		Lib: lib, Plat: plat, Files: files, Run: run, Scan: &index.Scanner{Store: lib, Files: files},
		Counts: counts.NewCounts(lib),
	}
	return &rig{Base: b, Origins: NewOrigins(b)}
}

// newRigAt is a rig on the in-memory library with a folder of a few files.
func newRigAt(t *testing.T) (*rig, *platformtest.Fake, string) {
	t.Helper()
	root := t.TempDir()
	for name, body := range map[string]string{"a.png": "png-bytes", "b.tif": "t", "notes.txt": "n", "sub/c.jpg": "c"} {
		p := filepath.Join(root, filepath.FromSlash(name))
		must(t, os.MkdirAll(filepath.Dir(p), 0o755))
		must(t, os.WriteFile(p, []byte(body), 0o644))
	}
	plat := platformtest.NewFake()
	return newRig(memlib.New(), plat, plat, aRun()), plat, root
}

// UseSources hands the origins the sources job as the assembly does:
// the library's files to read, and sources.changed after a pass.
func (r *rig) UseSources(s *Sources) {
	r.Origins.Sources = s
	s.Files = r.Origins.SourceFiles
	s.Changed.Add(func(struct{}) { r.SourcesChanged.Reset() })
}

// UseEvents sends the events through emit.
func (r *rig) UseEvents(emit event.Emit) {
	r.Emit = emit
	r.SourcesChanged = event.NewIDHub(api.EvSourcesChanged, emit)
}
