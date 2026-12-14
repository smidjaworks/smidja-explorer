package sqlitelib

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
)

// cancelAfter cancels the write's context once a statement starting with
// prefix ran: every statement of the transaction worked, its COMMIT fails.
type cancelAfter struct {
	prefix string
	cancel context.CancelFunc
}

func (h cancelAfter) BeforeQuery(ctx context.Context, _ *bun.QueryEvent) context.Context { return ctx }

func (h cancelAfter) AfterQuery(_ context.Context, e *bun.QueryEvent) {
	if e.Err == nil && strings.HasPrefix(e.Query, h.prefix) {
		h.cancel()
	}
}

// A write whose COMMIT fails tells nothing and leaves the store as it was
// (ADR 0051 §6).
func TestAFailedCommitTellsNothing(t *testing.T) {
	t.Parallel()
	lib := open(t)
	file := oneFile(t, lib)
	tag, err := lib.PutTag(context.Background(), 0, c.Tag{Type: c.TagGeneral, Name: "hands"})
	if err != nil {
		t.Fatal(err)
	}
	var told []c.Change
	lib.OnChange(func(ch c.Change) { told = append(told, ch) })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	lib.db = lib.db.WithQueryHook(cancelAfter{prefix: `INSERT INTO "file_tags"`, cancel: cancel})

	err = lib.SetState(ctx, 0, []c.FileID{file}, tag, c.TagConfirmed)
	if err == nil {
		t.Fatal("the write committed")
	}
	if len(told) != 0 {
		t.Errorf("a failed COMMIT told %+v", told)
	}
	if got, _ := lib.Assignments(context.Background(), file); len(got) != 0 {
		t.Errorf("the tag stayed: %+v", got)
	}
}

// oneFile lists one file into a folder.
func oneFile(t *testing.T, lib *Library) c.FileID {
	t.Helper()
	ctx := context.Background()
	if err := lib.UpsertScan(ctx, filepath.FromSlash("/lib"), []c.ScanEntry{{Name: "a.png", Kind: c.KindImage, Size: 1}}); err != nil {
		t.Fatal(err)
	}
	ids, err := lib.QueryIDs(ctx, c.Query{})
	if err != nil || len(ids) != 1 {
		t.Fatalf("files %v, %v", ids, err)
	}
	return ids[0]
}
