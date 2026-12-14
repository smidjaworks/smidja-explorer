package apierr

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// A nil error stays nil: a call that worked is not turned into a failure.
func TestStoreOfNoErrorIsNone(t *testing.T) {
	t.Parallel()
	if err := Store(nil, FileUnknown()); err != nil {
		t.Errorf("Store(nil) = %v", err)
	}
}

// An error already for the UI keeps its code and reason through Store,
// wrapped or not: a refusal is not turned into an internal error.
func TestStoreKeepsAnErrorForTheUI(t *testing.T) {
	t.Parallel()
	for _, in := range []error{FolderUnknown(), fmt.Errorf("put: %w", FolderUnknown())} {
		var e *api.APIError
		if err := Store(in, FileUnknown()); !errors.As(err, &e) || e.Reason != api.ReasonFolderUnknown {
			t.Errorf("Store(%v) = %v", in, err)
		}
	}
}

// The file itself is bad only by the worker's codes for the file; a
// request Go made wrong, or anything else, is not the file's fault.
func TestFileFaultIsTheWorkersAnswerAboutTheFile(t *testing.T) {
	t.Parallel()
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

// A folder the data or the models folder moves to is refused inside a
// library folder and above one, with the library folder named (board 160).
func TestAMoveMeetingALibraryFolderIsRefused(t *testing.T) {
	t.Parallel()
	p := filepath.FromSlash
	libraries := []string{p("/art"), p("/refs")}
	for path, want := range map[string]string{
		p("/refs/reflib-data"): api.ReasonMoveInLibrary,
		p("/refs"):             api.ReasonMoveInLibrary,
		p("/"):                 api.ReasonMoveHoldsLibrary,
		p("/models"):           "",
	} {
		err := MoveMeetsLibrary(path, libraries)
		var e *api.APIError
		switch {
		case want == "" && err != nil:
			t.Errorf("%s: refused with %v", path, err)
		case want != "" && (!errors.As(err, &e) || e.Reason != want || e.Values[api.ValueLibrary] == ""):
			t.Errorf("%s: %v, want %s with the library folder", path, err, want)
		}
	}
}
