package app

import (
	"context"
	"crypto/md5"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"
	"reflib/internal/thumbs"

	c "reflib/internal/contracts"
)

// hashLib is a core over a library folder in a scratch folder, with the
// hasher and the thumbnails' probe, and no background running.
type hashLib struct {
	core *Core
	hash *Hasher
	root string
}

func newHashLib(t *testing.T) *hashLib {
	t.Helper()
	ctx := tctx
	h := &hashLib{root: t.TempDir()}
	h.core = NewCore(memlib.New(), platformtest.NewFake(), platformtest.NewFake(), aRun())
	h.core.Thumbs = NewThumbs(thumbs.NewMemory(), contentMaker{}, h.core.Lib, h.core.Files)
	h.hash = NewHasher(h.core.Lib, h.core.Files, aRun())
	h.core.UseHasher(h.hash)
	lib := filepath.Join(h.root, "lib")
	must(t, os.MkdirAll(lib, 0o755))
	d, err := h.core.Lib.EnsureDir(ctx, lib)
	must(t, err)
	must(t, h.core.Lib.SetLibrary(ctx, d.ID, true))
	return h
}

// write makes a file of random bytes under the scratch folder.
func (h *hashLib) write(t *testing.T, rel string, size int) string {
	t.Helper()
	body := make([]byte, size)
	_, _ = rand.Read(body)
	path := filepath.Join(h.root, filepath.FromSlash(rel))
	must(t, os.MkdirAll(filepath.Dir(path), 0o755))
	must(t, os.WriteFile(path, body, 0o644))
	return path
}

// scanAndHash lists the scratch folder, as the scans do, then runs one
// pass of the hasher.
func (h *hashLib) scanAndHash(t *testing.T) {
	t.Helper()
	_, err := h.core.Scan.ScanTree(tctx, h.root, nil)
	must(t, err)
	must(t, h.hash.pass(tctx))
}

// row is the file at path; ok is false when the library has none there.
func (h *hashLib) row(t *testing.T, path string) (c.File, bool) {
	t.Helper()
	ctx := tctx
	d, err := h.core.Lib.DirByPath(ctx, filepath.Dir(path))
	if errors.Is(err, c.ErrNoRow) {
		return c.File{}, false
	}
	must(t, err)
	ids, err := h.core.Lib.QueryIDs(ctx, c.Query{Dirs: []c.DirID{d.ID}, ShowHidden: true})
	must(t, err)
	files, err := h.core.Lib.Files(ctx, ids)
	must(t, err)
	for _, f := range files {
		if f.Name == filepath.Base(path) {
			return f, true
		}
	}
	return c.File{}, false
}

// A video and a TGA, which the worker's probe never reads, are hashed by
// Go; tagged and moved outside the app, each takes its row back with its
// tags once the scan found it and the hasher read it, even when its row
// was looked at before it had an MD5.
func TestMovedVideosAndTGAsKeepTheirTags(t *testing.T) {
	ctx := tctx
	h := newHashLib(t)
	video := h.write(t, "lib/inbox/clip.mp4", 3*hashChunk+17)
	tga := h.write(t, "lib/inbox/study.tga", 4096)
	h.scanAndHash(t)
	tag, err := h.core.Lib.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "hands"})
	must(t, err)
	rows := map[string]c.FileID{}
	for _, path := range []string{video, tga} {
		f, ok := h.row(t, path)
		if !ok || f.MD5 == "" || f.Probed {
			t.Fatalf("%s: row %v, MD5 %q, probed %v", path, ok, f.MD5, f.Probed)
		}
		rows[path] = f.ID
		must(t, h.core.Lib.SetState(ctx, 0, []c.FileID{f.ID}, tag, c.TagConfirmed))
	}

	moved := map[string]string{video: filepath.Join(h.root, "lib", "kept", "clip 2.mp4"), tga: filepath.Join(h.root, "lib", "kept", "study.tga")}
	must(t, os.MkdirAll(filepath.Join(h.root, "lib", "kept"), 0o755))
	for was, now := range moved {
		must(t, os.Rename(was, now))
	}
	// A look at the new rows before their MD5 is read leaves them new.
	_, err = h.core.Scan.ScanTree(ctx, h.root, nil)
	must(t, err)
	for _, now := range moved {
		f, _ := h.row(t, now)
		h.core.Origins.Probed(ctx, f.ID)
	}
	must(t, h.hash.pass(ctx))

	for was, now := range moved {
		f, ok := h.row(t, now)
		if !ok || f.ID != rows[was] {
			t.Errorf("%s: row %d (%v), want %d", now, f.ID, ok, rows[was])
			continue
		}
		tags, err := h.core.Lib.TagsOf(ctx, []c.FileID{f.ID})
		must(t, err)
		if len(tags[f.ID]) != 1 || tags[f.ID][0] != tag {
			t.Errorf("%s: tags %v", now, tags[f.ID])
		}
	}
	if all, err := h.core.Lib.QueryIDs(ctx, c.Query{}); err != nil || len(all) != 2 {
		t.Errorf("rows %v %v, want the two kept", all, err)
	}
}

// A library file over the pre-hash limit waits until a missing file with
// an MD5 has its size; one at the limit is hashed ahead of a move.
func TestALargeFileIsHashedOnlyOnDemand(t *testing.T) {
	ctx := tctx
	h := newHashLib(t)
	h.hash.limit = 1000
	at := h.write(t, "lib/at.mp4", 1000)
	over := h.write(t, "lib/over.mp4", 1001)
	h.scanAndHash(t)
	if f, _ := h.row(t, at); f.MD5 == "" {
		t.Errorf("the file at the limit was not hashed")
	}
	if f, _ := h.row(t, over); f.MD5 != "" {
		t.Errorf("the file over the limit was hashed ahead of a move")
	}

	twin := h.write(t, "lib/old/twin.mp4", 1001)
	_, err := h.core.Scan.ScanTree(ctx, h.root, nil)
	must(t, err)
	f, _ := h.row(t, twin)
	must(t, h.core.Lib.SetProbe(ctx, f.ID, c.ProbeInfo{MD5: "0123456789abcdef0123456789abcdef"}))
	must(t, h.core.Lib.MarkMissing(ctx, []c.FileID{f.ID}))
	must(t, h.hash.pass(ctx))
	if f, _ := h.row(t, over); f.MD5 == "" {
		t.Errorf("the file over the limit was not hashed for a missing file of its size")
	}
}

// A new file outside the library folders is hashed only once a missing
// file has its size; an image the probe reads is left to the probe.
func TestAFreshFileIsHashedOnlyForAMissingTwin(t *testing.T) {
	ctx := tctx
	h := newHashLib(t)
	away := h.write(t, "visited/x.mp4", 100)
	img := h.write(t, "lib/a.png", 200)
	h.scanAndHash(t)
	for _, path := range []string{away, img} {
		if f, _ := h.row(t, path); f.MD5 != "" {
			t.Errorf("%s was hashed", path)
		}
	}

	twin := h.write(t, "lib/twin.mp4", 100)
	h.scanAndHash(t)
	f, _ := h.row(t, twin)
	must(t, os.Rename(twin, twin+".gone"))
	must(t, h.core.Lib.MarkMissing(ctx, []c.FileID{f.ID}))
	must(t, h.hash.pass(ctx))
	if f, _ := h.row(t, away); f.MD5 == "" {
		t.Errorf("the new file with a missing file's size was not hashed")
	}
}

// Hashing a file of many chunks stops within a chunk when told to.
func TestHashingStopsWithinAChunk(t *testing.T) {
	h := newHashLib(t)
	path := h.write(t, "lib/big.mp4", 2*hashChunk+1)
	ctx, cancel := context.WithCancel(tctx)
	defer cancel()
	turns := 0
	turn := func(ctx context.Context) bool {
		turns++
		if turns == 2 {
			cancel()
		}
		return ctx.Err() == nil
	}
	if _, err := hashFile(ctx, platformtest.NewFake(), path, 2*hashChunk+1, never, turn); !errors.Is(err, context.Canceled) || turns != 2 {
		t.Errorf("err %v after %d turns, want cancelled after 2", err, turns)
	}
	if _, err := hashFile(tctx, platformtest.NewFake(), path, 5, never, always); !errors.Is(err, errUnread) {
		t.Errorf("a file of another size than its listing: %v", err)
	}
}

func never() bool                 { return false }
func always(context.Context) bool { return true }

// While the work is held the file is closed: the owner can move it, and
// the hashing goes on where it was once the file is back as it was.
func TestHashingClosesTheFileWhileHeld(t *testing.T) {
	h := newHashLib(t)
	path := h.write(t, "lib/big.mp4", 2*hashChunk+1)
	body, err := os.ReadFile(path)
	must(t, err)
	want := md5.Sum(body)
	chunks := 0
	held := func() bool { chunks++; return chunks == 2 }
	turn := func(context.Context) bool {
		if chunks == 2 {
			must(t, os.Rename(path, path+".moved")) // fails while the file is open
			must(t, os.Rename(path+".moved", path))
		}
		return true
	}
	got, err := hashFile(tctx, platformtest.NewFake(), path, int64(len(body)), held, turn)
	if err != nil || got != hex.EncodeToString(want[:]) {
		t.Errorf("got %q, %v; want %x", got, err, want)
	}
}

// A file changed while the work was held is given up for now.
func TestHashingGivesUpAFileChangedWhileHeld(t *testing.T) {
	h := newHashLib(t)
	path := h.write(t, "lib/big.mp4", 2*hashChunk+1)
	chunks := 0
	held := func() bool { chunks++; return chunks == 2 }
	turn := func(context.Context) bool {
		if chunks == 2 {
			must(t, os.Chtimes(path, time.Now(), time.Now().Add(time.Hour)))
		}
		return true
	}
	if _, err := hashFile(tctx, platformtest.NewFake(), path, 2*hashChunk+1, held, turn); !errors.Is(err, errUnread) {
		t.Errorf("a file changed while held: %v, want errUnread", err)
	}
}

// listedFrom records the cursor of each listing of the library's files.
type listedFrom struct {
	c.Library
	afters []c.HashCursor
}

func (l *listedFrom) Unhashed(ctx context.Context, skip []string, maxSize int64, after c.HashCursor, limit int) ([]c.File, error) {
	l.afters = append(l.afters, after)
	return l.Library.Unhashed(ctx, skip, maxSize, after, limit)
}

// A kick ends a pass after the file under way; the next pass goes on from
// there, not from the first file, and comes round once for a file found
// behind it.
func TestAKickedPassGoesOnFromItsCursor(t *testing.T) {
	h := newHashLib(t)
	listed := &listedFrom{Library: h.core.Lib}
	h.hash.lib = listed
	small := h.write(t, "lib/a.mp4", 100)
	others := []string{h.write(t, "lib/b.mp4", 200), h.write(t, "lib/c.mp4", 300)}
	_, err := h.core.Scan.ScanTree(tctx, h.root, nil)
	must(t, err)
	kicks := 1
	h.hash.Hashed = func(context.Context, c.FileID) {
		if kicks > 0 {
			kicks--
			h.hash.Kick()
		}
	}
	must(t, h.hash.pass(tctx))
	first, _ := h.row(t, small)
	if first.MD5 == "" {
		t.Fatal("the first file was not hashed")
	}
	for _, path := range others {
		if f, _ := h.row(t, path); f.MD5 != "" {
			t.Errorf("%s was hashed after the kick", path)
		}
	}

	<-h.hash.Wake // the loop takes the kick before the next pass
	behind := h.write(t, "lib/0.mp4", 50)
	_, err = h.core.Scan.ScanTree(tctx, h.root, nil)
	must(t, err)
	must(t, h.hash.pass(tctx))
	for _, path := range append(others, behind) {
		if f, _ := h.row(t, path); f.MD5 == "" {
			t.Errorf("%s was not hashed", path)
		}
	}
	want := []c.HashCursor{{}, first.HashAfter(), {}}
	if !reflect.DeepEqual(listed.afters, want) {
		t.Errorf("listed from %+v, want %+v", listed.afters, want)
	}
}

// The hashing's line of the Queue knows its total from the start: the
// twins and the library's files still to read.
func TestTheHashingLineKnowsItsTotal(t *testing.T) {
	h := newHashLib(t)
	h.write(t, "lib/a.mp4", 100)
	h.write(t, "lib/b.tga", 200)
	h.write(t, "lib/c.png", 300) // the probe reads it
	_, err := h.core.Scan.ScanTree(tctx, h.root, nil)
	must(t, err)
	totals := []int{}
	h.hash.Hashed = func(context.Context, c.FileID) { totals = append(totals, h.hash.Line.Snapshot().Total) }
	must(t, h.hash.pass(tctx))
	if !reflect.DeepEqual(totals, []int{2, 2}) || h.hash.Line.Snapshot().Done != 2 {
		t.Errorf("totals %v, done %d; want 2 of 2 throughout", totals, h.hash.Line.Snapshot().Done)
	}
}
