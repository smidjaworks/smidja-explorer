package app

import (
	"path/filepath"
	"testing"

	c "reflib/internal/contracts"
)

// suggest puts a tag suggested on files, as the merge writes one.
func (r *assistantRig) suggest(t *testing.T, tag c.TagID, names ...string) {
	t.Helper()
	var out []c.MergeOutput
	for _, n := range names {
		f := r.ids[n]
		out = append(out, c.MergeOutput{File: f, Result: c.MergeResult{Assignments: []c.TagAssignment{
			{File: f, Tag: tag, State: c.TagSuggested, Confidence: 0.6, Producers: []string{"tagger"}},
		}}})
	}
	_, err := r.k.Lib.SaveMerges(tctx, out)
	must(t, err)
}

// An assistant lists the suggestions it may see, never those of a file
// or a tag the owner keeps from it, and its answer settles one (ADR 0028).
func TestAnAssistantListsAndAnswersTheSuggestionsItMaySee(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	r.scan(t, r.root, "a.png", "b.png", "d.png")
	cat, secret := r.tag(t, "cat"), r.tag(t, "secret")
	// b.png carries secret and c.png is in the private folder: both kept.
	r.suggest(t, cat, "b.png", "c.png", "d.png")
	r.suggest(t, secret, "a.png") // a.png is then kept too
	page, code := r.call(t, "list_suggestions", map[string]any{})
	if code != "" {
		t.Fatalf("list_suggestions: %s", code)
	}
	list, _ := page["suggestions"].([]any)
	if len(list) != 1 || page["total"] != float64(1) {
		t.Fatalf("suggestions %+v; want only cat on d.png", page)
	}
	one, _ := list[0].(map[string]any)
	if one["tag"] != "cat" {
		t.Errorf("the suggestion %+v", one)
	}
	if _, code := r.call(t, "list_suggestions", map[string]any{"tag": "secret"}); code == "" {
		t.Error("a tag kept from the assistant was listed")
	}
	file, _ := one["file"].(map[string]any)
	path, _ := file["path"].(string)
	if _, code := r.call(t, "answer_suggestions", map[string]any{"files": []string{path}, "tag": "cat", "accept": true}); code != "" {
		t.Fatalf("answer_suggestions: %s", code)
	}
	as, err := r.k.Lib.Assignments(tctx, r.ids["d.png"])
	must(t, err)
	if len(as) != 1 || as[0].Tag != cat || as[0].State != c.TagConfirmed {
		t.Errorf("d.png after the answer: %+v", as)
	}
	private := filepath.Join(r.root, "private", "c.png")
	if _, code := r.call(t, "answer_suggestions", map[string]any{"files": []string{private}, "tag": "cat", "accept": true}); code == "" {
		t.Error("a file kept from the assistant was answered")
	}
}
