package app

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/models"
	"reflib/internal/models/modeltest"
	"reflib/internal/models/serve"
	"reflib/internal/search"

	c "reflib/internal/contracts"
)

// The descriptions (ADR 0008, 0059; boards 83, 85): the description model
// in the describe job, on a fake model server, with the fake captioner.
// No llama-server and no model runs.

const (
	captionerID = "test-captioner-v1"
	textID      = "test-text-embedder-v1"
)

func captionerInfo() c.ModelInfo {
	return c.ModelInfo{
		ID: captionerID, Name: "Test captioner", Producer: c.ProducerCaptioner, FileKinds: []c.MediaKind{c.KindImage},
		Inputs: []c.ViewKind{c.ViewImage}, Trust: 0.6, PromptVersion: 3, Licence: c.Licence{SPDX: "Apache-2.0"},
	}
}

func textEmbedderInfo() c.ModelInfo {
	return c.ModelInfo{
		ID: textID, Name: "Test text embedder", Producer: c.ProducerEmbedder, FileKinds: []c.MediaKind{c.KindImage},
		Inputs: []c.ViewKind{c.ViewText}, Dim: 8, Trust: 1, Licence: c.Licence{SPDX: "Apache-2.0"},
	}
}

// served says a model of the rig runs on a server: a captioner, or an
// embedder of text only.
func served(info c.ModelInfo) bool {
	return info.Producer == c.ProducerCaptioner || (info.Producer == c.ProducerEmbedder && !info.Reads(c.ViewImage))
}

// serve is the rig's runner of a model on its fake server.
func (r *modelRig) serve(m models.ServerModel) (models.Served, error) {
	info := r.infos[m.Entry.ID]
	if info.Producer == c.ProducerCaptioner {
		r.captioner = modeltest.NewFakeCaptioner(info)
		r.resolver, r.matcher = modeltest.NewFakeResolver(info), modeltest.NewFakeMatcher(info)
		return models.Served{
			Captioner: servedCaptioner{r.captioner, r.server}, Server: r.server,
			Resolver: servedResolver{r.resolver, r.server}, Matcher: servedMatcher{r.matcher, r.server},
		}, nil
	}
	return models.Served{Embedder: modeltest.NewFakeEmbedder(info), Server: r.server}, nil
}

// servedCaptioner is the fake captioner on the fake server: the batch
// fails as the server does.
type servedCaptioner struct {
	*modeltest.FakeCaptioner
	srv *fakeModelServer
}

func (s servedCaptioner) Describe(ctx context.Context, in []c.Input) ([]c.CaptionResult, error) {
	if err := s.srv.Start(ctx); err != nil {
		return nil, err
	}
	return s.FakeCaptioner.Describe(ctx, in)
}

// servedResolver and servedMatcher are the fake tasks on the fake server.
type servedResolver struct {
	*modeltest.FakeResolver
	srv *fakeModelServer
}

func (s servedResolver) Resolve(ctx context.Context, in []c.ResolveInput) ([]c.ResolveResult, error) {
	if err := s.srv.Start(ctx); err != nil {
		return nil, err
	}
	return s.FakeResolver.Resolve(ctx, in)
}

type servedMatcher struct {
	*modeltest.FakeMatcher
	srv *fakeModelServer
}

func (s servedMatcher) Match(ctx context.Context, in []c.MatchInput) ([]c.MatchResult, error) {
	if err := s.srv.Start(ctx); err != nil {
		return nil, err
	}
	return s.FakeMatcher.Match(ctx, in)
}

// fakeModelServer starts unless told to fail.
type fakeModelServer struct {
	mu      sync.Mutex
	err     error
	running bool
	starts  int // how often it was asked to start, once a batch
	stops   int
}

func (f *fakeModelServer) Start(context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.starts++
	if f.err != nil {
		return f.err
	}
	f.running = true
	return nil
}

func (f *fakeModelServer) Stop(context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.running = false
	f.stops++
	return nil
}

func (f *fakeModelServer) startCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.starts
}

func (f *fakeModelServer) Health(context.Context) error { return nil }

func (f *fakeModelServer) APIKey() string { return "" }

func (f *fakeModelServer) BaseURL() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.running {
		return ""
	}
	return "http://127.0.0.1:1/v1"
}

func (f *fakeModelServer) fail(err error) {
	f.mu.Lock()
	f.err = err
	f.mu.Unlock()
}

// captionOf is a file's caption evidence of the captioner.
func (r *modelRig) captionOf(t *testing.T, file c.FileID) (c.Caption, bool) {
	t.Helper()
	rows := r.evidenceOf(t, file, captionerID)
	if len(rows) != 1 || rows[0].Kind != c.EvidenceCaption || rows[0].Producer != c.ProducerCaptioner {
		return c.Caption{}, false
	}
	var cp c.Caption
	must(t, json.Unmarshal(rows[0].Payload, &cp))
	return cp, true
}

func TestTheDescriptionsAreWrittenAsCaptionEvidence(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 6)
	var told []c.FileID
	r.describe.Described = func(files []c.FileID) { told = append(told, files...) }
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	r.drain(t)
	for _, f := range r.files {
		cp, ok := r.captionOf(t, f)
		if !ok || cp.Text == "" || cp.Prompt != 3 || cp.Fields["subject"] == "" {
			t.Errorf("file %d: %+v, %v", f, cp, ok)
		}
	}
	slices.Sort(told)
	if !slices.Equal(told, r.files) {
		t.Errorf("told of %v, want every file", told)
	}
	for _, b := range r.captioner.Batches() {
		if len(b) > captionBatch {
			t.Errorf("a batch of %d descriptions", len(b))
		}
	}
}

// The search index's caption column holds the description and its fields
// (ADR 0045, 0059): plain words find a picture by its description.
func TestTheSearchIndexReadsTheDescriptions(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 2)
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	r.drain(t)
	docs, err := search.Documents(tctx, r.lib, r.files)
	must(t, err)
	cp, _ := r.captionOf(t, r.files[0])
	doc := docs[r.files[0]].Doc(r.files[0])
	if !strings.Contains(doc.Caption, strings.ToLower(cp.Fields["subject"])) || !strings.Contains(doc.Caption, "picture") {
		t.Errorf("the caption column %q lacks the description %+v", doc.Caption, cp)
	}
}

// A server that does not answer stops the line, not the images (board
// 85): the jobs wait for it and count no attempt.
func TestAServerDownHoldsTheJobsWithoutAnAttempt(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 3)
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	r.server.fail(errors.New("connection refused"))
	running := r.describe.running()
	must(t, r.describe.fill(tctx, running))
	_, err := r.describe.turn(tctx, running)
	must(t, err)
	for _, j := range jobs(t, r.lib) {
		if j.State != c.JobPending || j.Attempts != 0 || j.LastError != api.ReasonServerDown {
			t.Errorf("job %+v: want pending, no attempt, server_down", j)
		}
	}
	lines := describeLines(t, r)
	if len(lines) != 1 || lines[0].State != api.JobWaiting || lines[0].Reason != api.ReasonServerDown {
		t.Errorf("the line %+v; want waiting for the server", lines)
	}
	r.server.fail(nil)
	r.describe.ServerAgain()
	if r.describe.waitOf(captionerID) != "" {
		t.Error("Start again kept the wait")
	}
}

// A server that fails at once is not asked for the next batch until its
// wait is over: the model's other jobs wait with those it failed.
func TestAServerDownIsAskedOnceForAllItsJobs(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 3*captionBatch)
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	r.server.fail(errors.New("the model server answers no input: 404"))
	must(t, r.oneTurn(t, func() {}))
	if n := r.server.startCount(); n != 1 {
		t.Errorf("the server was asked %d times, want once", n)
	}
	all := jobs(t, r.lib)
	for _, j := range all {
		if j.State != c.JobPending || j.Attempts != 0 || j.LastError != api.ReasonServerDown {
			t.Errorf("job %+v: want pending, no attempt, server_down", j)
		}
	}
	if len(all) != 3*captionBatch {
		t.Errorf("%d jobs wait, want all", len(all))
	}
}

func TestTheServersReasons(t *testing.T) {
	t.Parallel()
	cases := map[error]string{
		errNoProgram:                   api.ReasonNoProgram,
		errServerMemory:                api.ReasonGPUMemory,
		serve.ErrServerCrashed:         api.ReasonEndedTwice,
		errors.New("connection reset"): api.ReasonServerDown,
	}
	for err, want := range cases {
		if got := serverReason(err); got != want {
			t.Errorf("%v: %q, want %q", err, got, want)
		}
	}
}

// An answer cut at the token limit is that image's failure alone, tried
// again with its reason (board 85).
func TestACutAnswerFailsItsImageAlone(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 3)
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	path, err := r.lib.Path(tctx, r.files[1])
	must(t, err)
	r.captioner.Fail[path] = &c.WorkerError{Code: c.ErrCut, Message: "cut"}
	running := r.describe.running()
	must(t, r.describe.fill(tctx, running))
	_, err = r.describe.turn(tctx, running)
	must(t, err)
	for _, j := range jobs(t, r.lib) {
		if j.File == r.files[1] && (j.Attempts != 1 || j.LastError != c.ErrCut) {
			t.Errorf("the cut one: %+v", j)
		}
	}
	if _, ok := r.captionOf(t, r.files[0]); !ok {
		t.Error("the others were not described")
	}
}

// The text model reads the descriptions once written, and its vectors go
// to textvectors.db, never vectors.db (ADR 0027, 0059 §4); it is never the
// image embedder, nor has the classifier's rules.
func TestTheTextModelEmbedsTheDescriptionsApart(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 3)
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	r.install(t, textEmbedderInfo(), c.RoleEmbedderText)
	r.drain(t)
	has, err := r.texts.HasVectors(tctx, textID, r.files)
	must(t, err)
	in, err := r.vecs.HasVectors(tctx, textID, r.files)
	must(t, err)
	for _, f := range r.files {
		if !has[f] || in[f] || len(r.evidenceOf(t, f, textID)) != 1 {
			t.Errorf("file %d: in textvectors.db %v, in vectors.db %v", f, has[f], in[f])
		}
	}
	reg := r.roles.Registry()
	if _, ok := reg.Embedder(c.KindImage); ok {
		t.Error("the text model is the image embedder")
	}
	for _, m := range MergeModels(reg) {
		if strings.Contains(m.Model, textID) && m.Producer != c.ProducerEmbedder {
			t.Errorf("a classifier rule on the text model: %+v", m)
		}
	}
	if lines := describeLines(t, r); len(lines) != 2 {
		t.Errorf("%d lines; want the descriptions' and their vectors'", len(lines))
	}
}

// A text model made active after the descriptions were written reads them
// all from its backlog, even with the description model's own backlog off
// (board 97): the files described and without its vector.
func TestATextModelLaterEmbedsTheDescriptionsAlreadyWritten(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 3)
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	r.drain(t)
	r.describe.describeAll.Store(false)
	r.install(t, textEmbedderInfo(), c.RoleEmbedderText)
	r.drain(t)
	has, err := r.texts.HasVectors(tctx, textID, r.files)
	must(t, err)
	for _, f := range r.files {
		if !has[f] {
			t.Errorf("file %d: its description was not embedded", f)
		}
	}
}

// A description written again is read again by the text model.
func TestANewDescriptionIsEmbeddedAgain(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 2)
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	r.install(t, textEmbedderInfo(), c.RoleEmbedderText)
	r.drain(t)
	_, err := r.describe.Now(tctx, r.files[:1])
	must(t, err)
	r.drain(t)
	if n := len(jobs(t, r.lib)); n != 0 {
		t.Errorf("%d jobs left", n)
	}
	// the text model's job was made again and done: its marker is newer
	marks := r.evidenceOf(t, r.files[0], textID)
	caps := r.evidenceOf(t, r.files[0], captionerID)
	if len(marks) != 1 || len(caps) != 1 || marks[0].CreatedAt.Before(caps[0].CreatedAt) {
		t.Errorf("the vector is older than the description: %+v %+v", marks, caps)
	}
}

// A file without a description gives the text model nothing to read: it
// waits for its description, and without a store the text model is not run.
func TestTheTextModelWaitsForTheDescriptions(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 2)
	r.install(t, textEmbedderInfo(), c.RoleEmbedderText)
	r.drain(t)
	for _, f := range r.files {
		if len(r.evidenceOf(t, f, textID)) != 0 {
			t.Errorf("file %d embedded without a description", f)
		}
	}
	r.describe.UseTexts(nil)
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	r.drain(t)
	if n, _ := r.texts.CountVectors(tctx, textID); n != 0 {
		t.Errorf("%d vectors without a store", n)
	}
}

func TestDescribeNowPutsThePickedFirstAndCountsThem(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 4)
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	picked := r.files[1:3]
	n, err := r.describe.Now(tctx, picked)
	must(t, err)
	if n != 2 {
		t.Fatalf("queued %d", n)
	}
	for _, j := range jobs(t, r.lib) {
		if j.Priority != c.PrioritySelection {
			t.Errorf("a picked job at %d", j.Priority)
		}
	}
	lines, err := r.describe.Lines(tctx)
	must(t, err)
	// the picked pictures are one ask (board 97): the line counts the asks, Done of Total their pictures
	if now := lines[0].Now; now.Code != api.NowAsked || now.Count != 1 || now.Done != 0 || lines[0].Total != 2 {
		t.Errorf("the line says %+v of %d", now, lines[0].Total)
	}
	ended := false
	r.describe.WhenPicked(func() { ended = true })
	taken, err := r.describe.turn(tctx, r.describe.running())
	must(t, err)
	if taken != 2 || !ended {
		t.Errorf("took %d; the run past the holds ended: %v", taken, ended)
	}
	if _, ok := r.captionOf(t, r.files[0]); ok {
		t.Error("an unpicked file was described first")
	}
	// Describe again on a described file.
	if n, err := r.describe.Now(tctx, picked[:1]); err != nil || n != 1 || len(jobs(t, r.lib)) != 1 {
		t.Errorf("describe again: %d, %v, %+v", n, err, jobs(t, r.lib))
	}
}

func TestDescribeNowWithoutAModelIsRefused(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 1)
	if _, err := r.describe.Now(tctx, r.files); !errors.Is(err, errNoCaptioner) {
		t.Errorf("got %v", err)
	}
	if _, err := NewDescribeService(r.core).Now(conv64(r.files), false); err == nil {
		t.Error("the service did not refuse")
	}
}

func conv64(files []c.FileID) []int64 {
	out := make([]int64, len(files))
	for i, f := range files {
		out[i] = int64(f)
	}
	return out
}

func TestAFilesDescriptionAndItsState(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 2)
	f := r.files[0]
	d, err := r.core.description(tctx, f)
	must(t, err)
	if d.State != api.DescriptionNoModel || d.Text != "" {
		t.Errorf("without a model: %+v", d)
	}
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	must(t, r.describe.fill(tctx, r.describe.running()))
	if d, _ := r.core.description(tctx, f); d.State != api.DescriptionPending {
		t.Errorf("queued: %+v", d)
	}
	r.drain(t)
	d, err = r.core.description(tctx, f)
	must(t, err)
	if d.State != api.DescriptionDone || !d.Current || d.Text == "" || d.Prompt != 3 || d.Model != captionerID ||
		len(d.Fields) == 0 || d.Fields[0].Name != "subject" {
		t.Errorf("described: %+v", d)
	}
}

func TestAnEarlierModelsDescriptionIsShownUntilTheNewOne(t *testing.T) {
	t.Parallel()
	now := []c.Evidence{
		{Producer: c.ProducerCaptioner, Kind: c.EvidenceCaption, Model: "old", CreatedAt: tctxTime(2)},
		{Producer: c.ProducerCaptioner, Kind: c.EvidenceCaption, Model: "new", CreatedAt: tctxTime(1)},
		{Producer: c.ProducerTagger, Kind: c.EvidenceLabelScores, Model: "new", CreatedAt: tctxTime(3)},
	}
	if e, ok := currentCaption(now, "new"); !ok || e.Model != "new" {
		t.Errorf("the model in use's is not shown: %+v", e)
	}
	if e, ok := currentCaption(now[:1], "new"); !ok || e.Model != "old" {
		t.Errorf("the earlier one is not kept: %+v", e)
	}
	if d := descriptionOf(now[0], "new"); d.Current {
		t.Error("an earlier model's is current")
	}
}

// jobs are the library's jobs.
func jobs(t *testing.T, lib interface {
	Jobs(context.Context) ([]c.Job, error)
},
) []c.Job {
	t.Helper()
	all, err := lib.Jobs(tctx)
	must(t, err)
	return all
}

// tctxTime is a time a test's rows are made at, seconds after the epoch.
func tctxTime(sec int64) time.Time { return time.Unix(sec, 0) }

// describeLines are the describe lines alone, without the description
// model's tasks' lines.
func describeLines(t *testing.T, r *modelRig) []api.JobStatus {
	t.Helper()
	lines, err := r.describe.Lines(tctx)
	must(t, err)
	return slices.DeleteFunc(lines, func(l api.JobStatus) bool { return l.Kind != api.JobDescribe || l.Model == "" })
}

// A role no model holds keeps an idle line, "Not in use" (board 94).
func TestARoleWithoutAModelHasALineNotInUse(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 1)
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	lines, err := r.describe.Lines(tctx)
	must(t, err)
	var unused []string
	for _, l := range lines {
		if l.Reason == api.JobNotInUse {
			if l.Model != "" || l.State != api.JobIdle {
				t.Errorf("a role not in use: %+v", l)
			}
			unused = append(unused, l.Role)
		}
	}
	want := []string{
		string(c.RoleEmbedderImage), string(c.RoleTaggerImage), string(c.RoleTaggerImagePhoto), string(c.RoleEmbedderText),
		string(c.RoleDetectorFace), string(c.RoleRecogniserFace),
	}
	if !slices.Equal(unused, want) {
		t.Errorf("roles not in use: %v, want %v", unused, want)
	}
}

// Ctrl+A on the descriptions' tab (board 113, D6): Files hands back every
// picture the query finds, in the list's order, beyond the rows read.
func TestTheDescriptionsFilesAreEveryRowOfTheQuery(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 5)
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	r.drain(t)
	svc := NewDescriptionsService(r.core)
	q := api.DescriptionQuery{State: api.ShowDescribed, Sort: api.SortName}
	page, err := svc.List(tctx, q, 0, 2)
	must(t, err)
	files, err := svc.Files(tctx, q)
	must(t, err)
	if len(files) != page.Total || page.Total != len(r.files) {
		t.Fatalf("%d files of %d found; want every one of %d", len(files), page.Total, len(r.files))
	}
	for i, row := range page.Rows {
		if files[i] != row.File {
			t.Errorf("file %d is %d; the list has %d", i, files[i], row.File)
		}
	}
}

// Reading walks the list as it was when it opened (board 239): RowsOf hands
// back the rows of the files asked for, in that order, as List has them.
func TestTheDescriptionsRowsOfFilesKeepTheirOrder(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 4)
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	r.drain(t)
	svc := NewDescriptionsService(r.core)
	q := api.DescriptionQuery{State: api.ShowDescribed, Sort: api.SortName}
	page, err := svc.List(tctx, q, 0, 4)
	must(t, err)
	if len(page.Rows) != 4 {
		t.Fatalf("%d rows; want 4", len(page.Rows))
	}
	last, first := page.Rows[3], page.Rows[0]
	rows, err := svc.RowsOf(tctx, q, []int64{last.File, first.File})
	must(t, err)
	if want := []api.DescriptionRow{last, first}; !reflect.DeepEqual(rows, want) {
		t.Errorf("rows %+v\nwant %+v", rows, want)
	}
}
