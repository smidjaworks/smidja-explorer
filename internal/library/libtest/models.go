package libtest

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
	"reflib/internal/testkit"
)

// The models and their roles, the backlog's reads, and the evidence rules
// of phase 4 (ADR 0047 §10, §17).
var modelTests = map[string]func(*testing.T, Store){
	"ModelsKeepStateProgressAndLicence":   testModelsKeepStateProgressAndLicence,
	"RolesSwitchAndDropTheJobsLeft":       testRolesSwitchAndDropTheJobsLeft,
	"DeleteModelTakesItsEvidenceAndJobs":  testDeleteModelTakesItsEvidenceAndJobs,
	"EmbeddingMarkersAreNotMergeDue":      testEmbeddingMarkersAreNotMergeDue,
	"DeleteEvidenceMarksTheFile":          testDeleteEvidenceMarksTheFile,
	"DeleteEvidenceOfManyFiles":           testDeleteEvidenceOfManyFiles,
	"DescribeJobsWaitForTheClaim":         testDescribeJobsWaitForTheClaim,
	"DescribeDueIsTheLazyBacklog":         testDescribeDueIsTheLazyBacklog,
	"DescribeDueOnlyWhatTheWorkerDecodes": testDescribeDueOnlyWhatTheWorkerDecodes,
	"DescribeDueNeedsADescription":        testDescribeDueNeedsADescription,
	"DescribeDueTakesTheOwnersWords":      testDescribeDueTakesTheOwnersWords,
	"UnsettledAreTheClaimsStillOpen":      testUnsettledAreTheClaimsStillOpen,
	"EvidenceOnlyOfTheContentRead":        testEvidenceOnlyOfTheContentRead,
	"VectorsOfChangedContentAreStale":     testVectorsOfChangedContentAreStale,
	"DescribeDueWithNewNames":             testDescribeDueWithNewNames,
	"DescribeDueWithNoProducerWalksAll":   testDescribeDueWithNoProducerWalksAll,
	"JobsForAFile":                        testJobsForAFile,
	"JobsForManyFiles":                    testJobsForManyFiles,
	"BacklogOrderKeepsAFilesJobsTogether": testBacklogOrderKeepsAFilesJobsTogether,
	"EvidenceAfterStreamsByFile":          testEvidenceAfterStreamsByFile,
	"EmbeddingMarkersAreListed":           testEmbeddingMarkersAreListed,
	"FilesWithEvidenceOfAModel":           testFilesWithEvidenceOfAModel,
	"EvidenceFilesPagesAModelsFiles":      testEvidenceFilesPagesAModelsFiles,
	"CountDescribeLeftIsWhatAModelWaits":  testCountDescribeLeftIsWhatAModelWaits,
}

const (
	pixai  = "pixai-tagger-v0.9"
	joytag = "joytag-v1"
	siglip = "siglip2-so400m-16-384-v1"
)

func installed(id string, role c.ModelRole) c.InstalledModel {
	return c.InstalledModel{ID: id, Role: role, Manifest: json.RawMessage(`{"id":"` + id + `"}`)}
}

func modelOf(t *testing.T, l Store, id string) c.InstalledModel {
	t.Helper()
	m, err := l.Model(ctx, id)
	testkit.Must(t, err)
	return m
}

func testModelsKeepStateProgressAndLicence(t *testing.T, l Store) {
	l.SetClock(func() time.Time { return t0 })
	m := installed(pixai, c.RoleTaggerImage)
	m.Labels = []c.Label{{Name: "1girl", NS: "general"}, {Name: "hatsune_miku", NS: "character", Series: []string{"vocaloid"}}}
	testkit.Must(t, l.PutModel(ctx, m))
	testkit.Must(t, l.PutModel(ctx, installed("runtime-1.32", c.RoleRuntime)))

	got := modelOf(t, l, pixai)
	want := c.InstalledModel{
		ID: pixai, Role: c.RoleTaggerImage, Manifest: m.Manifest, InstalledAt: t0, State: c.ModelDownloading,
		Labels: []c.Label{{Name: "1girl", NS: "general", Series: []string{}}, {Name: "hatsune_miku", NS: "character", Series: []string{"vocaloid"}}},
	}
	if got.InstalledAt.Equal(t0) {
		got.InstalledAt = t0
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("as written:\n got %+v\nwant %+v", got, want)
	}

	testkit.Must(t, l.SetDownload(ctx, pixai, 512, 1024))
	testkit.Must(t, l.AcceptLicence(ctx, pixai, "abc", t0.Add(time.Minute)))
	testkit.Must(t, l.SetModelState(ctx, pixai, c.ModelFailedCheck, "cos:0.91"))
	got = modelOf(t, l, pixai)
	if got.BytesDone != 512 || got.BytesTotal != 1024 || got.LicenceSHA256 != "abc" ||
		!got.LicenceAccepted.Equal(t0.Add(time.Minute)) || got.State != c.ModelFailedCheck || got.StateDetail != "cos:0.91" {
		t.Errorf("after the download, the licence and the check: %+v", got)
	}

	testkit.Must(t, l.QueueModel(ctx, pixai, 1234))
	if got = modelOf(t, l, pixai); got.State != c.ModelQueued || got.StateDetail != "" || got.QueuedAt != 1234 {
		t.Errorf("queued: %+v", got)
	}
	got.QueuedAt = 5678
	testkit.Must(t, l.PutModel(ctx, got))
	if again := modelOf(t, l, pixai); again.QueuedAt != 5678 {
		t.Errorf("written again: queued at %d, want 5678", again.QueuedAt)
	}

	all, err := l.Models(ctx)
	testkit.Must(t, err)
	if len(all) != 2 || all[0].ID != pixai || all[1].ID != "runtime-1.32" {
		t.Errorf("models %+v", all)
	}
	checkUnknownModel(t, l)
}

func checkUnknownModel(t *testing.T, l Store) {
	t.Helper()
	for what, err := range map[string]error{
		"read":    func() error { _, err := l.Model(ctx, "nope"); return err }(),
		"state":   l.SetModelState(ctx, "nope", c.ModelReady, ""),
		"bytes":   l.SetDownload(ctx, "nope", 1, 2),
		"licence": l.AcceptLicence(ctx, "nope", "x", t0),
		"delete":  l.DeleteModel(ctx, "nope"),
		"role":    l.SetActive(ctx, c.RoleTaggerImage, "nope"),
	} {
		if !errors.Is(err, c.ErrNoRow) {
			t.Errorf("%s of an unknown model: %v", what, err)
		}
	}
}

func roles(t *testing.T, l Store) []c.RoleSlot {
	t.Helper()
	out, err := l.Roles(ctx)
	testkit.Must(t, err)
	return out
}

func testRolesSwitchAndDropTheJobsLeft(t *testing.T, l Store) {
	files := settledFiles(t, l, 2)
	for _, id := range []string{pixai, "pixai-tagger-v1.0", siglip} {
		testkit.Must(t, l.PutModel(ctx, installed(id, c.RoleTaggerImage)))
	}
	testkit.Must(t, l.SetActive(ctx, c.RoleTaggerImage, pixai))
	testkit.Must(t, l.SetActive(ctx, c.RoleEmbedderImage, siglip))
	testkit.Must(t, l.Ensure(ctx, []c.Job{
		{File: files[0], Kind: c.JobDescribe, Producer: c.ProducerTagger, Model: pixai},
		{File: files[1], Kind: c.JobDescribe, Producer: c.ProducerTagger, Model: pixai},
		{File: files[0], Kind: c.JobDescribe, Producer: c.ProducerEmbedder, Model: siglip},
	}, false))
	running, err := l.Take(ctx, []c.JobKind{c.JobDescribe}, 1)
	testkit.Must(t, err)

	testkit.Must(t, l.SetPending(ctx, c.RoleTaggerImage, "pixai-tagger-v1.0"))
	if n := len(jobs(t, l)); n != 3 {
		t.Errorf("a switch under way keeps the jobs: %d", n)
	}
	if err := l.PromotePending(ctx, c.RoleEmbedderImage); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("promote with none pending: %v", err)
	}
	testkit.Must(t, l.PromotePending(ctx, c.RoleTaggerImage))
	want := []c.RoleSlot{
		{Role: c.RoleEmbedderImage, Active: siglip},
		{Role: c.RoleTaggerImage, Active: "pixai-tagger-v1.0"},
	}
	if got := roles(t, l); !reflect.DeepEqual(got, want) {
		t.Errorf("roles %+v", got)
	}
	left := jobs(t, l)
	if len(running) != 1 || running[0].Model != pixai || len(left) != 2 {
		t.Fatalf("taken %+v, left %+v", running, left)
	}
	for _, j := range left {
		if j.Model == pixai && j.ID != running[0].ID {
			t.Errorf("a pending job of the model that left: %+v", j)
		}
	}
	testkit.Must(t, l.SetActive(ctx, c.RoleTaggerImage, ""))
	if got := roles(t, l); got[1].Active != "" {
		t.Errorf("an emptied role: %+v", got)
	}
}

func testDeleteModelTakesItsEvidenceAndJobs(t *testing.T, l Store) {
	files := settledFiles(t, l, 2)
	testkit.Must(t, l.PutModel(ctx, installed(pixai, c.RoleTaggerImage)))
	testkit.Must(t, l.SetActive(ctx, c.RoleTaggerImage, pixai))
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{
		labelRow(files[0], pixai), labelRow(files[1], joytag), rawRow(files[1], c.ProducerSidecar),
	}))
	testkit.Must(t, l.Ensure(ctx, []c.Job{{File: files[1], Kind: c.JobDescribe, Producer: c.ProducerTagger, Model: pixai}}, false))
	mergeAll(t, l)

	testkit.Must(t, l.DeleteModel(ctx, pixai))
	if _, err := l.Model(ctx, pixai); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("the row is still there: %v", err)
	}
	ev, err := l.EvidenceFor(ctx, files[0])
	testkit.Must(t, err)
	if len(ev) != 0 {
		t.Errorf("the model's evidence stays: %+v", ev)
	}
	if ev, err := l.EvidenceFor(ctx, files[1]); err != nil || len(ev) != 2 {
		t.Errorf("another model's and a sidecar's evidence go: %+v %v", ev, err)
	}
	testkit.Same(t, "the files that lost evidence are due", mergeDueFiles(t, l), files[:1])
	if n := len(jobs(t, l)); n != 0 {
		t.Errorf("the model's jobs stay: %d", n)
	}
	if got := roles(t, l); len(got) != 1 || got[0].Active != "" {
		t.Errorf("the role still names it: %+v", got)
	}
}

// labelRow is a tagger's compact answer for a file.
func labelRow(file c.FileID, model string) c.Evidence {
	payload, _ := json.Marshal(c.LabelScores{Labels: []int32{0, 7}, Scores: []uint16{912, 431}})
	return c.Evidence{File: file, Producer: c.ProducerTagger, Model: model, Kind: c.EvidenceLabelScores, Payload: payload}
}

func testEmbeddingMarkersAreNotMergeDue(t *testing.T, l Store) {
	files := settledFiles(t, l, 2)
	mergeAll(t, l)
	marker := c.Evidence{File: files[0], Producer: c.ProducerEmbedder, Model: siglip, Kind: c.EvidenceEmbedding, Payload: []byte(`{}`)}
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{marker}))
	read := c.Evidence{File: files[0], Producer: c.ProducerFaceRecogniser, Model: "sface", Kind: c.EvidenceFaces, Payload: []byte(`{"faces":0}`)}
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{read}))
	if isDue(t, l, files[0]) {
		t.Errorf("a marker marked its file for the merge")
	}
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{labelRow(files[1], pixai)}))
	testkit.Same(t, "a tagger's evidence marks its file", mergeDueFiles(t, l), files[1:])

	ev, err := l.EvidenceFor(ctx, files[1])
	testkit.Must(t, err)
	var got c.LabelScores
	if len(ev) != 1 || json.Unmarshal(ev[0].Payload, &got) != nil ||
		!reflect.DeepEqual(got, c.LabelScores{Labels: []int32{0, 7}, Scores: []uint16{912, 431}}) {
		t.Errorf("the compact payload read back: %+v", ev)
	}
}

func testDeleteEvidenceMarksTheFile(t *testing.T, l Store) {
	files := settledFiles(t, l, 1)
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{labelRow(files[0], joytag), labelRow(files[0], pixai), rawRow(files[0], c.ProducerSidecar)}))
	mergeAll(t, l)
	testkit.Must(t, l.DeleteEvidence(ctx, files[0], c.ProducerTagger, joytag))
	ev, err := l.EvidenceFor(ctx, files[0])
	testkit.Must(t, err)
	if len(ev) != 2 || ev[0].Model == joytag || ev[1].Model == joytag {
		t.Errorf("after deleting joytag's evidence: %+v", ev)
	}
	testkit.Same(t, "the file is due", mergeDueFiles(t, l), files)
	if err := l.DeleteEvidence(ctx, 999, c.ProducerTagger, joytag); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("an unknown file: %v", err)
	}
}

func testDeleteEvidenceOfManyFiles(t *testing.T, l Store) {
	files := settledFiles(t, l, 3)
	for _, f := range files {
		testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{labelRow(f, joytag), labelRow(f, pixai)}))
	}
	mergeAll(t, l)
	testkit.Must(t, l.DeleteEvidenceOf(ctx, []c.FileID{files[0], files[2], 999}, c.ProducerTagger, joytag))
	for i, f := range files {
		ev, err := l.EvidenceFor(ctx, f)
		testkit.Must(t, err)
		var models []string
		for _, e := range ev {
			models = append(models, e.Model)
		}
		want := []string{joytag, pixai}
		if i != 1 {
			want = []string{pixai}
		}
		slices.Sort(models)
		slices.Sort(want)
		if !slices.Equal(models, want) {
			t.Errorf("file %d after the delete: %v, want %v", i, models, want)
		}
	}
	testkit.Same(t, "the files are due", mergeDueFiles(t, l), []c.FileID{files[0], files[2]})
	testkit.Must(t, l.DeleteEvidenceOf(ctx, nil, c.ProducerTagger, joytag))
}

// settledFiles makes n files in the library folder /lib, each read with an
// MD5 of its own and claimed: no longer new.
func settledFiles(t *testing.T, l Store, n int) []c.FileID {
	t.Helper()
	markLibrary(t, l, "/lib")
	out := make([]c.FileID, n)
	for i := range n {
		name := string(rune('a' + i))
		out[i] = scanOne(t, l, "/lib", name+".png", int64(i+1), "md5-"+name)
		claim(t, l, out[i])
	}
	return out
}

func describe(file c.FileID, producer, model string, rank int) c.Job {
	return c.Job{File: file, Kind: c.JobDescribe, Producer: producer, Model: model, Rank: rank}
}

func testDescribeJobsWaitForTheClaim(t *testing.T, l Store) {
	markLibrary(t, l, "/lib")
	fresh := scanOne(t, l, "/lib", "new.png", 5, "") // no MD5 yet: new until claimed
	scan := c.DescribeScan{Producer: c.ProducerTagger, Model: pixai, Kinds: []c.MediaKind{c.KindImage}, Exts: []string{"png"}, Limit: 10}
	testkit.Must(t, l.Ensure(ctx, []c.Job{describe(fresh, c.ProducerTagger, pixai, 0), {File: fresh, Kind: c.JobThumbnail}}, false))
	if js := jobs(t, l); len(js) != 1 || js[0].Kind != c.JobThumbnail {
		t.Errorf("a new file got a describe job before its claim: %+v", js)
	}
	testkit.Same(t, "not due before its claim", dueFor(t, l, scan), nil)

	testkit.Must(t, l.SetProbe(ctx, fresh, c.ProbeInfo{Width: 4, Height: 3, MD5: "m-new"}))
	claim(t, l, fresh)
	testkit.Same(t, "due once claimed", dueFor(t, l, scan), []c.FileID{fresh})
	testkit.Must(t, l.Ensure(ctx, []c.Job{describe(fresh, c.ProducerTagger, pixai, 0)}, false))
	if js := jobs(t, l); len(js) != 2 {
		t.Errorf("the describe job once claimed: %+v", js)
	}

	// A file with an identity choice open waits for the owner.
	old := scanOne(t, l, "/lib", "old.png", 7, "twin")
	claim(t, l, old)
	gone(t, l, old)
	moved := scanOne(t, l, "/lib/b", "old.png", 7, "twin")
	claim(t, l, moved)
	testkit.Must(t, l.AddIdentityChoice(ctx, moved, []c.FileID{old}))
	testkit.Same(t, "a choice open", dueFor(t, l, scan), []c.FileID{fresh})
}

func dueFor(t *testing.T, l Store, s c.DescribeScan) []c.FileID {
	t.Helper()
	ids, err := l.DescribeDue(ctx, s)
	testkit.Must(t, err)
	return ids
}

func testDescribeDueIsTheLazyBacklog(t *testing.T, l Store) {
	files := settledFiles(t, l, 4)
	testkit.Must(t, l.UpsertScan(ctx, p("/lib"), []c.ScanEntry{{Name: "e.txt", Kind: c.KindText, Size: 9, CreatedAt: t0, ModifiedAt: t0}}))
	outside := scanOne(t, l, "/elsewhere", "x.png", 3, "md5-x")
	claim(t, l, outside)
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{labelRow(files[1], pixai), labelRow(files[2], joytag)}))

	scan := c.DescribeScan{Producer: c.ProducerTagger, Model: pixai, Kinds: []c.MediaKind{c.KindImage}, Exts: []string{"png"}, Limit: 2}
	testkit.Same(t, "the first page", dueFor(t, l, scan), []c.FileID{files[0], files[2]})
	scan.After = files[2]
	testkit.Same(t, "after the cursor", dueFor(t, l, scan), files[3:])
	scan.After = files[3]
	testkit.Same(t, "the end", dueFor(t, l, scan), nil)

	testkit.Must(t, l.Ensure(ctx, []c.Job{describe(files[0], c.ProducerTagger, pixai, 0), describe(files[2], c.ProducerTagger, pixai, 0)}, false))
	_, err := l.Take(ctx, []c.JobKind{c.JobDescribe}, 1)
	testkit.Must(t, err)
	counts, err := l.CountModelJobs(ctx, c.ProducerTagger, pixai)
	testkit.Must(t, err)
	if counts != (c.JobCounts{Pending: 1, Running: 1}) {
		t.Errorf("the model's jobs: %+v", counts)
	}
	if counts, _ := l.CountModelJobs(ctx, c.ProducerTagger, joytag); counts != (c.JobCounts{}) {
		t.Errorf("another model's jobs: %+v", counts)
	}
}

// A file the worker does not decode is never due: a camera raw or a PSD
// would be read as its small preview or not at all.
func testDescribeDueOnlyWhatTheWorkerDecodes(t *testing.T, l Store) {
	markLibrary(t, l, "/lib")
	var files []c.FileID
	for i, name := range []string{"a.jpg", "b.NEF", "c.psd", "d.JPG"} {
		files = append(files, scanOne(t, l, "/lib", name, int64(i+1), "md5-"+name))
		claim(t, l, files[i])
	}
	scan := c.DescribeScan{Producer: c.ProducerTagger, Model: pixai, Kinds: []c.MediaKind{c.KindImage}, Exts: []string{"jpg", "png"}, Limit: 10}
	testkit.Same(t, "the decoded ones", dueFor(t, l, scan), []c.FileID{files[0], files[3]})
	scan.Exts = nil
	testkit.Same(t, "no extensions", dueFor(t, l, scan), nil)
}

// A scan with no producer is the walk over the whole library: every
// settled file is in it, whatever evidence it has. The walk once named a
// model with a NUL in it, which bun cannot put in SQL ("unrecognized
// token: "!"").
func testDescribeDueWithNoProducerWalksAll(t *testing.T, l Store) {
	files := settledFiles(t, l, 3)
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{labelRow(files[1], pixai)}))
	scan := c.DescribeScan{Kinds: []c.MediaKind{c.KindImage}, Exts: []string{"png"}, Limit: 2}
	testkit.Same(t, "the first chunk", dueFor(t, l, scan), files[:2])
	scan.After = files[1]
	testkit.Same(t, "the rest", dueFor(t, l, scan), files[2:])
}

// The text embedder reads descriptions: only a file with a captioner's
// evidence is due for it (ADR 0059 §4).
func testDescribeDueNeedsADescription(t *testing.T, l Store) {
	files := settledFiles(t, l, 3)
	caption := c.Evidence{
		File: files[1], View: c.ViewRef{Kind: c.ViewImage}, Producer: c.ProducerCaptioner,
		Model: "cap-v1", Kind: c.EvidenceCaption, Payload: []byte(`{"text":"A fox."}`),
	}
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{caption, labelRow(files[2], pixai)}))
	scan := c.DescribeScan{
		Producer: c.ProducerEmbedder, Model: "text-v1", Kinds: []c.MediaKind{c.KindImage},
		Exts: []string{"png"}, Limit: 10, Needs: c.ProducerCaptioner,
	}
	testkit.Same(t, "the described file", dueFor(t, l, scan), []c.FileID{files[1]})
	marker := c.Evidence{
		File: files[1], View: c.ViewRef{Kind: c.ViewText}, Producer: c.ProducerEmbedder,
		Model: "text-v1", Kind: c.EvidenceEmbedding, Payload: []byte(`{}`),
	}
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{marker}))
	testkit.Same(t, "once embedded", dueFor(t, l, scan), nil)
	scan.Needs = ""
	testkit.Same(t, "without a need", dueFor(t, l, scan), []c.FileID{files[0], files[2]})
}

// The owner's own description is one the text model reads, with no
// description of the model's; what else the owner wrote is not.
func testDescribeDueTakesTheOwnersWords(t *testing.T, l Store) {
	files := settledFiles(t, l, 3)
	other := c.OwnCaptionEvidence(files[2], c.OwnCaption{Text: "x", At: t0})
	other.Kind, other.Payload = c.EvidenceRawTags, []byte(`[]`)
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{c.OwnCaptionEvidence(files[1], c.OwnCaption{Text: "My fox.", At: t0}), other}))
	scan := c.DescribeScan{
		Producer: c.ProducerEmbedder, Model: "text-v1", Kinds: []c.MediaKind{c.KindImage},
		Exts: []string{"png"}, Limit: 10, Needs: c.ProducerCaptioner,
	}
	testkit.Same(t, "the file the owner described", dueFor(t, l, scan), []c.FileID{files[1]})
	n, err := l.CountDescribeLeft(ctx, c.DescribeLeft{Scan: scan})
	testkit.Must(t, err)
	testkit.Same(t, "counted", n, 1)
	scan.Needs = c.ProducerFaceDetector
	testkit.Same(t, "for another need", dueFor(t, l, scan), nil)
}

// The files Ensure makes no describe job of: new, or with an identity
// choice open.
func testUnsettledAreTheClaimsStillOpen(t *testing.T, l Store) {
	files := settledFiles(t, l, 2)
	fresh := scanOne(t, l, "/lib", "new.png", 9, "md5-new")
	testkit.Must(t, l.AddIdentityChoice(ctx, files[0], one(files[1])))
	got, err := l.Unsettled(ctx, []c.FileID{fresh, files[1], files[0], fresh, 9999})
	testkit.Must(t, err)
	testkit.Same(t, "the unsettled", got, []c.FileID{files[0], fresh})
	claim(t, l, fresh)
	got, err = l.Unsettled(ctx, one(fresh))
	testkit.Must(t, err)
	testkit.Same(t, "once claimed", got, []c.FileID{})
}

// Evidence made from a file's bytes is kept only while the file is what
// was read; the other files of the batch keep theirs.
func testEvidenceOnlyOfTheContentRead(t *testing.T, l Store) {
	files := settledFiles(t, l, 3)
	var read []c.FileVersion
	var rows []c.Evidence
	for _, f := range files {
		read, rows = append(read, c.VersionOf(fileOf(t, l, f))), append(rows, labelRow(f, pixai))
	}
	later := t0.Add(time.Hour)
	testkit.Must(t, l.UpsertScan(ctx, p("/lib"), []c.ScanEntry{entry("a.png", 77, t0), entry("b.png", 2, later)}))
	rows, read = append(rows, labelRow(9999, pixai)), append(read, c.FileVersion{File: 9999})
	changed, err := l.PutEvidenceIfSame(ctx, rows, read)
	testkit.Must(t, err)
	testkit.Same(t, "another size, another time, not stored", changed, []c.FileID{files[0], files[1], 9999})
	have, err := l.FilesWithEvidence(ctx, c.ProducerTagger, pixai, files)
	testkit.Must(t, err)
	testkit.Same(t, "written", have, files[2:])
	changed, err = l.PutEvidenceIfSame(ctx, nil, nil)
	testkit.Must(t, err)
	testkit.Same(t, "nothing asked", changed, nil)
}

// A file whose content changed, or whose evidence a new stand-in dropped,
// is listed until its vectors are deleted, and goes from the list with its
// row.
func testVectorsOfChangedContentAreStale(t *testing.T, l Store) {
	files := settledFiles(t, l, 3)
	stale := func(what string, want ...c.FileID) {
		t.Helper()
		got, err := l.StaleVectors(ctx, -1)
		testkit.Must(t, err)
		testkit.Same(t, what, got, want)
	}
	stale("at first")
	testkit.Must(t, l.UpsertScan(ctx, p("/lib"), []c.ScanEntry{entry("a.png", 1, t0), entry("b.png", 77, t0), entry("c.png", 78, t0)}))
	stale("two changed", files[1], files[2])
	testkit.Must(t, l.VectorsDropped(ctx, one(files[1])))
	stale("one dropped", files[2])
	testkit.Must(t, l.MarkMissing(ctx, one(files[2])))
	_, err := l.RemoveMissing(ctx, one(files[2]))
	testkit.Must(t, err)
	stale("its file gone")
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{labelRow(files[0], pixai)}))
	_, err = l.DropDescribedByExtension(ctx, []string{"png"})
	testkit.Must(t, err)
	stale("read again by a stand-in", files[0])
}

// The leftover resolver's backlog: the files with a new name waiting that
// it has not answered (ADR 0012 step 3).
func testDescribeDueWithNewNames(t *testing.T, l Store) {
	files := settledFiles(t, l, 3)
	name := c.ReviewItem{Kind: c.ReviewUnresolved, Type: c.TagGeneral, Key: "rim lighting", Score: 0.8}
	unsure := c.ReviewItem{Kind: c.ReviewUnsure, Type: c.TagGeneral, Key: ",1,", Score: 0.4}
	_, err := l.SaveMerges(ctx, []c.MergeOutput{
		{File: files[0], Result: c.MergeResult{Review: []c.ReviewItem{name}}},
		{File: files[1], Result: c.MergeResult{Review: []c.ReviewItem{unsure}}},
		{File: files[2], Result: c.MergeResult{Review: []c.ReviewItem{name}}},
	})
	testkit.Must(t, err)
	scan := c.DescribeScan{
		Producer: c.ProducerResolver, Model: "cap-v1", Kinds: []c.MediaKind{c.KindImage},
		Exts: []string{"png"}, Limit: 10, NewNames: true,
	}
	testkit.Same(t, "the files with a new name", dueFor(t, l, scan), []c.FileID{files[0], files[2]})
	answered := c.Evidence{
		File: files[0], Producer: c.ProducerResolver, Model: "cap-v1", Kind: c.EvidenceResolved,
		Payload: []byte(`{"k":["rim lighting"],"t":[0]}`),
	}
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{answered}))
	testkit.Same(t, "once answered", dueFor(t, l, scan), []c.FileID{files[2]})
}

// JobsFor lists a kind's jobs on the files, whatever their state.
func testJobsForAFile(t *testing.T, l Store) {
	files := settledFiles(t, l, 3)
	testkit.Must(t, l.Ensure(ctx, []c.Job{
		describe(files[0], c.ProducerCaptioner, "cap-v1", 0),
		describe(files[1], c.ProducerCaptioner, "cap-v1", 0),
		describe(files[1], c.ProducerTagger, pixai, 1),
		{File: files[1], Kind: c.JobThumbnail},
		describe(files[2], c.ProducerCaptioner, "cap-v1", 0),
	}, false))
	for _, j := range jobs(t, l) {
		if j.File == files[1] && j.Producer == c.ProducerCaptioner {
			testkit.Must(t, l.Fail(ctx, j.ID, c.ErrCut))
		}
	}
	got, err := l.JobsFor(ctx, c.JobDescribe, []c.FileID{files[1], files[2]})
	testkit.Must(t, err)
	if len(got) != 3 || got[0].ID > got[1].ID {
		t.Fatalf("the describe jobs of two files: %+v", got)
	}
	failed := 0
	for _, j := range got {
		if j.File == files[0] || j.Kind != c.JobDescribe {
			t.Errorf("a job not asked for: %+v", j)
		}
		if j.State == c.JobFailed && j.LastError == c.ErrCut {
			failed++
		}
	}
	if failed != 1 {
		t.Errorf("the failed one with its reason: %+v", got)
	}
	if none, err := l.JobsFor(ctx, c.JobDescribe, nil); err != nil || len(none) != 0 {
		t.Errorf("no files: %v, %v", none, err)
	}
}

// More files than one IN list holds, each given twice, in no order: every
// job once, by ID. Thumbnail jobs, as describe jobs wait for each file's
// claim.
func testJobsForManyFiles(t *testing.T, l Store) {
	markLibrary(t, l, "/lib")
	entries := make([]c.ScanEntry, 1200)
	for i := range entries {
		entries[i] = entry(fmt.Sprintf("f%04d.png", i), int64(i+1), t0)
	}
	testkit.Must(t, l.UpsertScan(ctx, p("/lib"), entries))
	files := query(t, l, c.Query{WholeLibrary: true, Order: oldestFirst})
	var want []c.Job
	for _, f := range slices.Backward(files) { // the newest file's job first
		want = append(want, c.Job{File: f, Kind: c.JobThumbnail})
	}
	testkit.Must(t, l.Ensure(ctx, want, false))
	asked := append(slices.Clone(files[:1000]), files[:1000]...)
	slices.Reverse(asked[:700])
	got, err := l.JobsFor(ctx, c.JobThumbnail, asked)
	testkit.Must(t, err)
	if !slices.IsSortedFunc(got, func(a, b c.Job) int { return int(a.ID - b.ID) }) {
		t.Error("the jobs are not in the order of ID")
	}
	in := conv.Set(files[:1000])
	n := 0
	for _, j := range want {
		if in[j.File] {
			n++
		}
	}
	seen := map[c.JobID]bool{}
	for _, j := range got {
		if seen[j.ID] || !in[j.File] {
			t.Fatalf("a job twice or not asked for: %+v", j)
		}
		seen[j.ID] = true
	}
	if len(got) != n {
		t.Errorf("%d jobs, want %d", len(got), n)
	}
}

// One file's jobs come together, the embedding first, then the taggers in
// role order; across files, the newest first (ADR 0047 §17).
func testBacklogOrderKeepsAFilesJobsTogether(t *testing.T, l Store) {
	l.SetClock(func() time.Time { return t0 })
	markLibrary(t, l, "/lib")
	older := scanOne(t, l, "/lib", "older.png", 1, "m-older")
	testkit.Must(t, l.UpsertScan(ctx, p("/lib"), []c.ScanEntry{entry("newer.png", 2, t0.Add(time.Hour))}))
	newer := scanOne(t, l, "/lib", "newer.png", 2, "m-newer")
	claim(t, l, older)
	claim(t, l, newer)
	testkit.Must(t, l.Ensure(ctx, []c.Job{
		describe(older, c.ProducerTagger, joytag, 2),
		describe(older, c.ProducerTagger, pixai, 1),
		describe(newer, c.ProducerTagger, pixai, 1),
		describe(older, c.ProducerEmbedder, siglip, 0),
		describe(newer, c.ProducerEmbedder, siglip, 0),
	}, false))
	taken, err := l.Take(ctx, []c.JobKind{c.JobDescribe}, 10)
	testkit.Must(t, err)
	type fileModel struct {
		file  c.FileID
		model string
	}
	got := make([]fileModel, len(taken))
	for i, j := range taken {
		got[i] = fileModel{j.File, j.Model}
	}
	want := []fileModel{{newer, siglip}, {newer, pixai}, {older, siglip}, {older, pixai}, {older, joytag}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the order:\n got %v\nwant %v", got, want)
	}
	if taken[0].Rank != 0 || taken[1].Rank != 1 {
		t.Errorf("the rank is kept: %+v", taken[:2])
	}
}

func testEvidenceAfterStreamsByFile(t *testing.T, l Store) {
	files := settledFiles(t, l, 3)
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{
		labelRow(files[2], pixai), labelRow(files[0], pixai), labelRow(files[0], joytag), rawRow(files[1], c.ProducerSidecar),
	}))
	page := func(after c.FileID) []c.FileID {
		ev, err := l.EvidenceAfter(ctx, c.ProducerTagger, after, 1)
		testkit.Must(t, err)
		out := []c.FileID{}
		for _, e := range ev {
			out = append(out, e.File)
		}
		return out
	}
	testkit.Same(t, "the first file's rows", page(0), []c.FileID{files[0], files[0]})
	testkit.Same(t, "the next file with any", page(files[0]), files[2:])
	testkit.Same(t, "the end", page(files[2]), nil)
}

func testEmbeddingMarkersAreListed(t *testing.T, l Store) {
	files := settledFiles(t, l, 3)
	marker := func(file c.FileID, model string, index int) c.Evidence {
		return c.Evidence{
			File: file, View: c.ViewRef{Kind: c.ViewImage, Index: index}, Producer: c.ProducerEmbedder,
			Model: model, Kind: c.EvidenceEmbedding, Payload: []byte(`{}`),
		}
	}
	// A face model's markers are listed too (ADR 0065 §5); a recogniser's
	// row that says a picture is read is none.
	face := marker(files[1], "sface", 1)
	face.Producer, face.View.Kind = c.ProducerFaceRecogniser, c.ViewFace
	read := marker(files[1], "sface", 0)
	read.Producer, read.Kind = c.ProducerFaceRecogniser, c.EvidenceFaces
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{
		marker(files[2], siglip, 0), marker(files[0], siglip, 0), marker(files[0], siglip, 1),
		marker(files[1], "base-v1", 0), labelRow(files[1], pixai), face, read,
	}))
	models, err := l.MarkerModels(ctx)
	testkit.Must(t, err)
	if !reflect.DeepEqual(models, []string{"base-v1", "sface", siglip}) {
		t.Errorf("the models with markers: %v", models)
	}
	if n, err := l.CountMarkers(ctx, "sface"); err != nil || n != 1 {
		t.Errorf("the recogniser's markers: %d, %v, want its one vector's", n, err)
	}

	n, err := l.CountMarkers(ctx, siglip)
	testkit.Must(t, err)
	if n != 3 {
		t.Errorf("siglip's markers: %d, want 3 (one per view)", n)
	}
	page, err := l.MarkedFiles(ctx, siglip, 0, 1)
	testkit.Must(t, err)
	testkit.Same(t, "the first page", page, files[:1])
	page, err = l.MarkedFiles(ctx, siglip, files[0], 10)
	testkit.Must(t, err)
	testkit.Same(t, "after the first", page, files[2:])
	none, err := l.MarkedFiles(ctx, pixai, 0, 10)
	testkit.Must(t, err)
	testkit.Same(t, "a tagger has no markers", none, []c.FileID{})
}

// The files of a set that hold a model's evidence: the photo tagger's
// rows found on files whose condition turned to no (ADR 0047 §3).
func testFilesWithEvidenceOfAModel(t *testing.T, l Store) {
	files := settledFiles(t, l, 4)
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{
		labelRow(files[2], joytag), labelRow(files[0], joytag), labelRow(files[1], pixai),
		{
			File: files[0], View: c.ViewRef{Kind: c.ViewImage, Index: 1}, Producer: c.ProducerTagger, Model: joytag,
			Kind: c.EvidenceLabelScores, Payload: []byte(`{"labels":[1],"scores":[500]}`),
		},
	}))
	got, err := l.FilesWithEvidence(ctx, c.ProducerTagger, joytag, []c.FileID{files[3], files[2], files[1], files[0], 9999})
	testkit.Must(t, err)
	testkit.Same(t, "joytag's files, each once, by ID", got, []c.FileID{files[0], files[2]})
	got, err = l.FilesWithEvidence(ctx, c.ProducerEmbedder, joytag, files)
	testkit.Must(t, err)
	testkit.Same(t, "another producer", got, []c.FileID{})
	got, err = l.FilesWithEvidence(ctx, c.ProducerTagger, joytag, nil)
	testkit.Must(t, err)
	testkit.Same(t, "no files asked", got, []c.FileID{})
}

func testEvidenceFilesPagesAModelsFiles(t *testing.T, l Store) {
	files := settledFiles(t, l, 4)
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{
		labelRow(files[3], joytag), labelRow(files[0], joytag), labelRow(files[2], joytag), labelRow(files[1], pixai),
		{
			File: files[0], View: c.ViewRef{Kind: c.ViewImage, Index: 1}, Producer: c.ProducerTagger, Model: joytag,
			Kind: c.EvidenceLabelScores, Payload: []byte(`{"labels":[1],"scores":[500]}`),
		},
	}))
	page := func(producer, model string, limit int) []c.FileID {
		t.Helper()
		got, err := l.EvidenceFiles(ctx, producer, model, limit)
		testkit.Must(t, err)
		return got
	}
	testkit.Same(t, "the first two, each once, by ID", page(c.ProducerTagger, joytag, 2), []c.FileID{files[0], files[2]})
	testkit.Same(t, "all of them", page(c.ProducerTagger, joytag, 10), []c.FileID{files[0], files[2], files[3]})
	testkit.Same(t, "another producer", page(c.ProducerEmbedder, joytag, 10), nil)
	testkit.Same(t, "no room", page(c.ProducerTagger, joytag, 0), nil)
	testkit.Must(t, l.DeleteEvidenceOf(ctx, files[:3], c.ProducerTagger, joytag))
	testkit.Same(t, "after a page is deleted", page(c.ProducerTagger, joytag, 2), files[3:])
}

// What a conditional model has still to read is counted as its filler
// would find it: the files its condition matches and the examples, less
// those it has read and those that failed for good.
func testCountDescribeLeftIsWhatAModelWaits(t *testing.T, l Store) {
	const det, rec = "det-v1", "rec-v1"
	files := settledFiles(t, l, 6)
	cos := scanOne(t, l, "/lib/cos/deep", "z.png", 9, "md5-z")
	claim(t, l, cos)
	photo, err := l.PutTag(ctx, 0, c.Tag{Type: c.TagMedium, Name: "Photo"})
	testkit.Must(t, err)
	mira := person(t, l, "Mira Hoshi")
	testkit.Must(t, l.PutConditionScores(ctx, photo, siglip, map[c.FileID]float32{
		files[0]: 0.9, files[1]: 0.9, files[2]: 0.1, files[4]: 0.9, files[5]: 0.1,
	}))
	testkit.Must(t, l.SetState(ctx, 0, files[5:], mira, c.TagConfirmed))
	left := c.DescribeLeft{
		Scan: c.DescribeScan{Producer: c.ProducerFaceDetector, Model: det, Kinds: []c.MediaKind{c.KindImage}, Exts: []string{"png"}},
		Role: c.RoleDetectorFace, Cond: &c.RoleCondition{TagType: c.TagMedium, TagName: "photo", Min: 0.5, Model: siglip},
	}
	count := func(what string, q c.DescribeLeft, want int) {
		t.Helper()
		got, err := l.CountDescribeLeft(ctx, q)
		testkit.Must(t, err)
		if got != want {
			t.Errorf("%s: %d left, want %d", what, got, want)
		}
	}
	count("the photos by their score", left, 3)
	left.Examples = []c.TagID{mira}
	count("and the example that is no photo", left, 4)
	testkit.Must(t, l.SetState(ctx, 0, files[:1], photo, c.TagRejected))
	testkit.Must(t, l.SetState(ctx, 0, files[2:3], photo, c.TagConfirmed))
	count("the owner's answer comes before the score", left, 4) // 1, 2, 4, 5

	looked := c.Evidence{File: files[1], Producer: c.ProducerFaceDetector, Model: det, Kind: c.EvidenceEmbedding, Payload: []byte(`{"faces":1}`)}
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{looked}))
	count("less the one looked at", left, 3) // 2, 4, 5
	testkit.Must(t, l.Ensure(ctx, []c.Job{describe(files[4], c.ProducerFaceDetector, det, 0), describe(files[2], c.ProducerFaceDetector, "other", 0)}, false))
	for _, j := range jobs(t, l) {
		testkit.Must(t, l.Fail(ctx, j.ID, "decode_failed"))
	}
	count("less the one that failed for good", left, 2) // 2, 5

	dir, err := l.DirByPath(ctx, p("/lib/cos"))
	testkit.Must(t, err)
	testkit.Must(t, l.SetRoleRule(ctx, 0, dir.ID, c.RoleDetectorFace, c.RoleAlways))
	count("a folder's rule always, from above", left, 3) // 2, 5, cos
	lib, err := l.DirByPath(ctx, p("/lib"))
	testkit.Must(t, err)
	testkit.Must(t, l.SetRoleRule(ctx, 0, lib.ID, c.RoleDetectorFace, c.RoleNever))
	testkit.Must(t, l.SetRoleRule(ctx, 0, lib.ID, c.RoleTaggerImagePhoto, c.RoleAlways)) // another role's
	testkit.Must(t, l.PutConditionScores(ctx, photo, siglip, map[c.FileID]float32{files[3]: 0.9}))
	count("the nearest rule wins, the answers and the examples stand", left, 3)

	every := c.DescribeLeft{Scan: left.Scan}
	count("with no condition, every file not read and not failed", every, 5)
	every.Scan.Exts = nil
	count("no extensions", every, 0)
	read := c.DescribeLeft{Scan: c.DescribeScan{
		Producer: c.ProducerFaceRecogniser, Model: rec, Kinds: []c.MediaKind{c.KindImage}, Exts: []string{"png"}, Needs: c.ProducerFaceDetector,
	}, NeedsModel: det}
	count("the pictures looked at and not read", read, 1)
	read.NeedsModel = "other"
	count("looked at by another detector", read, 0)
	read.NeedsModel = ""
	count("looked at by any", read, 1)
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{{File: files[1], Producer: c.ProducerFaceRecogniser, Model: rec, Kind: c.EvidenceFaces, Payload: []byte(`{"faces":1}`)}}))
	count("once read", read, 0)
}
