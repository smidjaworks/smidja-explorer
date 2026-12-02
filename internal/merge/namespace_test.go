package merge

import (
	"testing"

	c "reflib/internal/contracts"
)

// A namespace in a tag's text is read as the read of sources reads it:
// the name after it trimmed, and nothing after it no namespace at all.
func TestANamespaceInTheTextStatesTheKind(t *testing.T) {
	got := rawTags(sidecar(t, "txt", raw("artist: beta "), raw("artist:"), raw("re:zero")))
	want := []struct {
		text string
		kind c.TagType
	}{{"beta", c.TagArtist}, {"artist:", ""}, {"re:zero", ""}}
	if len(got) != len(want) {
		t.Fatalf("observations %+v", got)
	}
	for i, w := range want {
		if got[i].Text != w.text || got[i].kind != w.kind {
			t.Errorf("%d: %q of kind %q, want %q of kind %q", i, got[i].Text, got[i].kind, w.text, w.kind)
		}
	}
}
