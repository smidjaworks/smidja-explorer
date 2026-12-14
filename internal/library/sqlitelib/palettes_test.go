package sqlitelib

import (
	"cmp"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/palette"
	"reflib/internal/sqlitedb/dbtest"
	"reflib/internal/testkit"
)

// A colour searched for reads the cells near it through the index of the
// colours alone, once for the query, not the colours of each file.
func TestAColourIsReadThroughItsCells(t *testing.T) {
	t.Parallel()
	l := open(t)
	red, _ := palette.FromHex("#ff0000")
	sel, err := l.matching(c.Query{WholeLibrary: true, Colours: []c.ColourTerm{{Lab: red}}})
	testkit.Must(t, err)
	plan := planOf(t, l, sel)
	if strings.Contains(plan, "CORRELATED") {
		t.Errorf("the colours are read for each file:\n%s", plan)
	}
	wantPlan(t, plan, "USING COVERING INDEX palette_colours_cell (cell=? AND share>?)")
}

// randomPalette is up to palette.Most colours of sRGB, their shares
// adding up to 1000, the largest first.
func randomPalette(r *rand.Rand) c.Palette {
	p := c.Palette{Version: palette.Version}
	left := 1000
	for i := range 1 + r.IntN(palette.Most) {
		share := left
		if i < palette.Most-1 {
			share = min(left, 100+r.IntN(500))
		}
		if share <= 0 {
			break
		}
		left -= share
		p.Swatches = append(p.Swatches, c.Swatch{
			Lab: palette.FromRGB(uint8(r.IntN(256)), uint8(r.IntN(256)), uint8(r.IntN(256))), Share: share,
		})
	}
	slices.SortStableFunc(p.Swatches, func(x, y c.Swatch) int { return cmp.Compare(y.Share, x.Share) })
	return p
}

// putPalettes writes a palette for each file at once, as the job would
// one by one.
func putPalettes(t *testing.T, l *Library, ids []c.FileID, r *rand.Rand) {
	t.Helper()
	heads := make([]paletteRow, 0, len(ids))
	var rows []paletteColourRow
	for _, id := range ids {
		heads = append(heads, paletteRow{FileID: int64(id), Version: palette.Version})
		for rank, s := range randomPalette(r).Swatches {
			rows = append(rows, paletteColourRow{
				FileID: int64(id), Rank: rank, L: s.L, A: s.A, B: s.B, Share: s.Share, Cell: palette.Cell(s.Lab),
			})
		}
	}
	const chunk = 2000
	for at := 0; at < len(heads); at += chunk {
		part := heads[at:min(at+chunk, len(heads))]
		_, err := l.db.NewInsert().Model(&part).Exec(ctx)
		testkit.Must(t, err)
	}
	for at := 0; at < len(rows); at += chunk {
		part := rows[at:min(at+chunk, len(rows))]
		_, err := l.db.NewInsert().Model(&part).Exec(ctx)
		testkit.Must(t, err)
	}
}

// The colour queries over a whole library of 150,000 images with random
// palettes (ADR 0057): a colour, two, a colour with a word, and "like this
// palette". It prints timings and fails only on a wrong count.
func TestColoursOfAWholeLibrary(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("skipped with -short")
	}
	const n = 150_000
	l := open(t)
	dir := filepath.Join(t.TempDir(), "big")
	testkit.Must(t, l.UpsertScan(ctx, dir, manyImages(n)))
	d, err := l.EnsureDir(ctx, dir)
	testkit.Must(t, err)
	testkit.Must(t, l.SetLibrary(ctx, d.ID, true))
	ids, err := l.QueryIDs(ctx, c.Query{WholeLibrary: true})
	testkit.Must(t, err)
	if len(ids) != n {
		t.Fatalf("listed %d files, want %d", len(ids), n)
	}
	r := rand.New(rand.NewPCG(7, 7))
	dbtest.Timed(t, "palettes written", n, func() { putPalettes(t, l, ids, r) })
	colour := func(hex string) c.ColourTerm {
		v, _ := palette.FromHex(hex)
		return c.ColourTerm{Lab: v}
	}
	queries := map[string]c.Query{
		"red":                {WholeLibrary: true, Colours: []c.ColourTerm{colour("#ff0000")}},
		"grey":               {WholeLibrary: true, Colours: []c.ColourTerm{colour("#808080")}},
		"red and blue":       {WholeLibrary: true, Colours: []c.ColourTerm{colour("#ff0000"), colour("#0000ff")}},
		"red, a word":        {WholeLibrary: true, Colours: []c.ColourTerm{colour("#ff0000")}, Words: []c.SearchWord{{Text: "pic"}}},
		"red, newest first":  {WholeLibrary: true, Colours: []c.ColourTerm{colour("#ff0000")}, Order: []c.SortBy{{Key: c.SortCreated}}},
		"not red, by name":   {WholeLibrary: true, Colours: []c.ColourTerm{{Lab: colour("#ff0000").Lab, Negated: true}}, Order: []c.SortBy{{Key: c.SortName, Ascending: true}}},
		"red, in the folder": {Dirs: []c.DirID{d.ID}, Recursive: true, InLibrary: true, Colours: []c.ColourTerm{colour("#ff0000")}},
	}
	for name, q := range queries {
		var got []c.FileID
		dbtest.Timed(t, name, 0, func() {
			got, err = l.QueryIDs(ctx, q)
			testkit.Must(t, err)
		})
		t.Logf("%-36s %8d files", name, len(got))
		if len(got) == 0 || len(got) == n {
			t.Errorf("%s found %d of %d", name, len(got), n)
		}
	}
	asked := randomPalette(rand.New(rand.NewPCG(1, 1)))
	var hits []c.PaletteHit
	dbtest.Timed(t, "like this palette", 0, func() {
		hits, err = l.PalettesLike(ctx, asked, c.Query{WholeLibrary: true}, 200)
		testkit.Must(t, err)
	})
	if len(hits) != 200 {
		t.Errorf("like this palette found %d", len(hits))
	}
}
