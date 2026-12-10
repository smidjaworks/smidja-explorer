package extensions

import (
	"encoding/json"
	"reflect"
	"testing"
)

// roundTrip decodes a document of testdata as T through def, encodes it
// again, and checks the encoding still passes def and decodes to the same.
func roundTrip[T any](t *testing.T, def, name string) T {
	t.Helper()
	v, ps := Decode[T](def, readTestdata(t, name))
	if len(ps) > 0 {
		t.Fatalf("%s as %s: %v", name, def, ps)
	}
	b, ps := Encode(def, v)
	if len(ps) > 0 {
		t.Fatalf("%s encoded again fails %s: %v", name, def, ps)
	}
	again, ps := Decode[T](def, b)
	b2, err := json.Marshal(again)
	if len(ps) > 0 || err != nil || !jsonEqual(b, b2) {
		t.Errorf("%s changed in a round trip: %v %v", name, ps, err)
	}
	if !jsonEqual(b, readTestdata(t, name)) {
		t.Errorf("%s encoded again is not the same JSON:\n%s", name, b)
	}
	return v
}

func TestTheTypesCarryTheExamples(t *testing.T) {
	m := roundTrip[Manifest](t, "manifest", "manifest.json")
	if m.App != AppID || m.ID != "source-lookup" || m.Name.Text["en"] != "Source lookup" {
		t.Errorf("manifest read as %+v", m)
	}
	req := roundTrip[Request[SourceFindRequest]](t, "request", "source-find-request.json")
	if req.Call.Hook != "source.find" || req.Data.File.Ref != 42 || len(req.Data.File.Thumbnail.Data) == 0 {
		t.Errorf("request read as %+v", req)
	}
	roundTrip[Request[json.RawMessage]](t, "request", "action-request.json")
}

func TestEveryUseCaseManifestReadsAsAManifest(t *testing.T) {
	for _, c := range decodeTestdata[[]useCase](t, "use-cases/index.json") {
		if !c.Later {
			t.Run(c.ID, func(t *testing.T) { roundTrip[Manifest](t, "manifest", "use-cases/"+c.ID+".manifest.json") })
		}
	}
}

func TestAReplyIsReadWithItsOK(t *testing.T) {
	r, ps := DecodeReply[SourceFindReply]("sourceFindReply", readTestdata(t, "source-find-reply.json"))
	if len(ps) > 0 || r.OK == nil || len(r.OK.Claims) == 0 || r.OK.Claims[0].Confidence == 0 {
		t.Fatalf("read %+v, %v", r, ps)
	}
	_, ps = DecodeReply[SourceFindReply]("sourceFindReply", []byte(`{"protocol": 1, "ok": {"claims": [{"site": "pixiv"}]}}`))
	if len(ps) == 0 || ps[0].Path != "ok.claims[0]" {
		t.Errorf("a claim without confidence fails at %v, want ok.claims[0]", ps)
	}
	r, ps = DecodeReply[SourceFindReply]("sourceFindReply", []byte(`{"protocol": 1, "error": {"code": "rate_limited", "message": "later", "retryAfter": 30}}`))
	if len(ps) > 0 || r.Error == nil || r.Error.Code != CodeRateLimited || r.Error.RetryAfter != 30 {
		t.Errorf("an error read as %+v, %v", r, ps)
	}
}

func TestAnIconIsANameOrAFile(t *testing.T) {
	for doc, want := range map[string]Icon{
		`"search"`: {Name: "search"},
		`{"file": "icon.svg", "fallback": "search"}`: {File: "icon.svg", Fallback: "search"},
	} {
		var got Icon
		if err := json.Unmarshal([]byte(doc), &got); err != nil || got != want {
			t.Errorf("%s read as %+v, %v", doc, got, err)
		}
		if b, _ := json.Marshal(got); !jsonEqual(b, []byte(doc)) {
			t.Errorf("%+v written as %s, want %s", got, b, doc)
		}
	}
}

func TestLocalisedIsAKeyOrWords(t *testing.T) {
	for doc, want := range map[string]Localised{
		`"%name%"`:                      {Key: "name"},
		`{"en": "Name", "cs": "Jméno"}`: {Text: map[string]string{"en": "Name", "cs": "Jméno"}},
	} {
		var got Localised
		if err := json.Unmarshal([]byte(doc), &got); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%s read as %+v, %v", doc, got, err)
		}
		if b, _ := json.Marshal(got); !jsonEqual(b, []byte(doc)) {
			t.Errorf("%+v written as %s, want %s", got, b, doc)
		}
	}
}

func TestBrokenDocumentsAreProblems(t *testing.T) {
	if ps := Validate("manifest", []byte(`{`)); len(ps) != 1 {
		t.Errorf("not JSON gives %v", ps)
	}
	if ps := Validate("nothing", []byte(`{}`)); len(ps) != 1 {
		t.Errorf("an unknown definition gives %v", ps)
	}
	if _, ps := Encode("manifest", map[string]any{"id": "x"}); len(ps) == 0 {
		t.Error("an incomplete manifest was encoded")
	}
}

func TestHighestIsTheHighestBothServe(t *testing.T) {
	for _, c := range []struct {
		ours, theirs []int
		want         int
		ok           bool
	}{
		{[]int{1}, []int{1}, 1, true},
		{[]int{1, 2}, []int{2, 1, 3}, 2, true},
		{[]int{1}, []int{2}, 0, false},
		{[]int{1}, nil, 0, false},
	} {
		if got, ok := Highest(c.ours, c.theirs); got != c.want || ok != c.ok {
			t.Errorf("Highest(%v, %v) = %d, %v", c.ours, c.theirs, got, ok)
		}
	}
}

func TestPathsAreWrittenAsJSONPaths(t *testing.T) {
	for want, tokens := range map[string][]string{
		"":                       nil,
		"commands[0].hook":       {"commands", "0", "hook"},
		"[2]":                    {"2"},
		"blocks[0].colours[1].x": {"blocks", "0", "colours", "1", "x"},
	} {
		if got := path(tokens); got != want {
			t.Errorf("path(%v) = %q, want %q", tokens, got, want)
		}
	}
}

func TestALeadingLookaheadPatternMatches(t *testing.T) {
	re, err := compilePattern(`^(?!/)(?!.*(^|/)\.\.?(/|$))[^\\:]+\.(svg|png)$`)
	if err != nil {
		t.Fatal(err)
	}
	for s, want := range map[string]bool{
		"icon.svg": true, "art/icon.png": true, "../icon.svg": false, "/icon.svg": false,
		"a/./icon.svg": false, "a/../b.png": false, "c:\\icon.svg": false, "icon.gif": false, "..icon.svg": true,
	} {
		if re.MatchString(s) != want {
			t.Errorf("%q matches %v, want %v", s, !want, want)
		}
	}
	if _, err := compilePattern(`(?!a)b`); err == nil {
		t.Error("a lookahead not at the start was compiled")
	}
}

// jsonEqual says whether two JSON documents hold the same value.
func jsonEqual(a, b []byte) bool {
	var x, y any
	return json.Unmarshal(a, &x) == nil && json.Unmarshal(b, &y) == nil && reflect.DeepEqual(x, y)
}

func TestSameJSON(t *testing.T) {
	for _, c := range []struct {
		a, b string
		same bool
	}{
		{`{"a":1,"b":[1,2]}`, `{ "b": [1, 2], "a": 1 }`, true},
		{`{"a":1}`, `{"a":2}`, false},
		{`[1,2]`, `[2,1]`, false},
		{`null`, ` null `, true},
		{`{`, `{`, true},
		{`{`, `{}`, false},
	} {
		if got := SameJSON([]byte(c.a), []byte(c.b)); got != c.same {
			t.Errorf("SameJSON(%s, %s) = %v", c.a, c.b, got)
		}
	}
}
