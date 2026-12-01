package memlib

import (
	"context"

	c "reflib/internal/contracts"
)

// The store methods that are a step of undo: each runs its change through
// inStep (undo.go).

func (l *Library) SetNote(_ context.Context, step c.StepID, id c.FileID, note string) error {
	return l.inStep(step, func() error { return l.setNote(id, note) })
}

func (l *Library) LabelBatch(_ context.Context, step c.StepID, id c.BatchID, label string) error {
	return l.inStep(step, func() error { return l.labelBatch(id, label) })
}

func (l *Library) PutTag(_ context.Context, step c.StepID, t c.Tag) (c.TagID, error) {
	return stepped(l, step, func() (c.TagID, error) { return l.putTag(t) })
}

func (l *Library) PutAlias(_ context.Context, step c.StepID, a c.Alias) error {
	return l.inStep(step, func() error { return l.putAlias(a) })
}

func (l *Library) CheckAlias(_ context.Context, step c.StepID, text string) error {
	return l.inStep(step, func() error { return l.checkAlias(text) })
}

func (l *Library) SetSeries(_ context.Context, step c.StepID, character c.TagID, series []c.TagID) error {
	return l.inStep(step, func() error { return l.setSeries(character, series) })
}

func (l *Library) DeleteAlias(_ context.Context, step c.StepID, text string) error {
	return l.inStep(step, func() error { return l.deleteAlias(text) })
}

func (l *Library) MergeTags(_ context.Context, step c.StepID, from, into c.TagID) error {
	return l.inStep(step, func() error { return l.mergeTags(from, into) })
}

func (l *Library) DeleteTag(_ context.Context, step c.StepID, tag c.TagID) error {
	return l.inStep(step, func() error { return l.deleteTag(tag) })
}

func (l *Library) DeleteEmptyTags(_ context.Context, step c.StepID) ([]c.TagID, error) {
	return stepped(l, step, l.deleteEmptyTags)
}

func (l *Library) SetNotDuplicate(_ context.Context, step c.StepID, p c.TagPair) error {
	return l.inStep(step, func() error { return l.setNotDuplicate(p) })
}

func (l *Library) SetState(_ context.Context, step c.StepID, files []c.FileID, tag c.TagID, s c.TagState) error {
	return l.inStep(step, func() error { return l.setState(files, tag, s) })
}

func (l *Library) TakeOff(_ context.Context, step c.StepID, files []c.FileID, tag c.TagID) error {
	return l.inStep(step, func() error { return l.takeOff(files, tag) })
}

func (l *Library) SetTagDescription(_ context.Context, step c.StepID, tag c.TagID, text string) error {
	return l.inStep(step, func() error { return l.setTagDescription(tag, text) })
}

func (l *Library) SettleTags(_ context.Context, step c.StepID, files []c.FileID, decisions []c.TagDecision) error {
	return l.inStep(step, func() error { return l.settleTags(files, decisions) })
}

func (l *Library) SetIgnored(_ context.Context, step c.StepID, key string, ignored bool) error {
	return l.inStep(step, func() error { return l.setIgnored(key, ignored) })
}

func (l *Library) AnswerDuplicates(_ context.Context, step c.StepID, files []c.FileID, answer c.DuplicateAnswer) error {
	return l.inStep(step, func() error { return l.answerDuplicates(files, answer) })
}

func (l *Library) AnswerCopy(_ context.Context, step c.StepID, file c.FileID, others []c.FileID, answer c.DuplicateAnswer) error {
	return l.inStep(step, func() error { return l.answerCopy(file, others, answer) })
}

func (l *Library) MergeDuplicate(_ context.Context, step c.StepID, removed, kept c.FileID) error {
	return l.inStep(step, func() error { return l.mergeDuplicate(removed, kept) })
}
