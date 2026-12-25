package app

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"reflib/internal/models"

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

// A filler reads on through pages that give no job, up to fillPages of
// them, and the loop goes on at once when more are left; one that read on
// to the end takes a page a look for a while.
func TestAFillerReadsOnThroughPagesWithoutAJob(t *testing.T) {
	t.Parallel()
	d := newModelRig(t, 1).describe
	if d.Kicked() { // the rig's own
		d.Await(tctx, 0)
	}
	reads := 0
	walk := func(most, jobAt, endAt int) int {
		reads = 0
		must(t, d.walkPages(tctx, most, func() (int, bool, error) {
			reads++
			made := 0
			if reads == jobAt {
				made = 1
			}
			return made, reads == endAt, nil
		}))
		return reads
	}
	if n := walk(fillPages, 3, 0); n != 3 || d.Kicked() {
		t.Errorf("a job on the third page: %d reads, kicked %v", n, d.Kicked())
	}
	if n := walk(fillPages, 0, 5); n != 5 || d.Kicked() {
		t.Errorf("the end on the fifth page: %d reads, kicked %v", n, d.Kicked())
	}
	if n := walk(1, 0, 0); n != 1 || d.Kicked() {
		t.Errorf("a page a look: %d reads, kicked %v", n, d.Kicked())
	}
	if n := walk(fillPages, 0, 0); n != fillPages || !d.Kicked() {
		t.Errorf("no job and no end: %d reads, kicked %v; want %d, and the loop to go on", n, d.Kicked(), fillPages)
	}
}

// The one photo behind two full pages of pictures its tagger does not read
// gets its job from one look.
func TestAPhotoBehindPagesOfOthersGetsItsJobAtOnce(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 1)
	path, err := r.lib.Path(tctx, r.files[0])
	must(t, err)
	entries := make([]c.ScanEntry, 2*describeRead+10)
	for i := range entries {
		at := time.Unix(int64(i), 0)
		entries[i] = c.ScanEntry{Name: fmt.Sprintf("p%05d.png", i), Kind: c.KindImage, Size: int64(i + 1), CreatedAt: at, ModifiedAt: at}
	}
	must(t, r.lib.UpsertScan(tctx, filepath.Dir(path), entries))
	ids, err := r.lib.QueryIDs(tctx, c.Query{Dirs: []c.DirID{r.dir}})
	must(t, err)
	for _, id := range ids {
		if id != r.files[0] {
			must(t, r.lib.SetProbe(tctx, id, c.ProbeInfo{Width: 4, Height: 4, MD5: fmt.Sprintf("m%d", id)}))
			_, err := r.lib.ClaimNew(tctx, id)
			must(t, err)
		}
	}
	photo, err := r.lib.PutTag(tctx, 0, c.Tag{Type: c.TagMedium, Name: "photo"})
	must(t, err)
	last := slices.Max(ids)
	must(t, r.lib.SetState(tctx, 0, []c.FileID{last}, photo, c.TagConfirmed))
	r.whens[joyID] = &models.When{TagType: c.TagMedium, TagName: "photo", Min: 0.5}
	r.install(t, taggerInfo(joyID, 0.8), c.RoleTaggerImagePhoto)
	must(t, r.describe.fill(tctx, r.describe.running()))
	if got := jobs(t, r.lib); len(got) != 1 || got[0].File != last {
		t.Errorf("%d jobs after one look; want the photo's", len(got))
	}
	if n := r.describe.pagesOf(joyID); n != 1 {
		t.Errorf("%d pages a look after the end; want one for a while", n)
	}
}
