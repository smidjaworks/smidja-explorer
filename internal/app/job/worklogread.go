package job

import (
	"cmp"
	"slices"
	"time"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/models"

	c "reflib/internal/contracts"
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
	return api.WorkNow{Lanes: w.shown(w.lanesNow())}
}

// shown are the lanes without the files hidden now.
func (w *WorkLog) shown(lanes []api.Lane) []api.Lane {
	if w.Hidden == nil {
		return lanes
	}
	var ids []int64
	for _, l := range lanes {
		ids = append(ids, l.Last.File)
		for _, f := range slices.Concat(l.Files, l.Lost) {
			ids = append(ids, f.File)
		}
	}
	hidden := w.Hidden(ids)
	if len(hidden) == 0 {
		return lanes
	}
	is := func(f api.LaneFile) bool { return hidden[f.File] }
	for i := range lanes {
		l := &lanes[i]
		l.Files, l.Lost = slices.DeleteFunc(l.Files, is), slices.DeleteFunc(l.Lost, is)
		if is(l.Last) {
			l.Last = api.LaneFile{}
		}
	}
	return lanes
}

// lanesNow are the lanes with every file in hand.
func (w *WorkLog) lanesNow() []api.Lane {
	var roles []models.Role
	if w.Roles != nil {
		roles = w.Roles()
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	now := w.now().UnixMilli()
	out := []api.Lane{w.laneOf(api.Lane{Key: api.LaneThumbnail, Where: api.WhereWorker}, now)}
	for _, name := range QueueRoles {
		lane := api.Lane{Key: string(name), Role: string(name)}
		if at := slices.IndexFunc(roles, func(r models.Role) bool { return r.Name == name }); at >= 0 {
			lane.Key, lane.Model, lane.Where = roles[at].Info().ID, roles[at].Info().ID, whereOf(roles[at])
		}
		out = append(out, w.laneOf(lane, now))
	}
	return out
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
	rows := w.shownRows(w.rowsOf(q))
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

// shownRows are the rows without those of files hidden now.
func (w *WorkLog) shownRows(rows []api.WorkDone) []api.WorkDone {
	if w.Hidden == nil {
		return rows
	}
	hidden := w.Hidden(conv.Map(rows, func(r api.WorkDone) int64 { return r.File }))
	return slices.DeleteFunc(rows, func(r api.WorkDone) bool { return hidden[r.File] })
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

// QueueRoles are the roles the Queue has a card for, model or not, in the
// order of the roles (board 94, rule 4).
var QueueRoles = []c.ModelRole{
	c.RoleEmbedderImage, c.RoleTaggerImage, c.RoleTaggerImagePhoto, c.RoleCaptionerImage, c.RoleEmbedderText,
	c.RoleDetectorFace, c.RoleRecogniserFace,
}
