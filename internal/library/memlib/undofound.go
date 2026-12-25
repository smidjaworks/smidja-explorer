package memlib

import (
	"maps"
	"reflect"

	c "reflib/internal/contracts"
)

// How a turn plans the rows of sequences, which the finder writes too, as
// sqlitelib's undofound.go. Every method here runs with mu held.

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
	l      *Library
	back   bool
	logged map[c.SequenceID]memRow
	// touched are the sequences whose steps the turn may take or put back.
	touched map[c.SequenceID]bool
}

func (l *Library) newFoundTurn(rows []memRow, back bool) *foundTurn {
	f := &foundTurn{l: l, back: back, logged: map[c.SequenceID]memRow{}, touched: map[c.SequenceID]bool{}}
	for _, r := range rows {
		if id, ok := r.key.(c.SequenceID); ok && r.table == tableSequences {
			f.logged[id] = r
		}
	}
	return f
}

func (f *foundTurn) has(table string) bool { return table == tableSequences || table == tableSteps }

// plan says what the turn does with a row that is now as given, and what
// the row becomes.
func (f *foundTurn) plan(r memRow, now any) (any, turnDoes) {
	want, put := pick(f.back, r.after, r.before), pick(f.back, r.before, r.after)
	if r.table == tableSteps {
		return f.step(now, want, put)
	}
	if id, ok := r.key.(c.SequenceID); ok {
		f.touched[id] = true
	}
	switch {
	case foundState(stateOf(want)) && foundState(stateOf(put)):
		if !foundState(stateOf(now)) {
			return nil, turnLeaves
		}
	case !reflect.DeepEqual(now, want):
		return nil, turnConflicts
	}
	return put, turnWrites
}

// step plans the row of a step.
func (f *foundTurn) step(now, want, put any) (any, turnDoes) {
	isNow, isWant, isPut := f.foundStep(now, f.stateNow), f.foundStep(want, f.stateWanted), f.foundStep(put, f.statePut)
	switch {
	case isWant && isPut && !isNow:
		return nil, turnLeaves
	case !reflect.DeepEqual(now, want) && (!isNow || !isWant):
		return nil, turnConflicts
	}
	st, ok := put.(memSeqStep)
	if !ok {
		return nil, turnWrites
	}
	state := f.stateAfter(st.Seq)
	switch {
	case isPut && (state == "" || !st.Offered && !foundState(state)):
		return nil, turnWrites
	case state == "":
		return nil, turnConflicts
	}
	return put, turnWrites
}

// foundStep says whether a step's row is the finder's, or no row.
func (f *foundTurn) foundStep(row any, state func(c.SequenceID) c.SequenceState) bool {
	st, ok := row.(memSeqStep)
	if !ok {
		return true
	}
	f.touched[st.Seq] = true
	return st.Offered || state(st.Seq) == c.SequenceSuggested
}

// stateNow is the state of a sequence now; "" when there is none.
func (f *foundTurn) stateNow(id c.SequenceID) c.SequenceState { return f.l.sequences[id].State }

// stateWanted and statePut are the state a sequence has beside the rows
// the turn starts from, and beside those it puts.
func (f *foundTurn) stateWanted(id c.SequenceID) c.SequenceState {
	if r, ok := f.logged[id]; ok {
		return stateOf(pick(f.back, r.after, r.before))
	}
	return f.stateNow(id)
}

func (f *foundTurn) statePut(id c.SequenceID) c.SequenceState {
	if r, ok := f.logged[id]; ok {
		return stateOf(pick(f.back, r.before, r.after))
	}
	return f.stateNow(id)
}

// stateAfter is the state a sequence has once the turn is done.
func (f *foundTurn) stateAfter(id c.SequenceID) c.SequenceState {
	now := f.stateNow(id)
	if _, ok := f.logged[id]; ok {
		want, put := f.stateWanted(id), f.statePut(id)
		if !foundState(want) || !foundState(put) || foundState(now) {
			return put
		}
	}
	return now
}

// stateOf is the state in a sequence's row; "" for no row.
func stateOf(row any) c.SequenceState {
	s, _ := row.(memSequence)
	return s.State
}

// foundState says whether a sequence of the state is the finder's to
// write; "", no sequence, is.
func foundState(state c.SequenceState) bool { return state == "" || state == c.SequenceSuggested }

// settleFound drops the steps of sequences a turn removed, as SQLite's
// cascade does, and the suggested ones it left with fewer than two steps.
func (l *Library) settleFound(touched map[c.SequenceID]bool) {
	maps.DeleteFunc(l.seqSteps, func(_ c.FileID, st memSeqStep) bool {
		_, ok := l.sequences[st.Seq]
		return touched[st.Seq] && !ok
	})
	for id := range touched {
		if l.sequences[id].State == c.SequenceSuggested {
			l.dropShort(id)
		}
	}
}
