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
		if got := ScopeOf(c.Extension{Scope: json.RawMessage(raw)}).Folders; !slices.Equal(got, want) {
			t.Errorf("%q: %v, want %v", raw, got, want)
		}
	}
	roots := func() []c.Dir { return []c.Dir{{ID: 3, Path: "a"}} }
	if see := sightOf(ScopeOf(c.Extension{Scope: json.RawMessage(`[3]`)}), roots); see.all || len(see.dirs) != 0 {
		t.Errorf("its events see %+v", see)
	}
}

// A scope with a folder that is no library folder any more, or one that could
// not be read, is changed by ticking another: the page sends the one before
// along. A folder never chosen, and a scope left with none, are refused.
func TestAScopeIsChangedPastAFolderThatIsGone(t *testing.T) {
	t.Parallel()
	library := []c.Dir{{ID: 1}, {ID: 2}}
	for _, tc := range []struct {
		name          string
		asked, before []c.DirID
		want          []c.DirID
		ok            bool
	}{
		{"every folder", nil, []c.DirID{1}, nil, true},
		{"one more beside one gone", []c.DirID{7, 2}, []c.DirID{7}, []c.DirID{2}, true},
		{"one after a scope not read", []c.DirID{noFolder, 1}, []c.DirID{noFolder}, []c.DirID{1}, true},
		{"only the one gone", []c.DirID{7}, []c.DirID{7, 1}, nil, false},
		{"one never chosen", []c.DirID{1, 9}, []c.DirID{1}, nil, false},
	} {
		if got, ok := scopeOfNow(tc.asked, tc.before, library); ok != tc.ok || !slices.Equal(got, tc.want) {
			t.Errorf("%s: %v, %v; want %v, %v", tc.name, got, ok, tc.want, tc.ok)
		}
	}
}
