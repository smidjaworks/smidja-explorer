package app

import (
	"testing"

	"reflib/internal/app/job"
)

// Without vectors.db there is nothing to group: no groups are kept and no
// job of them is registered.
func TestNoFaceGroupsWithoutVectors(t *testing.T) {
	t.Parallel()
	core := newBareCore(t)
	core.Vectors = nil
	core.UseFaceGroups()
	if core.FaceGroups != nil {
		t.Error("groups kept without vectors.db")
	}
	if _, ok := core.Runner.Job(job.KindFaceGroups); ok {
		t.Error("the groups' job registered without vectors.db")
	}
}
