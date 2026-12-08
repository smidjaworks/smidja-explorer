package app

import (
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"
	"reflib/internal/thumbs"

	c "reflib/internal/contracts"
)

// A video and a TGA, which the worker's probe never reads, are hashed by
// Go; tagged and moved outside the app, each takes its row back with its
// tags once the scan found it and the hasher read it, even when its row
// was looked at before it had an MD5. The hasher runs as the assembly
// wires it (UseHasher): kicked by what the scans find, each file it hashed
// matched by the origins against the missing ones.
func TestMovedVideosAndTGAsKeepTheirTags(t *testing.T) {
	t.Parallel()
	ctx := tctx
	core, hash, held, root := hashedCore(t)
	video := writeRandom(t, filepath.Join(root, "inbox", "clip.mp4"), 3*(4<<20)+17)
	tga := writeRandom(t, filepath.Join(root, "inbox", "study.tga"), 4096)
	_, err := core.Scan.ScanTree(ctx, root, nil)
	must(t, err)
	hash.Kick() // as the scans do for what they find
	tag, err := core.Lib.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "hands"})
	must(t, err)
	rows := map[string]c.FileID{}
	for _, path := range []string{video, tga} {
		eventually(t, path+" hashed", func() bool { f, _ := rowAt(t, core.Lib, path); return f.MD5 != "" })
		f, _ := rowAt(t, core.Lib, path)
		if f.Probed {
			t.Fatalf("%s: probed", path)
		}
		rows[path] = f.ID
		must(t, core.Lib.SetState(ctx, 0, []c.FileID{f.ID}, tag, c.TagConfirmed))
	}

	moved := map[string]string{video: filepath.Join(root, "kept", "clip 2.mp4"), tga: filepath.Join(root, "kept", "study.tga")}
	must(t, os.MkdirAll(filepath.Join(root, "kept"), 0o755))
	for was, now := range moved {
		must(t, os.Rename(was, now))
	}
	// A look at the new rows before their MD5 is read leaves them new: the
	// hasher is held, so neither is read meanwhile.
	held.Store(true)
	_, err = core.Scan.ScanTree(ctx, root, nil)
	must(t, err)
	for was, now := range moved {
		f, ok := rowAt(t, core.Lib, now)
		if !ok {
			t.Fatalf("%s: no row after the scan", now)
		}
		core.Origins.Probed(ctx, f.ID)
		if f, _ := rowAt(t, core.Lib, now); f.ID == rows[was] || f.MD5 != "" {
			t.Errorf("%s: looked at before its MD5 was read, it took row %d (MD5 %q); want a new row", now, f.ID, f.MD5)
		}
	}
	held.Store(false)
	hash.Kick()
	for was, now := range moved {
		eventually(t, now+" takes its row back", func() bool { f, _ := rowAt(t, core.Lib, now); return f.ID == rows[was] })
		tags, err := core.Lib.TagsOf(ctx, []c.FileID{rows[was]})
		must(t, err)
		if len(tags[rows[was]]) != 1 || tags[rows[was]][0] != tag {
			t.Errorf("%s: tags %v", now, tags[rows[was]])
		}
	}
	if all, err := core.Lib.QueryIDs(ctx, c.Query{}); err != nil || len(all) != 2 {
		t.Errorf("rows %v %v, want the two kept", all, err)
	}
}

// hashedCore is a core over a library folder in a scratch folder, with the
// thumbnails' probe and the hasher running, waiting for a kick; held holds
// the hasher, as the owner's pause does, while it is set.
func hashedCore(t *testing.T) (*Core, *thumbwork.Hasher, *atomic.Bool, string) {
	t.Helper()
	core := NewCore(memlib.New(), platformtest.NewFake(), platformtest.NewFake(), aRun())
	core.Thumbs = thumbwork.NewThumbs(thumbs.NewMemory(), contentMaker{}, core.Lib, core.Files)
	hash := thumbwork.NewHasher(core.Lib, core.Files, aRun())
	held := &atomic.Bool{}
	hash.Held = held.Load // the runner's hold asks it first
	core.UseHasher(hash)
	root := filepath.Join(t.TempDir(), "lib")
	must(t, os.MkdirAll(root, 0o755))
	d, err := core.Lib.EnsureDir(tctx, root)
	must(t, err)
	must(t, core.Lib.SetLibrary(tctx, d.ID, true))
	hash.Start()
	t.Cleanup(hash.Stop)
	return core, hash, held, root
}

// writeRandom makes a file of size random bytes at path.
func writeRandom(t *testing.T, path string, size int) string {
	t.Helper()
	body := make([]byte, size)
	_, _ = rand.Read(body)
	must(t, os.MkdirAll(filepath.Dir(path), 0o755))
	must(t, os.WriteFile(path, body, 0o644))
	return path
}

// rowAt is the file at path; ok is false when the library has none there.
func rowAt(t *testing.T, lib c.Library, path string) (c.File, bool) {
	t.Helper()
	d, err := lib.DirByPath(tctx, filepath.Dir(path))
	if errors.Is(err, c.ErrNoRow) {
		return c.File{}, false
	}
	must(t, err)
	ids, err := lib.QueryIDs(tctx, c.Query{Dirs: []c.DirID{d.ID}, ShowHidden: true})
	must(t, err)
	files, err := lib.Files(tctx, ids)
	must(t, err)
	for _, f := range files {
		if f.Name == filepath.Base(path) {
			return f, true
		}
	}
	return c.File{}, false
}
