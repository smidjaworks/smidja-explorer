package libtest

import (
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/search"
)

// sizedFolder is sortedFolder with sizes: a.jpg 1,920 × 1,080, b.PNG
// 1,000 × 1,500, d.png 1,200 × 800 turned a quarter (shown 800 × 1,200),
// c.mp4 a video of 1,920 × 1,080, README not read.
func sizedFolder(t *testing.T, l Store) map[string]c.FileID {
	t.Helper()
	f := sortedFolder(t, l)
	must(t, l.SetProbe(ctx, f["a.jpg"], c.ProbeInfo{Width: 1920, Height: 1080, Format: "jpeg"}))
	must(t, l.SetProbe(ctx, f["b.PNG"], c.ProbeInfo{Width: 1000, Height: 1500, Format: "png"}))
	must(t, l.SetProbe(ctx, f["d.png"], c.ProbeInfo{Width: 1200, Height: 800, Format: "png"}))
	must(t, l.SetProbe(ctx, f["c.mp4"], c.ProbeInfo{Width: 1920, Height: 1080, Format: "mp4"}))
	must(t, l.SetTurn(ctx, f["d.png"], 1))
	return f
}

// testQueryBySize: size terms on the sizes as shown, a minus outside the
// range, a file whose size is not known in neither (board 114).
func testQueryBySize(t *testing.T, l Store) {
	f := sizedFolder(t, l)
	byName := []c.SortBy{{Key: c.SortName, Ascending: true}}
	find := func(text string) []c.FileID {
		return query(t, l, c.Query{Sizes: search.Parse(text).Sizes, Order: byName})
	}
	same(t, "landscape", find("orientation:landscape"), []c.FileID{f["a.jpg"]})
	same(t, "portrait, the turned one by its turn", find("orientation:portrait"), []c.FileID{f["b.PNG"], f["d.png"]})
	same(t, "not portrait leaves out the sizes not known", find("-orientation:portrait"), []c.FileID{f["a.jpg"]})
	same(t, "width as shown", find("width:<=1000"), []c.FileID{f["b.PNG"], f["d.png"]})
	same(t, "height as shown", find("height:1200"), []c.FileID{f["d.png"]})
	same(t, "the longer side", find("long:1500..1920"), []c.FileID{f["a.jpg"], f["b.PNG"]})
	same(t, "a ratio within 1%", find("ratio:16:9"), []c.FileID{f["a.jpg"]})
	same(t, "a ratio as a number", find("ratio:<1"), []c.FileID{f["b.PNG"], f["d.png"]})
	same(t, "two terms make a range", find("width:>=900 width:<1920"), []c.FileID{f["b.PNG"]})
	same(t, "a negated width", find("-width:<1000"), []c.FileID{f["a.jpg"], f["b.PNG"]})
	same(t, "the sizes not known", query(t, l, c.Query{Unsized: true, Order: byName}),
		[]c.FileID{f["c.mp4"], f["README"]})
}

// testQueryByPixels: width times height, the largest first, a file whose
// size is not known last in either direction.
func testQueryByPixels(t *testing.T, l Store) {
	f := sizedFolder(t, l)
	by := func(ascending bool) []c.FileID {
		return query(t, l, c.Query{Order: []c.SortBy{{Key: c.SortPixels, Ascending: ascending}}})
	}
	unknown := []c.FileID{f["c.mp4"], f["README"]}
	if f["README"] < f["c.mp4"] {
		unknown = []c.FileID{f["README"], f["c.mp4"]}
	}
	largest := append([]c.FileID{f["a.jpg"], f["b.PNG"], f["d.png"]}, unknown[1], unknown[0])
	same(t, "the largest first", by(false), largest)
	smallest := append([]c.FileID{f["d.png"], f["b.PNG"], f["a.jpg"]}, unknown...)
	same(t, "the smallest first, the unknown still last", by(true), smallest)
}
