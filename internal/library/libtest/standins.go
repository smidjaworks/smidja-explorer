package libtest

import (
	"testing"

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
	must(t, err)
	must(t, l.Ensure(ctx, []c.Job{
		{File: raw, Kind: c.JobThumbnail},
		{File: raw, Kind: c.JobDescribe, Producer: c.ProducerTagger, Model: "m"},
		{File: raw, Kind: c.JobOrigin},
		{File: png, Kind: c.JobThumbnail},
		{File: cr3, Kind: c.JobThumbnail},
	}, false))
	for _, j := range jobs(t, l) {
		must(t, l.Fail(ctx, j.ID, c.ErrUnsupported))
	}

	n, err := l.RetryFailedByExtension(ctx, []string{"nef", "cr3"})
	must(t, err)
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

func testDropDescribedByExtension(t *testing.T, l Store) {
	markLibrary(t, l, "/lib")
	raw := scanOne(t, l, "/lib", "a.dng", 1, "md5-a")
	png := scanOne(t, l, "/lib", "b.png", 2, "md5-b")
	row := func(f c.FileID, producer, model string) c.Evidence {
		return c.Evidence{File: f, Producer: producer, Model: model, Kind: c.EvidenceRawTags, Payload: []byte(`[]`)}
	}
	must(t, l.PutEvidence(ctx, []c.Evidence{
		row(raw, c.ProducerTagger, "wd"), row(raw, c.ProducerClassifier, "centroid:siglip"),
		row(raw, c.ProducerMetadata, ""), row(raw, c.ProducerManual, ""),
		{File: raw, Producer: c.ProducerEmbedder, Model: "siglip", Kind: c.EvidenceEmbedding, Payload: []byte(`{}`)},
		row(png, c.ProducerTagger, "wd"),
	}))
	mergeAll(t, l)

	n, err := l.DropDescribedByExtension(ctx, []string{"dng"})
	must(t, err)
	if n != 1 {
		t.Errorf("%d files lost evidence, want the raw file", n)
	}
	left, err := l.EvidenceFor(ctx, raw)
	must(t, err)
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
	same(t, "merge due", mergeDueFiles(t, l), []c.FileID{raw})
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
	must(t, l.SetProbe(ctx, id, probe))
	if got := fileOf(t, l, id); got.ProbeInfo != probe {
		t.Errorf("read back %+v, want %+v", got.ProbeInfo, probe)
	}
	must(t, l.UpsertScan(ctx, p("/lib"), []c.ScanEntry{entry("a.arw", 11, t0)}))
	if got := fileOf(t, l, id); got.StandIn != (c.StandIn{}) {
		t.Errorf("a file whose content changed kept its stand-in: %+v", got.StandIn)
	}
}
