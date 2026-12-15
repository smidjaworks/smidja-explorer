package extensions

import (
	"context"

	c "reflib/internal/contracts"
)

// How an extension goes off and how its files are swapped, each in one
// place. turnOff is every way off: the owner's switch, failures, a changed
// file, a changed command. Its row is written first, then what it has
// running ends (halt): its commands, its tool, its views. holdTool keeps
// its tool from starting while its version is swapped or its row removed
// (Update, GoBack, Remove), so no call brings the version before back.

// turnOff switches the extension id off and ends what it has running. The
// row is written whatever became of ctx: the stop ends a start under way,
// whose context this may be. The caller tells the UI.
func (x *Extensions) turnOff(ctx context.Context, id string) error {
	err := x.store.SetExtensionOn(context.WithoutCancel(ctx), id, false)
	x.halt(id)
	return err
}

// halt ends what the extension id has running: its commands are
// cancelled, its tool stopped without waiting, its dialogs and places
// forgotten. Its background line ends as the UI is told (changed).
func (x *Extensions) halt(id string) {
	x.runs.cancelOf(id)
	x.stopTool(id)
	x.dialogs.dropOf(id)
}

// holdTool halts e and keeps its tool from starting until release; a call
// meanwhile waits, then goes by the row as it is. For an archive, whose
// program runs from files about to go, it waits until the tool has ended
// (at most quitWithin).
func (x *Extensions) holdTool(e c.Extension) (release func()) {
	release = func() {}
	if x.tools != nil {
		release = x.tools.hold(e.ID)
	}
	x.halt(e.ID)
	if x.tools != nil && e.Form == c.ExtensionArchive {
		x.tools.wait(e.ID, quitWithin)
	}
	return release
}
