package apierr

import (
	"context"
	"fmt"
	"testing"

	c "reflib/internal/contracts"
)

// A nil error stays nil: a call that worked is not turned into a failure.
func TestStoreOfNoErrorIsNone(t *testing.T) {
	if err := Store(nil, FileUnknown()); err != nil {
		t.Errorf("Store(nil) = %v", err)
	}
}

// The file itself is bad only by the worker's codes for the file; a
// request Go made wrong, or anything else, is not the file's fault.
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
		if got := FileFault(tc.err); got != tc.want {
			t.Errorf("FileFault(%v) = %v", tc.err, got)
		}
	}
}
