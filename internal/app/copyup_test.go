package app

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"reflib/internal/api"
)

// putFiles writes files below dir, by slash path.
func putFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		must(t, os.MkdirAll(filepath.Dir(p), 0o755))
		must(t, os.WriteFile(p, []byte(body), 0o644))
	}
}

// fileNames are the names of the files directly in dir, sorted.
func fileNames(t *testing.T, dir string) string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	must(t, err)
	var out []string
	for _, e := range entries {
		if !e.IsDir() {
			out = append(out, e.Name())
		}
	}
	slices.Sort(out)
	return strings.Join(out, ",")
}

func TestCopyUpSkipsTheSameFilesAndCountsTheTakenNames(t *testing.T) {
	t.Parallel()
	r, wait := newTransferRig(t)
	folder := filepath.Join(t.TempDir(), "Shenhe")
	putFiles(t, folder, map[string]string{
		"keep.jpg": "X", "a/001.jpg": "one", "a/dup.jpg": "X",
		"b/001.jpg": "two", "b/twin.png": "one", "b/c/deep.png": "d",
	})
	d := r.dir(t, folder)
	plan, err := r.ops.CopyUpPlan(tctx, d.ID)
	must(t, err)
	if plan.Found != 5 || plan.Subfolders != 3 || plan.Same != 2 || plan.Copy != 3 || plan.Taken != 1 || plan.Bytes != 7 {
		t.Fatalf("plan: %+v", plan)
	}
	if _, err := r.ops.CopyUp(plan.ID+1, "ask"); reason(err) != api.ReasonPlanGone {
		t.Errorf("another plan: %v", err)
	}
	id, err := r.ops.CopyUp(plan.ID, "keep_both")
	must(t, err)
	tr := wait(id, "done")
	if tr.Done != 3 || tr.Kind != "copyup" || tr.Renamed != 1 || tr.Clash != nil {
		t.Errorf("the copy: %+v", tr)
	}
	if got := fileNames(t, folder); got != "001 (2).jpg,001.jpg,deep.png,keep.jpg" {
		t.Errorf("the folder holds %s", got)
	}
	if got := fileNames(t, filepath.Join(folder, "b")); got != "001.jpg,twin.png" {
		t.Errorf("a subfolder changed: %s", got)
	}
	steps, err := r.core.Lib.Steps(tctx, 5)
	if err != nil || len(steps) == 0 || steps[0].Action != "file.copyup" || steps[0].Args["subfolders"] != "3" {
		t.Errorf("the step: %+v, %v", steps, err)
	}
}

func TestCopyUpRefusesAnAnswerItDoesNotKnow(t *testing.T) {
	t.Parallel()
	r, _ := newTransferRig(t)
	folder := filepath.Join(t.TempDir(), "f")
	putFiles(t, folder, map[string]string{"a/1.png": "1"})
	plan, err := r.ops.CopyUpPlan(tctx, r.dir(t, folder).ID)
	must(t, err)
	if _, err := r.ops.CopyUp(plan.ID, "replace"); reason(err) != api.ReasonBadChoice {
		t.Errorf("replace ahead: %v", err)
	}
}
