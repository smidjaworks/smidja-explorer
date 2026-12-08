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

// A file neither the worker nor a stand-in adapter decodes gets no
// describe job, from the backlog or as a file just claimed: its poor
// reading would be stored as its evidence. A raw file, which the raw
// adapter reads (ADR 0056), gets its job.
func TestOnlyFilesTheWorkerOrAnAdapterDecodesAreDescribed(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 2)
	raw := r.addFile(t, "shot.nef")
	tga := r.addFile(t, "layers.tga")
	r.install(t, taggerInfo(pixaiID, 0.9), c.RoleTaggerImage)
	must(t, r.describe.EnsureFiles(tctx, []c.FileID{raw, tga}))
	if counts, err := r.lib.CountModelJobs(tctx, c.ProducerTagger, pixaiID); err != nil || counts.Pending != 1 {
		t.Errorf("the jobs of files just claimed: %+v, %v; want the raw file's alone", counts, err)
	}
	r.drain(t)
	for _, f := range append(r.files, raw) {
		if len(r.evidenceOf(t, f, pixaiID)) != 1 {
			t.Errorf("file %d was not described", f)
		}
	}
	if ev := r.evidenceOf(t, tga, pixaiID); len(ev) != 0 {
		t.Errorf("the TGA, which nothing decodes, was described: %+v", ev)
	}
}
