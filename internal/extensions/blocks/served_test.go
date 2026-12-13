package blocks

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
)

// svgImage is an image block of a small SVG, with more fields.
func svgImage(svg, more string) string {
	data := base64.StdEncoding.EncodeToString([]byte(svg))
	return `{"type":"image","mime":"image/svg+xml","width":10,"height":10,"alt":"A","data":"` + data + `"` + more + `}`
}

func TestAServedViewNamesItsImagesAndCarriesNoData(t *testing.T) {
	one, two := `<svg><rect width="1" height="1"/></svg>`, `<svg><rect width="2" height="2"/></svg>`
	b := view(`{"type":"text","text":"T"}`, svgImage(one, ""),
		`{"type":"section","id":"s","title":"S","blocks":[`+svgImage(two, "")+`]}`,
		`{"type":"card","id":"c","title":"C","blocks":[{"type":"text","text":"U"}]}`)
	v, _ := checked(t, b, testEnv(PlaceTab))
	got := Served(v, func(sum string) string { return "/ext/x/image/" + sum })

	top := got.Blocks[1].(*Image)
	inner := got.Blocks[2].(*Section).Blocks[0].(*Image)
	if top.Data != "" || inner.Data != "" {
		t.Error("a served image carries its data")
	}
	if !strings.HasPrefix(top.Src, "/ext/x/image/") || len(top.Src) != len("/ext/x/image/")+2*sumLen || top.Src == inner.Src {
		t.Errorf("addresses %q and %q", top.Src, inner.Src)
	}
	if v.Blocks[1].(*Image).Data == "" || v.Blocks[1].(*Image).Src != "" || v.Blocks[2].(*Section).Blocks[0].(*Image).Data == "" {
		t.Error("the view kept was changed")
	}
	if got.Blocks[0] != v.Blocks[0] || got.Blocks[3] != v.Blocks[3] {
		t.Error("a block without an image was copied")
	}
	raw, err := json.Marshal(got)
	if err != nil || strings.Contains(string(raw), `"data"`) || !strings.Contains(string(raw), `"src":"/ext/x/image/`) {
		t.Errorf("as JSON: %s, %v", raw, err)
	}
}

func TestAViewWithoutImagesIsServedAsItIs(t *testing.T) {
	v, _ := checked(t, view(`{"type":"text","text":"T"}`, `{"type":"section","id":"s","title":"S","blocks":[{"type":"text","text":"U"}]}`), testEnv(PlaceTab))
	got := Served(v, func(string) string { return "x" })
	if &got.Blocks[0] != &v.Blocks[0] {
		t.Error("the blocks were copied")
	}
}

func TestAPictureByItsSum(t *testing.T) {
	svg := `<svg><rect width="3" height="3"/></svg>`
	v, _ := checked(t, view(`{"type":"card","id":"c","blocks":[`+svgImage(svg, "")+`]}`), testEnv(PlaceTab))
	img := v.Blocks[0].(*Card).Blocks[0].(*Image)
	mime, data, ok := Picture(v, img.Sum())
	if !ok || mime != "image/svg+xml" || string(data) != svg {
		t.Errorf("got %q %q %v", mime, data, ok)
	}
	if _, _, ok := Picture(v, "0000"); ok {
		t.Error("a sum the view has not found a picture")
	}
	// An image made by hand, not by the check, is named by the same sum.
	if byHand := (&Image{Data: img.Data}); byHand.Sum() != img.Sum() {
		t.Errorf("sums %q and %q", byHand.Sum(), img.Sum())
	}
}

// A hotspot after one left out says its place in the tool's list.
func TestAHotspotKeepsItsPlaceInTheToolsList(t *testing.T) {
	spots := `,"hotspots":[{"shape":"rect","coords":[0,0,5,5],"label":"A"},{"shape":"rect","coords":[0,0,50,5],"label":"B"},{"shape":"rect","coords":[5,5,9,9],"label":"C"}]`
	v, ps := checked(t, view(svgImage(`<svg></svg>`, spots)), testEnv(PlaceTab))
	wantProblem(t, ps, "blocks[0].hotspots[1].coords[2]")
	hs := v.Blocks[0].(*Image).Hotspots
	if len(hs) != 2 || hs[0].Spot != nil || hs[1].Spot == nil || *hs[1].Spot != 2 {
		t.Errorf("hotspots %+v", hs)
	}
}
