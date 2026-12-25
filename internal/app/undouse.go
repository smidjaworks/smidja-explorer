package app

import (
	"context"
	"slices"

	"reflib/internal/app/feature/metafiles"

	"reflib/internal/app/feature/browse"
	"reflib/internal/app/feature/duplicates"
	"reflib/internal/app/feature/undo"
	c "reflib/internal/contracts"

	"reflib/internal/conv"
)

// The undo's ties to the rest of the app (ADR 0069 step 18): how the
// features turn their own steps, and what they are told after an undo or
// a redo of rows.

// The tables of the library an undo writes that more than one feature is
// told of.
const (
	tableTags     = "tags"
	tableFileTags = "file_tags"
	tableTagFaces = "tag_faces"
)

// vocabularyTables are the tables of the vocabulary the merge reads: an undo
// that writes one has every view read its tags again and every file merged
// again.
var vocabularyTables = []string{tableTags, "aliases", "character_series", "ignored_names", "tag_not_duplicates"}

// useUndo makes the undo over the base and fills its table of turns.
func (k *Core) useUndo() {
	k.Undoing = undo.NewUndoing(k.Base)
	k.RenameAt = k.RenameRowAt
	k.CarryAt = k.CarryBack
	k.Turns = undo.Turns{
		Steps: map[string]undo.StepTurn{
			duplicates.StepRemove: k.turnRemoval, duplicates.StepKeepOnly: k.turnRemoval, duplicates.StepKeepSuggested: k.turnRemoval,
			browse.StepRemoveLibrary: k.turnLibraryRemove, browse.StepLeaveOut: k.turnLeaveOut,
		},
		Files: map[string]undo.FileTurn{metafiles.StepMetadata: k.Metafiles.TurnMetadata},
		Rows: map[string]undo.RowsTurn{
			stepRoleRule: func(ctx context.Context, st c.Step, _ bool) { k.roleRuleTurned(ctx, st) },
			stepSplit:    k.splitTurned,
		},
		Again: map[string]undo.RowsAgain{
			stepSplit: k.splitAgain,
			stepMerge: k.mergeAgain, stepKindMerge: k.mergeAgain, stepMergeMany: k.mergeAgain,
		},
		Tables: []undo.TablesTurn{
			{Tables: append(slices.Clone(vocabularyTables), tableFileTags), Turned: k.tagsTurned},
			{Tables: []string{"dirs", tableTags, tableFileTags}, Turned: k.nsfwTurned},
			{Tables: []string{"tag_pictures", "tag_links"}, Turned: func(context.Context, c.UndoResult, map[string]bool) { k.TagsChanged.Reset() }},
			{Tables: []string{"face_apart", "face_hidden", tableTagFaces}, Turned: func(context.Context, c.UndoResult, map[string]bool) { k.faceGroupsTurned() }},
			{Tables: []string{"face_marks"}, Turned: func(ctx context.Context, res c.UndoResult, _ map[string]bool) { k.facesMarksTurned(ctx, res) }},
			{Tables: []string{"lookalike_dismissed"}, Turned: func(context.Context, c.UndoResult, map[string]bool) { k.lookalikeAnswersTurned() }},
			{Tables: []string{tableTags, tableFileTags, tableTagFaces}, Turned: func(context.Context, c.UndoResult, map[string]bool) { k.examplesTurned() }},
			{Tables: []string{"evidence"}, Turned: func(_ context.Context, res c.UndoResult, _ map[string]bool) { k.touched(res.Files...) }},
			{Turned: func(context.Context, c.UndoResult, map[string]bool) { k.IndexChanged() }},
		},
	}
}

// splitTurned has a split of a tag done again checked again, and the tag it
// made again never sent when the old one is not.
func (k *Core) splitTurned(ctx context.Context, st c.Step, back bool) {
	if !back {
		logError("redo: the never-send rules of a split", k.splitAgain(ctx, st))
		logError("redo: Check again of a split", k.splitRedone(ctx, st))
	}
}

// tagsTurned tells the views what an undo or a redo of the tags or the
// files' tags changed, and has the files it touched merged again.
func (k *Core) tagsTurned(ctx context.Context, res c.UndoResult, tables map[string]bool) {
	if slices.ContainsFunc(vocabularyTables, func(t string) bool { return tables[t] }) {
		k.TagsChanged.Reset()
		logError("undo: Check again of a split undone", k.dropStaleRechecks(ctx))
		logError("undo: the merge after a change of the vocabulary", k.Lib.MarkAllMergeDue(ctx))
		logError("undo: the merge", k.vocabularyChanged(ctx, nil, nil))
		k.peopleChanged(ctx)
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
