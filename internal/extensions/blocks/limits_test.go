package blocks

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"testing"

	"reflib/internal/extensions"
)

// view is a view of the blocks given as JSON.
func view(blocks ...string) []byte {
	return []byte(`{"id":"v","blocks":[` + strings.Join(blocks, ",") + `]}`)
}

// many joins n of f's JSON with commas.
func many(n int, f func(i int) string) string {
	parts := make([]string, n)
	for i := range parts {
		parts[i] = f(i)
	}
	return strings.Join(parts, ",")
}

// image is an image block of a PNG of size bytes.
func image(size int) string {
	b := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, size-8)...)
	return `{"type":"image","mime":"image/png","width":10,"height":10,"alt":"a","data":"` + base64.StdEncoding.EncodeToString(b) + `"}`
}

func notice(i int) string { return fmt.Sprintf(`{"type":"notice","text":"n%d"}`, i) }

func action(i int) string { return fmt.Sprintf(`{"id":"a%d","label":"Do %d"}`, i, i) }

func checked(t *testing.T, b []byte, env Env) (View, []extensions.Problem) {
	t.Helper()
	v, ps, err := Check(b, env)
	if err != nil {
		t.Fatalf("refused: %v", err)
	}
	return v, ps
}

// wantProblem fails unless a problem names path.
func wantProblem(t *testing.T, ps []extensions.Problem, path string) {
	t.Helper()
	for _, p := range ps {
		if p.Path == path {
			return
		}
	}
	t.Errorf("no problem at %s in %v", path, ps)
}

func TestARefusedView(t *testing.T) {
	long := `{"type":"text","text":"` + strings.Repeat("x", MaxLongText) + `"}`
	cases := map[string][]byte{
		"not JSON":        []byte(`{"id":`),
		"no id":           []byte(`{"blocks":[]}`),
		"a bad id":        []byte(`{"id":"Main","blocks":[]}`),
		"no blocks":       []byte(`{"id":"v"}`),
		"a long state":    []byte(`{"id":"v","state":"` + strings.Repeat("s", MaxState+1) + `","blocks":[]}`),
		"past 256 KiB":    view(many(14, func(int) string { return long })),
		"past every wire": make([]byte, maxWireBytes+1),
	}
	for name, b := range cases {
		if _, _, err := Check(b, testEnv(PlaceTab)); !errors.Is(err, ErrRefused) {
			t.Errorf("%s: got %v, want refused", name, err)
		}
	}
}

func TestImagesDoNotCountInTheViewsBytes(t *testing.T) {
	v, _ := checked(t, view(image(MaxViewBytes)), testEnv(PlaceTab))
	if _, ok := v.Blocks[0].(*Image); !ok {
		t.Fatalf("got %T, want the image", v.Blocks[0])
	}
}

func TestTheViewsFields(t *testing.T) {
	v, ps := checked(t, []byte(`{"id":"v","refresh":2,"title":"a\u0007b","blocks":[]}`), testEnv(PlaceTab))
	wantProblem(t, ps, "refresh")
	if v.Refresh != MinRefresh || v.Title != "ab" {
		t.Errorf("got refresh %d, title %q", v.Refresh, v.Title)
	}
}

func TestBlocksPastTwoHundred(t *testing.T) {
	heading := func(int) string { return `{"type":"heading","text":"h"}` }
	v, ps := checked(t, view(many(MaxBlocks+5, heading)), testEnv(PlaceTab))
	wantProblem(t, ps, "blocks[200]")
	if len(v.Blocks) != MaxBlocks {
		t.Errorf("got %d blocks", len(v.Blocks))
	}
	// A section counts itself and its blocks.
	v, ps = checked(t, view(`{"type":"section","id":"s","title":"S","blocks":[`+many(MaxBlocks, heading)+`]}`), testEnv(PlaceTab))
	wantProblem(t, ps, "blocks[0].blocks[199]")
	if n := len(v.Blocks[0].(*Section).Blocks); n != MaxBlocks-1 {
		t.Errorf("got %d blocks in the section", n)
	}
}

func TestAGroupInAGroupIsItsBlocks(t *testing.T) {
	inner := `{"type":"card","title":"C","blocks":[{"type":"heading","text":"in"}]}`
	v, ps := checked(t, view(`{"type":"section","id":"s","title":"S","blocks":[`+inner+`]}`), testEnv(PlaceTab))
	wantProblem(t, ps, "blocks[0].blocks[0]")
	if h, ok := v.Blocks[0].(*Section).Blocks[0].(*Heading); !ok || h.Text != "in" {
		t.Errorf("got %#v", v.Blocks[0].(*Section).Blocks)
	}
}

func TestATextPastItsLimitIsCut(t *testing.T) {
	v, ps := checked(t, view(`{"type":"heading","text":"`+strings.Repeat("é", MaxText+1)+`"}`,
		`{"type":"text","text":"`+strings.Repeat("x", MaxLongText+1)+`"}`), testEnv(PlaceTab))
	wantProblem(t, ps, "blocks[0].text")
	wantProblem(t, ps, "blocks[1].text")
	h := v.Blocks[0].(*Heading).Text
	if r := []rune(h); len(r) != MaxText || r[len(r)-1] != '…' {
		t.Errorf("heading of %d characters", len(r))
	}
	if n := len([]rune(v.Blocks[1].(*Text).Text)); n != MaxLongText {
		t.Errorf("text of %d characters", n)
	}
}

func TestPastThreeNotices(t *testing.T) {
	v, ps := checked(t, view(many(5, notice)), testEnv(PlaceTab))
	wantProblem(t, ps, "blocks[3]")
	if len(v.Blocks) != MaxNotices || v.Blocks[2].(*Notice).More != 2 {
		t.Errorf("got %d notices, the last for %d more", len(v.Blocks), v.Blocks[len(v.Blocks)-1].(*Notice).More)
	}
}

func TestAnImagePastItsLimits(t *testing.T) {
	v, ps := checked(t, view(image(MaxImageBytes+1)), testEnv(PlaceTab))
	wantProblem(t, ps, "blocks[0]")
	if n, ok := v.Blocks[0].(*Notice); !ok || n.Code != CodeImage || n.Text != "a" {
		t.Errorf("got %#v", v.Blocks[0])
	}
	if testing.Short() {
		return
	}
	four := many(4, func(int) string { return image(MaxImageBytes) })
	v, ps = checked(t, view(four, image(100)), testEnv(PlaceTab))
	wantProblem(t, ps, "blocks[4]")
	if _, ok := v.Blocks[4].(*Notice); !ok {
		t.Errorf("the fifth image got %T", v.Blocks[4])
	}
}

// listLimit is a case of a list's limit: the block holding n of an item,
// the path of the first left out, and the count kept.
type listLimit struct {
	name  string
	limit int
	block func(items string) string
	item  func(i int) string
	path  string
	count func(View) int
}

func TestEveryListsLimit(t *testing.T) {
	for _, c := range listLimits() {
		t.Run(c.name, func(t *testing.T) {
			v, ps := checked(t, view(c.block(many(c.limit+1, c.item))), testEnv(PlaceTab))
			wantProblem(t, ps, c.path)
			if n := c.count(v); n != c.limit {
				t.Errorf("kept %d, want %d", n, c.limit)
			}
		})
	}
}

func listLimits() []listLimit {
	first := func(v View) Block { return v.Blocks[0] }
	row := func(i int) string { return fmt.Sprintf(`{"id":"r%d","cells":{"c":"x"}}`, i) }
	col := func(i int) string { return fmt.Sprintf(`{"id":"c%d","label":"C"}`, i) }
	field := func(i int) string { return fmt.Sprintf(`{"name":"f%d","kind":"checkbox","label":"F"}`, i) }
	option := func(i int) string { return fmt.Sprintf(`{"value":"o%d","label":"O"}`, i) }
	return []listLimit{
		{"list", 100, wrap(`{"type":"list","items":[%s]}`), func(i int) string { return fmt.Sprintf(`{"id":"i%d","title":"T"}`, i) }, "blocks[0].items", func(v View) int { return len(first(v).(*List).Items) }},
		{"table rows", 1000, wrap(`{"type":"table","columns":[{"id":"c","label":"C"}],"rows":[%s]}`), row, "blocks[0].rows", func(v View) int { return len(first(v).(*Table).Rows) }},
		{"table columns", 8, wrap(`{"type":"table","columns":[%s],"rows":[]}`), col, "blocks[0].columns", func(v View) int { return len(first(v).(*Table).Columns) }},
		{"table menu", 6, wrap(`{"type":"table","columns":[{"id":"c","label":"C"}],"rows":[],"menu":[%s]}`), action, "blocks[0].menu", func(v View) int { return len(first(v).(*Table).Menu) }},
		{"row actions", 3, wrap(`{"type":"list","items":[{"id":"i","title":"T","actions":[%s]}]}`), action, "blocks[0].items[0].actions", func(v View) int { return len(first(v).(*List).Items[0].Actions) }},
		{"actions", 6, wrap(`{"type":"actions","items":[%s]}`), action, "blocks[0].items", func(v View) int { return len(first(v).(*Actions).Items) }},
		{"card actions", 3, wrap(`{"type":"card","blocks":[],"actions":[%s]}`), action, "blocks[0].actions", func(v View) int { return len(first(v).(*Card).Actions) }},
		{"form fields", 30, wrap(`{"type":"form","id":"f","fields":[%s]}`), field, "blocks[0].fields", func(v View) int { return len(first(v).(*Form).Fields) }},
		{"select options", 100, wrap(`{"type":"form","id":"f","fields":[{"name":"s","kind":"select","label":"S","options":[%s]}]}`), option, "blocks[0].fields[0].options", func(v View) int { return len(first(v).(*Form).Fields[0].Options) }},
		{"segmented options", 4, wrap(`{"type":"form","id":"f","fields":[{"name":"s","kind":"segmented","label":"S","options":[%s]}]}`), option, "blocks[0].fields[0].options", func(v View) int { return len(first(v).(*Form).Fields[0].Options) }},
		{"fields", 100, wrap(`{"type":"fields","items":[%s]}`), func(int) string { return `{"label":"L","value":"v"}` }, "blocks[0].items", func(v View) int { return len(first(v).(*Fields).Items) }},
		{"facts", 12, wrap(`{"type":"facts","items":[%s]}`), func(int) string { return `{"label":"L","value":"v"}` }, "blocks[0].items", func(v View) int { return len(first(v).(*Facts).Items) }},
		{"files", 200, wrap(`{"type":"files","refs":[%s]}`), func(i int) string { return fmt.Sprint(i + 1) }, "blocks[0].refs", func(v View) int { return len(first(v).(*Files).Refs) }},
		{"tags", 200, wrap(`{"type":"tags","names":[%s]}`), func(i int) string { return fmt.Sprintf(`"t%d"`, i) }, "blocks[0].names", func(v View) int { return len(first(v).(*Tags).Names) }},
		{"swatches", 24, wrap(`{"type":"swatches","colours":[%s]}`), func(int) string { return `{"hex":"#aabbcc"}` }, "blocks[0].colours", func(v View) int { return len(first(v).(*Swatches).Colours) }},
		{"hotspots", 500, wrap(`{"type":"image","mime":"image/svg+xml","width":10,"height":10,"alt":"a","data":"PHN2Zz48L3N2Zz4=","hotspots":[%s]}`), func(int) string { return `{"shape":"rect","coords":[0,0,5,5],"label":"L"}` }, "blocks[0].hotspots", func(v View) int { return len(first(v).(*Image).Hotspots) }},
		{"series", 10, wrap(`{"type":"chart","kind":"line","series":[%s]}`), func(i int) string { return fmt.Sprintf(`{"name":"s%d","points":[{"x":1,"y":2}]}`, i) }, "blocks[0].series", func(v View) int { return len(first(v).(*Chart).Series) }},
		{"points", 5000, wrap(`{"type":"chart","kind":"line","series":[{"name":"a","points":[%s]}]}`), func(i int) string { return fmt.Sprintf(`{"x":%d,"y":1}`, i) }, "blocks[0].series[0].points", func(v View) int { return len(first(v).(*Chart).Series[0].Points) }},
	}
}

func wrap(format string) func(string) string {
	return func(items string) string { return fmt.Sprintf(format, items) }
}

func TestNumbersOutsideTheirRange(t *testing.T) {
	b := view(`{"type":"canvas","component":"c","height":10}`,
		`{"type":"facts","columns":9,"items":[{"label":"L","value":"v"}]}`,
		`{"type":"progress","value":1.5}`,
		`{"type":"form","id":"f","fields":[{"name":"n","kind":"slider","label":"N","min":0,"max":10,"value":50},{"name":"t","kind":"textarea","label":"T","rows":40,"maxLength":30000}]}`)
	env := testEnv(PlaceTab)
	env.Components = []string{"c"}
	v, ps := checked(t, b, env)
	for _, p := range []string{"blocks[0].height", "blocks[1].columns", "blocks[2].value", "blocks[3].fields[0].value", "blocks[3].fields[1].rows", "blocks[3].fields[1].maxLength"} {
		wantProblem(t, ps, p)
	}
	if h := v.Blocks[0].(*Canvas).Height; h != minCanvasTop {
		t.Errorf("canvas height %d", h)
	}
	if f := v.Blocks[3].(*Form).Fields[0]; string(f.Value) != "10" {
		t.Errorf("slider value %s", f.Value)
	}
}
