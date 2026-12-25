package app

import (
	"context"
	"encoding/json"
	"maps"
	"math"
	"slices"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/models"

	c "reflib/internal/contracts"
)

// The matcher in the describe lane (ADR 0036 step 2): a match job's image
// and the described tags it is to be checked against (Checks: step 1's
// shortlist, or one tag's) go to the description model on its server; its
// yes and no answers are the matcher's evidence, one row per file with
// every tag it was checked against and that tag's description, so a
// changed description makes the check stale. Like the resolver it runs
// with the description model, held and paused with it, and waits for its
// server with the same codes. "Suggest tags" follows the checks.

// matchBatch checks the jobs' images: an image with nothing to check is
// done at once; the others go to the model in one call.
func (d *Describe) matchBatch(ctx context.Context, b modelBatch) error {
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
	if len(files) == 0 {
		return nil
	}
	checks, err := d.checksOf(ctx, files)
	if err != nil {
		d.retryAll(ctx, jobsOf(files), retryReason(err))
		return err
	}
	asked, inputs := d.matchInputs(ctx, files, checks)
	defer d.suggestProgress(ctx)
	if len(asked) == 0 {
		return nil
	}
	d.busy.Add(1)
	ids := conv.Map(asked, func(f batchFile) c.FileID { return f.job.File })
	asking, task := d.handed(ctx, b.role, c.JobMatch, ids, func(i int) c.FileID { return inputs[i].File })
	start := time.Now()
	res, err := b.role.Matcher.Match(asking, inputs)
	d.busy.Add(-1)
	if err != nil {
		d.batchLost(ctx, task.Lane, ids, err)
		d.batchFailed(ctx, b.role, asked, err)
		return nil
	}
	tags := map[c.FileID]int{}
	for _, in := range inputs {
		tags[in.File] += len(in.Tags)
	}
	gaveResults(d.Work, task.Lane, res, func(r c.MatchResult) (c.FileID, workOut, error) {
		return r.File, matchOut(r, tags[r.File]), r.Err
	})
	d.pace.note(c.JobMatch, time.Since(start), len(asked))
	d.setWait(b.role.Info().ID, "")
	return d.writeChecks(ctx, b.role.Info().ID, asked, checks, res)
}

// checksOf are the tags each job asks about; none without Checks.
func (d *Describe) checksOf(ctx context.Context, files []batchFile) (map[c.JobID][]c.TagCheck, error) {
	if d.Checks == nil {
		return map[c.JobID][]c.TagCheck{}, nil
	}
	return d.Checks(ctx, conv.Map(files, func(f batchFile) c.Job { return f.job }))
}

// matchInputs are the inputs of the files with tags to check; a file with
// none is done here.
func (d *Describe) matchInputs(ctx context.Context, files []batchFile, checks map[c.JobID][]c.TagCheck) ([]batchFile, []c.MatchInput) {
	var asked []batchFile
	var inputs []c.MatchInput
	for _, f := range files {
		tags := checks[f.job.ID]
		if len(tags) == 0 {
			d.finish(ctx, f.job)
			d.checksDone(1, 0)
			continue
		}
		asked = append(asked, f)
		for _, v := range f.views {
			inputs = append(inputs, c.MatchInput{Input: c.Input{File: f.job.File, View: v}, Tags: tags})
		}
	}
	return asked, inputs
}

// writeChecks writes each file's answers over the checks it had, in one
// call, and ends the jobs; a job whose answer is an error has it, and one
// whose picture changed since it was read is asked again. A batch may hold
// two jobs of one picture (two tags' images asked for): its answers are in
// the jobs' order, and its one row has what both checked.
func (d *Describe) writeChecks(ctx context.Context, model string, asked []batchFile, checks map[c.JobID][]c.TagCheck, res []c.MatchResult) error {
	have, err := d.lib.EvidenceOf(ctx, c.ProducerMatcher, conv.Map(asked, func(f batchFile) c.FileID { return f.job.File }))
	if err != nil {
		d.retryAll(ctx, jobsOf(asked), retryReason(err))
		return err
	}
	byFile := map[c.FileID][]c.MatchResult{}
	for _, r := range res {
		byFile[r.File] = append(byFile[r.File], r)
	}
	scored := map[c.FileID]map[c.TagID]checkScore{}
	var done []c.Job
	failed := 0
	for _, f := range asked {
		file := f.job.File
		n := min(len(f.views), len(byFile[file]))
		got := byFile[file][:n]
		byFile[file] = byFile[file][n:]
		if err := matchError(got, len(f.views)); err != nil {
			d.failed(ctx, f.job, err)
			failed++
			continue
		}
		scores := scored[file]
		if scores == nil {
			scores = checkedScores(have[file], model)
			scored[file] = scores
		}
		for _, tc := range checks[f.job.ID] {
			scores[tc.Tag] = checkScore{yes: appliesIn(got, tc.Tag), desc: c.DescriptionHash(tc.Description)}
		}
		done = append(done, f.job)
	}
	var rows []c.Evidence
	for _, file := range slices.Sorted(maps.Keys(scored)) {
		rows = append(rows, matchRow(file, model, scored[file]))
	}
	changed, err := d.lib.PutEvidenceIfSame(ctx, rows, versionsOf(asked))
	if err != nil {
		d.retryAll(ctx, done, retryReason(err))
		return err
	}
	done = d.unchanged(ctx, done, changed)
	for _, j := range done {
		d.finish(ctx, j)
	}
	d.checksDone(len(done), failed)
	return nil
}

// matchError is the first error of a file's answers, or a view left
// without one.
func matchError(got []c.MatchResult, views int) error {
	if len(got) < views {
		return errMissingAnswer
	}
	for _, r := range got {
		if r.Err != nil {
			return r.Err
		}
	}
	return nil
}

// appliesIn says whether any view's answer has the tag apply.
func appliesIn(got []c.MatchResult, tag c.TagID) bool {
	for _, r := range got {
		for _, t := range r.Applies {
			if t == tag {
				return true
			}
		}
	}
	return false
}

// checkScore is a tag's check: whether it applies, and the hash of the
// description it was checked against.
type checkScore struct {
	yes  bool
	desc uint32
}

// checkedScores are a file's checks of the model, by tag.
func checkedScores(rows []c.Evidence, model string) map[c.TagID]checkScore {
	out := map[c.TagID]checkScore{}
	for _, e := range rows {
		var ts c.TagScores
		if e.Model != model || e.Kind != c.EvidenceTagScores || json.Unmarshal(e.Payload, &ts) != nil ||
			len(ts.Scores) != len(ts.Tags) || len(ts.Descs) != len(ts.Tags) {
			continue
		}
		for i, tag := range ts.Tags {
			out[tag] = checkScore{yes: ts.Scores[i] > 0, desc: ts.Descs[i]}
		}
	}
	return out
}

// matchRow is a file's matcher evidence: every tag checked, by ID, 1000
// for a yes and 0 for a no, each with its description's hash.
func matchRow(file c.FileID, model string, scores map[c.TagID]checkScore) c.Evidence {
	ts := c.TagScores{Tags: slices.Sorted(maps.Keys(scores))}
	for _, tag := range ts.Tags {
		s := uint16(0)
		if scores[tag].yes {
			s = 1000
		}
		ts.Scores, ts.Descs = append(ts.Scores, s), append(ts.Descs, scores[tag].desc)
	}
	return c.Evidence{
		File: file, View: c.ViewRef{Kind: c.ViewImage}, Producer: c.ProducerMatcher, Model: model,
		Kind: c.EvidenceTagScores, Payload: mustJSON(ts), CreatedAt: time.Now(),
	}
}

// checkRun is how many checks were made, and failed, since they last ran
// out.
type checkRun struct {
	done, failed int
}

// checksDone counts checks made and failed.
func (d *Describe) checksDone(done, failed int) {
	d.mu.Lock()
	d.checked.done += done
	d.checked.failed += failed
	d.mu.Unlock()
	if role, ok := d.roles().Captioner(); ok {
		d.taskLine(c.JobMatch, role.Info().ID).Add(done)
	}
}

// startChecks starts the count again when no check is waiting: a new run.
func (d *Describe) startChecks(ctx context.Context) error {
	counts, err := d.lib.CountJobs(ctx, c.JobMatch)
	if err != nil || counts.Pending+counts.Running > 0 {
		return err
	}
	d.mu.Lock()
	d.checked = checkRun{}
	d.mu.Unlock()
	return nil
}

// Checking is how far the checks are: Done of Total since they last ran
// out, and what their line does or waits for.
func (d *Describe) Checking(ctx context.Context) (api.SuggestProgress, error) {
	counts, err := d.lib.CountJobs(ctx, c.JobMatch)
	if err != nil {
		return api.SuggestProgress{}, err
	}
	d.mu.Lock()
	run := d.checked
	d.mu.Unlock()
	st := api.SuggestProgress{Done: run.done, Failed: run.failed, Total: run.done + run.failed + counts.Pending + counts.Running}
	st.State, st.Reason = d.checkState(counts)
	if role, ok := d.roles().Captioner(); ok {
		st.Seconds = d.estimate(role, counts.Pending+counts.Running)
	}
	return st, nil
}

// checkState is the state of the checks' line, and its reason.
func (d *Describe) checkState(counts c.JobCounts) (state, reason string) {
	if counts.Pending+counts.Running == 0 {
		return api.JobIdle, ""
	}
	switch hold := heavyHeld(d.Held, d.Governor); {
	case hold == api.ReasonUserPause:
		return api.JobPaused, ""
	case hold != "":
		return api.JobHeld, hold
	}
	if role, ok := d.roles().Captioner(); ok {
		if wait := d.waitOf(role.Info().ID); wait != "" {
			return api.JobWaiting, wait
		}
	}
	return api.JobWorking, ""
}

// suggestProgress sends suggest.progress; nothing once ctx ended.
func (d *Describe) suggestProgress(ctx context.Context) {
	d.sugRevs.Send(d.Emit, api.EvSuggestProgress, func(rev api.Rev) (any, bool) {
		st, err := d.Checking(ctx)
		if err != nil {
			if ctx.Err() == nil {
				describeLog.Error("the checks", "err", err)
			}
			return nil, false
		}
		st.Rev = rev
		return st, true
	})
}

// The time of a check before one was seen (ADR 0036: seconds per image),
// and of the app's server loading the model before its first answer.
const (
	checkSeconds = 4.0
	serverLoad   = 30 * time.Second
)

// estimate is how long n checks take, in whole seconds: at the pace the
// checks were seen to keep, else the descriptions', else checkSeconds;
// with the loading of the app's server when it is not running.
func (d *Describe) estimate(role models.Role, n int) int {
	if n == 0 {
		return 0
	}
	per, ok := d.pace.of(c.JobMatch)
	if !ok {
		per, ok = d.pace.of(c.JobDescribe)
	}
	if !ok {
		per = checkSeconds
	}
	secs := per * float64(n)
	if role.Server != nil && role.Server.BaseURL() == "" {
		secs += serverLoad.Seconds()
	}
	return max(1, int(math.Ceil(secs)))
}

// pace is the seconds an input of each kind of server work was seen to
// take, a moving mean over the batches.
type pace struct {
	mu   sync.Mutex
	secs map[c.JobKind]float64
}

// paceWeight is how much a new batch moves the mean.
const paceWeight = 0.3

// note counts a batch of n inputs that took d.
func (p *pace) note(kind c.JobKind, d time.Duration, n int) {
	if n <= 0 {
		return
	}
	each := d.Seconds() / float64(n)
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.secs == nil {
		p.secs = map[c.JobKind]float64{}
	}
	if was, ok := p.secs[kind]; ok {
		each = was + paceWeight*(each-was)
	}
	p.secs[kind] = each
}

// of is the seconds an input of the kind takes, as seen.
func (p *pace) of(kind c.JobKind) (float64, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	s, ok := p.secs[kind]
	return s, ok
}
