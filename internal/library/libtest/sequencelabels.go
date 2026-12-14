package libtest

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// The labelled pairs of sequences (ADR 0061 §3).

var sequenceLabelTests = map[string]func(*testing.T, Store){
	"SequenceLabelsAreKeptInOrder":         testSequenceLabelsAreKeptInOrder,
	"BadSequenceLabelsAreRefusedWholly":    testBadSequenceLabelsAreRefusedWholly,
	"SequenceLabelsFollowTheirAnswersUndo": testSequenceLabelsFollowTheirAnswersUndo,
	"SequenceLabelsGoWithTheirFiles":       testSequenceLabelsGoWithTheirFiles,
}

func labels(t *testing.T, l Store) []c.SequenceLabel {
	t.Helper()
	got, err := l.SequenceLabels(ctx)
	testkit.Must(t, err)
	return got
}

func testSequenceLabelsAreKeptInOrder(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	in := []c.SequenceLabel{
		{A: b, B: a, Same: true, Source: c.LabelConfirm, At: t0, Finder: "rules@3", Features: `{"features":[1,0]}`},
		{A: a, B: cc, Source: c.LabelNotStep, Missed: true, At: t0},
	}
	testkit.Must(t, l.RecordSequenceLabels(ctx, 0, in))
	want := []c.SequenceLabel{
		{A: min(a, b), B: max(a, b), Same: true, Source: c.LabelConfirm, At: t0, Finder: "rules@3", Features: `{"features":[1,0]}`},
		{A: min(a, cc), B: max(a, cc), Source: c.LabelNotStep, Missed: true, At: t0, Features: "{}"},
	}
	got := labels(t, l)
	if len(got) != 2 {
		t.Fatalf("labels: %+v", got)
	}
	for i := range got {
		if !got[i].At.Equal(want[i].At) {
			t.Errorf("label %d at %v; want %v", i, got[i].At, want[i].At)
		}
		got[i].At = want[i].At
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("labels:\n got %+v\nwant %+v", got, want)
	}
}

func testBadSequenceLabelsAreRefusedWholly(t *testing.T, l Store) {
	a, b, _ := fill(t, l)
	ok := c.SequenceLabel{A: a, B: b, Same: true, Source: c.LabelAdd, At: t0}
	if err := l.RecordSequenceLabels(ctx, 0, []c.SequenceLabel{ok, {A: a, B: 999, Source: c.LabelAdd, At: t0}}); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("an unknown file: %v", err)
	}
	if err := l.RecordSequenceLabels(ctx, 0, []c.SequenceLabel{ok, {A: a, B: a, Source: c.LabelAdd, At: t0}}); !errors.Is(err, c.ErrBadSequence) {
		t.Errorf("a pair of one file: %v", err)
	}
	if got := labels(t, l); len(got) != 0 {
		t.Errorf("kept %+v", got)
	}
}

func testSequenceLabelsFollowTheirAnswersUndo(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	id := makeSeq(t, l, "s", steps(a, b, cc))
	step := newStep(t, l, "sequence.not_sequence")
	testkit.Must(t, l.RejectSequence(ctx, step, id))
	testkit.Must(t, l.RecordSequenceLabels(ctx, step, []c.SequenceLabel{
		{A: a, B: b, Source: c.LabelNotSequence, At: t0}, {A: a, B: cc, Source: c.LabelNotSequence, At: t0},
	}))
	if got := labels(t, l); len(got) != 2 {
		t.Fatalf("labels: %+v", got)
	}
	res, err := l.UndoStep(ctx, step)
	testkit.Must(t, err)
	if got := labels(t, l); len(got) != 0 || res.State != c.StepUndone {
		t.Errorf("undone, the labels stay: %+v", got)
	}
	_, err = l.RedoStep(ctx, step)
	testkit.Must(t, err)
	if got := labels(t, l); len(got) != 2 || got[0].Source != c.LabelNotSequence {
		t.Errorf("done again: %+v", got)
	}
}

func testSequenceLabelsGoWithTheirFiles(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	testkit.Must(t, l.RecordSequenceLabels(ctx, 0, []c.SequenceLabel{
		{A: a, B: b, Same: true, Source: c.LabelMakeSequence, At: t0}, {A: b, B: cc, Same: true, Source: c.LabelMakeSequence, At: t0},
	}))
	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{a}, t0))
	_, err := l.PurgeDeleted(ctx, t0.Add(time.Hour))
	testkit.Must(t, err)
	if got := labels(t, l); len(got) != 1 || got[0].A != min(b, cc) {
		t.Errorf("after the file went: %+v", got)
	}
}
