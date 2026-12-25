package browse

import (
	"path/filepath"
	"slices"
	"testing"

	c "reflib/internal/contracts"
)

// A list of folders follows one renamed or moved: with all below it, or
// alone; kept beside it while the move runs; each place listed once.
func TestAListOfFoldersFollowsAMove(t *testing.T) {
	t.Parallel()
	root := filepath.Join(t.TempDir(), "Refs")
	at := func(rel string) string { return filepath.Join(root, filepath.FromSlash(rel)) }
	for _, tc := range []struct {
		name    string
		w       Went
		in, out []string
	}{
		{"the folder and those below", Went{From: at("a"), To: at("b"), Below: true}, []string{at("a"), at("a/x"), at("ab")}, []string{at("b"), at("b/x"), at("ab")}},
		{"both places while it moves", Went{From: at("a"), To: at("b"), Below: true, Keep: true}, []string{at("a/x")}, []string{at("a/x"), at("b/x")}},
		{"the old place dropped after", Went{From: at("a"), To: at("b"), Below: true}, []string{at("a/x"), at("b/x")}, []string{at("b/x")}},
		{"alone, file by file", Went{From: at("a"), To: at("b"), Keep: true}, []string{at("a"), at("a/x")}, []string{at("a"), at("b"), at("a/x")}},
		{"gone", Went{From: at("a")}, []string{at("a"), at("a/x")}, []string{at("a/x")}},
		{"another folder", Went{From: at("a"), To: at("b"), Below: true}, []string{at("z"), root}, []string{at("z"), root}},
	} {
		got, changed := tc.w.Paths(tc.in)
		if !slices.Equal(got, tc.out) || changed == slices.Equal(tc.in, tc.out) {
			t.Errorf("%s: %v, changed %v; want %v", tc.name, got, changed, tc.out)
		}
	}
	if c.PathKey("A") == c.PathKey("a") { // a change of case alone is spelled anew
		got, _ := Went{From: at("a"), To: at("A"), Below: true}.Paths([]string{at("a/x")})
		if !slices.Equal(got, []string{at("A/x")}) {
			t.Errorf("a change of case: %v", got)
		}
	}
}
