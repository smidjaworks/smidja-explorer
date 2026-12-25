package app

import (
	"context"
	"io"

	"reflib/internal/api"

	"reflib/internal/app/feature/datafolder"
	"reflib/internal/app/feature/extensions"
	"reflib/internal/datafiles"
	marketreach "reflib/internal/extensions/market/reach"
	modelfetch "reflib/internal/models/fetch"

	c "reflib/internal/contracts"
)

// The extensions' ties to the rest of the app (ADR 0072, steps 2.1 and
// 2.2, 3.1): their call log in the logs folder, what their commands are
// given (extensiongive.go), what a dialog's view is checked against
// (extensionplace.go), the rows of the chooser of its folder and file
// fields (extensionchooser.go), the tools the app starts with
// their output there, the crash marker read at the start, the sources read
// again when an extension's results are dropped, the files and the hold of
// their background lines (step 3.4, extensionfind.go), the pictures they
// make of files (extensionpreview.go), the reads of a
// canvas's bridge and the tokens its document starts with (stage 6,
// extensionbridge.go), the language its calls say, the client of the
// marketplace's sources (ADR 0076), and the job of their handshakes, whose
// stop also stops the tools.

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
	x.Give, x.FolderFiles, x.FindFiles = k.giveExtension, k.extensionFolder, k.extensionFindFiles
	x.MayGive, x.HeldBack = k.extensionMayGive, k.extensionHeldBack
	x.RefsIn, x.FolderIn = k.extensionRefs, k.extensionFolderIn
	x.ChooserRows = k.extensionChooser
	x.Language = k.ShownLanguage
	x.BridgeRead, x.CanvasTokens = k.extensionBridgeRead, extensions.Tokens(k.CanvasTokens) // the canvas and its bridge (stage 6)
	x.UseFindHold(k.Runner.Hold(api.JobExtensionFind, false, nil))                          // the pause and the governor's light hold
	x.UsePreviewHold(k.Runner.Hold(api.JobExtensionPreview, false, nil))
	k.useExtensionPreviews(x)
	k.Market = newExtensionMarket(k.Base, k.Lib, x)
	if k.Plat != nil { // the marketplace's sources, through the app's client of the internet (ADR 0076)
		k.Market.Use(&marketreach.Client{HTTP: modelfetch.ExternalClient(k.Plat), Public: modelfetch.PublicClient(k.Plat)}, nil)
	}
	k.useExtensionEvents(x)
	k.Extensions = x
	k.Runner.Add(x.Job())
}

// WatchForExtensions is lib watched for the extensions' events (step
// 3.3): the shell hands NewCore the library so wrapped, and UseExtensions
// has its changes told. A core on a library not wrapped sends no events.
func WatchForExtensions(lib c.Library) c.Library { return extensions.Watch(lib) }

// useExtensionEvents has the library's changes told to the extensions
// (step 3.3), held while the pause holds the light work.
func (k *Core) useExtensionEvents(x *extensions.Extensions) {
	if w, ok := k.Lib.(*extensions.Watched); ok {
		w.Use(x)
	}
	x.UseEventHold(func() bool {
		if k.Governor == nil {
			return false
		}
		a, _ := k.Governor.Allow(c.WorkLight)
		return a == c.AllowPaused
	})
}
