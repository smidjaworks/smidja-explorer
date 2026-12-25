package app

import (
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"

	c "reflib/internal/contracts"
)

// A picture's companions, its JSON sidecar and its XMP file, follow it
// through the app's delete, rename, move, copy from subfolders and import
// from a folder (ADR 0061 §5.4, review C22).

// companionsOf writes a sidecar and an XMP file beside path.
func putCompanions(t *testing.T, path, body string) {
	t.Helper()
	must(t, os.WriteFile(path+c.AppMetaSuffix, []byte(body), 0o644))
	must(t, os.WriteFile(path+c.XMPSuffix, []byte("<x:xmpmeta/>"), 0o644))
}

func TestADeletedPictureTakesItsCompanionsToTheBinAndBack(t *testing.T) {
	t.Parallel()
	core, plat, root := newCore(t)
	plat.BinDir = t.TempDir()
	o := openRoot(t, core, root)
	allowDelete(t, core, true)
	a := filepath.Join(root, "a.png")
	putCompanions(t, a, "{}")
	if res, err := o.lib.Delete([]int64{o.rows[0].ID}); err != nil || len(res.Recycled) != 1 {
		t.Fatalf("delete: %+v, %v", res, err)
	}
	if len(plat.Trashed) != 3 || !free(a+c.AppMetaSuffix) || !free(a+c.XMPSuffix) {
		t.Fatalf("the bin got %v", plat.Trashed)
	}
	undo := newUndo(core)
	res, err := undo.Undo()
	if err != nil || res.Done != 1 || len(res.Left) != 0 {
		t.Fatalf("undo: %+v, %v", res, err)
	}
	if free(a) || free(a+c.AppMetaSuffix) || free(a+c.XMPSuffix) {
		t.Errorf("not all back: %v", plat.Restored)
	}
	mustTurn(t, undo.Redo, api.StepDone)
	if !free(a + c.AppMetaSuffix) {
		t.Error("deleted again, the sidecar stayed")
	}
}

func TestARenamedPictureRenamesItsCompanionsAndTheirRecord(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	a := filepath.Join(root, "a.png")
	putCompanions(t, a, "{}")
	id := c.FileID(o.rows[0].ID)
	must(t, core.Lib.RecordWritten(tctx, []c.WrittenFile{{Kind: c.WrittenSidecar, File: id, Path: a + c.AppMetaSuffix, MD5: "aa"}}))
	if _, err := browse.NewFileOpsService(core.Browser).Rename(int64(id), "pose.png"); err != nil {
		t.Fatal(err)
	}
	pose := filepath.Join(root, "pose.png")
	if !exists(pose+c.AppMetaSuffix) || !exists(pose+c.XMPSuffix) || exists(a+c.AppMetaSuffix) {
		t.Errorf("the folder holds %s", fileNames(t, root))
	}
	recs, err := core.Lib.WrittenOf(tctx, c.WrittenSidecar, []c.FileID{id})
	if err != nil || recs[id].Path != pose+c.AppMetaSuffix {
		t.Errorf("the record: %+v, %v", recs, err)
	}
}

func TestAMovedPicturesCompanionsGoWithItAndStayTheAppsOwn(t *testing.T) {
	t.Parallel()
	r, wait := newTransferRig(t)
	sub := r.dir(t, filepath.Join(r.root, "sub"))
	a := filepath.Join(r.root, "a.png")
	putCompanions(t, a, "{}")
	id := c.FileID(r.o.rows[0].ID)
	must(t, r.core.Lib.RecordWritten(tctx, []c.WrittenFile{{Kind: c.WrittenSidecar, File: id, Path: a + c.AppMetaSuffix, MD5: "aa"}}))
	tr, err := r.ops.Move([]int64{int64(id)}, nil, sub.ID)
	must(t, err)
	if got := wait(tr, "done"); got.Done != 1 || len(got.Failed) != 0 {
		t.Fatalf("the move: %+v", got)
	}
	moved := filepath.Join(r.root, "sub", "a.png")
	if got := fileNames(t, filepath.Join(r.root, "sub")); got != "a.png,a.png.reflib.json,a.png.xmp,c.jpg" {
		t.Errorf("sub holds %s", got)
	}
	recs, err := r.core.Lib.WrittenOf(tctx, c.WrittenSidecar, []c.FileID{id})
	if err != nil || recs[id].Path != moved+c.AppMetaSuffix {
		t.Errorf("the record: %+v, %v", recs, err)
	}
}

// Copy from subfolders leaves sidecars out of its count and carries each
// with its picture: a picture copied under a free name takes its sidecar
// under that name, and the sidecar of the picture there is left as it is.
func TestCopyUpCarriesSidecarsUnderThePicturesName(t *testing.T) {
	t.Parallel()
	r, wait := newTransferRig(t)
	folder := filepath.Join(t.TempDir(), "f")
	putFiles(t, folder, map[string]string{
		"x.png": "top", "x.png.reflib.json": "top's",
		"a/x.png": "below", "a/x.png.reflib.json": "below's", "a/orphan.png.reflib.json": "{}",
	})
	plan, err := r.ops.CopyUpPlan(tctx, r.dir(t, folder).ID)
	must(t, err)
	if plan.Found != 1 || plan.Copy != 1 || plan.Taken != 1 {
		t.Fatalf("plan: %+v", plan)
	}
	id, err := r.ops.CopyUp(plan.ID, "keep_both")
	must(t, err)
	wait(id, "done")
	if got := fileNames(t, folder); got != "x (2).png,x (2).png.reflib.json,x.png,x.png.reflib.json" {
		t.Errorf("the folder holds %s", got)
	}
	if body, _ := os.ReadFile(filepath.Join(folder, "x (2).png.reflib.json")); string(body) != "below's" {
		t.Errorf("the copy's sidecar holds %q", body)
	}
	if body, _ := os.ReadFile(filepath.Join(folder, "x.png.reflib.json")); string(body) != "top's" {
		t.Errorf("the sidecar there holds %q", body)
	}
}

// Import from a folder counts no sidecar as a file, carries it with its
// picture, and puts no folder tag on it.
func TestImportCarriesSidecarsAndTagsOnlyThePictures(t *testing.T) {
	t.Parallel()
	r := newImportRig(t)
	putFiles(t, r.from, map[string]string{"mori/3.png.reflib.json": "{}"})
	into := filepath.Join(r.root, "sub")
	must(t, r.svc.Plan(api.FolderImportOptions{From: r.from, Into: into, Tags: []string{"reference"}}))
	plan := r.phase(t, api.FolderImportReady).Plan
	if plan.Files != 5 {
		t.Fatalf("plan: %+v", plan)
	}
	id, err := r.svc.Start(plan.ID, false, false, nil, "")
	must(t, err)
	r.wait(id, "done")
	r.phase(t, api.FolderImportDone)
	mori := filepath.Join(into, "gallery", "mori")
	if got := fileNames(t, mori); got != "3.png,3.png.reflib.json" {
		t.Fatalf("mori holds %s", got)
	}
	if _, err := r.core.Scan.ScanDir(tctx, mori); err != nil {
		t.Fatal(err)
	}
	rows, err := r.core.EnsureRowsIn(tctx, mori)
	must(t, err)
	tags, err := r.core.Lib.TagsOf(tctx, []c.FileID{rows["3.png"], rows["3.png.reflib.json"]})
	must(t, err)
	if len(tags[rows["3.png"]]) != 1 || len(tags[rows["3.png.reflib.json"]]) != 0 {
		t.Errorf("tags: %v", tags)
	}
}
