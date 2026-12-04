package sequences

import (
	"context"
	"errors"
	"reflect"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/sequences/seqtest"
)

func TestFindersAreJoined(t *testing.T) {
	first := seqtest.Fake{Called: "first", At: 1, Signals: "post", Sets: [][]c.FileID{{1, 2}, {3, 4}}}
	second := seqtest.Fake{Called: "second", At: 2, Signals: "post,likeness", Sets: [][]c.FileID{{2, 1}, {4, 5}, {6, 7}}}
	var pics []Picture
	for id := range c.FileID(8) {
		pics = append(pics, Picture{SequenceInput: c.SequenceInput{ID: id + 1}})
	}
	got, err := FindAll(context.Background(), []c.SequenceFinder{first, second}, pics, never)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(files(unjoined(got)), [][]c.FileID{{1, 2}, {3, 4}, {6, 7}}) {
		t.Fatalf("joined %v; want the same set once, the first's of two meeting, and the second's own", files(unjoined(got)))
	}
	refs := Refs([]c.SequenceFinder{first, second})
	if !reflect.DeepEqual(got[0].With, refs) || got[0].FoundBy != "post,likeness" || got[0].Name != "set 1" {
		t.Errorf("the same set by both: %+v", got[0])
	}
	if !reflect.DeepEqual(got[1].With, refs[:1]) || !reflect.DeepEqual(got[2].With, refs[1:]) {
		t.Errorf("found with: %+v, %+v", got[1].With, got[2].With)
	}
}

func TestAFinderErrorStopsThemAll(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := FindAll(ctx, []c.SequenceFinder{Rules{}}, nil, never)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("err %v", err)
	}
}

// unjoined are the sequences of the joined.
func unjoined(js []Joined) []Found {
	out := make([]Found, len(js))
	for i, j := range js {
		out[i] = j.FoundSequence
	}
	return out
}
