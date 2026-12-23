package blocks

import (
	"strings"
	"testing"
)

// A status is one state in words: kept as sent when it fits, mended with
// its path named when a part does not, and left out without its words.
func TestAStatusIsOneStateInWords(t *testing.T) {
	t.Parallel()
	const signedIn = `{"type":"status","tone":"idle","text":"Signed in","detail":"as example_artist","action":{"id":"out","label":"Sign out"}}`
	v, ps := checked(t, view(signedIn), testEnv(PlaceTab))
	if len(ps) != 0 || len(v.Blocks) != 1 {
		t.Fatalf("a whole status: %d blocks, %v", len(v.Blocks), ps)
	}
	s, ok := v.Blocks[0].(*Status)
	if !ok || s.Tone != "idle" || s.Text != "Signed in" || s.Detail != "as example_artist" || s.Action == nil || s.Action.ID != "out" {
		t.Fatalf("got %#v", v.Blocks[0])
	}
	for _, tc := range []struct {
		what, block, path string
		mended            func(*Status) bool // nil: left out
	}{
		{"another tone", `{"type":"status","tone":"loud","text":"On"}`, "blocks[0].tone", func(s *Status) bool { return s.Tone == "" && s.Text == "On" }},
		{"words too long", `{"type":"status","text":"` + strings.Repeat("x", 61) + `"}`, "blocks[0].text", func(s *Status) bool { return s.Text == strings.Repeat("x", 59)+"…" }},
		{"an action that is none", `{"type":"status","text":"On","action":{"id":"No id","label":"L"}}`, "blocks[0].action.id", func(s *Status) bool { return s.Action == nil && s.Text == "On" }},
		{"no words", `{"type":"status","tone":"error","detail":"why"}`, "blocks[0].text", nil},
		{"words of control characters", `{"type":"status","text":"\u0001\t "}`, "blocks[0].text", nil},
		{"words that are no text", `{"type":"status","text":3}`, "blocks[0].text", nil},
	} {
		v, ps := checked(t, view(tc.block), testEnv(PlaceTab))
		wantProblem(t, ps, tc.path)
		if kept := len(v.Blocks) == 1; kept != (tc.mended != nil) {
			t.Errorf("%s: kept %v", tc.what, kept)
		} else if kept && !tc.mended(v.Blocks[0].(*Status)) {
			t.Errorf("%s: %#v", tc.what, v.Blocks[0])
		}
	}
}
