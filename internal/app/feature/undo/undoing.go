package undo

import (
	"context"

	"reflib/internal/api"
	"reflib/internal/app/base"

	c "reflib/internal/contracts"
)

// Undoing is the undo and the file log (ADR 0046 §3, ADR 0050, ADR 0069
// step 18): the one line of steps UndoService walks, the turns of the
// steps of files on disk, and FileLogService. How the other features'
// steps are turned, and what they are told after an undo, is in Turns,
// which the assembly fills.
type Undoing struct {
	*base.Base
	// Turns are how the features turn their own steps; the assembly fills
	// them.
	Turns Turns
	// RenameAt renames the file or folder of a path's row, which must be at
	// from, as the browse renames it; the assembly sets it.
	RenameAt func(ctx context.Context, p c.PathChange, from, name string) error
	// CarryAt has the folder at to take what the one at from has, whose
	// files go there one by one; made says it was made for them. The
	// assembly sets it (the browse's CarryBack).
	CarryAt func(ctx context.Context, from, to string, made bool)
	// fileLog is the file log's row in the settings (UseFileLog); nil in
	// tests that do not need it.
	fileLog *fileLog
}

// NewUndoing is the undo over the base, its turns empty.
func NewUndoing(b *base.Base) *Undoing { return &Undoing{Base: b} }

// Turns are how the features turn their own steps and what they are told
// after an undo or a redo: one table, filled by the assembly.
type Turns struct {
	// Steps turn a step of files and rows whole, by its action, in place
	// of the turns of files: the duplicates' removal of copies.
	Steps map[string]StepTurn
	// Files turn a step of files by its action, before the undo's own
	// turns of renames, new folders, deletes, moves and copies: the
	// metadata files'.
	Files map[string]FileTurn
	// Rows are told after the store turned a step of rows of their action:
	// the roles' rules, the split of a tag.
	Rows map[string]RowsTurn
	// Again are asked before the store does a step of rows of their action
	// again: what must hold before its rows are back. An error refuses the
	// redo.
	Again map[string]RowsAgain
	// Tables are told, in order, after an undo or a redo of rows wrote one
	// of their tables.
	Tables []TablesTurn
}

// StepTurn undoes (back) or does again a whole step.
type StepTurn func(ctx context.Context, st c.Step, back bool) (api.UndoResult, error)

// FileTurn undoes (back) or does again the files of a step.
type FileTurn func(ctx context.Context, st c.Step, paths []c.PathChange, back bool) (api.UndoResult, error)

// RowsTurn is told that the store undid (back) or did again a step of rows.
type RowsTurn func(ctx context.Context, st c.Step, back bool)

// RowsAgain is asked before the store does a step of rows again.
type RowsAgain func(ctx context.Context, st c.Step) error

// TablesTurn is told when an undo or a redo of rows wrote one of Tables;
// with no Tables, after every one. tables are all the tables it wrote.
type TablesTurn struct {
	Tables []string
	Turned func(ctx context.Context, res c.UndoResult, tables map[string]bool)
}

// wrote says whether the tables written include one of t's; any with none
// named.
func (t TablesTurn) wrote(tables map[string]bool) bool {
	if len(t.Tables) == 0 {
		return true
	}
	for _, name := range t.Tables {
		if tables[name] {
			return true
		}
	}
	return false
}
