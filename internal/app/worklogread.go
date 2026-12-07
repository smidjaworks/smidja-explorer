package app

import (
	"cmp"
	"context"
	"log"
	"slices"
	"time"

	"reflib/internal/api"
	"reflib/internal/models"
)

// What the Queue reads of the work log (board 95): the lanes with what
// they have in hand, the pages of Processed files, and work.now while the
// Queue is shown.

// Now is every lane in the Queue's order: the thumbnails, then a lane for
// each role, its model's or, with no model, the role's alone.
func (w *WorkLog) Now() api.WorkNow {
	if w == nil {
		return api.WorkNow{Lanes: []api.Lane{}}
	}
	var roles []models.Role
	if w.Roles != nil {
		roles = w.Roles()
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	now := w.now().UnixMilli()
	out := []api.Lane{w.laneOf(api.Lane{Key: api.LaneThumbnail, Where: api.WhereWorker}, now)}
	for _, name := range queueRoles {
		lane := api.Lane{Key: string(name), Role: string(name)}
		if at := slices.IndexFunc(roles, func(r models.Role) bool { return r.Name == name }); at >= 0 {
			lane.Key, lane.Model, lane.Where = roles[at].Info().ID, roles[at].Info().ID, whereOf(roles[at])
		}
		out = append(out, w.laneOf(lane, now))
	}
	return api.WorkNow{Lanes: out}
}

// whereOf is where a role's model runs.
func whereOf(r models.Role) string {
	if r.Server != nil {
		return api.WhereServer
	}
	return api.WhereWorker
}

// laneOf fills a lane from what the log keeps of it. The caller holds the
// lock.
func (w *WorkLog) laneOf(lane api.Lane, now int64) api.Lane {
	lane.Files, lane.Lost = []api.LaneFile{}, []api.LaneFile{}
	l, ok := w.lanes[lane.Key]
	if !ok || lane.Model == "" && lane.Key != api.LaneThumbnail {
		return lane
	}
	lane.Last, lane.Lost = l.last, append(lane.Lost, l.lost...)
	for _, row := range l.ring {
		if row.EndMs > now-time.Second.Milliseconds() {
			lane.PerSecond++
		}
	}
	if len(l.hand) == 0 {
		return lane
	}
	lane.Doing, lane.Asked, lane.Batch = l.task.Kind, l.task.Asked, l.hand[0].batch
	hand := l.hand
	if lane.Key == api.LaneThumbnail {
		hand, lane.Batch = hand[max(len(hand)-thumbsShown, 0):], 0
	}
	for _, h := range hand {
		if h.answered.IsZero() { // an answered file waits only to be written
			lane.Files = append(lane.Files, h.f)
		}
	}
	return lane
}

// Done is a page of the rows the query chooses, in its order, with the
// counts of its kind.
func (w *WorkLog) Done(q api.WorkQuery, offset, limit int) api.WorkPage {
	out := api.WorkPage{Rows: []api.WorkDone{}}
	if w == nil {
		return out
	}
	rows := w.rowsOf(q)
	for _, r := range rows {
		if r.Result == api.WorkFailed {
			out.Failed++
		}
		if out.SinceMs == 0 || r.SentMs < out.SinceMs {
			out.SinceMs = r.SentMs
		}
	}
	out.Files = len(rows)
	if q.FailedOnly {
		rows = slices.DeleteFunc(rows, func(r api.WorkDone) bool { return r.Result != api.WorkFailed })
	}
	slices.SortFunc(rows, workOrder(q))
	out.Total = len(rows)
	offset = min(max(offset, 0), len(rows))
	out.Rows = append(out.Rows, rows[offset:min(offset+max(limit, 0), len(rows))]...)
	return out
}

// rowsOf are the rows of the query's kind, failed or not.
func (w *WorkLog) rowsOf(q api.WorkQuery) []api.WorkDone {
	w.mu.Lock()
	defer w.mu.Unlock()
	var out []api.WorkDone
	for key, l := range w.lanes {
		if (key == api.LaneThumbnail) != (q.Kind == api.LaneThumbnail) {
			continue
		}
		for _, r := range l.ring {
			if q.Kind == api.WorkAllModels || q.Kind == api.LaneThumbnail ||
				r.Kind == q.Kind && (q.Role == "" || r.Role == q.Role) {
				out = append(out, r)
			}
		}
	}
	return out
}

// workOrder orders rows by when they ended or how long they took, the
// latest or longest first unless ascending; later rows first on a tie.
func workOrder(q api.WorkQuery) func(a, b api.WorkDone) int {
	return func(a, b api.WorkDone) int {
		by := cmp.Compare(a.EndMs, b.EndMs)
		if q.Sort == api.WorkByTook {
			by = cmp.Compare(a.TookMs, b.TookMs)
		}
		if by == 0 {
			by = cmp.Compare(a.ID, b.ID)
		}
		if q.Ascending {
			return by
		}
		return -by
	}
}

// Watch has work.now sent while on, starting at once.
func (w *WorkLog) Watch(on bool) {
	if w == nil {
		return
	}
	w.mu.Lock()
	w.watched = on
	w.mu.Unlock()
	w.changed()
}

// changed says a lane changed: work.now goes at once if the last left a
// while ago, otherwise when workEvery has passed since it; nothing while
// not watched.
func (w *WorkLog) changed() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.watched || w.emit == nil || w.timer != nil {
		return
	}
	w.timer = time.AfterFunc(max(workEvery-time.Since(w.sentAt), 0), w.fire)
}

// fire sends the work.now changed asked for.
func (w *WorkLog) fire() {
	w.mu.Lock()
	w.timer, w.sentAt = nil, time.Now()
	watched, emit := w.watched, w.emit
	w.mu.Unlock()
	if !watched {
		return
	}
	w.revs.Send(emit, api.EvWorkNow, func(rev api.Rev) (any, bool) {
		now := w.Now()
		w.mu.Lock()
		now.Ended, w.ended = w.ended, 0
		w.mu.Unlock()
		now.Rev = rev
		return now, true
	})
}

// WorkService is api.WorkAPI.
type WorkService struct{ core *Core }

var _ api.WorkAPI = (*WorkService)(nil)

func NewWorkService(core *Core) *WorkService { return &WorkService{core: core} }

// Now is every lane with what it has in hand.
func (s *WorkService) Now() (api.WorkNow, error) { return s.core.Work.Now(), nil }

// Done is a page of Processed files.
func (s *WorkService) Done(_ context.Context, q api.WorkQuery, offset, limit int) (api.WorkPage, error) {
	return s.core.Work.Done(q, offset, limit), nil
}

// Watch has work.now sent while the Queue is shown.
func (s *WorkService) Watch(on bool) error {
	s.core.Work.Watch(on)
	return nil
}

// TryAgain puts the file's work back in its model's line.
func (s *WorkService) TryAgain(file int64, kind, model string) error {
	return s.Retry([]api.WorkAgain{{File: file, Kind: kind, Model: model}})
}

// Retry puts the work of every file picked back in its line (board 108);
// the first that cannot be is said, after the others went.
func (s *WorkService) Retry(files []api.WorkAgain) error {
	var first error
	for _, f := range files {
		if err := s.core.workAgain(context.Background(), f.File, f.Kind, f.Model); err != nil {
			log.Printf("work: try %d again: %v", f.File, err)
			first = cmp.Or(first, err)
		}
	}
	if first != nil {
		return storeError(first, errNotBuilt())
	}
	return nil
}
