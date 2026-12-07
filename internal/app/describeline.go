package app

import (
	"context"
	"slices"

	"reflib/internal/api"
	"reflib/internal/models"

	c "reflib/internal/contracts"
)

// The describe lines of the Queue (board 6): one per model in a role, its
// pass from the first batch after its jobs ran out to the next time they
// do, or to a hold.

// line is a model's line; nil without a board.
func (d *Describe) line(model string) *JobLine { return d.Jobs.Line(api.JobDescribe, model) }

// batchStarts starts the model's pass, if it has none, and says it reads
// a batch of n files.
func (d *Describe) batchStarts(role models.Role, n int) *JobLine {
	l := d.line(role.Info().ID)
	l.Start(0)
	l.Doing(api.NowBatch, "", n)
	return l
}

// endPasses ends every model's pass, and its tasks': the jobs ran out.
func (d *Describe) endPasses() {
	for _, l := range d.modelLines() {
		l.End(nil)
	}
}

// stopPasses stops every model's pass for the hold that came.
func (d *Describe) stopPasses() {
	if d.Jobs == nil {
		return
	}
	reason := d.Jobs.HoldReason(true)
	for _, l := range d.modelLines() {
		l.Stop(reason)
	}
}

// Lines are the describe lines, in role order: each model's jobs, its
// pass, and whether it waits for image similarity; then the description
// model's tasks' lines.
func (d *Describe) Lines(ctx context.Context) ([]api.JobStatus, error) {
	roles := d.shown()
	out := make([]api.JobStatus, 0, len(roles))
	for _, role := range roles {
		st, err := d.lineOf(ctx, role)
		if err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	waitForEmbedder(out, roles)
	d.faceLines(out, roles)
	out = append(out, unusedLines(d.filled())...)
	tasks, err := d.taskLines(ctx)
	return append(out, tasks...), err
}

// queueRoles are the roles the Queue has a card for, model or not, in the
// order of the roles (board 94, rule 4).
var queueRoles = []c.ModelRole{
	c.RoleEmbedderImage, c.RoleTaggerImage, c.RoleTaggerImagePhoto, c.RoleCaptionerImage, c.RoleEmbedderText,
	c.RoleDetectorFace, c.RoleRecogniserFace,
}

// unusedLines are an idle line for each role no model holds: "Not in use",
// so the Queue's cards never come and go with a setting.
func unusedLines(held []models.Role) []api.JobStatus {
	var out []api.JobStatus
	for _, name := range queueRoles {
		if !slices.ContainsFunc(held, func(r models.Role) bool { return r.Name == name }) {
			out = append(out, api.JobStatus{
				Kind: api.JobDescribe, Role: string(name), State: api.JobIdle, Reason: api.JobNotInUse,
			})
		}
	}
	return out
}

// lineOf is one role's line: done since its jobs last ran out, of that
// and what is due; working while any is.
func (d *Describe) lineOf(ctx context.Context, role models.Role) (api.JobStatus, error) {
	info := role.Info()
	counts, err := d.lib.CountModelJobs(ctx, info.Producer, info.ID)
	if err != nil {
		return api.JobStatus{}, err
	}
	st := d.line(info.ID).snapshot()
	st.Kind, st.Model, st.Role = api.JobDescribe, info.ID, string(role.Name)
	st.Pending, st.Running, st.Failed = counts.Pending, counts.Running, counts.Failed
	st.Total = st.Done + counts.Pending + counts.Running
	st.State = api.JobIdle
	if counts.Pending+counts.Running > 0 {
		st.State = api.JobWorking
	}
	if wait := d.waitOf(info.ID); wait != "" && st.State == api.JobWorking {
		st.State, st.Reason = api.JobWaiting, wait // its server (board 85)
	}
	if role.Captioner != nil && !role.Pending {
		d.captionerNow(&st)
	}
	return st, nil
}

// waitForEmbedder has a conditional role's line, which reads only what
// image similarity finds, wait while image similarity has files to read
// and its own model reads no batch.
func waitForEmbedder(lines []api.JobStatus, roles []models.Role) {
	if !embedderBusy(lines) {
		return
	}
	for i, role := range roles {
		if role.When != nil && role.Name != c.RoleEmbedderImage && lines[i].Now.Code != api.NowBatch {
			lines[i].State, lines[i].Reason = api.JobWaiting, api.JobWaitsFor+api.JobDescribe
		}
	}
}
