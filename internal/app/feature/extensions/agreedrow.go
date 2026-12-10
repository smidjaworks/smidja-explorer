package extensions

import (
	"context"

	c "reflib/internal/contracts"
)

// putAgreed writes what Agree agreed to onto the row as it is now, read
// again just before: the manifest, its hashes, version, name and address,
// the grant and the command. A switch, a scope or a cap changed while the
// files were read and the runtime checked stays as it was changed.
func (x *Extensions) putAgreed(ctx context.Context, next c.Extension) error {
	row, err := x.store.Extension(ctx, next.ID)
	if err != nil {
		return err
	}
	row.Manifest, row.ManifestSHA256, row.ProgramSHA256 = next.Manifest, next.ManifestSHA256, next.ProgramSHA256
	row.Version, row.Name, row.Address = next.Version, next.Name, next.Address
	row.Granted, row.Command = next.Granted, next.Command
	return x.store.PutExtension(ctx, row)
}
