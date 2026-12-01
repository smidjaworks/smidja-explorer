// Package changes is the part of contracts.ChangeStore both libraries share
// (ADR 0051 §2): the sequence of the writes and the function told of each.
package changes

import (
	"sync/atomic"

	c "reflib/internal/contracts"
)

// Teller tells the function set by OnChange of each committed write. The
// zero value tells no one.
type Teller struct {
	seq atomic.Uint64
	fn  atomic.Pointer[func(c.Change)]
}

// OnChange sets the function told; nil tells no one.
func (t *Teller) OnChange(fn func(c.Change)) {
	if fn == nil {
		t.fn.Store(nil)
		return
	}
	t.fn.Store(&fn)
}

// Tell tells of one committed write that changed the areas; a write that
// changed none tells nothing.
func (t *Teller) Tell(areas c.Area) {
	if areas == 0 {
		return
	}
	seq := t.seq.Add(1)
	if fn := t.fn.Load(); fn != nil {
		(*fn)(c.Change{Seq: seq, Areas: areas})
	}
}

// Told tells the areas when the write's error is nil. A method defers it
// with its named error, so it tells after the method's transaction
// committed and its locks are released.
func (t *Teller) Told(areas c.Area, err *error) {
	if *err == nil {
		t.Tell(areas)
	}
}

// ToldAs is Told with areas the method learns as it writes.
func (t *Teller) ToldAs(areas *c.Area, err *error) {
	t.Told(*areas, err)
}
