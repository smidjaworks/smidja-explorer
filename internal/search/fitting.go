package search

import (
	"strings"
	"unicode/utf8"
)

// The description's sentence that fits a sentence searched by meaning
// (board 86, "From the description"): the vectors say a file fits, not
// where; Go shows the sentence of its description that shares the most
// words with the one searched, those words marked. The descriptions are in
// English, as the model writes them (ADR 0008), so the words that say
// nothing are English ones.

// minFitRunes is the shortest word that counts.
const minFitRunes = 3

// plainWords say nothing of a picture: they are not counted nor marked.
var plainWords = map[string]bool{
	"the": true, "and": true, "with": true, "from": true, "that": true, "this": true, "into": true,
	"onto": true, "over": true, "under": true, "for": true, "are": true, "its": true, "his": true,
	"her": true, "their": true, "has": true, "have": true, "was": true, "were": true, "which": true,
	"while": true, "who": true, "there": true, "some": true, "one": true, "two": true, "out": true,
}

// Fitting is the sentence of the file's descriptions that shares the most
// words with the sentence searched, as a Hit of FieldDescribed with those
// words marked; ties go to the first. A description that shares none gives
// its first sentence unmarked. ok is false when the file has none.
func Fitting(d Document, sentence string) (hit Hit, ok bool) {
	keys := fitKeys(sentence)
	best, bestCount := "", -1
	var bestMarks []Span
	for _, p := range d {
		if p.Column != ColCaption || p.Field != FieldDescribed {
			continue
		}
		for _, s := range sentencesOf(p.Text) {
			marks, count := keyMarks(s, keys)
			if count > bestCount {
				best, bestCount, bestMarks = s, count, marks
			}
		}
	}
	if bestCount < 0 {
		return Hit{}, false
	}
	return excerpt(FieldDescribed, best, bestMarks, Line), true
}

// fitKeys are the keys of the words of a sentence that count.
func fitKeys(sentence string) map[string]bool {
	out := map[string]bool{}
	for _, k := range Keys(sentence) {
		if utf8.RuneCountInString(k) >= minFitRunes && !plainWords[k] {
			out[k] = true
		}
	}
	return out
}

// keyMarks is where the keys occur in a text, and how many of them do.
func keyMarks(text string, keys map[string]bool) ([]Span, int) {
	var marks []Span
	found := map[string]bool{}
	for _, t := range IndexTokens(text) {
		if keys[t.Key] {
			marks = append(marks, Span{t.Start, t.End})
			found[t.Key] = true
		}
	}
	return joinSpans(marks), len(found)
}

// sentencesOf splits a text after each full stop, question or exclamation
// mark that ends a sentence, trimmed; empty ones are left out.
func sentencesOf(text string) []string {
	var out []string
	start := 0
	for i, r := range text {
		if r != '.' && r != '!' && r != '?' {
			continue
		}
		next := i + 1
		if next < len(text) && text[next] != ' ' && text[next] != '\n' {
			continue // "1.5", "e.g."
		}
		out = appendTrimmed(out, text[start:next])
		start = next
	}
	return appendTrimmed(out, text[start:])
}

func appendTrimmed(out []string, s string) []string {
	if s = strings.TrimSpace(s); s != "" {
		out = append(out, s)
	}
	return out
}
