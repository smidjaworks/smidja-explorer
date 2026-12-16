package libtest

import (
	"errors"
	"slices"
	"testing"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// The files a stand-in adapter reads (ADR 0056): read again when an
// adapter for their extension comes or changes.

func testRetryFailedByExtension(t *testing.T, l Store) {
	markLibrary(t, l, "/lib")
	raw := scanOne(t, l, "/lib", "a.NEF", 1, "md5-a")
	png := scanOne(t, l, "/lib", "b.png", 2, "md5-b")
	cr3 := scanOne(t, l, "/lib", "c.cr3", 3, "")
	_, err := l.ClaimNew(ctx, raw) // a describe job waits for the claim
	testkit.Must(t, err)
	testkit.Must(t, l.Ensure(ctx, []c.Job{
		{File: raw, Kind: c.JobThumbnail},
		{File: raw, Kind: c.JobDescribe, Producer: c.ProducerTagger, Model: "m"},
		{File: raw, Kind: c.JobOrigin},
		{File: png, Kind: c.JobThumbnail},
		{File: cr3, Kind: c.JobThumbnail},
	}, false))
	for _, j := range jobs(t, l) {
		testkit.Must(t, l.Fail(ctx, j.ID, c.ErrUnsupported))
	}

	n, err := l.RetryFailedByExtension(ctx, []string{"nef", "cr3"})
	testkit.Must(t, err)
	if n != 3 {
		t.Errorf("put back %d jobs, want the raw files' thumbnails and describe job", n)
	}
	for _, j := range jobs(t, l) {
		back := j.File != png && j.Kind != c.JobOrigin
		if back != (j.State == c.JobPending) || (back && (j.Attempts != 0 || j.LastError != "")) {
			t.Errorf("job %+v: put back %v", j, back)
		}
	}
	if f := fileOf(t, l, raw); f.Probed || f.MD5 != "md5-a" {
		t.Errorf("the raw file is to be read again with its probe kept until then: %+v", f)
	}
	if f := fileOf(t, l, png); !f.Probed {
		t.Error("a file of another extension was marked unread")
	}
	if n, err := l.RetryFailedByExtension(ctx, nil); err != nil || n != 0 {
		t.Errorf("no extensions: %d, %v", n, err)
	}
}

func testSetKindByExtension(t *testing.T, l Store) {
	markLibrary(t, l, "/lib")
	a := scanOne(t, l, "/lib", "a.KRA", 1, "")
	b := scanOne(t, l, "/lib", "b.exr", 2, "")
	other := scanOne(t, l, "/lib", "c.png", 3, "")
	kinds := func(want ...c.MediaKind) {
		t.Helper()
		for i, id := range []c.FileID{a, b, other} {
			if got := fileOf(t, l, id).Kind; got != want[i] {
				t.Errorf("file %d is %s, want %s", id, got, want[i])
			}
		}
	}
	n, err := l.SetKindByExtension(ctx, []string{"kra", "exr"}, c.KindOther)
	testkit.Must(t, err)
	if n != 2 {
		t.Errorf("%d files changed, want 2", n)
	}
	kinds(c.KindOther, c.KindOther, c.KindImage)
	if n, err = l.SetKindByExtension(ctx, []string{"kra"}, c.KindImage); err != nil || n != 1 {
		t.Errorf("%d changed, %v, want the one", n, err)
	}
	kinds(c.KindImage, c.KindOther, c.KindImage)
	if n, err = l.SetKindByExtension(ctx, nil, c.KindOther); err != nil || n != 0 {
		t.Errorf("no extensions: %d, %v", n, err)
	}
}

func testDropDescribedByExtension(t *testing.T, l Store) {
	markLibrary(t, l, "/lib")
	raw := scanOne(t, l, "/lib", "a.dng", 1, "md5-a")
	png := scanOne(t, l, "/lib", "b.png", 2, "md5-b")
	row := func(f c.FileID, producer, model string) c.Evidence {
		return c.Evidence{File: f, Producer: producer, Model: model, Kind: c.EvidenceRawTags, Payload: []byte(`[]`)}
	}
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{
		row(raw, c.ProducerTagger, "wd"), row(raw, c.ProducerClassifier, "centroid:siglip"),
		row(raw, c.ProducerMetadata, ""), row(raw, c.ProducerManual, ""),
		{File: raw, Producer: c.ProducerEmbedder, Model: "siglip", Kind: c.EvidenceEmbedding, Payload: []byte(`{}`)},
		row(png, c.ProducerTagger, "wd"),
	}))
	mergeAll(t, l)

	n, err := l.DropDescribedByExtension(ctx, []string{"dng"})
	testkit.Must(t, err)
	if n != 1 {
		t.Errorf("%d files lost evidence, want the raw file", n)
	}
	left, err := l.EvidenceFor(ctx, raw)
	testkit.Must(t, err)
	if len(left) != 2 {
		t.Errorf("the raw file kept %+v, want its metadata and the owner's", left)
	}
	for _, e := range left {
		if e.Producer != c.ProducerMetadata && e.Producer != c.ProducerManual {
			t.Errorf("kept a model's evidence: %+v", e)
		}
	}
	if other, _ := l.EvidenceFor(ctx, png); len(other) != 1 {
		t.Errorf("a file of another extension lost evidence: %+v", other)
	}
	testkit.Same(t, "merge due", mergeDueFiles(t, l), []c.FileID{raw})
	if n, err := l.DropDescribedByExtension(ctx, []string{"dng"}); err != nil || n != 0 {
		t.Errorf("again: %d, %v; nothing is left to drop", n, err)
	}
}

func testStandInIsKeptWithTheProbe(t *testing.T, l Store) {
	id := scanOne(t, l, "/lib", "a.arw", 10, "")
	probe := c.ProbeInfo{
		Width: 6000, Height: 4000, MD5: "md5", Format: "raw",
		StandIn: c.StandIn{Source: "embedded-jpeg", Width: 1616, Height: 1080},
	}
	testkit.Must(t, l.SetProbe(ctx, id, probe))
	if got := fileOf(t, l, id); got.ProbeInfo != probe {
		t.Errorf("read back %+v, want %+v", got.ProbeInfo, probe)
	}
	testkit.Must(t, l.UpsertScan(ctx, p("/lib"), []c.ScanEntry{entry("a.arw", 11, t0)}))
	if got := fileOf(t, l, id); got.StandIn != (c.StandIn{}) {
		t.Errorf("a file whose content changed kept its stand-in: %+v", got.StandIn)
	}
}

// A video (ADR 0082): hashed before it was read, it keeps its hash.
func testSetVideoProbeKeepsTheHash(t *testing.T, l Store) {
	id := scanOne(t, l, "/lib", "a.mp4", 10, "")
	if ok, err := l.SetMD5(ctx, fileOf(t, l, id), "md5-a"); err != nil || !ok {
		t.Fatalf("hash it: %v, %v", ok, err)
	}
	probe := c.VideoProbe{Width: 1920, Height: 1080, DurationMs: 20_000, Format: "h264"}
	testkit.Must(t, l.SetVideoProbe(ctx, id, probe))
	want := c.ProbeInfo{Width: 1920, Height: 1080, DurationMs: 20_000, Format: "h264", MD5: "md5-a"}
	if f := fileOf(t, l, id); f.ProbeInfo != want || !f.Probed {
		t.Errorf("read back %+v (read %v), want %+v", f.ProbeInfo, f.Probed, want)
	}
	if err := l.SetVideoProbe(ctx, 9999, probe); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("a file not known: %v, want ErrNoRow", err)
	}
	testkit.Must(t, l.UpsertScan(ctx, p("/lib"), []c.ScanEntry{entry("a.mp4", 11, t0)}))
	if f := fileOf(t, l, id); f.Probed || f.DurationMs != 0 {
		t.Errorf("a video whose content changed is read again: %+v", f)
	}
}

// The animations (ADR 0068): the length of a file read before the probe
// said it is set from its header alone.

func testSetDurationOfAFileThatWasRead(t *testing.T, l Store) {
	read := scanOne(t, l, "/lib", "a.gif", 1, "md5-a")
	unread := scanOne(t, l, "/lib", "b.gif", 2, "")
	testkit.Must(t, l.SetDuration(ctx, read, 700))
	if f := fileOf(t, l, read); f.DurationMs != 700 || !f.Animated() || f.MD5 != "md5-a" || f.Width != 4 {
		t.Errorf("the length alone is set: %+v", f)
	}
	testkit.Must(t, l.SetDuration(ctx, read, 0))
	if f := fileOf(t, l, read); f.Animated() {
		t.Errorf("a length of 0 is no animation: %+v", f)
	}
	for _, id := range []c.FileID{unread, 9999} {
		if err := l.SetDuration(ctx, id, 700); !errors.Is(err, c.ErrNoRow) {
			t.Errorf("file %d, not read or not known: %v, want ErrNoRow", id, err)
		}
	}
	if f := fileOf(t, l, unread); f.DurationMs != 0 || f.Probed {
		t.Errorf("a file not read keeps waiting for its probe: %+v", f)
	}
}

func testProbedByExtensionPagesInOrderOfID(t *testing.T, l Store) {
	gif1 := scanOne(t, l, "/lib", "a.gif", 1, "md5-a")
	scanOne(t, l, "/lib", "b.png", 2, "md5-b")
	webp := scanOne(t, l, "/lib", "c.WEBP", 3, "md5-c")
	scanOne(t, l, "/lib", "d.gif", 4, "") // not read yet
	binned := scanOne(t, l, "/lib", "e.gif", 5, "md5-e")
	gif2 := scanOne(t, l, "/lib", "f.gif", 6, "md5-f")
	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{binned}, t0))
	exts := []string{"gif", "webp"}
	page := func(after c.FileID, limit int) []c.FileID {
		t.Helper()
		ids, err := l.ProbedByExtension(ctx, exts, after, limit)
		testkit.Must(t, err)
		return ids
	}
	want := []c.FileID{gif1, webp, gif2}
	slices.Sort(want)
	if got := page(0, 10); !slices.Equal(got, want) {
		t.Errorf("every one: %v, want %v", got, want)
	}
	if got := page(0, 2); !slices.Equal(got, want[:2]) {
		t.Errorf("the first two: %v, want %v", got, want[:2])
	}
	if got := page(want[1], 2); !slices.Equal(got, want[2:]) {
		t.Errorf("after the second: %v, want %v", got, want[2:])
	}
	if got, err := l.ProbedByExtension(ctx, nil, 0, 10); err != nil || len(got) != 0 {
		t.Errorf("no extensions: %v, %v", got, err)
	}
	if got := page(0, 0); len(got) != 0 {
		t.Errorf("limit 0: %v", got)
	}
}
