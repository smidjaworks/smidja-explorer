package app

import (
	"context"
	"fmt"
	"testing"

	c "reflib/internal/contracts"
)

// The file itself is bad only by the worker's codes for the file; a
// request Go made wrong, or anything else, is not the file's fault, though
// a job fails for good on bad_request too.
func TestFileFaultIsTheWorkersAnswerAboutTheFile(t *testing.T) {
	cases := []struct {
		err  error
		want bool
	}{
		{&c.WorkerError{Code: c.ErrNotFound}, true},
		{&c.WorkerError{Code: c.ErrDecodeFailed}, true},
		{fmt.Errorf("batch: %w", &c.WorkerError{Code: c.ErrUnsupported}), true},
		{&c.WorkerError{Code: c.ErrNoPreview}, true},
		{&c.WorkerError{Code: c.ErrBadRequest}, false},
		{&c.WorkerError{Code: c.ErrOutOfMemory}, false},
		{context.DeadlineExceeded, false},
	}
	for _, tc := range cases {
		if got := fileFault(tc.err); got != tc.want {
			t.Errorf("fileFault(%v) = %v", tc.err, got)
		}
	}
	if !permanent(&c.WorkerError{Code: c.ErrBadRequest}) || permanent(&c.WorkerError{Code: c.ErrOutOfMemory}) {
		t.Error("a job fails for good on bad_request and the file's faults alone")
	}
}
