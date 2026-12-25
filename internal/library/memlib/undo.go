package memlib

import (
	"context"
	"reflect"
	"slices"
	"time"

	c "reflib/internal/contracts"
)

// The undo log in memory (ADR 0046 §3). A change that is a step runs
// through inStep: every tracked table is read before and after, and the
// rows that differ are the step's, folded per key with what the step held
// already. Undo and redo are generic over the tables (undotables.go), as in
// sqlitelib.

// staleOpen is how long a step may stay open with nothing written.
const staleOpen = time.Hour

// memRow is one row a step changed: nil is no row.
type memRow struct {
	table         string
	key           any
	before, after any
}

// memStep is one step with its rows.
type memStep struct {
	c.Step
	open  bool
	rows  []memRow
	paths []c.PathChange
	held  map[string]c.HeldFile // what the files it wrote again held before, by path
	// result is what an import from a folder did, as JSON; it goes with
	// the step (ADR 0052).
	result    string
	hasResult bool
}

func (l *Library) NewStep(_ context.Context, info c.StepInfo) (c.StepID, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if info.Args == nil {
		info.Args = map[string]string{}
	}
	l.steps = slices.DeleteFunc(l.steps, func(s *memStep) bool { return !s.open && s.State == c.StepUndone })
	l.nextStep++
	s := &memStep{Step: c.Step{ID: l.nextStep, StepInfo: info, State: c.StepDone, Created: l.Clock()}, open: info.NotUndoable == ""}
	s.Reason = info.NotUndoable
	l.steps = append(l.steps, s)
	l.dropSteps(l.Clock().Add(-c.UndoAge), c.UndoKeep, s.ID)
	return s.ID, nil
}

// step is the step with the ID; nil when there is none. The caller holds mu.
func (l *Library) step(id c.StepID) *memStep {
	for _, s := range l.steps {
		if s.ID == id {
			return s
		}
	}
	return nil
}

// inStep runs fn as part of the step; step 0 is no step.
func (l *Library) inStep(step c.StepID, fn func() error) error {
	if step == 0 {
		return fn()
	}
	l.mu.Lock()
	known := l.step(step) != nil
	before := l.snapshot()
	l.mu.Unlock()
	if !known {
		return c.ErrNoRow
	}
	if err := fn(); err != nil {
		return err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	s := l.step(step)
	if s == nil {
		return c.ErrNoRow
	}
	s.rows = foldRows(s.rows, diffRows(before, l.snapshot()))
	if len(s.rows) > 0 {
		s.open = false
	}
	return nil
}

// stepped is inStep for a change that returns a value.
func stepped[T any](l *Library, step c.StepID, fn func() (T, error)) (T, error) {
	var out T
	err := l.inStep(step, func() error {
		var err error
		out, err = fn()
		return err
	})
	return out, err
}

// snapshot reads every tracked table. The caller holds mu.
func (l *Library) snapshot() map[string]map[any]any {
	out := make(map[string]map[any]any, len(undoTables))
	for _, t := range undoTables {
		out[t.name()] = t.snap(l)
	}
	return out
}

// diffRows are the rows that differ between two snapshots, by table in the
// order of undoTables.
func diffRows(before, after map[string]map[any]any) []memRow {
	var out []memRow
	for _, t := range undoTables {
		was, now := before[t.name()], after[t.name()]
		for k, v := range was {
			if w, ok := now[k]; !ok || !reflect.DeepEqual(v, w) {
				out = append(out, memRow{table: t.name(), key: k, before: v, after: w})
			}
		}
		for k, w := range now {
			if _, ok := was[k]; !ok {
				out = append(out, memRow{table: t.name(), key: k, after: w})
			}
		}
	}
	return out
}

// foldRows adds the new rows to a step's: a key it holds keeps its first
// before and takes the new after; a row that ends as it began goes.
func foldRows(rows, more []memRow) []memRow {
	for _, r := range more {
		at := slices.IndexFunc(rows, func(o memRow) bool { return o.table == r.table && o.key == r.key })
		if at < 0 {
			rows = append(rows, r)
			continue
		}
		rows[at].after = r.after
	}
	return slices.DeleteFunc(rows, func(r memRow) bool { return reflect.DeepEqual(r.before, r.after) })
}

func (l *Library) AddPaths(_ context.Context, step c.StepID, changes []c.PathChange) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	s := l.step(step)
	if s == nil {
		return c.ErrNoRow
	}
	s.paths = append(s.paths, changes...)
	if len(s.paths) > 0 {
		s.open = false
	}
	return nil
}

func (l *Library) StepPaths(_ context.Context, step c.StepID) ([]c.PathChange, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if s := l.step(step); s != nil {
		return slices.Clone(s.paths), nil
	}
	return []c.PathChange{}, nil
}

func (l *Library) Steps(_ context.Context, limit int) ([]c.Step, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.Step{}
	for _, s := range slices.Backward(l.steps) {
		if limit >= 0 && len(out) == limit {
			break
		}
		if !s.open {
			st := s.Step
			st.Paths, st.HasResult = len(s.paths) > 0, s.hasResult
			out = append(out, st)
		}
	}
	return out, nil
}

func (l *Library) SetStepState(_ context.Context, step c.StepID, state c.StepState) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	s := l.step(step)
	if s == nil || s.open {
		return c.ErrNoRow
	}
	s.State = state
	if state == c.StepUndone {
		s.Undone = l.Clock()
	}
	return nil
}

func (l *Library) DropSteps(_ context.Context, before time.Time, keep int) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := l.dropSteps(before, keep, 0)
	stale := l.Clock().Add(-staleOpen)
	l.steps = slices.DeleteFunc(l.steps, func(s *memStep) bool { return s.open && s.Created.Before(stale) })
	return n, nil
}

// dropSteps removes the listed steps made before the cutoff and those past
// the newest keep; the step newest, just made, counts as listed. The
// caller holds mu.
func (l *Library) dropSteps(before time.Time, keep int, newest c.StepID) int {
	listed := 0
	was := len(l.steps)
	kept := make([]*memStep, 0, len(l.steps))
	for _, s := range slices.Backward(l.steps) {
		if !s.open || s.ID == newest {
			listed++
			if listed > keep || s.Created.Before(before) {
				continue
			}
		}
		kept = append(kept, s)
	}
	slices.Reverse(kept)
	l.steps = kept
	return was - len(kept)
}

func (l *Library) UndoStep(_ context.Context, step c.StepID) (_ c.UndoResult, err error) {
	defer l.changes.Told(c.AreaAll, &err)
	return l.turnStep(step, c.StepDone, c.StepUndone, true)
}

func (l *Library) RedoStep(_ context.Context, step c.StepID) (_ c.UndoResult, err error) {
	defer l.changes.Told(c.AreaAll, &err)
	return l.turnStep(step, c.StepUndone, c.StepDone, false)
}

func (l *Library) CheckStep(_ context.Context, id c.StepID, back bool) (c.UndoResult, error) {
	from, to := c.StepUndone, c.StepDone
	if back {
		from, to = c.StepDone, c.StepUndone
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	_, plan, err := l.planStep(id, from, back)
	if err != nil {
		return c.UndoResult{}, err
	}
	res := plan.result()
	res.State = to
	if plan.conflict {
		res.State, res.Reason = c.StepBlocked, c.UndoChanged
	}
	return res, nil
}

// planStep is the step of the ID in the state from, and the plan of its
// turn; ErrNoRow when there is no such step. The caller holds mu.
func (l *Library) planStep(id c.StepID, from c.StepState, back bool) (*memStep, turnPlan, error) {
	s := l.step(id)
	if s == nil || s.open || s.State != from || s.NotUndoable != "" {
		return nil, turnPlan{}, c.ErrNoRow
	}
	rows := slices.Clone(s.rows)
	if back {
		slices.Reverse(rows)
	}
	return s, l.planTurn(rows, back), nil
}

// turnStep undoes (back) or redoes the library rows of one step, whole or
// not at all.
func (l *Library) turnStep(id c.StepID, from, to c.StepState, back bool) (c.UndoResult, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	s, plan, err := l.planStep(id, from, back)
	if err != nil {
		return c.UndoResult{}, err
	}
	res := plan.result()
	if plan.conflict {
		s.State, s.Reason, s.Undone = c.StepBlocked, c.UndoChanged, time.Time{}
		res.State, res.Reason = c.StepBlocked, c.UndoChanged
		return res, nil
	}
	for _, r := range plan.rows {
		tableNamed(r.table).put(l, r.key, r.put)
	}
	l.settleFound(plan.found)
	s.State, s.Reason, res.State = to, "", to
	s.Undone = time.Time{}
	if back {
		s.Undone = l.Clock()
	}
	return res, nil
}

func pick(first bool, a, b any) any {
	if first {
		return a
	}
	return b
}

// planned is one row to write back, and what it becomes: nil is no row.
type planned struct {
	table    string
	key, put any
}

// turnPlan is what a turn will write, checked first.
type turnPlan struct {
	rows     []planned
	files    map[c.FileID]bool
	gone     map[c.FileID]bool
	tables   []string
	found    map[c.SequenceID]bool // the sequences whose steps the turn may take
	conflict bool
}

func (p turnPlan) result() c.UndoResult {
	files := make([]c.FileID, 0, len(p.files))
	for f := range p.files {
		files = append(files, f)
	}
	slices.Sort(files)
	return c.UndoResult{Files: files, Gone: len(p.gone), Tables: p.tables}
}

// planTurn checks each row against what it must be now; the rows of files
// gone are left out. The rows of sequences are planned by foundTurn. The
// caller holds mu.
func (l *Library) planTurn(rows []memRow, back bool) turnPlan {
	p := turnPlan{files: map[c.FileID]bool{}, gone: map[c.FileID]bool{}}
	seqs := l.newFoundTurn(rows, back)
	p.found = seqs.touched
	now := l.snapshot()
	for _, r := range rows {
		t := tableNamed(r.table)
		files := t.files(r.key)
		if l.anyGone(files, p.gone) {
			continue
		}
		cur, want := now[r.table][r.key], pick(back, r.after, r.before)
		put, does := pick(back, r.before, r.after), turnWrites
		if seqs.has(r.table) {
			put, does = seqs.plan(r, cur)
		} else if !reflect.DeepEqual(cur, want) && (!t.soft(cur) || !t.soft(want)) {
			does = turnConflicts
		}
		if does == turnLeaves {
			continue
		}
		p.conflict = p.conflict || does == turnConflicts
		p.rows = append(p.rows, planned{table: r.table, key: r.key, put: put})
		if !slices.Contains(p.tables, r.table) {
			p.tables = append(p.tables, r.table)
		}
		for _, f := range files {
			p.files[f] = true
		}
	}
	return p
}

// anyGone says whether one of the files has no row, and keeps it in gone.
func (l *Library) anyGone(files []c.FileID, gone map[c.FileID]bool) bool {
	lost := false
	for _, f := range files {
		if l.files[f] == nil {
			gone[f], lost = true, true
		}
	}
	return lost
}

// tableNamed is the tracked table of the name; every row a step holds is of one.
func tableNamed(name string) undoTable {
	return undoTables[slices.IndexFunc(undoTables, func(t undoTable) bool { return t.name() == name })]
}

func (l *Library) PutImportResult(_ context.Context, step c.StepID, result string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	s := l.step(step)
	if s == nil {
		return c.ErrNoRow
	}
	s.result, s.hasResult = result, true
	return nil
}

func (l *Library) ImportResult(_ context.Context, step c.StepID) (string, bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if s := l.step(step); s != nil && s.hasResult {
		return s.result, true, nil
	}
	return "", false, nil
}
