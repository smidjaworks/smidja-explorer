package libtest

import (
	"errors"
	"reflect"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/palette"
	"reflib/internal/testkit"
)

// The palettes (ADR 0057).

var paletteTests = map[string]func(*testing.T, Store){
	"PaletteIsKeptAndReplaced":          testPaletteIsKeptAndReplaced,
	"UnpalettedListsImagesNewestFirst":  testUnpalettedListsImagesNewestFirst,
	"AColourSearchFindsTheNearColours":  testAColourSearchFindsTheNearColours,
	"PalettesLikeAreTheMostAlikeFirst":  testPalettesLikeAreTheMostAlikeFirst,
	"APaletteGoesWithItsFile":           testAPaletteGoesWithItsFile,
	"AColourIsCountedLikeAnyOtherTerms": testAColourIsCountedLikeAnyOtherTerms,
	"BestMatchByColourIsTheMostCover":   testBestMatchByColourIsTheMostCover,
	"APaletteGoesWhenTheContentChanges": testAPaletteGoesWhenTheContentChanges,
}

// A file whose content changed loses its palette, so the palette job
// makes it again from the new thumbnail (review GS-1).
func testAPaletteGoesWhenTheContentChanges(t *testing.T, l Store) {
	libraryDir(t, l, "/lib")
	id := hashed(t, l, "/lib", "a.png", 10, "", 0)
	testkit.Must(t, l.SetPalette(ctx, id, pal(t, "#ff0000", 1000)))
	testkit.Must(t, l.UpsertScan(ctx, p("/lib"), []c.ScanEntry{entry("a.png", 20, t0)}))
	got, err := l.Palettes(ctx, []c.FileID{id})
	testkit.Must(t, err)
	if len(got) != 0 {
		t.Errorf("the old palette stays: %+v", got)
	}
	testkit.Must(t, l.SetProbe(ctx, id, c.ProbeInfo{Width: 4, Height: 3}))
	testkit.Same(t, "made again", unpalettedIDs(t, l, palette.Version), []c.FileID{id})
	red := query(t, l, c.Query{Colours: []c.ColourTerm{{Lab: lab(t, "#ff0000")}}, Order: oldestFirst})
	testkit.Same(t, "the old colours searched", red, []c.FileID{})
}

// "Best match" with colours and no words puts first the files where the
// colours searched cover most: the least cover of the colours, a near
// shade adding to it; ties by the ID, as every order.
func testBestMatchByColourIsTheMostCover(t *testing.T, l Store) {
	libraryDir(t, l, "/lib")
	little := coloured(t, l, "little.png", pal(t, "#ffffff", 900, "#ff0000", 100))
	most := coloured(t, l, "most.png", pal(t, "#ff0000", 800, "#0000ff", 200))
	shades := coloured(t, l, "shades.png", pal(t, "#ff0000", 450, "#dc143c", 400, "#ffffff", 150))
	half := coloured(t, l, "half.png", pal(t, "#ff0000", 500, "#0000ff", 500))
	red := func(negated bool) c.ColourTerm { return c.ColourTerm{Lab: lab(t, "#ff0000"), Negated: negated} }
	blue := c.ColourTerm{Lab: lab(t, "#0000ff")}
	best := []c.SortBy{{Key: c.SortMatch}}
	testkit.Same(t, "red", query(t, l, c.Query{Colours: []c.ColourTerm{red(false)}, Order: best}), []c.FileID{shades, most, half, little})
	testkit.Same(t, "red, least first", query(t, l, c.Query{Colours: []c.ColourTerm{red(false)}, Order: []c.SortBy{{Key: c.SortMatch, Ascending: true}}}),
		[]c.FileID{little, half, most, shades})
	testkit.Same(t, "red and blue", query(t, l, c.Query{Colours: []c.ColourTerm{red(false), blue}, Order: best}), []c.FileID{half, most})
	testkit.Same(t, "not red: the default order", query(t, l, c.Query{Colours: []c.ColourTerm{red(true)}, Order: best}), []c.FileID{})
	testkit.Same(t, "no colour: the default order", query(t, l, c.Query{Dirs: nil, Order: best}), []c.FileID{half, shades, most, little})
}

// lab is the colour of a hex code.
func lab(t *testing.T, hex string) c.Lab {
	t.Helper()
	v, ok := palette.FromHex(hex)
	if !ok {
		t.Fatalf("%q is not a colour", hex)
	}
	return v
}

// pal is a palette of the current version: hex codes and their shares.
func pal(t *testing.T, colours ...any) c.Palette {
	t.Helper()
	p := c.Palette{Version: palette.Version, Swatches: []c.Swatch{}}
	for i := 0; i+1 < len(colours); i += 2 {
		hex, _ := colours[i].(string)
		share, _ := colours[i+1].(int)
		p.Swatches = append(p.Swatches, c.Swatch{Lab: lab(t, hex), Share: share})
	}
	return p
}

// coloured lists an image in /lib, read by the worker, with its palette.
func coloured(t *testing.T, l Store, name string, p c.Palette) c.FileID {
	t.Helper()
	id := hashed(t, l, "/lib", name, 10, "", 0)
	testkit.Must(t, l.SetPalette(ctx, id, p))
	return id
}

func testPaletteIsKeptAndReplaced(t *testing.T, l Store) {
	libraryDir(t, l, "/lib")
	id := hashed(t, l, "/lib", "a.png", 10, "", 0)
	other := hashed(t, l, "/lib", "b.png", 10, "", 0)
	first := pal(t, "#ff0000", 700, "#ffffff", 300)
	testkit.Must(t, l.SetPalette(ctx, id, first))
	got, err := l.Palettes(ctx, []c.FileID{id, other})
	testkit.Must(t, err)
	if want := map[c.FileID]c.Palette{id: first}; !reflect.DeepEqual(got, want) {
		t.Errorf("stored %+v, want %+v", got, want)
	}
	none := c.Palette{Version: palette.Version + 1, Swatches: []c.Swatch{}}
	testkit.Must(t, l.SetPalette(ctx, id, none))
	got, err = l.Palettes(ctx, []c.FileID{id})
	testkit.Must(t, err)
	if want := map[c.FileID]c.Palette{id: none}; !reflect.DeepEqual(got, want) {
		t.Errorf("replaced by none: %+v, want %+v", got, want)
	}
	if err := l.SetPalette(ctx, 9999, first); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("a palette of no file: %v, want ErrNoRow", err)
	}
}

// unpalettedIDs lists the files with no palette of the version, by pages
// of two.
func unpalettedIDs(t *testing.T, l Store, version int) []c.FileID {
	t.Helper()
	out := []c.FileID{}
	before := c.FileID(0)
	for {
		page, err := l.Unpaletted(ctx, version, []string{"png", "jpg"}, before, 2)
		testkit.Must(t, err)
		out = append(out, fileIDs(page)...)
		if len(page) < 2 {
			return out
		}
		before = page[len(page)-1].ID
	}
}

func testUnpalettedListsImagesNewestFirst(t *testing.T, l Store) {
	libraryDir(t, l, "/lib")
	a := hashed(t, l, "/lib", "a.png", 10, "", 0)
	scanOne(t, l, "/lib", "unread.png", 10, "") // no thumbnail yet
	b := hashed(t, l, "/lib/sub", "b.jpg", 10, "", 0)
	hashed(t, l, "/lib", "c.psd", 10, "", 0) // no extension asked for
	testkit.Must(t, l.UpsertScan(ctx, p("/lib"), []c.ScanEntry{{Name: "v.png", Kind: c.KindVideo, Size: 4, CreatedAt: t0, ModifiedAt: t0}}))
	hashed(t, l, "/visited", "x.png", 10, "", 0)
	gone(t, l, hashed(t, l, "/lib", "lost.png", 10, "", 0))
	deleted := hashed(t, l, "/lib", "bin.png", 10, "", 0)
	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{deleted}, t0))
	d := hashed(t, l, "/lib", "d.png", 10, "", 0)
	testkit.Same(t, "newest first", unpalettedIDs(t, l, palette.Version), []c.FileID{d, b, a})
	testkit.Must(t, l.SetPalette(ctx, b, pal(t, "#00ff00", 1000)))
	testkit.Same(t, "one has its palette", unpalettedIDs(t, l, palette.Version), []c.FileID{d, a})
	testkit.Same(t, "another version", unpalettedIDs(t, l, palette.Version+1), []c.FileID{d, b, a})
	n, err := l.CountUnpaletted(ctx, palette.Version, []string{"png", "jpg"})
	testkit.Must(t, err)
	if n != 2 {
		t.Errorf("counted %d, want 2", n)
	}
	if none, err := l.Unpaletted(ctx, palette.Version, nil, 0, 0); err != nil || len(none) != 0 {
		t.Errorf("no extension listed %v, %v", fileIDs(none), err)
	}
}

func testAColourSearchFindsTheNearColours(t *testing.T, l Store) {
	libraryDir(t, l, "/lib")
	red := coloured(t, l, "red.png", pal(t, "#ff0000", 800, "#ffffff", 200))
	crimson := coloured(t, l, "crimson.png", pal(t, "#ffffff", 600, "#dc143c", 400))
	blue := coloured(t, l, "blue.png", pal(t, "#0000ff", 1000))
	speck := coloured(t, l, "speck.png", pal(t, "#0000ff", 960, "#ff0000", palette.MinShare-10))
	orange := coloured(t, l, "orange.png", pal(t, "#ff8000", 1000))
	plain := hashed(t, l, "/lib", "plain.png", 10, "", 0) // no palette yet
	colour := func(hex string, negated bool) c.ColourTerm {
		return c.ColourTerm{Lab: lab(t, hex), Negated: negated}
	}
	found := func(terms ...c.ColourTerm) []c.FileID {
		return query(t, l, c.Query{Colours: terms, Order: oldestFirst})
	}
	testkit.Same(t, "red", found(colour("#ff0000", false)), []c.FileID{red, crimson})
	testkit.Same(t, "red and white", found(colour("#ff0000", false), colour("#fff", false)), []c.FileID{red, crimson})
	testkit.Same(t, "blue", found(colour("#0000ff", false)), []c.FileID{blue, speck})
	testkit.Same(t, "not red", found(colour("#ff0000", true)), []c.FileID{blue, speck, orange, plain})
	testkit.Same(t, "orange, not red", found(colour("#ff8000", false), colour("#ff0000", true)), []c.FileID{orange})
}

func testPalettesLikeAreTheMostAlikeFirst(t *testing.T, l Store) {
	lib := libraryDir(t, l, "/lib")
	asked := pal(t, "#ff0000", 700, "#ffffff", 300)
	same1 := coloured(t, l, "same.png", asked)
	half := coloured(t, l, "half.png", pal(t, "#ff0000", 500, "#ffffff", 500))
	redOnly := coloured(t, l, "red.png", pal(t, "#ff0000", 1000))
	coloured(t, l, "blue.png", pal(t, "#0000ff", 700, "#ffffff", 300)) // its first colour is far
	coloured(t, l, "none.png", pal(t))
	below := hashed(t, l, "/lib/sub", "sub.png", 10, "", 0)
	testkit.Must(t, l.SetPalette(ctx, below, asked))
	like := func(q c.Query, limit int) []c.FileID {
		hits, err := l.PalettesLike(ctx, asked, q, limit)
		testkit.Must(t, err)
		ids := []c.FileID{}
		for _, h := range hits {
			ids = append(ids, h.File)
		}
		return ids
	}
	testkit.Same(t, "the whole library", like(c.Query{}, 10), []c.FileID{same1, below, half, redOnly})
	testkit.Same(t, "the folder", like(c.Query{Dirs: []c.DirID{lib.ID}}, 10), []c.FileID{same1, half, redOnly})
	testkit.Same(t, "at most two", like(c.Query{}, 2), []c.FileID{same1, below})
	hits, err := l.PalettesLike(ctx, pal(t), c.Query{}, 10)
	testkit.Must(t, err)
	if len(hits) != 0 {
		t.Errorf("a palette with no colour found %+v", hits)
	}
}

func testAPaletteGoesWithItsFile(t *testing.T, l Store) {
	libraryDir(t, l, "/lib")
	id := coloured(t, l, "a.png", pal(t, "#ff0000", 1000))
	gone(t, l, id)
	removed, err := l.RemoveMissing(ctx, []c.FileID{id})
	testkit.Must(t, err)
	testkit.Same(t, "removed", removed, []c.FileID{id})
	got, err := l.Palettes(ctx, []c.FileID{id})
	testkit.Must(t, err)
	if len(got) != 0 {
		t.Errorf("a removed file kept its palette: %+v", got)
	}
	again := coloured(t, l, "a.png", pal(t, "#0000ff", 1000))
	testkit.Same(t, "the colour of the file listed again", query(t, l, c.Query{Colours: []c.ColourTerm{{Lab: lab(t, "#ff0000")}}}), []c.FileID{})
	testkit.Same(t, "its own colour", query(t, l, c.Query{Colours: []c.ColourTerm{{Lab: lab(t, "#0000ff")}}}), []c.FileID{again})
}

// A colour narrows the counts of a view as any other term does: the
// counts read the same matching files.
func testAColourIsCountedLikeAnyOtherTerms(t *testing.T, l Store) {
	libraryDir(t, l, "/lib")
	red := coloured(t, l, "red.png", pal(t, "#ff0000", 1000))
	coloured(t, l, "blue.png", pal(t, "#0000ff", 1000))
	tag, err := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "sky"})
	testkit.Must(t, err)
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{red}, tag, c.TagConfirmed))
	counts, err := l.CountTagsIn(ctx, c.Query{Colours: []c.ColourTerm{{Lab: lab(t, "#ff0000")}}})
	testkit.Must(t, err)
	if len(counts) != 1 || counts[tag] != 1 {
		t.Errorf("tags in the red files: %+v", counts)
	}
	counts, err = l.CountTagsIn(ctx, c.Query{Colours: []c.ColourTerm{{Lab: lab(t, "#0000ff")}}})
	testkit.Must(t, err)
	if len(counts) != 0 {
		t.Errorf("tags in the blue files: %+v", counts)
	}
}
