package lookalikes

import (
	"cmp"
	"errors"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/app/base"
	"reflib/internal/conv"
	"reflib/internal/index"
	"reflib/internal/platform/platformtest"

	c "reflib/internal/contracts"
)

var (
	tctx   = apptest.Ctx
	must   = apptest.Must
	reason = apptest.Reason
	near   = apptest.Near
	idsIn  = apptest.IDsIn
)

// lookalikeLib is apptest's LikeLib with the look-alikes over a base of it.
type lookalikeLib struct {
	*apptest.LikeLib
	look *Lookalikes
}

func newLookalikeLib(t *testing.T) *lookalikeLib {
	t.Helper()
	l := apptest.NewLikeLib(t)
	b := newBase(l.Lib)
	b.Held, b.Vectors = l.Held, l.Vectors
	return &lookalikeLib{LikeLib: l, look: NewLookalikes(b)}
}

// newBase is a base on lib with the fakes of the platform.
func newBase(lib c.Library) *base.Base {
	fake := platformtest.NewFake()
	return &base.Base{Lib: lib, Plat: fake, Files: fake, Run: apptest.ARun(), Scan: &index.Scanner{Store: lib, Files: fake}}
}

// undoLast turns the newest step back and makes the groups again, as
// the assembly's undo does once it has turned an answer.
func (l *lookalikeLib) undoLast() error {
	steps, err := l.Lib.Steps(tctx, c.UndoKeep)
	if err != nil || len(steps) == 0 {
		return cmp.Or(err, errors.New("no step to undo"))
	}
	if _, err := l.Lib.UndoStep(tctx, steps[0].ID); err != nil {
		return err
	}
	return l.look.Regroup(tctx)
}

func rowIDs(rows []api.FileRow) []c.FileID {
	return conv.Map(rows, func(r api.FileRow) c.FileID { return c.FileID(r.ID) })
}

func memberIDs(members []api.LookalikeMember) []c.FileID {
	return conv.Map(members, func(m api.LookalikeMember) c.FileID { return c.FileID(m.File.ID) })
}

func groupsOf(t *testing.T, svc *LookalikeService) api.LookalikePage {
	t.Helper()
	page, err := svc.LookalikeGroups(tctx, api.LookalikesLargest, 0, 100)
	must(t, err)
	return page
}
