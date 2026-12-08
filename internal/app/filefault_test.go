package app

import (
	"testing"

	c "reflib/internal/contracts"
)

// A request Go made wrong is not the file's fault (apierr.FileFault),
// though a job fails for good on bad_request too.
func TestAJobFailsForGoodOnBadRequestToo(t *testing.T) {
	t.Parallel()
	if !permanent(&c.WorkerError{Code: c.ErrBadRequest}) || permanent(&c.WorkerError{Code: c.ErrOutOfMemory}) {
		t.Error("a job fails for good on bad_request and the file's faults alone")
	}
}
