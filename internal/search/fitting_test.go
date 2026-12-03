package search

import (
	"reflect"
	"testing"
)

func described(texts ...string) Document {
	d := Document{{Column: ColName, Field: FieldName, Text: "knight.png"}}
	for _, t := range texts {
		d = append(d, Part{Column: ColCaption, Field: FieldDescribed, Text: t})
	}
	return d
}

func TestFittingIsTheDescriptionsSentenceWithTheMostWordsSearched(t *testing.T) {
	d := described("A knight stands on a hill. The low sun lights a torn banner behind him. Painted loosely.")
	hit, ok := Fitting(d, "a torn banner at dusk in the low sun")
	if !ok || hit.Field != FieldDescribed || hit.Excerpt != "The low sun lights a torn banner behind him." {
		t.Fatalf("hit %+v %v", hit, ok)
	}
	var words []string
	for _, m := range hit.Marks {
		words = append(words, hit.Excerpt[m.Start:m.End])
	}
	if want := []string{"low", "sun", "torn", "banner"}; !reflect.DeepEqual(words, want) {
		t.Errorf("marked %q, want %q: the words that say nothing are not marked", words, want)
	}
}

func TestFittingLooksInEveryDescriptionAndTiesGoToTheFirst(t *testing.T) {
	d := described("A red knight.", "A red banner. A red knight.")
	if hit, _ := Fitting(d, "red knight"); hit.Excerpt != "A red knight." || len(hit.Marks) != 2 {
		t.Errorf("hit %+v", hit)
	}
	if hit, _ := Fitting(d, "banner"); hit.Excerpt != "A red banner." {
		t.Errorf("hit %+v, want the second description's sentence", hit)
	}
}

func TestADescriptionSharingNoWordGivesItsFirstSentence(t *testing.T) {
	hit, ok := Fitting(described("A cat sleeps. It is grey."), "a castle at night")
	if !ok || hit.Excerpt != "A cat sleeps." || len(hit.Marks) != 0 {
		t.Errorf("hit %+v %v", hit, ok)
	}
}

func TestAFileWithoutADescriptionHasNoFittingSentence(t *testing.T) {
	if _, ok := Fitting(Document{{Column: ColName, Field: FieldName, Text: "a knight.png"}}, "knight"); ok {
		t.Error("a name is no description")
	}
}

func TestSentencesSplitAtTheirEndsOnly(t *testing.T) {
	got := sentencesOf("Version 1.5 of it. Is it? Yes!\nDone")
	if want := []string{"Version 1.5 of it.", "Is it?", "Yes!", "Done"}; !reflect.DeepEqual(got, want) {
		t.Errorf("%q", got)
	}
}
