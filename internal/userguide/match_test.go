package userguide

import (
	"reflect"
	"testing"
)

func TestSpansMatchTheStartOfWordsWithoutCaseOrDiacritics(t *testing.T) {
	cases := []struct {
		typed, text string
		want        []Span
	}{
		{"undo", "Undo and redo", []Span{{0, 4, []int{0}}}},
		{"kos", "Přesun do koše", []Span{{10, 13, []int{0}}}},
		{"KOŠ", "kos", []Span{{0, 3, []int{0}}}},
		{"do", "undo", nil},
		{"ctrl+z", "Press Ctrl and Z, not zoom", []Span{{6, 10, []int{0}}, {15, 16, []int{1}}}},
		{"to top", "Back to top", []Span{{5, 7, []int{0}}, {8, 11, []int{0, 1}}}},
		{"tags tag", "Tags, a tag", []Span{{0, 4, []int{0, 1}}, {8, 11, []int{1}}}},
		{"undo undo", "Undo", []Span{{0, 4, []int{0}}}},
		{"", "anything", nil},
	}
	for _, c := range cases {
		if got := ParseQuery(c.typed).Spans(c.text); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q in %q: %v, want %v", c.typed, c.text, got, c.want)
		}
	}
}

func TestSpansCountUTF16(t *testing.T) {
	// 😀 is two UTF-16 units: the match after it starts at 3, as the UI counts.
	got := ParseQuery("tag").Spans("😀 tag")
	if want := []Span{{3, 6, []int{0}}}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestCalloutTone(t *testing.T) {
	if tone, title := calloutTone("Caution: your answers are kept"); tone != ToneCaution || title != "Your answers are kept" {
		t.Errorf("got %q %q", tone, title)
	}
	if tone, _ := calloutTone("Warning"); tone != "" {
		t.Errorf("Warning is no callout, got %q", tone)
	}
}

func TestPhrasesCountTheWordsInTheirOrder(t *testing.T) {
	q := ParseQuery("ctrl+z")
	if n := q.Phrases("Press Ctrl+Z, or Ctrl and then Z, or Ctrl + Z"); n != 2 {
		t.Errorf("got %d, want 2", n)
	}
	for typed, text := range map[string]string{"back to top": "The button Back to top", "tag tags": "to tag tags"} {
		if n := ParseQuery(typed).Phrases(text); n != 1 {
			t.Errorf("%q in %q: %d, want 1", typed, text, n)
		}
	}
	if n := ParseQuery("to top").Phrases("top top"); n != 0 {
		t.Errorf("the start of a word is no whole word before the next: %d", n)
	}
}
