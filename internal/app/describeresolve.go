package app

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"reflib/internal/conv"
	"reflib/internal/merge"
	"reflib/internal/models"

	c "reflib/internal/contracts"
)

// The leftover resolver in the describe lane (ADR 0012 step 3, 0045 §10):
// a library image with a new name the description model has not been
// asked about gets a resolve job, from a cursor as the models' backlog
// does, and again when the merge leaves it a new name not asked about. The
// job gives the model the file's new names, each with the known tags it
// may be, and its description; the answer is the resolver's evidence, a
// tag or none for each name, which the merge counts while the name is
// still new. It runs with the description model, on its server, held and
// paused with it, and waits for the server with the same codes.

// resolverCursor is the key of the resolver's cursor beside the models'.
const resolverCursor = "resolver:"

// taskBatches are the jobs of the description model's tasks, by kind,
// captionBatch at most each, on the role of the description model in use
// when they are its; the others are left to the orphans.
func taskBatches(jobs []c.Job, taken []bool, running []models.Role) []modelBatch {
	role, ok := captionerOf(running)
	if !ok {
		return nil
	}
	var out []modelBatch
	for _, kind := range []c.JobKind{c.JobResolve, c.JobMatch} {
		var b []c.Job
		for i, j := range jobs {
			if !taken[i] && j.Kind == kind && j.Model == role.Info().ID {
				taken[i] = true
				b = append(b, j)
			}
		}
		for start := 0; start < len(b); start += captionBatch {
			out = append(out, modelBatch{role: role, kind: kind, jobs: b[start:min(start+captionBatch, len(b))]})
		}
	}
	return out
}

// captionerOf is the running description model's role.
func captionerOf(running []models.Role) (models.Role, bool) {
	for _, role := range running {
		if role.Captioner != nil && !role.Pending {
			return role, true
		}
	}
	return models.Role{}, false
}

// fillLeftovers tops up the resolver's jobs from its cursor: the files with
// a new name and no answer of the description model in use.
func (d *Describe) fillLeftovers(ctx context.Context, running []models.Role) error {
	role, ok := captionerOf(running)
	if !ok || role.Resolver == nil {
		return nil
	}
	key := resolverCursor + role.Info().ID
	if d.isCaught(key) {
		return nil
	}
	counts, err := d.lib.CountJobs(ctx, c.JobResolve)
	if err != nil || counts.Pending >= describeKeep {
		return err
	}
	after, err := d.cursor(ctx, key)
	if err != nil {
		return err
	}
	files, err := d.lib.DescribeDue(ctx, c.DescribeScan{
		Producer: c.ProducerResolver, Model: role.Info().ID, Kinds: []c.MediaKind{c.KindImage}, Exts: d.exts,
		After: after, Limit: describeRead, NewNames: true,
	})
	if err != nil {
		return err
	}
	next := c.FileID(0)
	if len(files) == describeRead {
		next = files[len(files)-1]
	} else {
		d.setCaught(key)
	}
	if err := d.ensureTask(ctx, role, c.JobResolve, files, c.PriorityBacklog, ""); err != nil {
		return err
	}
	return d.setCursor(ctx, key, next)
}

// LeftoversChanged gives files the merge left a new name not asked about
// a resolve job, at the new files' priority.
func (d *Describe) LeftoversChanged(ctx context.Context, files []c.FileID) {
	role, ok := captionerOf(d.running())
	if !ok || role.Resolver == nil || len(files) == 0 {
		return
	}
	if err := d.ensureTask(ctx, role, c.JobResolve, files, c.PriorityNew, ""); err != nil {
		log.Printf("describe: the leftovers of %d files: %v", len(files), err)
	}
}

// ensureTask makes the jobs of a task of the description model's on the
// files, after its own jobs on each.
func (d *Describe) ensureTask(ctx context.Context, role models.Role, kind c.JobKind, files []c.FileID, p c.Priority, arg string) error {
	if len(files) == 0 {
		return nil
	}
	producer := map[c.JobKind]string{c.JobResolve: c.ProducerResolver, c.JobMatch: c.ProducerMatcher}[kind]
	jobs := conv.Map(files, func(f c.FileID) c.Job {
		return c.Job{File: f, Kind: kind, Producer: producer, Model: role.Info().ID, Arg: arg, Priority: p, Rank: role.Rank + 1}
	})
	if err := d.lib.Ensure(ctx, jobs, true); err != nil {
		return err
	}
	d.jobLoop.Kick()
	return nil
}

// resolveBatch asks the resolver about the jobs' files' new names: a file
// with none to ask about is done at once; the others go to the model in
// one call, and each answer is written with the names answered before.
func (d *Describe) resolveBatch(ctx context.Context, b modelBatch) error {
	in, asked, direct, err := d.leftovers(ctx, b)
	if err != nil {
		d.retryAll(ctx, b.jobs, retryReason(err))
		return err
	}
	// When the batch fails, its jobs are put back or wait for the server,
	// and only the files with nothing to ask are written.
	res := d.askResolver(ctx, b.role, in, asked)
	return d.writeResolved(ctx, b.role.Info().ID, asked, append(res, direct...))
}

// askResolver asks the model about the inputs; nothing when the batch
// failed, its jobs then put back or waiting for the server.
func (d *Describe) askResolver(ctx context.Context, role models.Role, in []c.ResolveInput, asked map[c.FileID]askedFile) []c.ResolveResult {
	if len(in) == 0 {
		return nil
	}
	d.busy.Add(1)
	ids := conv.Map(in, func(r c.ResolveInput) c.FileID { return r.File })
	asking, task := d.handed(ctx, role, c.JobResolve, ids, func(i int) c.FileID { return in[i].File })
	start := time.Now()
	res, err := role.Resolver.Resolve(asking, in)
	d.busy.Add(-1)
	if err != nil {
		d.batchLost(ctx, task.Lane, ids, err)
		files := conv.Map(in, func(r c.ResolveInput) batchFile { return batchFile{job: asked[r.File].job} })
		d.batchFailed(ctx, role, files, err)
		return nil
	}
	gaveResults(d.Work, task.Lane, res, func(r c.ResolveResult) (c.FileID, workOut, error) { return r.File, resolveOut(r), r.Err })
	d.pace.note(c.JobResolve, time.Since(start), len(in))
	d.setWait(role.Info().ID, "")
	return res
}

// askedFile is a resolve job's file: the job, and the names answered
// before, with those that have no candidates answered none.
type askedFile struct {
	job  c.Job
	have c.Resolved
}

// leftovers are the inputs of the jobs' files with new names to ask
// about, and the results of those with only names without candidates; a
// job with no new name to answer is done here.
func (d *Describe) leftovers(ctx context.Context, b modelBatch) ([]c.ResolveInput, map[c.FileID]askedFile, []c.ResolveResult, error) {
	files := conv.Map(b.jobs, func(j c.Job) c.FileID { return j.File })
	v, err := readVocabulary(ctx, d.lib)
	if err != nil {
		return nil, nil, nil, err
	}
	ev, err := d.lib.EvidenceOf(ctx, c.ProducerResolver, files)
	if err != nil {
		return nil, nil, nil, err
	}
	caps, err := d.lib.EvidenceOf(ctx, c.ProducerCaptioner, files)
	if err != nil {
		return nil, nil, nil, err
	}
	alike, model := v.Alike(), b.role.Info().ID
	var in []c.ResolveInput
	var direct []c.ResolveResult
	asked := map[c.FileID]askedFile{}
	for _, j := range b.jobs {
		have := resolvedOf(ev[j.File], model)
		ask, none, err := d.leftoversOf(ctx, alike, j.File, have)
		switch {
		case err != nil:
			return nil, nil, nil, err
		case len(ask) == 0 && len(none) == 0:
			d.finish(ctx, j)
			d.taskLine(c.JobResolve, model).Add(1)
			continue
		case len(ask) == 0:
			direct = append(direct, c.ResolveResult{File: j.File})
		default:
			in = append(in, c.ResolveInput{File: j.File, Leftovers: ask, Captions: captionsOf(caps[j.File])})
		}
		for _, key := range none {
			have.Keys, have.Tags = append(have.Keys, key), append(have.Tags, 0)
		}
		asked[j.File] = askedFile{job: j, have: have}
	}
	return in, asked, direct, nil
}

// leftoversOf are a file's new names the model has not answered: those
// to ask about, and the keys of those without candidates.
func (d *Describe) leftoversOf(ctx context.Context, alike *merge.Alike, file c.FileID, have c.Resolved) ([]c.Leftover, []string, error) {
	items, err := d.lib.ReviewOf(ctx, file)
	if err != nil {
		return nil, nil, err
	}
	answered := make(map[string]bool, len(have.Keys))
	for _, key := range have.Keys {
		answered[key] = true
	}
	ask, none := alike.Leftovers(items, answered)
	return ask, none, nil
}

// resolvedOf is a file's resolver evidence of the model, empty for none.
func resolvedOf(rows []c.Evidence, model string) c.Resolved {
	var out c.Resolved
	for _, e := range rows {
		if e.Model == model && e.Kind == c.EvidenceResolved && json.Unmarshal(e.Payload, &out) == nil && len(out.Keys) == len(out.Tags) {
			return out
		}
	}
	return c.Resolved{}
}

// captionsOf are a file's descriptions, the context of its names.
func captionsOf(rows []c.Evidence) []c.Caption {
	var out []c.Caption
	for _, e := range rows {
		if e.Kind != c.EvidenceCaption {
			continue
		}
		if cp, ok := c.ReadCaption(e.Payload); ok && cp.Text != "" {
			out = append(out, cp)
		}
	}
	return out
}

// writeResolved writes each file's answers with those it had, in one
// call, and ends the jobs; a file's own error is its job's.
func (d *Describe) writeResolved(ctx context.Context, model string, asked map[c.FileID]askedFile, res []c.ResolveResult) error {
	var rows []c.Evidence
	var done []c.Job
	at := time.Now()
	for _, r := range res {
		a := asked[r.File]
		if r.Err != nil {
			d.failed(ctx, a.job, r.Err)
			continue
		}
		next := a.have
		for _, ans := range r.Answers {
			next.Keys, next.Tags = append(next.Keys, ans.Key), append(next.Tags, ans.Tag)
		}
		rows = append(rows, c.Evidence{
			File: r.File, Producer: c.ProducerResolver, Model: model, Kind: c.EvidenceResolved, Payload: mustJSON(next), CreatedAt: at,
		})
		done = append(done, a.job)
	}
	if err := d.lib.PutEvidence(ctx, rows); err != nil {
		d.retryAll(ctx, done, retryReason(err))
		return err
	}
	for _, j := range done {
		d.finish(ctx, j)
	}
	d.taskLine(c.JobResolve, model).Add(len(done))
	return nil
}
