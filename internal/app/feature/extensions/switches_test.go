package extensions

import (
	"encoding/json"
	"slices"
	"testing"

	c "reflib/internal/contracts"
)

// A scope that cannot be read sees no folder; an empty one sees every one.
func TestAScopeThatCannotBeReadSeesNothing(t *testing.T) {
	t.Parallel()
	for raw, want := range map[string][]c.DirID{
		"": nil, "{}": nil, `{"folders":[3]}`: {3},
		`{"folders":"all"}`: {noFolder}, `[3]`: {noFolder},
	} {
		if got := ScopeOf(json.RawMessage(raw)).Folders; !slices.Equal(got, want) {
			t.Errorf("%q: %v, want %v", raw, got, want)
		}
	}
	roots := func() []c.Dir { return []c.Dir{{ID: 3, Path: "a"}} }
	if see := sightOf(ScopeOf(json.RawMessage(`[3]`)), roots); see.all || len(see.dirs) != 0 {
		t.Errorf("its events see %+v", see)
	}
}
