package extensions

import (
	"context"

	c "reflib/internal/contracts"
)

// putAgreed writes what Agree agreed to onto the row, and only that: the
// manifest, its hashes, version, name and address, the grant and the
// command. A switch, a scope or a cap changed while the files were read
// and the runtime checked stays as it was changed.
func (x *Extensions) putAgreed(ctx context.Context, next c.Extension) error {
	return x.store.SetExtensionAgreed(ctx, next.ID, c.ExtensionAgreed{
		ExtensionRead: readOfRow(next), Granted: next.Granted, Command: next.Command,
	})
}

// readOfRow is what a manifest read set on the row e.
func readOfRow(e c.Extension) c.ExtensionRead {
	return c.ExtensionRead{
		Name: e.Name, Version: e.Version, Address: e.Address,
		Manifest: e.Manifest, ManifestSHA256: e.ManifestSHA256, ProgramSHA256: e.ProgramSHA256,
	}
}
