package sqlitelib

import (
	"strings"
	"testing"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// With the marked files left out, each list reads what is marked once for
// the statement, from the partial index of the folders and the index of the
// tag, and the files as it did before (ADR 0079).
func TestHidingNsfwReadsWhatIsMarkedByIndex(t *testing.T) {
	t.Parallel()
	l := open(t)
	for name, q := range map[string]c.Query{
		"a folder":    {Dirs: []c.DirID{1}},
		"a tree":      {Dirs: []c.DirID{1}, Recursive: true},
		"the library": {WholeLibrary: true},
	} {
		sel, err := l.matching(q)
		testkit.Must(t, err)
		before := planOf(t, l, inOrder(sel, q))
		q.Nsfw = c.NsfwHide
		sel, err = l.matching(q)
		testkit.Must(t, err)
		plan := planOf(t, l, inOrder(sel, q))
		wantPlan(t, plan, "SEARCH dirs USING COVERING INDEX dirs_nsfw (nsfw=?)",
			"SEARCH d USING COVERING INDEX dirs_parent (parent_id=?)",
			"SEARCH nt USING COVERING INDEX file_tags_tag (tag_id=? AND state=?)", "tags_builtin (builtin=?)")
		wantNoPlan(t, plan, "CORRELATED", "SCAN dirs", "SCAN nt", "SCAN tags")
		if firstLine(before) != firstLine(plan) {
			t.Errorf("%s: the files are read another way:\n%s\nbefore:\n%s", name, plan, before)
		}
	}
}

// The marks of a move outside the app are carried from what is marked and
// missing: with nothing marked no file is read for them.
func TestCarryingNsfwReadsOnlyWhatIsMarked(t *testing.T) {
	t.Parallel()
	l := open(t)
	onNew := planText(l, bound(l, keepOnNew, 1, 1, "a.png"))
	wantPlan(t, onNew, "SEARCH n USING INDEX sqlite_autoindex_files_1 (dir_id=? AND name_key=?)",
		"SEARCH nt USING COVERING INDEX file_tags_tag (tag_id=? AND state=?)", "dirs_nsfw (nsfw=?)")
	wantNoPlan(t, onNew, "CORRELATED", "SCAN n\n", "SCAN f\n", "SCAN dirs")
	onGone := planText(l, bound(l, keepOnGone, 1))
	wantPlan(t, onGone, "SCAN gone", "SEARCH n USING INDEX files_unhashed (size=?)")
	wantNoPlan(t, onGone, "SCAN n\n", "SCAN f\n", "SCAN dirs")
}

// Why a page of files counts is read by their keys, never from every
// marked file.
func TestWhyAFileIsNsfwIsReadByItsKey(t *testing.T) {
	t.Parallel()
	l := open(t)
	plan := planText(l, bound(l, nsfwOwn, 1))
	wantPlan(t, plan, "SEARCH f USING INTEGER PRIMARY KEY", "SEARCH nt USING PRIMARY KEY (file_id=? AND tag_id=?)")
	plan = planText(l, bound(l, nearestNsfw, 1))
	wantPlan(t, plan, "SEARCH dirs USING INTEGER PRIMARY KEY", "SEARCH d USING INTEGER PRIMARY KEY")
	plan = planText(l, bound(l, twinDirs, "a", 1, 1))
	wantPlan(t, plan, "SEARCH f USING INDEX sqlite_autoindex_files_1 (dir_id=? AND name_key=?)")
}

// bound is a raw statement with its arguments in place.
func bound(l *Library, query string, args ...any) string { return l.db.NewRaw(query, args...).String() }

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}
