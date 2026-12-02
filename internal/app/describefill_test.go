package app

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	c "reflib/internal/contracts"
)

// addFile scans one more image file into the rig's library folder, read
// and claimed.
func (r *modelRig) addFile(t *testing.T, name string) c.FileID {
	t.Helper()
	ctx := tctx
	first, err := r.lib.Path(ctx, r.files[0])
	must(t, err)
	root := filepath.Dir(first)
	must(t, os.WriteFile(filepath.Join(root, name), []byte(name), 0o644))
	at := time.Unix(1_000, 0)
	must(t, r.lib.UpsertScan(ctx, root, []c.ScanEntry{{Name: name, Kind: c.KindImage, Size: 99, CreatedAt: at, ModifiedAt: at}}))
	ids, err := r.lib.QueryIDs(ctx, c.Query{Dirs: []c.DirID{r.dir}})
	must(t, err)
	files, err := r.lib.Files(ctx, ids)
	must(t, err)
	for _, f := range files {
		if f.Name == name {
			must(t, r.lib.SetProbe(ctx, f.ID, c.ProbeInfo{Width: 4, Height: 4, MD5: "md5-" + name}))
			_, err := r.lib.ClaimNew(ctx, f.ID)
			must(t, err)
			return f.ID
		}
	}
	t.Fatalf("%s was not scanned", name)
	return 0
}

// A file the worker does not decode gets no describe job, from the
// backlog or as a file just claimed: its poor reading would be stored as
// its evidence.
func TestOnlyFilesTheWorkerDecodesAreDescribed(t *testing.T) {
	r := newModelRig(t, 2)
	raw := r.addFile(t, "shot.nef")
	psd := r.addFile(t, "layers.psd")
	r.install(t, taggerInfo(pixaiID, 0.9), c.RoleTaggerImage)
	must(t, r.describe.EnsureFiles(tctx, []c.FileID{raw, psd}))
	if counts, err := r.lib.CountModelJobs(tctx, c.ProducerTagger, pixaiID); err != nil || counts != (c.JobCounts{}) {
		t.Errorf("the jobs of files just claimed: %+v, %v", counts, err)
	}
	r.drain(t)
	for _, f := range r.files {
		if len(r.evidenceOf(t, f, pixaiID)) != 1 {
			t.Errorf("file %d was not described", f)
		}
	}
	for _, f := range []c.FileID{raw, psd} {
		if ev := r.evidenceOf(t, f, pixaiID); len(ev) != 0 {
			t.Errorf("file %d, which the worker does not decode, was described: %+v", f, ev)
		}
	}
}
