package app

import (
	"context"

	"reflib/internal/app/feature/datafolder"
	"reflib/internal/app/feature/extensions"
	"reflib/internal/datafiles"

	c "reflib/internal/contracts"
)

// The extensions' ties to the rest of the app (ADR 0072, step 2.1): their
// call log in the logs folder, the sources read again when an extension's
// results are dropped, and the job of their handshakes.

// UseExtensions makes the extensions over the core's library and base,
// with their call log when the core has a data folder, and registers their
// job. Call it after DataDir is set.
func (k *Core) UseExtensions() {
	x := extensions.NewExtensions(k.Base, k.Lib)
	if k.DataDir != "" {
		calls, err := datafolder.OpenCallLog(datafolder.LogDir(k.DataDir), datafiles.ExtensionCalls, extensions.CallsKept, extensions.Call.Whole)
		if err != nil {
			logger.Error("extensions: open the call log", "err", err)
		} else {
			x.Log = calls
		}
	}
	x.Reread = func(ctx context.Context, files []c.FileID) {
		if k.Origins.Sources != nil {
			k.Origins.Sources.Reread(ctx, files)
		}
	}
	k.Extensions = x
	k.Runner.Add(x.Job())
}
