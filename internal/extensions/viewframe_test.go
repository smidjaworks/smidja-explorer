package extensions

import (
	"encoding/json"
	"testing"
)

// frameCases are replies that hold a view: whether the frame alone takes
// them. The schema whole refuses every one of them.
var frameCases = map[string]struct {
	def, ok string
	taken   bool
}{
	"a block of a newer profile": {"view", `{"id":"v","blocks":[{"type":"globe"},{"type":"text","text":"x"}]}`, true},
	"a value past its limit":     {"view", `{"id":"v","blocks":[{"type":"heading","text":"H","level":9}]}`, true},
	"a refresh too often":        {"view", `{"id":"v","refresh":1,"blocks":[]}`, true},
	"a command's view":           {"filesCommandReply", `{"view":{"id":"v","blocks":[{"type":"globe"}]}}`, true},
	"an action's view":           {"actionReply", `{"view":{"id":"v","blocks":[{"type":"globe"}]}}`, true},
	"an action's patch":          {"actionReply", `{"patch":[{"id":"a","block":{"type":"globe"}}]}`, true},
	"no id":                      {"view", `{"blocks":[]}`, false},
	"no blocks":                  {"view", `{"id":"v"}`, false},
	"blocks not a list":          {"view", `{"id":"v","blocks":"none"}`, false},
	"blocks null":                {"view", `{"id":"v","blocks":null}`, false},
	"a title not a text":         {"view", `{"id":"v","title":3,"blocks":[]}`, false},
	"a field the frame lacks":    {"view", `{"id":"v","blocks":[],"colour":"red"}`, false},
	"a view not an object":       {"actionReply", `{"view":[]}`, false},
	"a patch without an id":      {"actionReply", `{"patch":[{"block":{"type":"globe"}}]}`, false},
	"a patch's block no block":   {"actionReply", `{"patch":[{"id":"a","block":{"text":"x"}}]}`, false},
	"a view and a patch":         {"actionReply", `{"view":{"id":"v","blocks":[]},"patch":[]}`, false},
	"a write off the schema":     {"actionReply", `{"view":{"id":"v","blocks":[]},"toast":"Done"}`, false},
	"a reply without a view":     {"sourceFindReply", `{"claims":"none"}`, false},
}

func TestAViewsFrameIsHeldToTheSchemaAndItsBlocksAreNot(t *testing.T) {
	t.Parallel()
	for name, tc := range frameCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := []byte(`{"protocol":1,"ok":` + tc.ok + `}`)
			if _, ps := DecodeReply[json.RawMessage](tc.def, b); len(ps) == 0 {
				t.Error("the whole schema takes it")
			}
			rep, ps := DecodeReplyFrame[json.RawMessage](tc.def, b)
			if taken := len(ps) == 0; taken != tc.taken {
				t.Fatalf("taken %v, want %v: %v", taken, tc.taken, ps)
			}
			if tc.taken && !SameJSON(*rep.OK, []byte(tc.ok)) {
				t.Errorf("the reply came changed: %s", *rep.OK)
			}
		})
	}
}
