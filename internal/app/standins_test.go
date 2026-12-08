package app

import (
	"bytes"
	"crypto/md5"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/app/feature/browse"
	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"
	"reflib/internal/standin"
	"reflib/internal/thumbs"

	c "reflib/internal/contracts"
)

// bareRaw is a TIFF-based raw file of its format with no JPEG in it: only
// its camera's make (board 81's "No embedded preview").
func bareRaw() []byte {
	le := binary.LittleEndian
	b := []byte{'I', 'I', 42, 0, 8, 0, 0, 0}
	const maker = "NIKON\x00"
	b = le.AppendUint16(b, 1)
	b = le.AppendUint16(b, 0x010F)
	b = le.AppendUint16(b, 2)
	b = le.AppendUint32(b, uint32(len(maker)))
	b = le.AppendUint32(b, 8+2+12+4)
	b = le.AppendUint32(b, 0)
	return append(b, maker...)
}

// standInCore is a core over a folder holding shot.nef (a raw turned on
// its side), broken.nef (a raw without a preview) and a.png, with
// thumbnails and stand-ins on; rows are in name order: a.png, broken.nef,
// shot.nef.
func standInCore(t *testing.T) (*Core, *fakeMaker, []api.FileRow, []byte) {
	t.Helper()
	root, raw := t.TempDir(), apptest.RawFile(t, 6)
	for name, body := range map[string][]byte{"shot.nef": raw, "broken.nef": bareRaw(), "a.png": []byte("png")} {
		if err := os.WriteFile(filepath.Join(root, name), body, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	plat := platformtest.NewFake()
	core := NewCore(memlib.New(), plat, plat, aRun())
	core.DataDir = t.TempDir()
	maker := &fakeMaker{}
	core.Thumbs = thumbwork.NewThumbs(thumbs.NewMemory(), maker, core.Lib, core.Files)
	core.Thumbs.StandIns = thumbwork.NewStandIns(core.DataDir, core.Files)
	t.Cleanup(core.Thumbs.StandIns.Close)
	loc, err := browse.NewNavService(core.Browser).Open(tctx, root)
	if err != nil {
		t.Fatal(err)
	}
	lib := NewLibraryService(core)
	res, err := lib.Query(tctx, api.Filter{Dirs: []int64{loc.Dir.ID}, Order: []api.SortBy{{Key: "name", Ascending: true}}})
	must(t, err)
	rows, err := lib.Rows(res.IDs)
	if err != nil || len(rows) != 3 {
		t.Fatalf("rows: %v, %v", rows, err)
	}
	return core, maker, rows, raw
}

func TestARawsThumbnailIsMadeFromItsStandIn(t *testing.T) {
	t.Parallel()
	core, maker, rows, raw := standInCore(t)
	shot := rows[2]
	if !strings.HasSuffix(shot.ThumbV, "-raw"+strconv.Itoa(standin.Raw{}.Version())) || !shot.Previewed {
		t.Fatalf("the raw's row: %+v, want a thumbnail with the adapter's version, shown by a preview", shot)
	}
	if got := fetch(core.Routes(nil), thumbURL(shot, shot.ThumbV)); got.Code != 200 {
		t.Fatalf("thumb: %d %s", got.Code, got.Body)
	}
	p, _ := maker.Last.Load().(c.ThumbnailParams)
	if filepath.Dir(p.Path) != filepath.Join(core.DataDir, standInsFolder) || !p.Probe {
		t.Fatalf("the worker was asked for %+v, want the stand-in in the data folder with the probe", p)
	}
	if data, err := os.ReadFile(p.Path); err != nil || !bytes.HasPrefix(data, []byte{0xFF, 0xD8}) {
		t.Errorf("the stand-in is kept a while after its use as a JPEG: %v", err)
	}

	f, err := core.File(tctx, c.FileID(shot.ID))
	must(t, err)
	sum := md5.Sum(raw)
	want := c.ProbeInfo{
		Width: 30, Height: 40, MD5: hex.EncodeToString(sum[:]), Format: "raw",
		StandIn: c.StandIn{Source: "embedded-jpeg", Width: 30, Height: 40},
	}
	f.PHash = 0
	if f.ProbeInfo != want {
		t.Errorf("probe %+v, want %+v: the original's MD5, the adapter's size, turned, and name", f.ProbeInfo, want)
	}
	meta, err := NewLibraryService(core).FileMetadata(shot.ID)
	must(t, err)
	if len(meta.Parts) != 1 || len(meta.Parts[0].Fields) != 1 || meta.Parts[0].Fields[0].Text != "NIKON CORPORATION" {
		t.Errorf("the raw's own EXIF in the panel, not the stand-in's: %+v", meta)
	}
	d, err := NewLibraryService(core).Detail(shot.ID)
	must(t, err)
	if d.StandIn != (api.StandIn{Source: "embedded-jpeg", Width: 30, Height: 40, Adapter: "raw"}) {
		t.Errorf("the viewer is told %+v", d.StandIn)
	}
	if d.Row.StandIn != "embedded-jpeg" {
		t.Errorf("the tile is told %q, want the source for its format badge (board 81)", d.Row.StandIn)
	}

	core.Thumbs.StandIns.Close()
	if _, err := os.Stat(p.Path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the stand-in outlived Close: %v", err)
	}
}

func TestARawWithoutAPreviewIsNoPreview(t *testing.T) {
	t.Parallel()
	core, maker, rows, _ := standInCore(t)
	broken := rows[1]
	got := fetch(core.Routes(nil), thumbURL(broken, broken.ThumbV))
	if got.Code != 415 || maker.Calls.Load() != 0 {
		t.Errorf("got %d after %d worker calls, want 415 without asking the worker", got.Code, maker.Calls.Load())
	}
	dir := t.TempDir()
	junk := filepath.Join(dir, "junk.nef")
	must(t, os.WriteFile(junk, []byte("not a raw at all"), 0o644))
	for path, want := range map[string]string{
		filepath.Join(dir, "x.nef"): c.ErrNotFound,
		junk:                        c.ErrDecodeFailed, // not of its format: damaged, never "no preview"
	} {
		_, _, err := core.Thumbs.StandIns.Take(tctx, c.FileID(broken.ID), path)
		var w *c.WorkerError
		if !errors.As(err, &w) || w.Code != want {
			t.Errorf("%s: %v, want %s", filepath.Base(path), err, want)
		}
	}
	d, err := NewLibraryService(core).Detail(broken.ID)
	must(t, err)
	if d.StandIn != (api.StandIn{Adapter: "raw"}) {
		t.Errorf("the viewer is told %+v, want the raw adapter's name without a source", d.StandIn)
	}
}

// The thumbnail job of a raw without a preview fails for good with
// no_preview, which the tile and the Queue are told (board 81, rule 6).
func TestTheJobOfARawWithoutAPreviewFailsAsNoPreview(t *testing.T) {
	t.Parallel()
	bt := newBacklogTest(t)
	must(t, os.WriteFile(filepath.Join(bt.root, "bare.nef"), bareRaw(), 0o644))
	must(t, os.WriteFile(filepath.Join(bt.root, "junk.nef"), []byte("not a raw"), 0o644))
	bt.core.Thumbs.StandIns = thumbwork.NewStandIns(t.TempDir(), bt.core.Files)
	t.Cleanup(bt.core.Thumbs.StandIns.Close)
	bt.addLibrary(t)
	files := bt.files(t)
	// The grid asked first and was refused: a second call, as the job's, is
	// told the same code, not a bare refusal.
	for range 2 {
		err := bt.core.Thumbs.Fill(tctx, files["bare.nef"], filepath.Join(bt.root, "bare.nef"))
		var w *c.WorkerError
		if !errors.Is(err, thumbwork.ErrNoThumb) || !errors.As(err, &w) || w.Code != c.ErrNoPreview {
			t.Fatalf("the grid's fill: %v, want no_preview", err)
		}
	}
	bt.start(t)
	eventually(t, "the thumbnails are done", func() bool { return bt.idle(t) })
	want := map[string]string{"bare.nef": c.ErrNoPreview, "junk.nef": c.ErrDecodeFailed}
	rows, err := NewLibraryService(bt.core).Rows([]int64{int64(files["bare.nef"].ID), int64(files["junk.nef"].ID)})
	if err != nil || len(rows) != 2 {
		t.Fatalf("rows: %v, %v", rows, err)
	}
	for _, r := range rows {
		if r.ThumbFailed != want[r.Name] {
			t.Errorf("%s: the tile is told %q, want %q", r.Name, r.ThumbFailed, want[r.Name])
		}
	}
	failures, err := NewJobService(bt.core).Failures("", 10)
	must(t, err)
	for _, f := range failures {
		if w, ok := want[f.Name]; ok && f.Code != w {
			t.Errorf("%s: the Queue is told %q, want %q", f.Name, f.Code, w)
		}
		delete(want, f.Name)
	}
	if len(want) > 0 {
		t.Errorf("not among the Queue's failures: %v", want)
	}
}

func TestTheViewersPreviewIsMadeFromTheStandIn(t *testing.T) {
	t.Parallel()
	core, maker, rows, _ := standInCore(t)
	shot := rows[2]
	got := fetch(core.Routes(nil), api.RoutePreview+strconv.FormatInt(shot.ID, 10)+"?v="+shot.ThumbV)
	if got.Code != 200 {
		t.Fatalf("preview: %d %s", got.Code, got.Body)
	}
	if p, _ := maker.Last.Load().(c.ThumbnailParams); !strings.HasSuffix(p.Path, ".jpg") || p.Format != "jpeg" {
		t.Errorf("the worker was asked for %+v", p)
	}
}

func TestTheExtractorHandsOverTheStandIn(t *testing.T) {
	t.Parallel()
	core, _, rows, _ := standInCore(t)
	f, err := core.File(tctx, c.FileID(rows[2].ID))
	must(t, err)
	path, err := core.Lib.Path(tctx, f.ID)
	must(t, err)
	x := imageExtractor{files: core.Files, standIns: core.HeldStandIns()}
	got, err := x.Extract(tctx, path, f)
	must(t, err)
	if len(got.Views) != 1 || filepath.Dir(got.Views[0].ImagePath) != filepath.Join(core.DataDir, standInsFolder) || got.Release == nil {
		t.Fatalf("extracted %+v", got)
	}
	got.Done()
	plain, err := x.Extract(tctx, filepath.Join(filepath.Dir(path), "a.png"), f)
	if err != nil || plain.Views[0].ImagePath == "" || plain.Release != nil {
		t.Errorf("a file the worker reads is handed over itself: %+v, %v", plain, err)
	}
}

func TestTheSweepReadsAnAdaptersFilesAgainOnce(t *testing.T) {
	t.Parallel()
	lib := memlib.New()
	must(t, lib.UpsertScan(tctx, filepath.FromSlash("/lib"), []c.ScanEntry{{Name: "a.nef", Kind: c.KindImage, Size: 1}}))
	ids, err := lib.QueryIDs(tctx, c.Query{})
	must(t, err)
	raw := ids[0]
	must(t, lib.SetProbe(tctx, raw, c.ProbeInfo{Width: 160, Height: 120, MD5: "m", Format: "tiff"}))
	must(t, lib.Ensure(tctx, []c.Job{{File: raw, Kind: c.JobThumbnail}}, false))
	jobs, err := lib.Jobs(tctx)
	must(t, err)
	must(t, lib.Fail(tctx, jobs[0].ID, c.ErrUnsupported))
	tagged := c.Evidence{File: raw, Producer: c.ProducerTagger, Model: "wd", Kind: c.EvidenceRawTags, Payload: []byte(`[]`)}
	must(t, lib.PutEvidence(tctx, []c.Evidence{tagged}))
	plat := platformtest.NewFake()
	core := NewCore(lib, plat, plat, aRun())

	must(t, core.SweepStandIns(tctx))
	if ev, _ := lib.EvidenceFor(tctx, raw); len(ev) != 0 {
		t.Errorf("the evidence from before the adapter was kept: %+v", ev)
	}
	if f, _ := core.File(tctx, raw); f.Probed {
		t.Error("the raw is not to be read again")
	}
	if jobs, _ := lib.Jobs(tctx); jobs[0].State != c.JobPending {
		t.Errorf("its failed thumbnail stayed failed: %+v", jobs[0])
	}
	version := strconv.Itoa(standin.Raw{}.Version())
	if v, ok, _ := lib.Setting(tctx, "standins.swept.nef"); !ok || v != version {
		t.Errorf("the sweep was not recorded: %q, want %s", v, version)
	}

	must(t, lib.PutEvidence(tctx, []c.Evidence{tagged}))
	must(t, lib.SetProbe(tctx, raw, c.ProbeInfo{Width: 160, Height: 120, MD5: "m", Format: "raw"}))
	must(t, core.SweepStandIns(tctx))
	if ev, _ := lib.EvidenceFor(tctx, raw); len(ev) != 1 {
		t.Errorf("a second start dropped the evidence again: %+v", ev)
	}
	if f, _ := core.File(tctx, raw); !f.Probed {
		t.Error("a second start read the raw again")
	}

	// A newer adapter (the raw's version 2 reads its EXIF) reads the files
	// again, keeping what the models said.
	must(t, lib.PutSetting(tctx, "standins.swept.nef", "1"))
	must(t, core.SweepStandIns(tctx))
	if f, _ := core.File(tctx, raw); f.Probed {
		t.Error("a newer adapter did not read the raw again")
	}
	if ev, _ := lib.EvidenceFor(tctx, raw); len(ev) != 1 {
		t.Errorf("a newer adapter dropped the evidence: %+v", ev)
	}
}
