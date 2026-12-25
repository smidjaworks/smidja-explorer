package memlib

import (
	"context"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
)

// The store methods that are a step of undo: each runs its change through
// inStep (undo.go).

func (l *Library) SetNote(_ context.Context, step c.StepID, id c.FileID, note string) error {
	return l.inStep(step, func() error { return l.setNote(id, note) })
}

func (l *Library) SetDirsNsfw(_ context.Context, step c.StepID, ids []c.DirID, on bool) (err error) {
	defer l.changes.Told(c.AreaFiles, &err)
	return l.inStep(step, func() error { return l.setDirsNsfw(ids, on) })
}

func (l *Library) LabelBatch(_ context.Context, step c.StepID, id c.BatchID, label string) (err error) {
	defer l.changes.Told(c.AreaBatches, &err)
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

func (l *Library) MergeTags(_ context.Context, step c.StepID, from, into c.TagID) (err error) {
	defer l.changes.Told(c.AreaTags|c.AreaSuggestions|c.AreaReview|l.nsfwArea(into), &err)
	return l.inStep(step, func() error { return l.mergeTags(from, into) })
}

func (l *Library) DeleteTag(_ context.Context, step c.StepID, tag c.TagID) (err error) {
	defer l.changes.Told(c.AreaTags|c.AreaSuggestions|c.AreaReview, &err)
	return l.inStep(step, func() error { return l.deleteTag(tag) })
}

func (l *Library) DeleteEmptyTags(_ context.Context, step c.StepID, only []c.TagID) (_ []c.TagID, err error) {
	defer l.changes.Told(c.AreaTags, &err)
	return stepped(l, step, func() ([]c.TagID, error) { return l.deleteEmptyTags(only) })
}

func (l *Library) SetNotDuplicate(_ context.Context, step c.StepID, p c.TagPair) error {
	return l.inStep(step, func() error { return l.setNotDuplicate(p) })
}

func (l *Library) SetState(_ context.Context, step c.StepID, files []c.FileID, tag c.TagID, s c.TagState) (err error) {
	defer l.changes.Told(c.AreaTags|c.AreaSuggestions|l.nsfwArea(tag), &err)
	return l.inStep(step, func() error { return l.setState(files, tag, s) })
}

func (l *Library) TakeOff(_ context.Context, step c.StepID, files []c.FileID, tag c.TagID) (err error) {
	defer l.changes.Told(c.AreaTags|c.AreaSuggestions|l.nsfwArea(tag), &err)
	return l.inStep(step, func() error { return l.takeOff(files, tag) })
}

func (l *Library) SetTagDescription(_ context.Context, step c.StepID, tag c.TagID, text string) error {
	return l.inStep(step, func() error { return l.setTagDescription(tag, text) })
}

func (l *Library) SetTagLinks(_ context.Context, step c.StepID, tag c.TagID, links []c.TagLink) error {
	return l.inStep(step, func() error { return l.setTagLinks(tag, links) })
}

func (l *Library) SetTagMedia(_ context.Context, step c.StepID, tag c.TagID, media c.TagMedia) error {
	return l.inStep(step, func() error { return l.setTagMedia(tag, media) })
}

func (l *Library) SettleTags(_ context.Context, step c.StepID, files []c.FileID, decisions []c.TagDecision) (err error) {
	defer l.changes.Told(c.AreaTags|c.AreaSuggestions|c.AreaReview|l.nsfwArea(tagsOf(decisions)...), &err)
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

func (l *Library) MergeDuplicate(_ context.Context, step c.StepID, removed, kept c.FileID) (err error) {
	defer l.changes.Told(c.AreaAll, &err)
	return l.inStep(step, func() error { return l.mergeDuplicate(removed, kept) })
}

// tagsOf are the tags the decisions are about.
func tagsOf(decisions []c.TagDecision) []c.TagID {
	return conv.Map(decisions, func(d c.TagDecision) c.TagID { return d.Tag })
}
