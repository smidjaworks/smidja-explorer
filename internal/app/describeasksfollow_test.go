package app

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/models"

	c "reflib/internal/contracts"
)

// followedAsk has the folder rel asked for with its subfolders, and
// followed.
func followedAsk(t *testing.T, r *transferRig, rel string) {
	t.Helper()
	roles := NewModelRoles(r.core.Lib, nil, models.Runners{})
	r.core.UseModels(roles, NewDescribe(r.core.Lib, nil, roles.Registry, r.core.Files, aRun()), NewCensus(r.core.Lib, roles.Registry))
	r.core.Describe.asks.all = []*ask{{
		ID: 1, Name: r.at(rel),
		Scope: api.DescribeScope{Kind: api.ScopeDir, Dir: r.dir(t, r.at(rel)).ID, Below: true, Follow: true},
	}}
	r.core.Describe.saveAsks(tctx)
}

// arrives lists a new picture in the folder new below rel and tells the
// asks of it.
func arrives(t *testing.T, r *transferRig, rel string) c.FileID {
	t.Helper()
	dir := filepath.Join(r.at(rel), "new")
	must(t, os.MkdirAll(dir, 0o755))
	must(t, os.WriteFile(filepath.Join(dir, "fresh.png"), []byte(rel), 0o600))
	_, err := r.core.Scan.ScanDir(tctx, dir)
	must(t, err)
	rows, err := r.core.Lib.FilesAt(tctx, []string{filepath.Join(dir, "fresh.png")})
	must(t, err)
	if len(rows) != 1 {
		t.Fatalf("%d rows of the new picture", len(rows))
	}
	must(t, r.core.Describe.followNew(tctx, []c.FileID{rows[0].ID}))
	return rows[0].ID
}

// A followed folder is followed wherever the app takes it, and back: the
// Queue names where it is, and the new pictures of its subfolders join the
// ask, after a restart too.
func TestAFollowedFolderIsFollowedWhereItGoes(t *testing.T) {
	t.Parallel()
	for _, tc := range allFollows() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r, wait := newFollowRig(t)
			followedAsk(t, r, tc.rule)
			named := func(when, rel string) {
				t.Helper()
				if got := r.core.Describe.AsksNow()[0].Name; got != r.at(rel) {
					t.Errorf("%s the ask is of %s, want %s", when, got, r.at(rel))
				}
			}
			tc.goes(t, r, wait)
			named("after it", tc.after)
			fresh := arrives(t, r, tc.after)
			if left := r.core.Describe.asks.all[0].Left; !slices.Contains(left, fresh) {
				t.Errorf("the ask has %v, want the new picture %d", left, fresh)
			}
			must(t, r.core.Describe.loadAsks(tctx))
			named("after a restart", tc.after)
			if res := mustTurn(t, newUndo(r.core).Undo, api.StepUndone); res.Transfer != 0 {
				wait(res.Transfer, "done")
			}
			named("undone", tc.rule)
		})
	}
}
