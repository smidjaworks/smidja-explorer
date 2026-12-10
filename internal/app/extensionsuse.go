package app

import (
	"context"
	"io"

	"reflib/internal/app/feature/datafolder"
	"reflib/internal/app/feature/extensions"
	"reflib/internal/datafiles"

	c "reflib/internal/contracts"
)

// The extensions' ties to the rest of the app (ADR 0072, steps 2.1 and
// 2.2, 3.1): their call log in the logs folder, what their commands are
// given (extensiongive.go), the tools the app starts with
// their output there, the crash marker read at the start, the sources read
// again when an extension's results are dropped, and the job of their
// handshakes, whose stop also stops the tools.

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
	tools := x.UseTools()
	if k.DataDir != "" {
		logs := datafolder.LogDir(k.DataDir)
		tools.Log = func(id string) (io.WriteCloser, error) { return datafolder.OpenToolLog(logs, id) }
	}
	x.ReadCrashMarker()
	x.Reread = func(ctx context.Context, files []c.FileID) {
		if k.Origins.Sources != nil {
			k.Origins.Sources.Reread(ctx, files)
		}
	}
	x.Give, x.FolderFiles = k.giveExtension, k.extensionFolder
	k.Extensions = x
	k.Runner.Add(x.Job())
}
