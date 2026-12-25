package app

import (
	"context"
	"errors"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/conv"
	"reflib/internal/models"
	"reflib/internal/models/serve"
	"reflib/internal/worker"

	c "reflib/internal/contracts"
)

// One batch of describe jobs: the files read, a conditional role's files
// checked again, the views made, the model asked once for all of them,
// and each file's answer written or its error recorded on its job alone.
//
// A job's life: Take has it running; from there it always comes back, on
// one of four ways. It is finished: the answer written, or nothing to do.
// It fails for good, or is retried at a cost of an attempt: its file's own
// error, or a store that failed. It is postponed, counting none: its folder
// or its server is away. Or it is released as it was: a hold, the app's
// end, or a picture whose content changed between prepare and the write,
// whose answers are of what it was.

// batchFile is one job's file with its views.
type batchFile struct {
	job   c.Job
	read  c.FileVersion // the file's row before its views were made
	views []c.View
	got   c.Extracted // what made the views, released after the batch
	// found is what the detector found in the picture, for a recogniser:
	// its views are the faces that count (ADR 0065 §3).
	found c.FileFaces
}

// batch runs one model's jobs. Its error is a write that failed; every
// other failure is recorded on the jobs.
func (d *Describe) batch(ctx context.Context, b modelBatch) error {
	if b.kind != c.JobDescribe {
		return d.taskBatch(ctx, b)
	}
	if b.role.Tagger == nil && b.role.Embedder == nil && b.role.Captioner == nil && !ofFaces(b.role) {
		d.retryAll(ctx, b.jobs, c.JobErrNoRole)
		return nil
	}
	files, err := d.prepare(ctx, b)
	defer func() {
		for _, f := range files {
			f.got.Done()
		}
	}()
	if err != nil {
		d.retryAll(ctx, b.jobs, retryReason(err))
		return err
	}
	if files, err = d.faceViews(ctx, b.role, files); err != nil {
		d.retryAll(ctx, jobsOf(files), retryReason(err))
		return err
	}
	if len(files) == 0 {
		return nil
	}
	var inputs []c.Input
	for _, f := range files {
		for _, v := range f.views {
			inputs = append(inputs, c.Input{File: f.job.File, View: v})
		}
	}
	if len(inputs) == 0 { // a recogniser's pictures without a face that counts
		return d.record(ctx, b.role, files, nil)
	}
	d.busy.Add(1)
	line := d.batchStarts(b.role, len(files))
	d.serverStarts(b.role)
	ids := conv.Map(files, func(f batchFile) c.FileID { return f.job.File })
	asking, task := d.handed(ctx, b.role, c.JobDescribe, ids, func(i int) c.FileID { return inputs[i].File })
	start := time.Now()
	answers, err := d.ask(asking, b.role, inputs, files)
	line.Doing("", "", 0)
	d.busy.Add(-1)
	if err != nil {
		d.batchLost(ctx, task.Lane, ids, err)
		d.batchFailed(ctx, b.role, files, err)
		return nil
	}
	if b.role.Captioner != nil { // the pace a check is estimated by before one was seen
		d.pace.note(c.JobDescribe, time.Since(start), len(inputs))
	}
	d.setWait(b.role.Info().ID, "")
	return d.record(ctx, b.role, files, answers)
}

// jobsOf are the files' jobs.
func jobsOf(files []batchFile) []c.Job {
	return conv.Map(files, func(f batchFile) c.Job { return f.job })
}

// versionsOf are the files as they were before their views were made.
func versionsOf(files []batchFile) []c.FileVersion {
	return conv.Map(files, func(f batchFile) c.FileVersion { return f.read })
}

// unchanged are the done jobs but those of the changed files, which are
// put back as they were: their pictures are read again as they are now.
func (d *Describe) unchanged(ctx context.Context, done []c.Job, changed []c.FileID) []c.Job {
	if len(changed) == 0 {
		return done
	}
	was := conv.Set(changed)
	var kept, back []c.Job
	for _, j := range done {
		if was[j.File] {
			back = append(back, j)
		} else {
			kept = append(kept, j)
		}
	}
	d.release(ctx, []modelBatch{{jobs: back}})
	return kept
}

// taskBatch runs a batch of the description model's tasks, or of jobs
// no running role has.
func (d *Describe) taskBatch(ctx context.Context, b modelBatch) error {
	if b.role.Captioner != nil {
		d.taskStarts(b)
	}
	switch {
	case b.kind == c.JobResolve && b.role.Resolver != nil:
		return d.resolveBatch(ctx, b)
	case b.kind == c.JobMatch && b.role.Matcher != nil:
		return d.matchBatch(ctx, b)
	}
	d.retryAll(ctx, b.jobs, c.JobErrNoRole)
	return nil
}

// answer is one input's answer, whichever kind of model gave it.
type answer struct {
	file    c.FileID
	ref     c.ViewRef
	tags    []c.RawTag
	vector  []float32
	caption c.Caption
	found   c.FileFaces // a detector's
	err     error
}

// ask hands the inputs to the role's model; files are the batch's, which
// a recogniser's faces are read from.
func (d *Describe) ask(ctx context.Context, role models.Role, in []c.Input, files []batchFile) ([]answer, error) {
	if ofFaces(role) {
		return askFaces(ctx, role, in, files)
	}
	if role.Captioner != nil {
		res, err := role.Captioner.Describe(ctx, in)
		return answersOf(res, err, func(r c.CaptionResult) answer {
			return answer{file: r.File, ref: r.Ref, caption: r.Caption, err: r.Err}
		})
	}
	if role.Tagger != nil {
		res, err := role.Tagger.Tag(ctx, in)
		return answersOf(res, err, func(r c.TagResult) answer { return answer{file: r.File, ref: r.Ref, tags: r.Tags, err: r.Err} })
	}
	res, err := role.Embedder.Embed(ctx, in)
	return answersOf(res, err, func(r c.EmbedResult) answer { return answer{file: r.File, ref: r.Ref, vector: r.Vector, err: r.Err} })
}

// answersOf is a model's results as answers, with the call's error.
func answersOf[R any](res []R, err error, f func(R) answer) ([]answer, error) {
	return conv.Map(res, f), err
}

// prepare reads the jobs' files and makes their views. A file gone, or
// one a conditional role no longer runs on, needs nothing more: its job is
// done, and a file that stopped matching loses the model's evidence; one
// without a description any more loses the text model's vector. The
// vectors of content that changed go once the rows are read: a change after
// that is seen by the write (PutEvidenceIfSame).
func (d *Describe) prepare(ctx context.Context, b modelBatch) ([]batchFile, error) {
	ids := conv.Map(b.jobs, func(j c.Job) c.FileID { return j.File })
	rows, err := d.lib.Files(ctx, ids)
	if err != nil {
		return nil, err
	}
	if err := d.dropStaleFor(ctx, b.role); err != nil {
		return nil, err
	}
	byID := keyed(rows, func(f c.File) c.FileID { return f.ID })
	keep, err := d.keepMatching(ctx, b.role, ids)
	if err != nil {
		return nil, err
	}
	texts, err := d.descriptionTexts(ctx, b.role, ids)
	if err != nil {
		return nil, err
	}
	var out []batchFile
	var untold []c.Job
	for _, j := range b.jobs {
		f, ok := byID[j.File]
		if !ok || f.Missing || !f.DeletedAt.IsZero() || !keep[j.File] {
			d.finish(ctx, j)
			continue
		}
		if texts != nil && texts[j.File] == "" {
			untold = append(untold, j)
			continue
		}
		got, err := d.viewsOf(ctx, f, texts)
		if err != nil {
			d.failed(ctx, j, err)
			continue
		}
		out = append(out, batchFile{job: j, read: c.VersionOf(f), views: got.Views, got: got})
	}
	d.forgetTexts(ctx, b.role, untold)
	return out, nil
}

// dropStaleFor drops the stale vectors before a batch of the role. When
// they cannot go, only the models that write vectors wait: a new one would
// go with the old. The others' batch goes on, and the error is logged.
func (d *Describe) dropStaleFor(ctx context.Context, role models.Role) error {
	err := d.dropStaleVectors(ctx)
	if err == nil || role.Embedder != nil || ofFaces(role) || ctx.Err() != nil {
		return err
	}
	describeLog.Error("the vectors of changed pictures", "model", role.Info().ID, "err", err)
	return nil
}

// keepMatching keeps the files the role runs on now, and gives them; a file of a
// conditional role that no longer matches loses the model's evidence.
func (d *Describe) keepMatching(ctx context.Context, role models.Role, ids []c.FileID) (map[c.FileID]bool, error) {
	if role.When == nil {
		return conv.Set(ids), nil
	}
	keep := map[c.FileID]bool{}
	cond := conditionModel(d.running())
	answers, err := d.matches(ctx, role, cond, ids)
	if err != nil {
		return nil, err
	}
	info := role.Info()
	for _, f := range ids {
		switch answers[f] {
		case c.MatchYes:
			keep[f] = true
		case c.MatchNo:
			if err := d.lib.DeleteEvidence(ctx, f, info.Producer, info.ID); err != nil && !errors.Is(err, c.ErrNoRow) {
				return nil, err
			}
		}
	}
	return keep, nil
}

// viewsOf are a file's views: its description's text for the text model
// (texts not nil), else the views from the extractor of its kind; Done
// releases them once the model has read them.
func (d *Describe) viewsOf(ctx context.Context, f c.File, texts map[c.FileID]string) (c.Extracted, error) {
	if texts != nil {
		return c.Extracted{Views: []c.View{{Ref: c.ViewRef{Kind: c.ViewText}, Text: texts[f.ID]}}}, nil
	}
	path, err := d.lib.Path(ctx, f.ID)
	if err != nil {
		return c.Extracted{}, err
	}
	return d.extract.Extract(ctx, path, f)
}

// batchFailed records an error of the whole batch: a cancelled context,
// or a hold that came while it ran (the card freed under it, so the worker
// lost its runtime, or the model server stopped), puts the jobs back as
// they were, costing no attempt; a model server that does not answer has
// them wait for it, costing none either (board 85); anything else (no
// runtime, the model disabled, the card out of memory) is tried again
// later.
func (d *Describe) batchFailed(ctx context.Context, role models.Role, files []batchFile, err error) {
	jobs := jobsOf(files)
	if ctx.Err() != nil || !d.mayRun() {
		d.setWait(jobs[0].Model, "")
		d.release(ctx, []modelBatch{{jobs: jobs}})
		return
	}
	describeLog.Error("a batch failed", "model", jobs[0].Model, "err", err)
	if role.Server != nil && !workerFault(err) {
		d.serverDown(ctx, jobs, serverReason(err))
		return
	}
	d.retryAll(ctx, jobs, retryReason(err))
}

// outcome is the context a job's outcome is written with: ctx's actor
// for the file log, never cancelled, so the app's end or a hold midway
// never leaves a job running that has its outcome (the backlog's way).
func outcome(ctx context.Context) context.Context { return context.WithoutCancel(ctx) }

// retryAll has the jobs tried again later; once ctx ended (the app's end,
// a hold) they are put back as they were, costing no attempt.
func (d *Describe) retryAll(ctx context.Context, jobs []c.Job, reason string) {
	if ctx.Err() != nil {
		d.release(ctx, []modelBatch{{jobs: jobs}})
		return
	}
	for _, j := range jobs {
		if err := d.lib.Retry(outcome(ctx), j.ID, time.Now().Add(backlogRetry), reason); err != nil {
			describeLog.Error("a job failed", "job", j.ID, "err", err)
		}
	}
}

// failed records one file's error on its job: a file whose library folder
// cannot be reached waits for it, counting no attempt; a file that cannot
// be read or decoded fails for good; anything else is tried again later.
// A file whose error came with the app's end or a hold is put back as it
// was, costing no attempt; one whose batch ended before the server came to
// it has the batch's error (left).
func (d *Describe) failed(ctx context.Context, j c.Job, err error) {
	if ctx.Err() != nil {
		d.release(ctx, []modelBatch{{jobs: []c.Job{j}}})
		return
	}
	if ended, ok := errors.AsType[*serve.BatchEnded](err); ok {
		d.left(ctx, j, ended.Err)
		return
	}
	var werr *c.WorkerError
	var rerr error
	w := outcome(ctx)
	switch {
	case d.away(ctx, j.File):
		rerr = d.lib.Postpone(w, j.ID, time.Now().Add(backlogRetry), c.JobErrAway)
	case errors.As(err, &werr) && permanent(err):
		d.Jobs.Line(string(j.Kind), j.Model).Failed(1)
		d.unpick(j.File)
		if j.Producer == c.ProducerCaptioner && j.Kind == c.JobDescribe {
			d.asksDescribed([]c.FileID{j.File}, true)
		}
		rerr = d.lib.Fail(w, j.ID, werr.Code)
	default:
		rerr = d.lib.Retry(w, j.ID, time.Now().Add(backlogRetry), retryReason(err))
	}
	if rerr != nil {
		describeLog.Error("a job failed", "job", j.ID, "err", rerr)
	}
}

// left is a job whose batch ended before its input was answered, the
// others' answers written: as batchFailed has the whole of one.
func (d *Describe) left(ctx context.Context, j c.Job, err error) {
	switch jobs := []c.Job{j}; {
	case !d.mayRun():
		d.release(ctx, []modelBatch{{jobs: jobs}})
	case workerFault(err):
		d.retryAll(ctx, jobs, retryReason(err))
	default:
		d.serverDown(ctx, jobs, serverReason(err))
	}
}

// away says whether the file's library folder cannot be reached: an
// unplugged drive, which the worker answers as a file not found.
func (d *Describe) away(ctx context.Context, id c.FileID) bool {
	path, err := d.lib.Path(ctx, id)
	return err == nil && awayIn(ctx, d.lib, d.files, path) != ""
}

// permanent says whether no retry can help a file's job: the file itself
// is bad, or the worker refused the request made for it (bad_request),
// which would be made the same way again. The job fails under the
// worker's code, so the two stay apart.
func permanent(err error) bool {
	var w *c.WorkerError
	return fileFault(err) || (errors.As(err, &w) && w.Code == c.ErrBadRequest)
}

// finish ends a job that needs nothing more.
func (d *Describe) finish(ctx context.Context, j c.Job) {
	if j.Producer == c.ProducerCaptioner {
		d.unpick(j.File)
	}
	if err := d.lib.Complete(outcome(ctx), j.ID); err != nil {
		describeLog.Error("a job failed", "job", j.ID, "err", err)
	}
}

// imageExtractor is the extractor of images: the file itself is its one
// view (ADR 0015), or its stand-in for a format the worker does not decode
// (ADR 0056).
type imageExtractor struct {
	files    c.Files             // the path handed to the worker is noted there (ADR 0050)
	standIns *thumbwork.StandIns // nil hands the worker every file itself
}

func (x imageExtractor) Kinds() []c.MediaKind { return []c.MediaKind{c.KindImage} }

func (x imageExtractor) Extract(ctx context.Context, path string, f c.File) (c.Extracted, error) {
	if x.standIns.Reads(path) {
		in, done, err := x.standIns.Take(ctx, f.ID, path)
		if err != nil {
			return c.Extracted{}, err
		}
		return c.Extracted{Views: []c.View{{Ref: c.ViewRef{Kind: c.ViewImage}, ImagePath: in.Path}}, Release: done}, nil
	}
	x.files.HandOver(ctx, path)
	return c.Extracted{Views: []c.View{{Ref: c.ViewRef{Kind: c.ViewImage}, ImagePath: path}}}, nil
}

// workerFault says a batch failed in the worker, not on the model server:
// the image a captioner is sent is the worker's thumbnail.
func workerFault(err error) bool {
	var w *c.WorkerError
	return errors.Is(err, worker.ErrStopped) || errors.Is(err, worker.ErrHung) || errors.As(err, &w)
}

// serverReason is the code of a model server's failure (board 85).
func serverReason(err error) string {
	switch {
	case errors.Is(err, errNoProgram):
		return api.ReasonNoProgram
	case errors.Is(err, errServerMemory):
		return api.ReasonGPUMemory
	case errors.Is(err, serve.ErrServerCrashed):
		return api.ReasonEndedTwice
	}
	return api.ReasonServerDown
}

// serverDown has the jobs wait for their model's server, counting no
// attempt: only one image's own failure counts against it (board 85). The
// model's other jobs wait as long (stillDown).
func (d *Describe) serverDown(ctx context.Context, jobs []c.Job, reason string) {
	until := time.Now().Add(serverRetry)
	d.setWait(jobs[0].Model, reason)
	d.mu.Lock()
	d.downUntil[jobs[0].Model] = until
	d.mu.Unlock()
	d.waitUntil(ctx, jobs, until, reason)
}

// stillDown has the jobs of a batch wait when their server failed another
// just now, asking it nothing: a server that answers wrongly at once would
// else be asked for one batch after another without a pause.
func (d *Describe) stillDown(ctx context.Context, b modelBatch) bool {
	if b.role.Server == nil {
		return false
	}
	model := b.role.Info().ID
	d.mu.Lock()
	until, reason := d.downUntil[model], d.waits[model]
	d.mu.Unlock()
	if reason == "" || !time.Now().Before(until) {
		return false
	}
	d.waitUntil(ctx, b.jobs, until, reason)
	return true
}

// waitUntil puts the jobs off until then for the reason, counting no
// attempt.
func (d *Describe) waitUntil(ctx context.Context, jobs []c.Job, until time.Time, reason string) {
	for _, j := range jobs {
		if err := d.lib.Postpone(outcome(ctx), j.ID, until, reason); err != nil {
			describeLog.Error("a job failed", "job", j.ID, "err", err)
		}
	}
}

// serverStarts says the model's line waits while its server, the app's,
// loads the model: up to two minutes (board 85).
func (d *Describe) serverStarts(role models.Role) {
	if role.Server != nil && role.Server.BaseURL() == "" {
		d.setWait(role.Info().ID, api.ReasonServerStarts)
	}
}

// setWait sets why a model's jobs wait for its server; "" for none.
func (d *Describe) setWait(model, reason string) {
	d.mu.Lock()
	changed := d.waits[model] != reason
	if reason == "" {
		delete(d.waits, model)
	} else {
		d.waits[model] = reason
	}
	d.mu.Unlock()
	if changed {
		d.Jobs.Changed()
	}
}

// waitOf is why a model's jobs wait for its server, "" when they do not.
func (d *Describe) waitOf(model string) string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.waits[model]
}

// ServerAgain forgets why the models waited for their servers and looks
// for work at once: "Start again" (board 85).
func (d *Describe) ServerAgain() {
	d.mu.Lock()
	clear(d.waits)
	clear(d.downUntil)
	d.mu.Unlock()
	d.Jobs.Changed()
	d.Kick()
}

// extractor is the describe jobs' extractor when it is the images' own,
// to give it the stand-ins; a test's fake is left as it is.
func (d *Describe) extractor() (imageExtractor, bool) {
	if d == nil {
		return imageExtractor{}, false
	}
	x, ok := d.extract.(imageExtractor)
	return x, ok
}
