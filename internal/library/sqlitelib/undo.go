package sqlitelib

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"reflib/internal/sqlitedb"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
)

// The undo log (ADR 0046 §3). A change that is a step runs through inStep:
// while undo_now holds the step, the triggers of the tracked tables log
// every row the change writes, foreign-key cascades too; the rows of one
// key are then folded into one, first before and last after. Undo and redo
// are generic over the tables (undotables.go).

// pathTable is the table name of the rows of a file operation.
const pathTable = "path"

// staleOpen is how long a step may stay open with nothing written before
// DropSteps takes it: an action that failed or wrote nothing.
const staleOpen = time.Hour

type undoStepRow struct {
	bun.BaseModel `bun:"table:undo_steps"`

	ID        int64  `bun:"id,pk,autoincrement"`
	Action    string `bun:"action"`
	Args      string `bun:"args"`
	State     string `bun:"state"`
	Undoable  bool   `bun:"undoable"`
	Reason    string `bun:"reason"`
	Files     int    `bun:"files"`
	CreatedAt int64  `bun:"created_at"`
	UndoneAt  int64  `bun:"undone_at"`
	Paths     bool   `bun:"paths,scanonly"`
	HasResult bool   `bun:"has_result,scanonly"`
}

func (r undoStepRow) step() c.Step {
	s := c.Step{
		ID: c.StepID(r.ID), State: c.StepState(r.State), Reason: r.Reason,
		Created: fromNanos(r.CreatedAt), Undone: fromNanos(r.UndoneAt), Paths: r.Paths, HasResult: r.HasResult,
		StepInfo: c.StepInfo{Action: r.Action, Args: fromJSON[map[string]string](r.Args), Files: r.Files},
	}
	if s.Args == nil {
		s.Args = map[string]string{}
	}
	if !r.Undoable {
		s.NotUndoable = r.Reason
	}
	return s
}

type undoRowRow struct {
	bun.BaseModel `bun:"table:undo_rows"`

	Ord    int64   `bun:"ord,pk,autoincrement"`
	StepID int64   `bun:"step_id"`
	Tbl    string  `bun:"tbl"`
	Key    string  `bun:"key"`
	Before *string `bun:"before"`
	After  *string `bun:"after"`
}

func (l *Library) NewStep(ctx context.Context, info c.StepInfo) (c.StepID, error) {
	row := undoStepRow{
		Action: info.Action, Args: toJSON(orEmptyMap(info.Args)), State: "open", Undoable: info.NotUndoable == "",
		Reason: info.NotUndoable, Files: info.Files, CreatedAt: nanos(l.clock()),
	}
	if !row.Undoable {
		row.State = string(c.StepDone)
	}
	err := l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		// A new action ends the line Redo walks.
		if _, err := tx.NewDelete().Model((*undoStepRow)(nil)).Where("state = ?", string(c.StepUndone)).Exec(ctx); err != nil {
			return err
		}
		if _, err := tx.NewInsert().Model(&row).Exec(ctx); err != nil {
			return err
		}
		_, err := dropSteps(ctx, tx, l.clock().Add(-c.UndoAge), c.UndoKeep, row.ID)
		return err
	})
	return c.StepID(row.ID), err
}

func orEmptyMap(m map[string]string) map[string]string {
	if m == nil {
		return map[string]string{}
	}
	return m
}

// inStep runs fn in one transaction that is part of the step; step 0 is no
// step, and fn runs as inTx runs it.
func (l *Library) inStep(ctx context.Context, step c.StepID, fn func(ctx context.Context, tx bun.Tx) error) error {
	if step == 0 {
		return l.inTx(ctx, fn)
	}
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		var mark int64
		if err := tx.NewSelect().Model((*undoRowRow)(nil)).ColumnExpr("coalesce(max(ord), 0)").Scan(ctx, &mark); err != nil {
			return err
		}
		if _, err := tx.NewRaw("INSERT INTO undo_now (step_id) VALUES (?)", int64(step)).Exec(ctx); err != nil {
			return err
		}
		if err := fn(ctx, tx); err != nil {
			return err
		}
		if _, err := tx.NewRaw("DELETE FROM undo_now").Exec(ctx); err != nil {
			return err
		}
		return foldRows(ctx, tx, step, mark)
	})
}

// foldRows folds the rows of each key the change wrote (those after mark)
// into the first row of that key in the step, with the last after; a row
// that ends as it began goes. A step with rows is done.
func foldRows(ctx context.Context, tx bun.Tx, step c.StepID, mark int64) error {
	const sameKey = "s.step_id = r.step_id AND s.tbl = r.tbl AND s.key = r.key"
	touched := "r.step_id = ? AND r.tbl <> ? AND EXISTS (SELECT 1 FROM undo_rows AS s WHERE " + sameKey + " AND s.ord > ?)"
	first := "r.ord = (SELECT min(s.ord) FROM undo_rows AS s WHERE " + sameKey + ")"
	for _, q := range []*bun.RawQuery{
		tx.NewRaw("UPDATE undo_rows AS r SET after = (SELECT s.after FROM undo_rows AS s WHERE "+sameKey+
			" ORDER BY s.ord DESC LIMIT 1) WHERE "+touched+" AND "+first, int64(step), pathTable, mark),
		tx.NewRaw("DELETE FROM undo_rows AS r WHERE "+touched+" AND NOT "+first, int64(step), pathTable, mark),
		tx.NewRaw("DELETE FROM undo_rows AS r WHERE "+touched+" AND r.before IS r.after", int64(step), pathTable, mark),
	} {
		if _, err := q.Exec(ctx); err != nil {
			return err
		}
	}
	return markDone(ctx, tx, step)
}

// markDone lists an open step once it holds a row.
func markDone(ctx context.Context, tx bun.Tx, step c.StepID) error {
	_, err := tx.NewUpdate().Model((*undoStepRow)(nil)).Set("state = ?", string(c.StepDone)).
		Where("id = ?", int64(step)).Where("state = 'open'").
		Where("EXISTS (SELECT 1 FROM undo_rows WHERE step_id = ?)", int64(step)).Exec(ctx)
	return err
}

func (l *Library) AddPaths(ctx context.Context, step c.StepID, changes []c.PathChange) error {
	if len(changes) == 0 {
		return nil
	}
	rows := conv.Map(changes, func(p c.PathChange) undoRowRow {
		key := map[string]any{"kind": string(p.Kind), "id": p.ID, "at": nanos(p.At)}
		if p.Kept != 0 {
			key["kept"] = int64(p.Kept)
		}
		if p.There {
			key["there"] = true
		}
		row := undoRowRow{StepID: int64(step), Tbl: pathTable, Key: toJSON(key)}
		if p.Before != "" {
			row.Before = ptr(toJSON(map[string]any{"path": p.Before}))
		}
		if p.After != "" {
			row.After = ptr(toJSON(map[string]any{"path": p.After, "size": p.Size, "modified": nanos(p.Modified)}))
		}
		return row
	})
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		if err := mustExist(ctx, tx, "undo_steps", int64(step)); err != nil {
			return err
		}
		for part := range slices.Chunk(rows, 500) {
			if _, err := tx.NewInsert().Model(&part).Exec(ctx); err != nil {
				return err
			}
		}
		return markDone(ctx, tx, step)
	})
}

func ptr[T any](v T) *T { return &v }

func (l *Library) StepPaths(ctx context.Context, step c.StepID) ([]c.PathChange, error) {
	var rows []undoRowRow
	err := l.db.NewSelect().Model(&rows).Where("step_id = ?", int64(step)).Where("tbl = ?", pathTable).Order("ord").Scan(ctx)
	return conv.Map(rows, pathChange), err
}

// pathChange reads a row of a file operation.
func pathChange(r undoRowRow) c.PathChange {
	k := fromJSON[struct {
		Kind  string `json:"kind"`
		ID    int64  `json:"id"`
		At    int64  `json:"at"`
		Kept  int64  `json:"kept"`
		There bool   `json:"there"`
	}](r.Key)
	out := c.PathChange{Kind: c.PathKind(k.Kind), ID: k.ID, At: fromNanos(k.At), Kept: c.FileID(k.Kept), There: k.There}
	if r.Before != nil {
		out.Before = fromJSON[struct {
			Path string `json:"path"`
		}](*r.Before).Path
	}
	if r.After != nil {
		a := fromJSON[struct {
			Path     string `json:"path"`
			Size     int64  `json:"size"`
			Modified int64  `json:"modified"`
		}](*r.After)
		out.After, out.Size, out.Modified = a.Path, a.Size, fromNanos(a.Modified)
	}
	return out
}

func (l *Library) Steps(ctx context.Context, limit int) ([]c.Step, error) {
	var rows []undoStepRow
	err := l.db.NewSelect().Model(&rows).
		ColumnExpr("undo_step_row.*").
		ColumnExpr("EXISTS (SELECT 1 FROM undo_rows AS p WHERE p.step_id = undo_step_row.id AND p.tbl = ?) AS paths", pathTable).
		ColumnExpr("EXISTS (SELECT 1 FROM import_results AS r WHERE r.step_id = undo_step_row.id) AS has_result").
		Where("state <> 'open'").Order("id DESC").Apply(sqlitedb.Limit(limit)).Scan(ctx)
	return conv.Map(rows, undoStepRow.step), err
}

func (l *Library) SetStepState(ctx context.Context, step c.StepID, state c.StepState) error {
	q := l.db.NewUpdate().Model((*undoStepRow)(nil)).Set("state = ?", string(state)).Where("id = ?", int64(step)).Where("state <> 'open'")
	if state == c.StepUndone {
		q = q.Set("undone_at = ?", nanos(l.clock()))
	}
	return changed(q.Exec(ctx))
}

func (l *Library) DropSteps(ctx context.Context, before time.Time, keep int) (int, error) {
	var n int
	err := l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		var err error
		n, err = dropSteps(ctx, tx, before, keep, 0)
		if err != nil {
			return err
		}
		_, err = tx.NewDelete().Model((*undoStepRow)(nil)).Where("state = 'open'").
			Where("created_at < ?", nanos(l.clock().Add(-staleOpen))).Exec(ctx)
		return err
	})
	return n, err
}

// dropSteps removes the listed steps made before the cutoff and those past
// the newest keep, their rows with them; the step newest, just made, counts
// as listed.
func dropSteps(ctx context.Context, tx bun.Tx, before time.Time, keep int, newest int64) (int, error) {
	res, err := tx.NewDelete().Model((*undoStepRow)(nil)).Where("state <> 'open'").
		WhereGroup(" AND ", func(q *bun.DeleteQuery) *bun.DeleteQuery {
			return q.Where("created_at < ?", nanos(before)).
				WhereOr("id NOT IN (SELECT id FROM undo_steps WHERE state <> 'open' OR id = ? ORDER BY id DESC LIMIT ?)", newest, max(keep, 0))
		}).Exec(ctx)
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	return int(n), err
}

func (l *Library) UndoStep(ctx context.Context, step c.StepID) (_ c.UndoResult, err error) {
	defer l.changes.Told(c.AreaAll, &err)
	return l.turnStep(ctx, step, turn{from: c.StepDone, to: c.StepUndone, back: true})
}

func (l *Library) RedoStep(ctx context.Context, step c.StepID) (_ c.UndoResult, err error) {
	defer l.changes.Told(c.AreaAll, &err)
	return l.turnStep(ctx, step, turn{from: c.StepUndone, to: c.StepDone})
}

func (l *Library) CheckStep(ctx context.Context, step c.StepID, back bool) (c.UndoResult, error) {
	t := turn{from: c.StepUndone, to: c.StepDone, back: back}
	if back {
		t.from, t.to = c.StepDone, c.StepUndone
	}
	var res c.UndoResult
	err := l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		rows, err := stepRows(ctx, tx, step, t)
		if err != nil {
			return err
		}
		plan, err := planTurn(ctx, tx, rows, t)
		if err != nil {
			return err
		}
		res, res.State = plan.result(), t.to
		if plan.conflict {
			res.State, res.Reason = c.StepBlocked, c.UndoChanged
		}
		return nil
	})
	return res, err
}

// turn is an undo (back: each row from after to before, newest first) or a
// redo (the other way, oldest first).
type turn struct {
	from, to c.StepState
	back     bool
}

// want is what a row must be now, and put what it becomes.
func (t turn) want(r undoRowRow) *string { return pick(t.back, r.After, r.Before) }
func (t turn) put(r undoRowRow) *string  { return pick(t.back, r.Before, r.After) }

func pick(first bool, a, b *string) *string {
	if first {
		return a
	}
	return b
}

// turnStep undoes or redoes the library rows of one step, in one
// transaction, whole or not at all.
func (l *Library) turnStep(ctx context.Context, step c.StepID, t turn) (c.UndoResult, error) {
	var res c.UndoResult
	err := l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		// Rows come back in an order the foreign keys may not like midway.
		if _, err := tx.ExecContext(ctx, "PRAGMA defer_foreign_keys = ON"); err != nil {
			return err
		}
		rows, err := stepRows(ctx, tx, step, t)
		if err != nil {
			return err
		}
		plan, err := planTurn(ctx, tx, rows, t)
		if err != nil {
			return err
		}
		res = plan.result()
		if plan.conflict {
			res.State, res.Reason = c.StepBlocked, c.UndoChanged
			return setState(ctx, tx, step, c.StepBlocked, c.UndoChanged, 0)
		}
		if err := plan.write(ctx, tx); err != nil {
			return err
		}
		res.State = t.to
		return setState(ctx, tx, step, t.to, "", undoneAt(t, l.clock()))
	})
	return res, err
}

func undoneAt(t turn, now time.Time) int64 {
	if t.back {
		return nanos(now)
	}
	return 0
}

// stepRows reads the library rows of a step that is in the state the turn
// starts from, in the order the turn writes them.
func stepRows(ctx context.Context, tx bun.Tx, step c.StepID, t turn) ([]undoRowRow, error) {
	ok, err := tx.NewSelect().Model((*undoStepRow)(nil)).Where("id = ?", int64(step)).
		Where("state = ?", string(t.from)).Where("undoable").Exists(ctx)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, c.ErrNoRow
	}
	order := "ord"
	if t.back {
		order = "ord DESC"
	}
	var rows []undoRowRow
	err = tx.NewSelect().Model(&rows).Where("step_id = ?", int64(step)).Where("tbl <> ?", pathTable).Order(order).Scan(ctx)
	return rows, err
}

func setState(ctx context.Context, tx bun.Tx, step c.StepID, state c.StepState, reason string, undone int64) error {
	_, err := tx.NewUpdate().Model((*undoStepRow)(nil)).Set("state = ?", string(state)).Set("reason = ?", reason).
		Set("undone_at = ?", undone).Where("id = ?", int64(step)).Exec(ctx)
	return err
}

// planned is one row to write back, and what it becomes: nil is no row.
type planned struct {
	table undoTable
	key   string
	put   *string
}

// turnPlan is what a turn will write, checked first.
type turnPlan struct {
	rows     []planned
	files    map[c.FileID]bool
	gone     map[c.FileID]bool
	tables   []string
	found    []int64 // the sequences whose steps the turn may take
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

// planTurn checks every row against what it must be now. A row of a file
// that is gone is left out; any other row that is not as the step left it
// is a conflict, unless both are the merge's own. The rows of sequences,
// which the finder writes too, are planned by foundTurn.
func planTurn(ctx context.Context, tx bun.Tx, rows []undoRowRow, t turn) (turnPlan, error) {
	p := turnPlan{files: map[c.FileID]bool{}, gone: map[c.FileID]bool{}}
	seqs := newFoundTurn(tx, rows, t)
	for _, r := range rows {
		table, ok := undoTables[r.Tbl]
		if !ok {
			return p, errors.New("undo: a row of an unknown table " + r.Tbl)
		}
		files, err := table.fileIDs(r.Key)
		if err != nil {
			return p, err
		}
		if lost, err := goneFiles(ctx, tx, files, p.gone); err != nil || lost {
			if err != nil {
				return p, err
			}
			continue
		}
		now, err := currentRow(ctx, tx, table, r.Key)
		if err != nil {
			return p, err
		}
		put, does, err := t.put(r), turnWrites, error(nil)
		if want := t.want(r); seqs.has(r.Tbl) {
			put, does, err = seqs.plan(ctx, r, now)
		} else if !sameRow(now, want) && (!table.isSoft(now) || !table.isSoft(want)) {
			does = turnConflicts
		}
		if err != nil {
			return p, err
		}
		if does == turnLeaves {
			continue
		}
		p.conflict = p.conflict || does == turnConflicts
		p.rows = append(p.rows, planned{table: table, key: r.Key, put: put})
		p.note(table.name, files)
	}
	p.found = seqs.touched
	return p, nil
}

// note records the table and the files a row belongs to.
func (p *turnPlan) note(table string, files []c.FileID) {
	if !slices.Contains(p.tables, table) {
		p.tables = append(p.tables, table)
	}
	for _, f := range files {
		p.files[f] = true
	}
}

// goneFiles says whether one of the files has no row any more, and keeps
// it in gone.
func goneFiles(ctx context.Context, tx bun.Tx, files []c.FileID, gone map[c.FileID]bool) (bool, error) {
	lost := false
	for _, f := range files {
		if gone[f] {
			lost = true
			continue
		}
		ok, err := exists(ctx, tx, "files", int64(f))
		if err != nil {
			return false, err
		}
		if !ok {
			gone[f], lost = true, true
		}
	}
	return lost, nil
}

// sameRow says whether the row now is the row wanted. A row logged before
// a column was added lacks it; the row now matches while its value there
// is still a zero, the default every added column has (review 2026-12-11).
func sameRow(now, want *string) bool {
	if now == nil || want == nil {
		return now == nil && want == nil
	}
	return *now == *want || sameButAdded(*now, *want)
}

// sameButAdded says whether the row now has every column of want with the
// same value, and a zero in each column want lacks.
func sameButAdded(now, want string) bool {
	var n, w map[string]json.RawMessage
	if json.Unmarshal([]byte(now), &n) != nil || json.Unmarshal([]byte(want), &w) != nil {
		return false
	}
	for col, v := range w {
		if nv, ok := n[col]; !ok || string(nv) != string(v) {
			return false
		}
	}
	for col, v := range n {
		if _, ok := w[col]; !ok && !zeroJSON[string(v)] {
			return false
		}
	}
	return true
}

// zeroJSON are the values of a column added with a zero default.
var zeroJSON = map[string]bool{"0": true, "0.0": true, `""`: true, "null": true}

// currentRow is a tracked row as the triggers write it; nil when there is
// none.
func currentRow(ctx context.Context, tx bun.Tx, t undoTable, key string) (*string, error) {
	cond, args := t.keyArgs(key)
	var out string
	err := tx.NewSelect().TableExpr("?", bun.Ident(t.name)).ColumnExpr("?", t.jsonOf()).Where(cond, args...).Limit(1).Scan(ctx, &out)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// write puts every planned row as the turn has it. A suggested sequence
// left with fewer than two steps goes.
func (p turnPlan) write(ctx context.Context, tx bun.Tx) error {
	for _, r := range p.rows {
		if err := writeRow(ctx, tx, r.table, r.key, r.put); err != nil {
			return err
		}
	}
	return dropShortFound(ctx, tx, p.found)
}

// writeRow makes a tracked row what value says: no row for nil, else its
// columns from the JSON. Whether the row is there is read again: a cascade
// of this turn may have removed it.
func writeRow(ctx context.Context, tx bun.Tx, t undoTable, key string, value *string) error {
	cond, args := t.keyArgs(key)
	if value == nil {
		_, err := tx.NewDelete().TableExpr("?", bun.Ident(t.name)).Where(cond, args...).Exec(ctx)
		return err
	}
	now, err := currentRow(ctx, tx, t, key)
	switch {
	case err != nil:
		return err
	case now != nil || t.partial:
		return updateRow(ctx, tx, t, *value, cond, args)
	}
	return insertRow(ctx, tx, t, *value)
}

// updateRow sets the row's columns the JSON holds; a column it lacks, one
// added after the row was logged, keeps what the row has.
func updateRow(ctx context.Context, tx bun.Tx, t undoTable, value, cond string, args []any) error {
	cols := logged(value, t.settable())
	if len(cols) == 0 {
		return nil
	}
	q := tx.NewUpdate().TableExpr("?", bun.Ident(t.name))
	for _, col := range cols {
		q = q.Set("? = json_extract(?, ?)", bun.Ident(col), value, "$."+col)
	}
	_, err := q.Where(cond, args...).Exec(ctx)
	return err
}

// insertRow inserts the row the JSON holds; a column it lacks, one added
// after the row was logged, takes the column's default.
func insertRow(ctx context.Context, tx bun.Tx, t undoTable, value string) error {
	have := logged(value, t.cols)
	cols := make([]string, len(have))
	vals := make([]string, len(have))
	args := []any{bun.Ident(t.name)}
	for i, col := range have {
		cols[i] = "?"
		args = append(args, bun.Ident(col))
	}
	for i, col := range have {
		vals[i] = "json_extract(?, ?)"
		args = append(args, value, "$."+col)
	}
	query := "INSERT INTO ? (" + strings.Join(cols, ", ") + ") VALUES (" + strings.Join(vals, ", ") + ")"
	_, err := tx.NewRaw(query, args...).Exec(ctx)
	return err
}

// logged are those of the columns the logged row holds, in their order: a
// row logged before a column was added lacks it (review 2026-12-11). A row
// that is not a JSON object keeps them all, for the write to refuse.
func logged(value string, cols []string) []string {
	var row map[string]json.RawMessage
	if err := json.Unmarshal([]byte(value), &row); err != nil {
		return cols
	}
	return slices.DeleteFunc(slices.Clone(cols), func(col string) bool {
		_, ok := row[col]
		return !ok
	})
}
