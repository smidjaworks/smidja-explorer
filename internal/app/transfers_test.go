package app

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"
	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/platform/platformtest"
	"reflib/internal/testkit"
	"reflib/internal/thumbs"

	c "reflib/internal/contracts"
)

// transferRig is a core with the engine running and its events kept.
type transferRig struct {
	core *Core
	plat *platformtest.Fake
	ops  *browse.FileOpsService
	root string
	o    opened
	mu   sync.Mutex
	evs  []api.Transfer
}

func newTransferRig(t *testing.T) (*transferRig, func(id int64, phase string) api.Transfer) {
	t.Helper()
	core, plat, root := newCore(t)
	r := &transferRig{core: core, plat: plat, ops: browse.NewFileOpsService(core.Browser), root: root}
	core.UseTransfers(func(name string, data any) {
		if tr, ok := data.(api.Transfer); ok && name == api.EvTransfer {
			r.mu.Lock()
			r.evs = append(r.evs, tr)
			r.mu.Unlock()
		}
	})
	t.Cleanup(core.Transfers.Close)
	r.o = openRoot(t, core, root)
	wait := func(id int64, phase string) api.Transfer {
		t.Helper()
		return waitTransfer(t, r.ops, id, phase)
	}
	return r, wait
}

// waitTransfer waits until the transfer id is in phase, and returns it.
func waitTransfer(t *testing.T, ops *browse.FileOpsService, id int64, phase string) api.Transfer {
	t.Helper()
	return testkit.WaitFor(t, 5*time.Second, fmt.Sprintf("transfer %d to be %s", id, phase), func() (api.Transfer, bool) {
		all, err := ops.Transfers()
		if err != nil {
			t.Fatal(err)
		}
		i := slices.IndexFunc(all, func(tr api.Transfer) bool { return tr.ID == id && tr.Phase == phase })
		if i < 0 {
			return api.Transfer{}, false
		}
		return all[i], true
	})
}

// events waits for the event of a transfer's phase and returns the events
// sent so far. The engine shows a new phase in Transfers before it sends
// its event, so a test reading the events waits for them, not the list.
func (r *transferRig) events(t *testing.T, id int64, phase string) []api.Transfer {
	t.Helper()
	return testkit.WaitFor(t, 5*time.Second, fmt.Sprintf("the %s event of transfer %d", phase, id), func() ([]api.Transfer, bool) {
		r.mu.Lock()
		evs := slices.Clone(r.evs)
		r.mu.Unlock()
		return evs, slices.ContainsFunc(evs, func(e api.Transfer) bool { return e.ID == id && e.Phase == phase })
	})
}

func (r *transferRig) dir(t *testing.T, path string) api.DirNode {
	t.Helper()
	d, err := r.core.Lib.EnsureDir(tctx, path)
	if err != nil {
		t.Fatal(err)
	}
	return api.DirNode{ID: int64(d.ID), Path: d.Path}
}

func TestMoveKeepsTheRowAndItsNote(t *testing.T) {
	t.Parallel()
	r, wait := newTransferRig(t)
	a := r.o.rows[0] // a.png
	if err := r.o.lib.SetNote(a.ID, "keep"); err != nil {
		t.Fatal(err)
	}
	sub := r.dir(t, filepath.Join(r.root, "sub"))
	id, err := r.ops.Move([]int64{a.ID}, nil, sub.ID)
	if err != nil {
		t.Fatal(err)
	}
	tr := wait(id, "done")
	if tr.Done != 1 || tr.Dest != sub.ID || tr.DestName != "sub" || tr.Op != "move" {
		t.Fatalf("the transfer: %+v", tr)
	}
	f, path, err := fileAndPath(r.core, c.FileID(a.ID))
	if err != nil || f.Note != "keep" || path != filepath.Join(r.root, "sub", "a.png") {
		t.Errorf("the moved row: %+v at %s, %v", f, path, err)
	}
	evs := r.events(t, id, "done")
	if len(evs) < 2 || evs[len(evs)-1].Phase != "done" || evs[0].Rev.Rev != 1 {
		t.Errorf("the events: %+v", evs)
	}
}

func TestMoveAFolderKeepsTheRowsBelow(t *testing.T) {
	t.Parallel()
	r, wait := newTransferRig(t)
	sub := r.dir(t, filepath.Join(r.root, "sub"))
	if _, err := r.core.Scan.ScanDir(tctx, sub.Path); err != nil {
		t.Fatal(err)
	}
	rows, err := r.core.RowsIn(tctx, sub.Path)
	if err != nil || rows["c.jpg"] == 0 {
		t.Fatalf("rows in sub: %v, %v", rows, err)
	}
	other, err := r.ops.NewFolder(r.o.loc.Dir.ID, "other")
	if err != nil {
		t.Fatal(err)
	}
	id, err := r.ops.Move(nil, []int64{sub.ID}, other.ID)
	if err != nil {
		t.Fatal(err)
	}
	wait(id, "done")
	path, err := r.core.Lib.Path(tctx, rows["c.jpg"])
	if err != nil || path != filepath.Join(r.root, "other", "sub", "c.jpg") || !exists(path) {
		t.Errorf("c.jpg is at %s (%v)", path, err)
	}
}

func TestReplaceNeedsDeletingOnAndUsesTheBin(t *testing.T) {
	t.Parallel()
	r, wait := newTransferRig(t)
	bin := t.TempDir()
	r.plat.BinDir = bin
	sub := r.dir(t, filepath.Join(r.root, "sub"))
	there := filepath.Join(sub.Path, "a.png")
	if err := os.WriteFile(there, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	id, err := r.ops.Copy([]int64{r.o.rows[0].ID}, nil, sub.ID)
	if err != nil {
		t.Fatal(err)
	}
	tr := wait(id, "asking")
	if tr.Clash == nil || tr.Clash.Name != "a.png" || tr.Clash.KeepName != "a (2).png" || tr.MayReplace {
		t.Fatalf("the question: %+v %+v", tr, tr.Clash)
	}
	if err := r.ops.AnswerClash(id, tr.Clash.Seq, "replace", false); reason(err) != api.ReasonDeleteOff {
		t.Fatalf("replace with deleting off: %v", err)
	}
	if err := writeSetting(tctx, r.core.Lib, keyAllowDelete, true); err != nil {
		t.Fatal(err)
	}
	if err := r.ops.AnswerClash(id, tr.Clash.Seq+1, "replace", false); reason(err) != api.ReasonNotAsking {
		t.Fatalf("an answer to another clash: %v", err)
	}
	if err := r.ops.AnswerClash(id, tr.Clash.Seq, "replace", false); err != nil {
		t.Fatal(err)
	}
	wait(id, "done")
	if b, _ := os.ReadFile(there); string(b) != "png-bytes" {
		t.Errorf("the file there holds %q", b)
	}
	if got, _ := os.ReadDir(bin); len(got) != 1 {
		t.Errorf("the bin holds %d files, want the old one", len(got))
	}
}

func TestADriveIsNotMoved(t *testing.T) {
	t.Parallel()
	r, _ := newTransferRig(t)
	drive := r.dir(t, filepath.VolumeName(r.root)+string(filepath.Separator))
	if _, err := r.ops.Move(nil, []int64{drive.ID}, r.o.loc.Dir.ID); reason(err) != api.ReasonNothingToMove {
		t.Errorf("a drive: %v", err)
	}
	if _, err := r.ops.Copy(nil, nil, r.o.loc.Dir.ID); reason(err) != api.ReasonNothingToMove {
		t.Errorf("nothing: %v", err)
	}
	if err := r.ops.AnswerClash(99, 1, "skip", false); reason(err) != api.ReasonTransferUnknown {
		t.Errorf("an unknown transfer: %v", err)
	}
	if err := r.ops.AnswerClash(99, 1, "overwrite", false); reason(err) != api.ReasonBadChoice {
		t.Errorf("an answer that is none: %v", err)
	}
}

func TestDropFromExplorerCopiesAndShiftMoves(t *testing.T) {
	t.Parallel()
	r, wait := newTransferRig(t)
	sub := r.dir(t, filepath.Join(r.root, "sub"))
	outside := t.TempDir()
	in := filepath.Join(outside, "in.png")
	if err := os.WriteFile(in, []byte("png"), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx := tctx
	id, err := r.core.Dropped(ctx, []string{in}, browse.DropTarget{Dir: strconv.FormatInt(sub.ID, 10)})
	if err != nil {
		t.Fatal(err)
	}
	if tr := wait(id, "done"); tr.Op != "copy" || tr.FilesDone != 1 {
		t.Fatalf("a drop copies: %+v", tr)
	}
	other := filepath.Join(outside, "other.png")
	if err := os.WriteFile(other, []byte("png"), 0o600); err != nil {
		t.Fatal(err)
	}
	id, err = r.core.Dropped(ctx, []string{other}, browse.DropTarget{Path: sub.Path, Move: true})
	if err != nil {
		t.Fatal(err)
	}
	if tr := wait(id, "done"); tr.Op != "move" {
		t.Fatalf("a drop with Shift moves, onto a tab by its path: %+v", tr)
	}
}

func TestDropOnNoFolderIsRefused(t *testing.T) {
	t.Parallel()
	r, _ := newTransferRig(t)
	ctx := tctx
	for name, at := range map[string]browse.DropTarget{
		"no target":     {},
		"relative path": {Path: "sub"},
		"gone":          {Path: filepath.Join(r.root, "gone")},
		"unknown id":    {Dir: "99999"},
	} {
		if _, err := r.core.Dropped(ctx, []string{filepath.Join(r.root, "a.png")}, at); err == nil {
			t.Errorf("%s: the drop was taken", name)
		}
	}
	if _, err := r.core.Dropped(ctx, []string{"relative.png"}, browse.DropTarget{Path: r.root}); err == nil {
		t.Error("a relative source was taken")
	}
}

// A copy that replaces a file gives the arriving file a row of its own: the
// replaced file's tags, note and thumbnails do not carry over.
func TestReplaceDoesNotReviveTheReplacedRow(t *testing.T) {
	t.Parallel()
	r, wait := newTransferRig(t)
	ctx := tctx
	r.plat.BinDir = t.TempDir()
	store := thumbs.NewMemory()
	r.core.Thumbs = thumbwork.NewThumbs(store, &fakeMaker{}, r.core.Lib, r.core.Files)
	if err := writeSetting(ctx, r.core.Lib, keyAllowDelete, true); err != nil {
		t.Fatal(err)
	}
	sub := r.dir(t, filepath.Join(r.root, "sub"))
	there := filepath.Join(sub.Path, "a.png")
	if err := os.WriteFile(there, []byte("png-bytes"), 0o600); err != nil {
		t.Fatal(err)
	}
	src, _ := os.Stat(filepath.Join(r.root, "a.png"))
	if err := os.Chtimes(there, src.ModTime(), src.ModTime()); err != nil { // the same size and time
		t.Fatal(err)
	}
	old := r.markedRow(t, sub.Path, "a.png", store)

	id, err := r.ops.Copy([]int64{r.o.rows[0].ID}, nil, sub.ID)
	if err != nil {
		t.Fatal(err)
	}
	asked := wait(id, "asking")
	if err := r.ops.AnswerClash(id, asked.Clash.Seq, "replace", false); err != nil {
		t.Fatal(err)
	}
	wait(id, "done")
	rows, err := r.core.RowsIn(ctx, sub.Path)
	if err != nil || rows["a.png"] == 0 || rows["a.png"] == old {
		t.Fatalf("the arriving file's row: %v (the replaced one %d), %v", rows, old, err)
	}
	f, _, err := fileAndPath(r.core, rows["a.png"])
	if err != nil || f.Note != "" {
		t.Errorf("the arriving file: %+v, %v", f, err)
	}
	if tags, _ := r.core.Lib.TagsOf(ctx, []c.FileID{rows["a.png"]}); len(tags) != 0 {
		t.Errorf("the arriving file has the old tags: %v", tags)
	}
	if _, kept, _ := store.Get(ctx, old, c.ThumbNormal, "v"); kept {
		t.Error("the replaced file's thumbnail was kept")
	}
}

// markedRow lists a folder and gives the file's row a note, a tag and a
// thumbnail.
func (r *transferRig) markedRow(t *testing.T, dir, name string, store c.ThumbStore) c.FileID {
	t.Helper()
	ctx := tctx
	if _, err := r.core.Scan.ScanDir(ctx, dir); err != nil {
		t.Fatal(err)
	}
	rows, err := r.core.RowsIn(ctx, dir)
	id := rows[name]
	if err != nil || id == 0 {
		t.Fatalf("rows in %s: %v, %v", dir, rows, err)
	}
	tag, err := r.core.Lib.PutTag(ctx, 0, c.Tag{Name: "pose", Type: c.TagGeneral})
	if err != nil {
		t.Fatal(err)
	}
	for _, err := range []error{
		r.core.Lib.SetNote(ctx, 0, id, "old"),
		r.core.Lib.SetState(ctx, 0, []c.FileID{id}, tag, c.TagConfirmed),
		store.Put(ctx, id, c.ThumbNormal, "v", []byte("webp")),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	return id
}

// A folder moved file by file, into a folder of the same name, is removed
// from the library too: a listing of the folder it was in changes nothing.
func TestAMergedMoveLeavesNothingForARescan(t *testing.T) {
	t.Parallel()
	r, wait := newTransferRig(t)
	ctx := tctx
	sub := r.dir(t, filepath.Join(r.root, "sub"))
	if _, err := r.core.Scan.ScanDir(ctx, sub.Path); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(r.root, "other", "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	other := r.dir(t, filepath.Join(r.root, "other"))
	id, err := r.ops.Move(nil, []int64{sub.ID}, other.ID)
	if err != nil {
		t.Fatal(err)
	}
	wait(id, "done")
	if exists(sub.Path) {
		t.Fatal("the moved folder stayed")
	}
	before := r.childState(t, r.o.loc.Dir.ID)
	if _, err := r.core.Scan.ScanDir(ctx, r.root); err != nil {
		t.Fatal(err)
	}
	if after := r.childState(t, r.o.loc.Dir.ID); after != before {
		t.Errorf("the rescan changed the folders: %s, then %s", before, after)
	}
}

// childState writes the folders below one, with their missing marks.
func (r *transferRig) childState(t *testing.T, id int64) string {
	t.Helper()
	subs, err := r.core.Lib.ChildDirs(tctx, c.DirID(id))
	if err != nil {
		t.Fatal(err)
	}
	out := ""
	for _, d := range subs {
		out += d.Name + "=" + strconv.FormatBool(d.Missing) + " "
	}
	return out
}
