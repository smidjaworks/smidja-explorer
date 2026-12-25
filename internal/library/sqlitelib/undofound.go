package sqlitelib

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
)

// How a turn plans the rows of sequences (ADR 0046 §3). The finder writes
// some of them outside the log: the suggested sequences with their steps,
// and the steps offered to a confirmed one. Whose a step is, is not in its
// row but in its sequence's state, so these rows are planned together:
//
//   - a row the finder's before and after the step never blocks a turn: it
//     is written over what the finder wrote since, and left as it is when
//     it is the owner's by now, who confirmed it;
//   - a step the turn gives back to the owner may take a file from a
//     suggestion made since;
//   - a suggested step whose sequence is gone, or confirmed without it, is
//     not put back: the finder finds it again.
//
// Any other row is checked as every row is.

// The tables of sequences the finder writes.
const (
	tableSequences = "sequences"
	tableSteps     = "sequence_steps"
)

// turnDoes is what a turn does with one row.
type turnDoes int

const (
	turnWrites    turnDoes = iota
	turnLeaves             // the row stays as it is now
	turnConflicts          // the row changed since: the whole turn is blocked
)

// foundTurn plans the rows of sequences of one turn.
type foundTurn struct {
	tx     bun.Tx
	t      turn
	logged map[int64]undoRowRow // the step's rows of sequences, by ID
	// touched are the sequences whose steps the turn may take or put back.
	touched []int64
}

func newFoundTurn(tx bun.Tx, rows []undoRowRow, t turn) *foundTurn {
	f := &foundTurn{tx: tx, t: t, logged: map[int64]undoRowRow{}}
	for _, r := range rows {
		if r.Tbl == tableSequences {
			f.logged[fromJSON[seqKey](r.Key).ID] = r
		}
	}
	return f
}

// seqKey is the key of a sequence, and seqCols what is read of its row.
type (
	seqKey struct {
		ID int64 `json:"id"`
	}
	seqCols struct {
		State string `json:"state"`
	}
	stepCols struct {
		SequenceID int64 `json:"sequence_id"`
		Offered    int   `json:"offered"`
	}
)

func (f *foundTurn) has(table string) bool { return table == tableSequences || table == tableSteps }

// plan says what the turn does with a row that is now as given, and what
// the row becomes.
func (f *foundTurn) plan(ctx context.Context, r undoRowRow, now *string) (*string, turnDoes, error) {
	if r.Tbl == tableSequences {
		return f.t.put(r), f.sequence(r, now), nil
	}
	return f.step(ctx, r, now)
}

// sequence plans the row of a sequence.
func (f *foundTurn) sequence(r undoRowRow, now *string) turnDoes {
	want, put := f.t.want(r), f.t.put(r)
	f.touched = append(f.touched, fromJSON[seqKey](r.Key).ID)
	switch {
	case foundState(stateOf(want)) && foundState(stateOf(put)):
		if !foundState(stateOf(now)) {
			return turnLeaves
		}
	case !sameRow(now, want):
		return turnConflicts
	}
	return turnWrites
}

// step plans the row of a step.
func (f *foundTurn) step(ctx context.Context, r undoRowRow, now *string) (*string, turnDoes, error) {
	want, put := f.t.want(r), f.t.put(r)
	var found [3]bool // now, want, put: the finder's, or no row
	for i, side := range []struct {
		row   *string
		state func(context.Context, int64) (string, error)
	}{{now, f.stateNow}, {want, f.stateWanted}, {put, f.statePut}} {
		var err error
		if found[i], err = f.foundStep(ctx, side.row, side.state); err != nil {
			return nil, turnConflicts, err
		}
	}
	switch isNow, isWant, isPut := found[0], found[1], found[2]; {
	case isWant && isPut && !isNow:
		return nil, turnLeaves, nil
	case !sameRow(now, want) && (!isNow || !isWant):
		return nil, turnConflicts, nil
	case put == nil:
		return nil, turnWrites, nil
	default:
		return f.fits(ctx, put, isPut)
	}
}

// fits is the step to put back once its sequence is as the turn leaves it.
// The finder's own is none when the sequence is gone, or the owner's by
// now without it; the owner's cannot be put back into one that is gone.
func (f *foundTurn) fits(ctx context.Context, put *string, found bool) (*string, turnDoes, error) {
	step := fromJSON[stepCols](*put)
	state, err := f.stateAfter(ctx, step.SequenceID)
	switch {
	case err != nil:
		return nil, turnConflicts, err
	case found && (state == "" || step.Offered == 0 && !foundState(state)):
		return nil, turnWrites, nil
	case state == "":
		return nil, turnConflicts, nil
	}
	return put, turnWrites, nil
}

// foundStep says whether a step's row is the finder's, or no row: offered,
// or of a sequence suggested as state has it.
func (f *foundTurn) foundStep(ctx context.Context, row *string, state func(context.Context, int64) (string, error)) (bool, error) {
	if row == nil {
		return true, nil
	}
	step := fromJSON[stepCols](*row)
	f.touched = append(f.touched, step.SequenceID)
	if step.Offered != 0 {
		return true, nil
	}
	s, err := state(ctx, step.SequenceID)
	return s == string(c.SequenceSuggested), err
}

// stateNow is the state of a sequence now; "" when there is none.
func (f *foundTurn) stateNow(ctx context.Context, id int64) (string, error) {
	var state string
	err := f.tx.NewSelect().Model((*sequenceRow)(nil)).Column("state").Where("id = ?", id).Scan(ctx, &state)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return state, err
}

// stateWanted and statePut are the state a sequence has beside the rows
// the turn starts from, and beside those it puts: the step's own row says
// it, or, when the step did not write it, the sequence now.
func (f *foundTurn) stateWanted(ctx context.Context, id int64) (string, error) {
	if r, ok := f.logged[id]; ok {
		return stateOf(f.t.want(r)), nil
	}
	return f.stateNow(ctx, id)
}

func (f *foundTurn) statePut(ctx context.Context, id int64) (string, error) {
	if r, ok := f.logged[id]; ok {
		return stateOf(f.t.put(r)), nil
	}
	return f.stateNow(ctx, id)
}

// stateAfter is the state a sequence has once the turn is done: the one
// put, unless the owner's by now is left.
func (f *foundTurn) stateAfter(ctx context.Context, id int64) (string, error) {
	now, err := f.stateNow(ctx, id)
	if r, ok := f.logged[id]; ok && err == nil {
		want, put := stateOf(f.t.want(r)), stateOf(f.t.put(r))
		if !foundState(want) || !foundState(put) || foundState(now) {
			return put, nil
		}
	}
	return now, err
}

// stateOf is the state in a sequence's row; "" for no row.
func stateOf(row *string) string {
	if row == nil {
		return ""
	}
	return fromJSON[seqCols](*row).State
}

// foundState says whether a sequence of the state is the finder's to
// write; "", no sequence, is.
func foundState(state string) bool { return state == "" || state == string(c.SequenceSuggested) }

// dropShortFound deletes those of the sequences that are suggested and
// left with fewer than two steps by a turn.
func dropShortFound(ctx context.Context, tx bun.Tx, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	list, err := json.Marshal(ids)
	if err != nil {
		return fmt.Errorf("undo: the sequences touched: %w", err)
	}
	_, err = tx.NewDelete().Model((*sequenceRow)(nil)).Where("sq.id IN (SELECT value FROM json_each(?))", string(list)).
		Where("sq.state = ?", string(c.SequenceSuggested)).
		Where("(SELECT count(*) FROM sequence_steps AS s WHERE s.sequence_id = sq.id) < 2").Exec(ctx)
	return err
}
