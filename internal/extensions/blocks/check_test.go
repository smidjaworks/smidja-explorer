package blocks

import (
	"encoding/base64"
	"encoding/json"
	"slices"
	"testing"
)

func TestRefsAgainstTheLibraryAndTheScope(t *testing.T) {
	asked := 0
	env := testEnv(PlaceTab)
	lib := env.Library
	env.Library = func(refs []int64) map[int64]bool { asked++; return lib(refs) }
	b := view(`{"type":"files","refs":[1,2000,666]}`,
		`{"type":"list","items":[{"id":"a","title":"A","ref":2000}]}`,
		`{"type":"table","columns":[{"id":"f","label":"F","kind":"ref"}],"rows":[{"id":"r","cells":{"f":666}}]}`,
		`{"type":"form","id":"f","fields":[{"name":"p","kind":"file","label":"P","value":2000}]}`)
	v, ps := checked(t, b, env)
	if asked != 1 {
		t.Errorf("the library asked %d times, want once", asked)
	}
	for _, p := range []string{"blocks[0].refs[1]", "blocks[0].refs[2]", "blocks[1].items[0].ref", "blocks[2].rows[0].cells.f", "blocks[3].fields[0].value"} {
		wantProblem(t, ps, p)
	}
	f := v.Blocks[0].(*Files)
	if !slices.Equal(f.Refs, []int64{1}) || f.Hidden != 2 {
		t.Errorf("files %v, hidden %d", f.Refs, f.Hidden)
	}
	if v.Blocks[1].(*List).Items[0].Ref != nil || len(v.Blocks[2].(*Table).Rows[0].Cells) != 0 || v.Blocks[3].(*Form).Fields[0].Value != nil {
		t.Error("a ref not shown was kept")
	}
}

// A number a tool left out is not 0: its point or cell is left out.
func TestAMissingNumberIsNotZero(t *testing.T) {
	v, ps := checked(t, view(
		`{"type":"chart","kind":"line","series":[{"name":"s","points":[{"x":1},{"x":2,"y":null},{"x":3,"y":0}]}]}`,
		`{"type":"table","columns":[{"id":"n","label":"N","kind":"number"}],"rows":[{"id":"r","cells":{"n":{"text":"n/a"}}}]}`), testEnv(PlaceTab))
	wantProblem(t, ps, "blocks[0].series[0].points[0].y")
	wantProblem(t, ps, "blocks[0].series[0].points[1].y")
	wantProblem(t, ps, "blocks[1].rows[0].cells.n.value")
	if n := len(v.Blocks[0].(*Chart).Series[0].Points); n != 1 {
		t.Errorf("%d points, want the one with a value", n)
	}
	if n := len(v.Blocks[1].(*Table).Rows[0].Cells); n != 0 {
		t.Errorf("%d cells, want none", n)
	}
}

func TestNoFuncsShowNothing(t *testing.T) {
	v, _ := checked(t, view(`{"type":"files","refs":[1]}`, `{"type":"tags","names":["cat"]}`), Env{Place: PlaceTab})
	if v.Blocks[0].(*Files).Hidden != 1 || v.KnownTags != nil {
		t.Errorf("got %#v, known %v", v.Blocks[0], v.KnownTags)
	}
}

func TestTagNamesAgainstTheVocabulary(t *testing.T) {
	b := view(`{"type":"tags","names":["cat","dog"," ","sleeping"],"confidence":[0.9,0.8,0.7,2]}`,
		`{"type":"table","columns":[{"id":"t","label":"T","kind":"tags"}],"rows":[{"id":"r","cells":{"t":["bamboo"]}}]}`,
		`{"type":"form","id":"f","fields":[{"name":"a","kind":"tag","label":"A","value":["cat","dog"]},{"name":"b","kind":"tag","label":"B","create":true,"value":["dog"]}]}`)
	v, ps := checked(t, b, testEnv(PlaceTab))
	wantProblem(t, ps, "blocks[0].confidence[3]")
	wantProblem(t, ps, "blocks[2].fields[0].value[1]")
	if !slices.Equal(v.KnownTags, []string{"bamboo", "cat", "sleeping"}) {
		t.Errorf("known %v", v.KnownTags)
	}
	tags := v.Blocks[0].(*Tags)
	if !slices.Equal(tags.Names, []string{"cat", "dog", "sleeping"}) || !slices.Equal(tags.Confidence, []float64{0.9, 0.8, 1}) {
		t.Errorf("tags %v %v", tags.Names, tags.Confidence)
	}
	fs := v.Blocks[2].(*Form).Fields
	if string(fs[0].Value) != `["cat"]` || string(fs[1].Value) != `["dog"]` {
		t.Errorf("values %s %s", fs[0].Value, fs[1].Value)
	}
}

func TestIDsOnceAView(t *testing.T) {
	b := view(`{"type":"heading","id":"h","text":"A"}`, `{"type":"heading","id":"h","text":"B"}`,
		`{"type":"heading","id":"Bad","text":"C"}`,
		`{"type":"list","items":[{"id":"a","title":"A"},{"id":"a","title":"B"}]}`,
		`{"type":"form","id":"f","fields":[{"name":"x","kind":"checkbox","label":"X"},{"name":"x","kind":"switch","label":"Y"}]}`)
	v, ps := checked(t, b, testEnv(PlaceTab))
	for _, p := range []string{"blocks[1].id", "blocks[2].id", "blocks[3].items[1].id", "blocks[4].fields[1].name"} {
		wantProblem(t, ps, p)
	}
	if len(v.Blocks) != 4 || v.Blocks[1].base().ID != "" || len(v.Blocks[2].(*List).Items) != 1 || len(v.Blocks[3].(*Form).Fields) != 1 {
		t.Errorf("got %d blocks", len(v.Blocks))
	}
}

func TestOnePrimaryAView(t *testing.T) {
	b := view(`{"type":"actions","items":[{"id":"a","label":"A","variant":"primary"},{"id":"b","label":"B","variant":"primary"}]}`,
		`{"type":"list","items":[{"id":"i","title":"I","actions":[{"id":"a","label":"A","variant":"primary"},{"id":"b","label":"B","variant":"primary"}]}]}`)
	v, ps := checked(t, b, testEnv(PlaceTab))
	wantProblem(t, ps, "blocks[0].items[1].variant")
	wantProblem(t, ps, "blocks[1].items[0].actions[1].variant")
	if v.Blocks[0].(*Actions).Items[1].Variant != "secondary" || v.Blocks[1].(*List).Items[0].Actions[0].Variant != "primary" {
		t.Error("the primaries are not as they should be")
	}
}

func TestAnUnknownTypeNeedsANewerApp(t *testing.T) {
	v, ps := checked(t, view(`{"type":"globe","spin":true}`), testEnv(PlaceTab))
	wantProblem(t, ps, "blocks[0].type")
	if n, ok := v.Blocks[0].(*Notice); !ok || n.Code != CodeNewer || n.About != "globe" {
		t.Errorf("got %#v", v.Blocks[0])
	}
}

func TestASettingsPageDrawsItsTypesOnly(t *testing.T) {
	v, ps := checked(t, view(`{"type":"heading","text":"H"}`, `{"type":"files","refs":[1]}`), testEnv(PlaceSettings))
	wantProblem(t, ps, "blocks[1]")
	if n, ok := v.Blocks[1].(*Notice); !ok || n.Code != CodePlace || n.About != "files" {
		t.Errorf("got %#v", v.Blocks[1])
	}
}

func TestWhatFailsIsLeftOutWithItsPath(t *testing.T) {
	cases := []struct{ block, path string }{
		{`{"type":"heading","text":3}`, "blocks[0].text"},
		{`{"type":"heading"}`, "blocks[0].text"},
		{`{"text":"no type"}`, "blocks[0]"},
		{`{"type":"section","title":"S","blocks":[]}`, "blocks[0].id"},
		{`{"type":"form","fields":[{"name":"a","kind":"text","label":"A"}]}`, "blocks[0].id"},
		{`{"type":"actions","items":[{"id":"a","label":"A","confirm":{"title":"T"}}]}`, "blocks[0].items[0].confirm.text"},
		{`{"type":"chart","kind":"pie","series":[]}`, "blocks[0].kind"},
		{`{"type":"canvas","component":"none"}`, "blocks[0].component"},
		{`{"type":"canvas","html":"<p>"}`, "blocks[0].html"},
		{`{"type":"swatches","colours":[{"hex":"red"}]}`, "blocks[0].colours[0].hex"},
		{`{"type":"form","id":"f","fields":[{"name":"s","kind":"slider","label":"S"}]}`, "blocks[0].fields[0]"},
		{`{"type":"form","id":"f","fields":[{"name":"s","kind":"segmented","label":"S","options":[{"value":"a","label":"A"}]}]}`, "blocks[0].fields[0].options"},
		{`{"type":"form","id":"f","fields":[{"name":"s","kind":"radio","label":"S"}]}`, "blocks[0].fields[0].kind"},
		{`{"type":"form","id":"f","fields":[{"name":"files","kind":"text","label":"F"}]}`, "blocks[0].fields[0].name"},
		{`{"type":"form","id":"f","fields":[{"name":"items","kind":"checkbox","label":"I"}]}`, "blocks[0].fields[0].name"},
	}
	for _, c := range cases {
		v, ps := checked(t, view(c.block), testEnv(PlaceTab))
		wantProblem(t, ps, c.path)
		if len(v.Blocks) != 0 {
			t.Errorf("%s: kept %#v", c.block, v.Blocks[0])
		}
	}
}

func TestWhatIsMendedIsKeptWithItsPath(t *testing.T) {
	cases := []struct{ block, path string }{
		{`{"type":"heading","text":"H","colour":"red"}`, "blocks[0]"},
		{`{"type":"heading","text":"H","level":3}`, "blocks[0].level"},
		{`{"type":"empty","title":"E","icon":"unicorn"}`, "blocks[0].icon"},
		{`{"type":"notice","text":"N","tone":"loud"}`, "blocks[0].tone"},
		{`{"type":"fields","items":[{"label":"L","value":"v","link":"javascript:alert(1)"}]}`, "blocks[0].items[0].link"},
		{`{"type":"actions","items":[{"id":"a","label":"A","iconOnly":true}]}`, "blocks[0].items[0]"},
		{`{"type":"table","columns":[{"id":"c","label":"C","kind":"number"}],"rows":[{"id":"r","cells":{"c":"x","d":1}}],"sortBy":{"column":"z"}}`, "blocks[0].rows[0].cells.c"},
		{`{"type":"table","columns":[{"id":"c","label":"C"}],"rows":[{"id":"r","cells":{"d":"x"}}]}`, "blocks[0].rows[0].cells.d"},
		{`{"type":"table","columns":[{"id":"c","label":"C"}],"rows":[],"sortBy":{"column":"z"}}`, "blocks[0].sortBy.column"},
		{`{"type":"chart","kind":"line","stacked":true,"series":[{"name":"s","points":[{"x":"a","y":1},{"x":2,"y":2}]}]}`, "blocks[0].series[0].points[0].x"},
		{`{"type":"files","refs":[1],"open":false}`, "blocks[0].open"},
		{`{"type":"form","id":"f","fields":[{"name":"t","kind":"text","label":"T","pattern":"(","value":5}]}`, "blocks[0].fields[0].pattern"},
		{`{"type":"form","id":"f","fields":[{"name":"d","kind":"folder","label":"D","value":"../up"}]}`, "blocks[0].fields[0].value"},
		{`{"type":"form","id":"f","fields":[{"name":"s","kind":"select","label":"S","value":"z","options":[{"value":"a","label":"A"}]}]}`, "blocks[0].fields[0].value"},
	}
	for _, c := range cases {
		v, ps := checked(t, view(c.block), testEnv(PlaceTab))
		wantProblem(t, ps, c.path)
		if len(v.Blocks) != 1 {
			t.Errorf("%s: left out", c.block)
		}
	}
}

func TestAnImagesBytesAndHotspots(t *testing.T) {
	svg := `"PHN2Zz48L3N2Zz4="` // <svg></svg>
	b := view(`{"type":"image","mime":"image/png","width":10,"height":10,"alt":"A","data":`+svg+`}`,
		`{"type":"image","mime":"image/svg+xml","width":10,"height":10,"alt":"","data":`+svg+`,"hotspots":[{"shape":"rect","coords":[0,0,20,5],"label":"L"},{"shape":"poly","coords":[0,0,5,5,0,5],"label":""}]}`)
	v, ps := checked(t, b, testEnv(PlaceTab))
	for _, p := range []string{"blocks[0]", "blocks[1].alt", "blocks[1].hotspots[0].coords[2]", "blocks[1].hotspots[1].label"} {
		wantProblem(t, ps, p)
	}
	if n, ok := v.Blocks[0].(*Notice); !ok || n.Code != CodeImage {
		t.Errorf("a PNG that is an SVG got %#v", v.Blocks[0])
	}
	if hs := v.Blocks[1].(*Image).Hotspots; len(hs) != 1 || hs[0].Shape != "poly" {
		t.Errorf("hotspots %v", hs)
	}
}

// An SVG image holding more than shapes, paint and text is drawn as its alt.
func TestAnUnsafeSVGImageIsANotice(t *testing.T) {
	data := base64.StdEncoding.EncodeToString([]byte(`<svg><style>rect{fill:red}</style></svg>`))
	v, ps := checked(t, view(`{"type":"image","mime":"image/svg+xml","width":10,"height":10,"alt":"A","data":"`+data+`"}`), testEnv(PlaceTab))
	wantProblem(t, ps, "blocks[0]")
	if n, ok := v.Blocks[0].(*Notice); !ok || n.Code != CodeImage {
		t.Errorf("an SVG with a style got %#v", v.Blocks[0])
	}
}

func TestControlCharactersAndLines(t *testing.T) {
	v, _ := checked(t, view(`{"type":"heading","text":" a\u0000b\nc\t "}`, `{"type":"snippet","text":"x\r\ny\u001b"}`), testEnv(PlaceTab))
	if h := v.Blocks[0].(*Heading).Text; h != "ab c" {
		t.Errorf("heading %q", h)
	}
	if s := v.Blocks[1].(*Snippet).Text; s != "x\ny" {
		t.Errorf("snippet %q", s)
	}
}

func TestACheckedViewMarshalsAsTheSchemaHasIt(t *testing.T) {
	v, _ := checked(t, view(`{"type":"actions","items":[{"id":"a","label":"A","confirm":"Sure?"}]}`), testEnv(PlaceTab))
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"id":"v","blocks":[{"type":"actions","items":[{"id":"a","label":"A","confirm":{"text":"Sure?"}}]}]}`
	if string(b) != want {
		t.Errorf("got %s", b)
	}
}

// What the schema would have refused for the whole reply is mended or left
// out here, and no required list reaches the interface as null.
func TestAListLeftOutIsAnEmptyOne(t *testing.T) {
	v, _ := checked(t, view(`{"type":"list"}`, `{"type":"table","columns":[{"id":"c","label":"C"}]}`,
		`{"type":"chart","kind":"line","series":[{"name":"s"}]}`), testEnv(PlaceTab))
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"id":"v","blocks":[{"type":"list","items":[]},{"type":"table","columns":[{"id":"c","label":"C"}],"rows":[]},` +
		`{"type":"chart","kind":"line","series":[{"name":"s","points":[]}]}]}`
	if string(b) != want {
		t.Errorf("got  %s\nwant %s", b, want)
	}
}

// What only the app sets is dropped from what a tool sends.
func TestWhatIsTheAppsAloneIsDropped(t *testing.T) {
	svg := `"PHN2Zz48L3N2Zz4="` // <svg></svg>
	v, _ := checked(t, view(`{"type":"image","mime":"image/svg+xml","width":10,"height":10,"alt":"A","src":"https://example.org/a.png","data":`+svg+
		`,"hotspots":[{"shape":"rect","coords":[0,0,5,5],"label":"L","spot":7}]}`), testEnv(PlaceTab))
	if img := v.Blocks[0].(*Image); img.Src != "" || img.Hotspots[0].Spot != nil {
		t.Errorf("kept src %q, spot %v", img.Src, img.Hotspots[0].Spot)
	}
}

// The notice in place of a block not known keeps its id, so a patch of it
// is taken; an id the view has already still leaves it out.
func TestAnUnknownBlockKeepsItsID(t *testing.T) {
	v, ps := checked(t, view(`{"type":"globe","id":"g"}`, `{"type":"globe","id":"g"}`), testEnv(PlaceTab))
	wantProblem(t, ps, "blocks[1].id")
	if len(v.Blocks) != 1 || IDOf(v.Blocks[0]) != "g" {
		t.Fatalf("got %d blocks, the first %q", len(v.Blocks), IDOf(v.Blocks[0]))
	}
	for _, block := range []string{`{"type":"globe","spin":true}`, `{"type":"text","text":"x"}`} {
		if _, err := Patch(v, patch("g", block), testEnv(PlaceTab)); err != nil {
			t.Errorf("patched with %s: %v", block, err)
		}
	}
}

func TestTheProblemsKeptAreBounded(t *testing.T) {
	_, ps := checked(t, view(many(maxProblems*2, func(int) string { return `1` })), testEnv(PlaceTab))
	if len(ps) != maxProblems {
		t.Errorf("%d problems kept, want %d", len(ps), maxProblems)
	}
}
