package audit

import (
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// join makes entries of the lines read newest first: an end line waits
// for its begin line, a step line names the step of its action's older
// lines, a root line gives its root's full path.
type join struct {
	ends  map[int64]*record    // by the seq of their begin line
	loose map[string][]*record // end lines without it, written before it was, by what they name
	steps map[string]int64     // the undo step of each action
	roots map[int64]string     // the full path of each root
}

func newJoin() *join {
	return &join{ends: map[int64]*record{}, loose: map[string][]*record{}, steps: map[string]int64{}, roots: map[int64]string{}}
}

// file hands visit the entries of one file's lines, newest first; false
// when visit said to stop.
func (j *join) file(recs []*record, visit func(*Entry) bool) bool {
	for _, r := range recs {
		if r.Op == opRoot && r.Path != "" {
			j.roots[r.Root] = r.Path
		}
	}
	for _, rec := range slices.Backward(recs) {
		if !j.take(rec) {
			continue
		}
		if !visit(j.entryOf(rec)) {
			return false
		}
	}
	return true
}

// take notes a line that is not an entry of its own and says false for
// it: a root, a step or an end line.
func (j *join) take(r *record) bool {
	switch {
	case r.Op == opRoot:
		return false
	case r.Op == opStep:
		if _, seen := j.steps[r.Action]; !seen && r.Action != "" {
			j.steps[r.Action] = r.Step // the newest, when an action has two
		}
		return false
	case r.Phase == phaseEnd:
		if r.Begin > 0 {
			j.ends[r.Begin] = r
		} else {
			k := keyOf(r)
			j.loose[k] = append(j.loose[k], r)
		}
		return false
	}
	return true
}

// endOf is the end line of a begin line, taken out of the waiting ones;
// nil when the change has none.
func (j *join) endOf(begin *record) *record {
	if end, ok := j.ends[begin.Seq]; ok {
		delete(j.ends, begin.Seq)
		return end
	}
	k := keyOf(begin)
	waiting := j.loose[k]
	if len(waiting) == 0 {
		return nil
	}
	end := waiting[len(waiting)-1] // the oldest end waiting: the first after the begin
	if len(waiting) == 1 {
		delete(j.loose, k)
	} else {
		j.loose[k] = waiting[:len(waiting)-1]
	}
	return end
}

// keyOf is what a change line names besides its phase and outcome, for an
// end line written without the seq of its begin line.
func keyOf(r *record) string {
	parts := append([]string{r.Op, r.By, r.Action, r.Job, strconv.FormatInt(r.Root, 10), r.Path, r.From, r.To}, r.Paths...)
	return strings.Join(parts, "\x00")
}

// entryOf is the entry of a begin, read or reads line.
func (j *join) entryOf(r *record) *Entry {
	e := &Entry{
		Seq: r.Seq, Kind: KindRead, T: r.T, Op: r.Op, Area: r.Area, Root: r.Root,
		Size: r.Size, By: r.By, Action: r.Action, Job: r.Job, Counts: r.Counts, Bytes: r.Bytes,
		Result: r.Result, Err: r.Err, Ms: r.Ms, Was: r.Was, Seen: r.Seen,
	}
	if r.Phase == phaseSeen {
		e.Kind = KindOutside
	}
	if r.Phase == phaseBegin {
		e.Kind, e.Result = KindChange, Unfinished
		if end := j.endOf(r); end != nil {
			e.EndT, e.Size, e.Result, e.Err, e.Ms = end.T, end.Size, end.Result, end.Err, end.Ms
		}
	}
	if r.Action != "" {
		e.Step = j.steps[r.Action]
	}
	full := j.fullIn(r.Root)
	e.Path, e.From, e.To = full(r.Path), full(r.From), full(r.To)
	for _, p := range r.Paths {
		e.Paths = append(e.Paths, full(p))
	}
	return e
}

// fullIn makes a path written relative to root full; a path as written
// when the root's line was not read.
func (j *join) fullIn(root int64) func(string) string {
	base := j.roots[root]
	return func(p string) string {
		if p == "" || base == "" {
			return p
		}
		return filepath.Join(base, p)
	}
}
