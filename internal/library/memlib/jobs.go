package memlib

import (
	"cmp"
	"context"
	"slices"
	"sort"
	"time"

	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// MaxAttempts is the shared limit, under the name this package always had.
const MaxAttempts = c.MaxJobAttempts

func sameJob(a, b *c.Job) bool {
	return a.File == b.File && a.Kind == b.Kind && a.Producer == b.Producer &&
		a.Model == b.Model && a.Arg == b.Arg
}

func (l *Library) Ensure(_ context.Context, jobs []c.Job, retryFailed bool) error {
	l.mu.Lock()
	defer l.mu.Unlock()
next:
	for _, want := range jobs {
		if want.Kind == c.JobDescribe && !l.settled(want.File) {
			continue // it waits for the new-file claim (ADR 0043, 0047 §17)
		}
		for _, have := range l.jobs {
			if !sameJob(have, &want) {
				continue
			}
			if have.State == c.JobFailed {
				if !retryFailed {
					continue next
				}
				have.State, have.Attempts, have.LastError = c.JobPending, 0, ""
				have.NotBefore, have.Suspect, have.Aside = time.Time{}, false, false
			}
			if want.Priority > have.Priority {
				have.Priority = want.Priority
			}
			continue next
		}
		l.nextJob++
		j := want
		j.ID, j.State, j.Attempts, j.Suspect, j.LastError = l.nextJob, c.JobPending, 0, false, ""
		l.jobs[j.ID] = &j
	}
	return nil
}

// SetVisible takes the files in the order they should be served: the first
// is handed out first.
func (l *Library) SetVisible(files []c.FileID) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.visible = make(map[c.FileID]int, len(files))
	for i, f := range files {
		if _, seen := l.visible[f]; !seen {
			l.visible[f] = i
		}
	}
}

func (l *Library) Take(_ context.Context, kinds []c.JobKind, n int) ([]c.Job, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	ready, running, suspectInFlight := l.runnable(kinds)
	if suspectInFlight {
		return []c.Job{}, nil // a suspect job is in flight and must stay alone
	}
	sort.Slice(ready, func(a, b int) bool { return l.before(ready[a], ready[b]) })

	out := []c.Job{}
	for _, j := range ready {
		if len(out) >= n {
			break
		}
		if j.Suspect {
			if running > 0 || len(out) > 0 {
				continue // wait until nothing else is in flight
			}
			j.State = c.JobRunning
			return []c.Job{*j}, nil
		}
		j.State = c.JobRunning
		out = append(out, *j)
	}
	return out, nil
}

// runnable returns the pending jobs of the given kinds whose time has come,
// how many jobs of those kinds are running, and whether one of the running
// ones is a suspect.
func (l *Library) runnable(kinds []c.JobKind) (ready []*c.Job, running int, suspectInFlight bool) {
	want := map[c.JobKind]bool{}
	for _, k := range kinds {
		want[k] = true
	}
	now := l.Clock()
	for _, j := range l.jobs {
		switch {
		case !want[j.Kind]:
		case j.State == c.JobRunning && j.Suspect:
			return nil, 0, true
		case j.State == c.JobRunning:
			running++
		case j.State == c.JobPending && !j.NotBefore.After(now):
			ready = append(ready, j)
		}
	}
	return ready, running, false
}

// before is the order jobs are handed out in: files on screen first, in the
// order SetVisible gave; then priority; then the newest file.
func (l *Library) before(x, y *c.Job) bool {
	vx, okx := l.visible[x.File]
	vy, oky := l.visible[y.File]
	switch {
	case okx != oky:
		return okx
	case okx && vx != vy:
		return vx < vy
	case x.Priority != y.Priority:
		return x.Priority > y.Priority
	}
	if tx, ty := l.created(x.File), l.created(y.File); !tx.Equal(ty) {
		return tx.After(ty)
	}
	switch {
	case x.File != y.File:
		return x.File > y.File
	case x.Rank != y.Rank:
		return x.Rank < y.Rank
	}
	return x.ID < y.ID
}

func (l *Library) created(f c.FileID) time.Time {
	if file := l.files[f]; file != nil {
		return file.CreatedAt
	}
	return time.Time{}
}

func (l *Library) Complete(_ context.Context, id c.JobID) error {
	return remove(l, l.jobs, id)
}

func (l *Library) Retry(_ context.Context, id c.JobID, notBefore time.Time, reason string) error {
	return edit(l, l.jobs, id, func(j *c.Job) {
		j.Attempts++
		j.LastError = reason
		if j.Attempts >= MaxAttempts {
			j.State = c.JobFailed
			return
		}
		j.State, j.NotBefore = c.JobPending, notBefore
	})
}

func (l *Library) Postpone(_ context.Context, id c.JobID, notBefore time.Time, reason string) error {
	return edit(l, l.jobs, id, func(j *c.Job) {
		j.State, j.NotBefore, j.LastError = c.JobPending, notBefore, reason
	})
}

func (l *Library) Fail(_ context.Context, id c.JobID, reason string) error {
	return edit(l, l.jobs, id, func(j *c.Job) { j.State, j.LastError = c.JobFailed, reason })
}

func (l *Library) RequeueAfterCrash(_ context.Context, kinds []c.JobKind) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	want := map[c.JobKind]bool{}
	for _, k := range kinds {
		want[k] = true
	}
	var flight []*c.Job
	for _, j := range l.jobs {
		if want[j.Kind] && j.State == c.JobRunning {
			flight = append(flight, j)
		}
	}
	for _, j := range flight {
		j.State, j.Suspect = c.JobPending, true
	}
	if len(flight) == 1 { // alone in flight: this one is the culprit
		j := flight[0]
		j.Attempts++
		j.LastError = c.JobErrCrashed
		if j.Attempts >= MaxAttempts {
			j.State = c.JobFailed
		}
	}
	return nil
}

func (l *Library) ResetRunning(context.Context) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, j := range l.jobs {
		if j.State == c.JobRunning {
			j.State = c.JobPending
		}
	}
	return nil
}

func (l *Library) Release(_ context.Context, ids []c.JobID) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, id := range ids {
		if j, ok := l.jobs[id]; ok && j.State == c.JobRunning {
			j.State = c.JobPending
		}
	}
	return nil
}

func (l *Library) CountJobs(_ context.Context, kind c.JobKind) (c.JobCounts, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	var out c.JobCounts
	for _, j := range l.jobs {
		if j.Kind != kind {
			continue
		}
		switch j.State {
		case c.JobPending:
			out.Pending++
		case c.JobRunning:
			out.Running++
		case c.JobFailed:
			if j.Aside {
				out.Aside++
			} else {
				out.Failed++
			}
		}
	}
	return out, nil
}

func (l *Library) FailedJobs(_ context.Context, kind c.JobKind, limit int) ([]c.Job, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.Job{}
	for _, j := range l.jobs {
		if j.Kind == kind && j.State == c.JobFailed && !j.Aside {
			out = append(out, *j)
		}
	}
	slices.SortFunc(out, func(a, b c.Job) int { return cmp.Compare(b.ID, a.ID) })
	out = conv.First(out, limit)
	return out, nil
}

func (l *Library) FailedOf(_ context.Context, kind c.JobKind, files []c.FileID) (map[c.FileID]string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	wanted := map[c.FileID]bool{}
	for _, f := range files {
		wanted[f] = true
	}
	out := map[c.FileID]string{}
	for _, j := range l.jobs {
		if j.Kind == kind && j.State == c.JobFailed && wanted[j.File] {
			out[j.File] = j.LastError
		}
	}
	return out, nil
}

func (l *Library) JobsFor(_ context.Context, kind c.JobKind, files []c.FileID) ([]c.Job, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.Job{}
	for _, j := range l.jobs {
		if j.Kind == kind && slices.Contains(files, j.File) {
			out = append(out, *j)
		}
	}
	slices.SortFunc(out, func(a, b c.Job) int { return cmp.Compare(a.ID, b.ID) })
	return out, nil
}

func (l *Library) RetryFailed(_ context.Context, kind c.JobKind) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for _, j := range l.jobs {
		if j.Kind == kind && j.State == c.JobFailed && !j.Aside {
			j.State, j.Attempts, j.LastError = c.JobPending, 0, ""
			j.NotBefore, j.Suspect = time.Time{}, false
			n++
		}
	}
	return n, nil
}

func (l *Library) SetAsideFailed(_ context.Context, kind c.JobKind, model string, codes []string) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for _, j := range l.jobs {
		if j.Kind == kind && j.State == c.JobFailed && !j.Aside && (model == "" || j.Model == model) &&
			slices.Contains(codes, j.LastError) {
			j.Aside = true
			n++
		}
	}
	return n, nil
}

func (l *Library) RetrySetAside(_ context.Context, kind c.JobKind) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for _, j := range l.jobs {
		if j.Kind == kind && j.State == c.JobFailed && j.Aside {
			j.State, j.Attempts, j.LastError = c.JobPending, 0, ""
			j.NotBefore, j.Suspect, j.Aside = time.Time{}, false, false
			n++
		}
	}
	return n, nil
}

// Jobs returns every job, by ID. It is not part of contracts.JobQueue; tests
// use it to look at the queue.
func (l *Library) Jobs(context.Context) ([]c.Job, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]c.Job, 0, len(l.jobs))
	for _, j := range l.jobs {
		out = append(out, *j)
	}
	slices.SortFunc(out, func(a, b c.Job) int { return cmp.Compare(a.ID, b.ID) })
	return out, nil
}
