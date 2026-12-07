package app

import (
	"context"

	c "reflib/internal/contracts"

	"reflib/internal/conv"
)

// The undo's ties to the rest of the app (ADR 0069 step 18): how the
// features turn their own steps, and what they are told after an undo or
// a redo of rows.

// useUndo makes the undo over the base and fills its table of turns.
func (k *Core) useUndo() {
	k.Undoing = NewUndoing(k.Base)
	k.RenameAt = k.renameAt
	k.Turns = Turns{
		Steps: map[string]StepTurn{stepDupesRemove: k.turnRemoval, stepDupesKeepOnly: k.turnRemoval},
		Files: map[string]FileTurn{stepMetadata: k.turnMetadata},
		Rows: map[string]RowsTurn{
			stepRoleRule: func(ctx context.Context, st c.Step, _ bool) { k.roleRuleTurned(ctx, st) },
			stepSplit:    k.splitTurned,
		},
		Tables: []TablesTurn{
			{Tables: []string{"tags", "aliases", "ignored_names", "tag_not_duplicates", "file_tags"}, Turned: k.tagsTurned},
			{Tables: []string{"face_apart", "tag_faces"}, Turned: func(context.Context, c.UndoResult, map[string]bool) { k.faceGroupsTurned() }},
			{Tables: []string{"lookalike_dismissed"}, Turned: func(context.Context, c.UndoResult, map[string]bool) { k.lookalikeAnswersTurned() }},
			{Tables: []string{"tags", "file_tags", "tag_faces"}, Turned: func(context.Context, c.UndoResult, map[string]bool) { k.examplesTurned() }},
			{Turned: func(context.Context, c.UndoResult, map[string]bool) { k.indexChanged() }},
		},
	}
}

// splitTurned has a split of a tag done again checked again.
func (k *Core) splitTurned(ctx context.Context, st c.Step, back bool) {
	if !back {
		logError("redo: Check again of a split", k.splitRedone(ctx, st))
	}
}

// tagsTurned tells the views what an undo or a redo of the tags or the
// files' tags changed, and has the files it touched merged again.
func (k *Core) tagsTurned(ctx context.Context, res c.UndoResult, tables map[string]bool) {
	if tables["tags"] || tables["aliases"] || tables["ignored_names"] || tables["tag_not_duplicates"] {
		k.TagsChanged.Reset()
		logError("undo: Check again of a split undone", k.dropStaleRechecks(ctx))
		logError("undo: the merge after a change of the vocabulary", k.Lib.MarkAllMergeDue(ctx))
		logError("undo: the merge", k.vocabularyChanged(ctx, nil, nil))
		return
	}
	k.TagsChanged.Add(conv.Plain(res.Files)...)
	logError("undo: the merge", k.Lib.MarkMergeDue(ctx, res.Files, true))
	k.MergeDue()
}

// examplesTurned has the tags an undo or a redo marked due fitted again
// soon, as the change itself does: the store marks a tag whose examples,
// answers for faces or switch Recognise by face were written back, and
// the loops are woken here (ADR 0065 §7). The scheduler looks again too:
// a switch back on has its examples looked at.
func (k *Core) examplesTurned() {
	k.faceLeft.forget()
	if k.Classifier != nil {
		k.Classifier.Kick()
	}
	if k.Describe != nil {
		k.Describe.Kick()
	}
}
