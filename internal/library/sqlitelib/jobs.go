package sqlitelib

import (
	"cmp"
	"context"
	"database/sql"
	"slices"
	"sort"
	"time"

	"reflib/internal/sqlitedb"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
)

// crashNote is the reason recorded on the job that was alone in flight when
// the worker went down.
const crashNote = c.JobErrCrashed

// ensureChunk is how many jobs one statement writes: SQLite takes a limited
// number of values per statement, and a library folder can bring a job for
// every file it holds.
const ensureChunk = 500

// Ensure creates each job that does not exist and raises the priority of one
// that does. A failed job is left alone unless retryFailed is set; then it
// starts again from nothing. All of it is one transaction.
func (l *Library) Ensure(ctx context.Context, jobs []c.Job, retryFailed bool) error {
	if len(jobs) == 0 {
		return nil
	}
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		jobs, err := settledOnly(ctx, tx, jobs)
		if err != nil {
			return err
		}
		for start := 0; start < len(jobs); start += ensureChunk {
			rows := conv.Map(jobs[start:min(start+ensureChunk, len(jobs))], newJobRow)
			if err := ensureRows(ctx, tx, rows, retryFailed); err != nil {
				return err
			}
			if err := copyFileCreated(ctx, tx, rows); err != nil {
				return err
			}
		}
		return nil
	})
}

// settledOnly leaves out the describe jobs of files whose new-file claim
// has not settled (ADR 0043, 0047 §17): they wait for it.
func settledOnly(ctx context.Context, tx bun.Tx, jobs []c.Job) ([]c.Job, error) {
	var files []c.FileID
	for _, j := range jobs {
		if j.Kind == c.JobDescribe {
			files = append(files, j.File)
		}
	}
	if len(files) == 0 {
		return jobs, nil
	}
	waiting := map[c.FileID]bool{}
	err := eachChunk(files, func(part []int64) error {
		var ids []int64
		err := tx.NewSelect().Model((*fileRow)(nil)).Column("f.id").Where("f.id IN (?)", bun.List(part)).
			Where("NOT "+claimSettled).Scan(ctx, &ids)
		for _, id := range ids {
			waiting[c.FileID(id)] = true
		}
		return err
	})
	return slices.DeleteFunc(slices.Clone(jobs), func(j c.Job) bool {
		return j.Kind == c.JobDescribe && waiting[j.File]
	}), err
}

// copyFileCreated copies the created time of their files onto the jobs of
// rows that do not have it yet. It looks at the jobs of these files only,
// through the unique index, not at the whole queue.
func copyFileCreated(ctx context.Context, tx bun.Tx, rows []jobRow) error {
	files := make([]int64, 0, len(rows))
	for _, r := range rows {
		if r.FileID != 0 {
			files = append(files, r.FileID)
		}
	}
	if len(files) == 0 {
		return nil
	}
	_, err := tx.NewUpdate().Model((*jobRow)(nil)).
		Set("file_created = COALESCE((SELECT f.created_at FROM files AS f WHERE f.id = j.file_id), 0)").
		Where("j.file_id IN (?)", bun.List(files)).Where("j.file_created = 0").Exec(ctx)
	return err
}

func ensureRows(ctx context.Context, tx bun.Tx, rows []jobRow, retryFailed bool) error {
	_, err := tx.NewInsert().Model(&rows).
		On("CONFLICT (file_id, kind, producer, model, arg) DO UPDATE").
		Set("priority = MAX(j.priority, EXCLUDED.priority)").
		Set("state = CASE WHEN j.state = ?0 THEN ?1 ELSE j.state END", c.JobFailed, c.JobPending).
		Set("attempts = CASE WHEN j.state = ? THEN 0 ELSE j.attempts END", c.JobFailed).
		Set("last_error = CASE WHEN j.state = ? THEN '' ELSE j.last_error END", c.JobFailed).
		Set("not_before = CASE WHEN j.state = ? THEN 0 ELSE j.not_before END", c.JobFailed).
		Set("suspect = CASE WHEN j.state = ? THEN 0 ELSE j.suspect END", c.JobFailed).
		Set("aside = CASE WHEN j.state = ? THEN 0 ELSE j.aside END", c.JobFailed).
		Where("j.state <> ? OR ?", c.JobFailed, retryFailed).
		Exec(ctx)
	return err
}

// SetVisible takes the files in the order they should be served: the first
// is handed out first.
func (l *Library) SetVisible(files []c.FileID) {
	visible := make(map[c.FileID]int, len(files))
	for i, f := range files {
		if _, seen := visible[f]; !seen {
			visible[f] = i
		}
	}
	l.mu.Lock()
	l.visible = visible
	l.mu.Unlock()
}

func (l *Library) Take(ctx context.Context, kinds []c.JobKind, n int) ([]c.Job, error) {
	out := []c.Job{}
	if len(kinds) == 0 || n <= 0 {
		return out, nil
	}
	err := l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		running, suspectInFlight, err := inFlight(ctx, tx, kinds)
		if err != nil || suspectInFlight {
			return err // a suspect job in flight must stay alone
		}
		ready, err := l.candidates(ctx, tx, kinds, n)
		if err != nil {
			return err
		}
		picked := choose(ready, n, running)
		if len(picked) == 0 {
			return nil
		}
		ids := conv.Map(picked, func(r jobRow) int64 { return r.ID })
		if _, err := tx.NewUpdate().Model((*jobRow)(nil)).
			Set("state = ?", c.JobRunning).Where("id IN (?)", bun.List(ids)).Exec(ctx); err != nil {
			return err
		}
		out = conv.Map(picked, func(r jobRow) c.Job {
			r.State = string(c.JobRunning)
			return r.job()
		})
		return nil
	})
	return out, err
}

// inFlight counts the running jobs of the given kinds and says whether one
// of them is a suspect.
func inFlight(ctx context.Context, db bun.IDB, kinds []c.JobKind) (running int, suspect bool, err error) {
	err = db.NewSelect().Model((*jobRow)(nil)).
		ColumnExpr("COUNT(*)").ColumnExpr("COALESCE(MAX(j.suspect), 0)").
		Where("j.state = ?", c.JobRunning).Where("j.kind IN (?)", bun.List(kinds)).
		Scan(ctx, &running, &suspect)
	return running, suspect, err
}

// candidates returns the jobs Take chooses from, in the order they are to be
// handed out: files on screen first, in the order SetVisible gave; then
// priority; then the newest file.
//
// The queue can hold a job for every file, so it is not read whole. Three
// small reads cover every job that can be chosen: the jobs of the files on
// screen, the first n of the rest, and the first suspect (only a suspect at
// the very front is ever handed out).
func (l *Library) candidates(ctx context.Context, db bun.IDB, kinds []c.JobKind, n int) ([]jobRow, error) {
	l.mu.Lock()
	visible := l.visible
	l.mu.Unlock()
	byID := map[int64]jobRow{}
	for _, q := range l.candidateReads(db, kinds, n, visible) {
		var rows []jobRow
		if err := q.Scan(ctx, &rows); err != nil {
			return nil, err
		}
		for _, r := range rows {
			byID[r.ID] = r
		}
	}
	all := make([]jobRow, 0, len(byID))
	for _, r := range byID {
		all = append(all, r)
	}
	sort.Slice(all, func(i, j int) bool { return before(visible, all[i], all[j]) })
	return all, nil
}

// candidateReads are the reads of the jobs that may run next: up to n
// that are not suspect, one suspect one, and those of the files on screen.
func (l *Library) candidateReads(db bun.IDB, kinds []c.JobKind, n int, visible map[c.FileID]int) []*bun.SelectQuery {
	now := nanos(l.clock())
	ready := func() *bun.SelectQuery {
		return db.NewSelect().Model((*jobRow)(nil)).
			Where("j.state = ?", c.JobPending).Where("j.kind IN (?)", bun.List(kinds)).
			Where("j.not_before <= ?", now).
			OrderExpr("j.priority DESC, j.file_created DESC, j.file_id DESC, j.rank_in_file ASC, j.id ASC")
	}
	reads := []*bun.SelectQuery{
		ready().Where("j.suspect = ?", false).Limit(int64(n)),
		ready().Where("j.suspect = ?", true).Limit(1),
	}
	if len(visible) > 0 {
		onScreen := make([]int64, 0, len(visible))
		for f := range visible {
			onScreen = append(onScreen, int64(f))
		}
		reads = append(reads, ready().Where("j.file_id IN (?)", bun.List(onScreen)))
	}
	return reads
}

// before is the order jobs are handed out in.
func before(visible map[c.FileID]int, x, y jobRow) bool {
	vx, okx := visible[c.FileID(x.FileID)]
	vy, oky := visible[c.FileID(y.FileID)]
	switch {
	case okx != oky:
		return okx
	case okx && vx != vy:
		return vx < vy
	case x.Priority != y.Priority:
		return x.Priority > y.Priority
	case x.FileCreated != y.FileCreated:
		return x.FileCreated > y.FileCreated
	case x.FileID != y.FileID:
		return x.FileID > y.FileID
	case x.Rank != y.Rank:
		return x.Rank < y.Rank
	}
	return x.ID < y.ID
}

// choose takes up to n jobs from the front. A suspect is only ever handed
// out alone, and only when nothing else is in flight.
func choose(ready []jobRow, n, running int) []jobRow {
	var out []jobRow
	for _, r := range ready {
		if len(out) >= n {
			break
		}
		if r.Suspect {
			if running > 0 || len(out) > 0 {
				continue
			}
			return []jobRow{r}
		}
		out = append(out, r)
	}
	return out
}

// Complete deletes the job.
func (l *Library) Complete(ctx context.Context, id c.JobID) error {
	return changed(l.db.NewDelete().Model((*jobRow)(nil)).Where("id = ?", int64(id)).Exec(ctx))
}

// countAttempt is the SET list shared by Retry and a crash: one more
// attempt, and failed for good once the limit is reached.
func countAttempt(q *bun.UpdateQuery, reason string) *bun.UpdateQuery {
	return q.
		Set("attempts = attempts + 1").
		Set("last_error = ?", reason).
		Set("state = CASE WHEN attempts + 1 >= ?0 THEN ?1 ELSE ?2 END", c.MaxJobAttempts, c.JobFailed, c.JobPending)
}

func (l *Library) Retry(ctx context.Context, id c.JobID, notBefore time.Time, reason string) error {
	q := l.db.NewUpdate().Model((*jobRow)(nil)).
		Set("not_before = CASE WHEN attempts + 1 >= ?0 THEN not_before ELSE ?1 END", c.MaxJobAttempts, nanos(notBefore)).
		Where("id = ?", int64(id))
	return changed(countAttempt(q, reason).Exec(ctx))
}

func (l *Library) Postpone(ctx context.Context, id c.JobID, notBefore time.Time, reason string) error {
	return changed(l.db.NewUpdate().Model((*jobRow)(nil)).
		Set("state = ?", c.JobPending).Set("not_before = ?", nanos(notBefore)).Set("last_error = ?", reason).
		Where("id = ?", int64(id)).Exec(ctx))
}

func (l *Library) Fail(ctx context.Context, id c.JobID, reason string) error {
	return changed(l.db.NewUpdate().Model((*jobRow)(nil)).
		Set("state = ?", c.JobFailed).Set("last_error = ?", reason).
		Where("id = ?", int64(id)).Exec(ctx))
}

func (l *Library) RequeueAfterCrash(ctx context.Context, kinds []c.JobKind) error {
	if len(kinds) == 0 {
		return nil
	}
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		var flight []int64
		if err := tx.NewSelect().Model((*jobRow)(nil)).Column("id").
			Where("state = ?", c.JobRunning).Where("kind IN (?)", bun.List(kinds)).Scan(ctx, &flight); err != nil {
			return err
		}
		if len(flight) == 0 {
			return nil
		}
		requeue := tx.NewUpdate().Model((*jobRow)(nil)).
			Set("suspect = ?", true).Where("id IN (?)", bun.List(flight))
		if len(flight) == 1 { // alone in flight: this one is the culprit
			requeue = countAttempt(requeue, crashNote)
		} else {
			requeue = requeue.Set("state = ?", c.JobPending)
		}
		_, err := requeue.Exec(ctx)
		return err
	})
}

func (l *Library) ResetRunning(ctx context.Context) error {
	_, err := l.db.NewUpdate().Model((*jobRow)(nil)).
		Set("state = ?", c.JobPending).Where("state = ?", c.JobRunning).Exec(ctx)
	return err
}

func (l *Library) Release(ctx context.Context, ids []c.JobID) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := l.db.NewUpdate().Model((*jobRow)(nil)).Set("state = ?", c.JobPending).
		Where("state = ?", c.JobRunning).Where("id IN (?)", bun.List(conv.Plain(ids))).Exec(ctx)
	return err
}

// jobStates are every state a job is in. A count of one kind's jobs names
// them, so it reads jobs_order's (state, kind) ranges of that kind alone,
// not the jobs of every kind.
var jobStates = []c.JobState{c.JobPending, c.JobRunning, c.JobFailed}

// jobCounts counts one kind's jobs by state.
func (l *Library) jobCounts(kind c.JobKind) *bun.SelectQuery {
	return l.db.NewSelect().Model((*jobRow)(nil)).Column("state").ColumnExpr("COUNT(*) AS n").
		Where("state IN (?)", bun.List(jobStates)).Where("kind = ?", kind).Group("state")
}

func (l *Library) CountJobs(ctx context.Context, kind c.JobKind) (c.JobCounts, error) {
	var rows []struct {
		State string `bun:"state"`
		N     int    `bun:"n"`
	}
	err := l.jobCounts(kind).Scan(ctx, &rows)
	var out c.JobCounts
	for _, r := range rows {
		switch c.JobState(r.State) {
		case c.JobPending:
			out.Pending = r.N
		case c.JobRunning:
			out.Running = r.N
		case c.JobFailed:
			out.Failed = r.N
		}
	}
	if err != nil || out.Failed == 0 {
		return out, err
	}
	// The failed are few: those set aside are counted apart, the index's count left as it is.
	aside, err := l.db.NewSelect().Model((*jobRow)(nil)).
		Where("j.state = ?", c.JobFailed).Where("j.kind = ?", kind).Where("j.aside").Count(ctx)
	out.Aside = int(aside)
	out.Failed -= out.Aside
	return out, err
}

func (l *Library) FailedJobs(ctx context.Context, kind c.JobKind, limit int) ([]c.Job, error) {
	var rows []jobRow
	q := l.db.NewSelect().Model(&rows).Where("j.kind = ?", kind).Where("j.state = ?", c.JobFailed).
		Where("NOT j.aside").OrderExpr("j.id DESC")
	if err := q.Apply(sqlitedb.Limit(limit)).Scan(ctx); err != nil {
		return nil, err
	}
	return conv.Map(rows, jobRow.job), nil
}

func (l *Library) FailedOf(ctx context.Context, kind c.JobKind, files []c.FileID) (map[c.FileID]string, error) {
	out := map[c.FileID]string{}
	if len(files) == 0 {
		return out, nil
	}
	var rows []jobRow
	err := l.db.NewSelect().Model(&rows).Column("file_id", "last_error").
		Where("j.kind = ?", kind).Where("j.state = ?", c.JobFailed).
		Where("j.file_id IN (?)", bun.List(files)).Scan(ctx)
	for _, r := range rows {
		out[c.FileID(r.FileID)] = r.LastError
	}
	return out, err
}

// JobsFor reads the files a part at a time, each file once however often
// it is given, and puts the parts' jobs back in the order of ID.
func (l *Library) JobsFor(ctx context.Context, kind c.JobKind, files []c.FileID) ([]c.Job, error) {
	if len(files) == 0 {
		return []c.Job{}, nil
	}
	var rows []jobRow
	err := eachChunk(slices.Compact(slices.Sorted(slices.Values(files))), func(part []int64) error {
		var some []jobRow
		err := l.db.NewSelect().Model(&some).Where("j.kind = ?", kind).
			Where("j.file_id IN (?)", bun.List(part)).OrderExpr("j.id").Scan(ctx)
		rows = append(rows, some...)
		return err
	})
	slices.SortFunc(rows, func(a, b jobRow) int { return cmp.Compare(a.ID, b.ID) })
	return conv.Map(rows, jobRow.job), err
}

func (l *Library) RetryFailed(ctx context.Context, kind c.JobKind) (int, error) {
	res, err := l.db.NewUpdate().Model((*jobRow)(nil)).
		Set("state = ?", c.JobPending).Set("attempts = 0").Set("last_error = ''").
		Set("not_before = 0").Set("suspect = ?", false).
		Where("kind = ?", kind).Where("state = ?", c.JobFailed).Where("NOT aside").Exec(ctx)
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	return int(n), err
}

func (l *Library) SetAsideFailed(ctx context.Context, kind c.JobKind, model string, codes []string) (int, error) {
	if len(codes) == 0 {
		return 0, nil
	}
	q := l.db.NewUpdate().Model((*jobRow)(nil)).Set("aside = ?", true).
		Where("kind = ?", kind).Where("state = ?", c.JobFailed).Where("NOT aside").
		Where("last_error IN (?)", bun.List(codes))
	if model != "" {
		q = q.Where("model = ?", model)
	}
	return affected(q.Exec(ctx))
}

func (l *Library) RetrySetAside(ctx context.Context, kind c.JobKind) (int, error) {
	return affected(l.db.NewUpdate().Model((*jobRow)(nil)).
		Set("state = ?", c.JobPending).Set("attempts = 0").Set("last_error = ''").
		Set("not_before = 0").Set("suspect = ?", false).Set("aside = ?", false).
		Where("kind = ?", kind).Where("state = ?", c.JobFailed).Where("aside").Exec(ctx))
}

// affected is how many rows an update changed.
func affected(res sql.Result, err error) (int, error) {
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	return int(n), err
}

// Jobs returns every job, by ID. It is not part of contracts.JobQueue; tests
// and the queue screen use it to look at the queue.
func (l *Library) Jobs(ctx context.Context) ([]c.Job, error) {
	var rows []jobRow
	if err := l.db.NewSelect().Model(&rows).Order("id").Scan(ctx); err != nil {
		return nil, err
	}
	return conv.Map(rows, jobRow.job), nil
}
