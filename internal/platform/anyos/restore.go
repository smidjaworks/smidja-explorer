package anyos

import (
	"context"
	"time"

	"reflib/internal/contracts"
)

// RestoreEach is contracts.Files' RestoreAll by one Restore for each item,
// for a system whose bin is not built and for the fakes.
func RestoreEach(ctx context.Context, files interface {
	Restore(ctx context.Context, path string, after time.Time) error
}, items []contracts.Binned,
) []error {
	errs := make([]error, len(items))
	for i, it := range items {
		errs[i] = files.Restore(ctx, it.Path, it.After)
	}
	return errs
}
