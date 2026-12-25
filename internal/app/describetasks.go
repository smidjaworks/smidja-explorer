package app

import (
	"context"
	"time"

	"reflib/internal/api"
	"reflib/internal/models"

	c "reflib/internal/contracts"
)

// The description model's two other lines of the Queue (board 93): "Tag
// checks", the matcher's jobs, and "New names", the leftover resolver's,
// listed after the describe lines while a description model is in use. A
// line's pass runs from its first batch to the next time the jobs run
// out, or to a hold; held, paused and waiting with the description model.
// Tag checks counts as suggest.progress does and names what asked; idle,
// it says it checked only what was asked while the whole-library switch
// is off.

// taskKinds are the description model's tasks with a line each, in the
// Queue's order.
var taskKinds = []c.JobKind{c.JobMatch, c.JobResolve}

// taskLine is the line of a task of the model; nil without a board.
func (d *Describe) taskLine(kind c.JobKind, model string) *JobLine {
	return d.Jobs.Line(string(kind), model)
}

// taskLines are the lines of the tasks of the description model in use;
// none without one.
func (d *Describe) taskLines(ctx context.Context) ([]api.JobStatus, error) {
	role, ok := d.roles().Captioner()
	if !ok {
		return nil, nil
	}
	var out []api.JobStatus
	for _, kind := range taskKinds {
		if !hasTask(role, kind) {
			continue
		}
		st, err := d.taskLineOf(ctx, role, kind)
		if err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, nil
}

// hasTask says whether the role's model does a task.
func hasTask(role models.Role, kind c.JobKind) bool {
	if kind == c.JobMatch {
		return role.Matcher != nil
	}
	return role.Resolver != nil
}

// taskLineOf is one task's line: done since its jobs last ran out, of
// that and what is due, in the state the checks have.
func (d *Describe) taskLineOf(ctx context.Context, role models.Role, kind c.JobKind) (api.JobStatus, error) {
	counts, err := d.lib.CountJobs(ctx, kind)
	if err != nil {
		return api.JobStatus{}, err
	}
	info := role.Info()
	st := d.taskLine(kind, info.ID).Snapshot()
	st.Kind, st.Model, st.Role = string(kind), info.ID, string(role.Name)
	st.Pending, st.Running, st.Failed = counts.Pending, counts.Running, counts.Failed
	if kind == c.JobMatch {
		d.mu.Lock()
		st.Done, st.Now = d.checked.done, d.checkNow
		d.mu.Unlock()
	}
	st.Total = st.Done + counts.Pending + counts.Running
	st.State, st.Reason = d.checkState(counts)
	if st.State == api.JobIdle {
		st.Now = api.JobNow{}
		if kind == c.JobMatch && !d.library.Load() {
			st.Reason = api.JobNotAsked
		}
	}
	return st, nil
}

// taskStarts starts the pass of a task's line, if it has none.
func (d *Describe) taskStarts(b modelBatch) {
	d.taskLine(b.kind, b.role.Info().ID).Start(0)
}

// asked says what asked for the checks now under way: the line names the
// last (board 93, rule 4).
func (d *Describe) asked(now api.JobNow) {
	d.mu.Lock()
	d.checkNow = now
	d.mu.Unlock()
}

// lineKinds are the kinds of the lines of model work: the describe lines
// and the description model's tasks.
var lineKinds = []string{api.JobDescribe, string(c.JobMatch), string(c.JobResolve)}

// modelLines are every line of model work.
func (d *Describe) modelLines() []*JobLine {
	var out []*JobLine
	for _, kind := range lineKinds {
		out = append(out, d.Jobs.OfKind(kind)...)
	}
	return out
}

// ---- the whole-library switch (ADR 0036, board 93) ----

// settingLibrary keeps the whole-library switch, off at first.
const settingLibrary = "suggest.library"

// The library's walk: the cursor's key beside the models', and how long
// after it reached the end it starts again from the first file.
const (
	matcherCursor = "matcher:"
	libraryAgain  = time.Hour
)

// loadLibrary reads the switch.
func (d *Describe) loadLibrary(ctx context.Context) error {
	on, err := readSetting[bool](ctx, d.lib, settingLibrary)
	d.library.Store(on)
	return err
}

// SetLibrary switches the whole-library check on or off; on, the walk
// starts again from the first file.
func (d *Describe) SetLibrary(ctx context.Context, on bool) error {
	if err := writeSetting(ctx, d.lib, settingLibrary, on); err != nil {
		return err
	}
	d.library.Store(on)
	d.mu.Lock()
	d.walked = time.Time{}
	d.mu.Unlock()
	d.Kick()
	return nil
}

// libraryChunk is the next describeRead library images after the cursor,
// and the cursor after them: 0 once the walk reached the end. The scan
// names no producer, so every settled library image is in it.
func (d *Describe) libraryChunk(ctx context.Context, after c.FileID) ([]c.FileID, c.FileID, error) {
	files, err := d.lib.DescribeDue(ctx, c.DescribeScan{
		Kinds: []c.MediaKind{c.KindImage}, Exts: d.exts(),
		After: after, Limit: describeRead,
	})
	if err != nil || len(files) < describeRead {
		return files, 0, err
	}
	return files, files[len(files)-1], nil
}

// fillMatches tops up the library's checks from its cursor while the
// switch is on, once the description model's own jobs ran out: the files
// with a described tag to check get a match job at the backlog's
// priority; pages without one are read on through (walkPages).
func (d *Describe) fillMatches(ctx context.Context, running []models.Role) error {
	role, ok := captionerOf(running)
	if !ok || role.Matcher == nil || d.Planned == nil || !d.walkDue() {
		return nil
	}
	if busy, err := d.matchesWait(ctx, role); err != nil || busy {
		return err
	}
	return d.walkPages(ctx, fillPages, func() (int, bool, error) { return d.matchPage(ctx, role) })
}

// matchPage makes the checks of the next page of the library: how many,
// and whether the page was the last.
func (d *Describe) matchPage(ctx context.Context, role models.Role) (made int, end bool, err error) {
	key := matcherCursor + role.Info().ID
	after, err := d.cursor(ctx, key)
	if err != nil {
		return 0, false, err
	}
	files, next, err := d.libraryChunk(ctx, after)
	if err != nil {
		return 0, false, err
	}
	due, err := d.Planned(ctx, files)
	if err != nil {
		return 0, false, err
	}
	if next == 0 {
		d.walkEnded()
	}
	if err := d.ensureLibrary(ctx, role, due); err != nil {
		return 0, false, err
	}
	return len(due), next == 0, d.setCursor(ctx, key, next)
}

// matchesWait says the library's checks wait: the descriptions have work,
// or enough checks wait already.
func (d *Describe) matchesWait(ctx context.Context, role models.Role) (bool, error) {
	info := role.Info()
	own, err := d.lib.CountModelJobs(ctx, info.Producer, info.ID)
	if err != nil || own.Pending+own.Running > 0 {
		return true, err
	}
	counts, err := d.lib.CountJobs(ctx, c.JobMatch)
	return counts.Pending >= describeKeep, err
}

// ensureLibrary gives the files their library check; the line says the
// whole library is checked when nothing asked for more.
func (d *Describe) ensureLibrary(ctx context.Context, role models.Role, files []c.FileID) error {
	if len(files) == 0 {
		return nil
	}
	tags, err := d.describedTags(ctx)
	if err != nil {
		return err
	}
	d.mu.Lock()
	if d.checkNow.Code == "" {
		d.checkNow = api.JobNow{Code: api.NowLibrary, Count: tags}
	}
	d.mu.Unlock()
	return d.ensureTask(ctx, role, c.JobMatch, files, c.PriorityBacklog, "")
}

// describedTags counts the tags with a description.
func (d *Describe) describedTags(ctx context.Context) (int, error) {
	tags, err := d.lib.Tags(ctx, "")
	n := 0
	for _, t := range tags {
		if t.Description != "" {
			n++
		}
	}
	return n, err
}

// walkDue says the library's walk may read: the switch is on, and the
// walk has not reached the end within libraryAgain.
func (d *Describe) walkDue() bool {
	if !d.library.Load() {
		return false
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.walked.IsZero() || time.Since(d.walked) >= libraryAgain
}

// walkEnded notes the walk reached the end of the library.
func (d *Describe) walkEnded() {
	d.mu.Lock()
	d.walked = time.Now()
	d.mu.Unlock()
}
