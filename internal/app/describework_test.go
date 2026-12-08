package app

import (
	"testing"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// A description batch tells the log of each file: done, or failed with
// its code (board 95).
func TestADescriptionBatchTellsTheWorkLog(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 3)
	r.describe.Work = NewWorkLog(r.lib)
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	path, err := r.lib.Path(tctx, r.files[1])
	must(t, err)
	r.captioner.Fail[path] = &c.WorkerError{Code: c.ErrCut, Message: "cut"}
	running := r.describe.running()
	must(t, r.describe.fill(tctx, running))
	_, err = r.describe.turn(tctx, running)
	must(t, err)
	page := r.describe.Work.Done(api.WorkQuery{Kind: api.JobDescribe, Role: string(c.RoleCaptionerImage)}, 0, 10)
	if page.Total != 3 || page.Failed != 1 {
		t.Fatalf("the batch in the log: %+v", page)
	}
	for _, row := range page.Rows {
		if row.Name == "" || row.DirPath == "" || (row.File == int64(r.files[1])) != (row.Code == c.ErrCut) {
			t.Errorf("a row: %+v", row)
		}
	}
}
