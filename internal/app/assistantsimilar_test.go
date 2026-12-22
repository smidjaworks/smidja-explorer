package app

import (
	"slices"
	"testing"

	"reflib/internal/conv"
	"reflib/internal/mcp"

	c "reflib/internal/contracts"
)

// The files with a palette like one's come nearest first, the file itself
// left out, and never one held back, however near its colours are.
func TestAnAssistantFindsByPaletteOnlyWhatItMaySee(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	r.scan(t, r.root, "a.png", "b.png", "near.png", "far.png", "unread.png")
	for name, l := range map[string]int{"a.png": 600, "b.png": 600, "c.png": 600, "near.png": 605, "far.png": 640} {
		must(t, r.k.Lib.SetPalette(tctx, r.ids[name], c.Palette{
			Version: 1, Swatches: []c.Swatch{{Lab: c.Lab{L: l, A: 200, B: 100}, Share: 1000}},
		}))
	}
	a := NewAssistant(r.k)
	for limit, want := range map[int][]string{0: {"Refs/near.png", "Refs/far.png"}, 1: {"Refs/near.png"}} {
		got, err := a.Similar(tctx, mcp.SimilarArgs{File: "Refs/a.png", By: "palette", Limit: limit})
		must(t, err)
		if names := conv.Map(got.Files, func(f mcp.SimilarFile) string { return f.Path }); !slices.Equal(names, want) {
			t.Errorf("limit %d: %v, want %v", limit, names, want)
		}
		if limit == 0 && len(got.Files) == 2 && got.Files[0].Likeness <= got.Files[1].Likeness {
			t.Errorf("likeness %v, then %v; want it falling", got.Files[0].Likeness, got.Files[1].Likeness)
		}
	}
	for _, refused := range []struct {
		args mcp.SimilarArgs
		code string
	}{
		{mcp.SimilarArgs{File: "Refs/unread.png", By: "palette"}, mcp.CodeUnavailable},
		{mcp.SimilarArgs{File: "Refs/b.png", By: "palette"}, mcp.CodeNotFound},
		{mcp.SimilarArgs{File: "Refs/a.png", By: "name"}, mcp.CodeInvalid},
	} {
		if _, err := a.Similar(tctx, refused.args); mcpCode(err) != refused.code {
			t.Errorf("%+v: %v, want %s", refused.args, err, refused.code)
		}
	}
}
