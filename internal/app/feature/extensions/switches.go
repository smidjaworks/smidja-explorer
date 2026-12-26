package extensions

import (
	"context"
	"encoding/json"
	"slices"

	"reflib/internal/app/setting"
	"reflib/internal/extensions"

	c "reflib/internal/contracts"
)

// Scope is what an extension may see, as the store keeps it: the library
// folders by ID; none is every library folder.
type Scope struct {
	Folders []c.DirID `json:"folders"`
}

// noFolder is the ID no folder has: a scope of it alone sees nothing.
const noFolder c.DirID = -1

// ScopeOf reads the scope stored of e: {} and the empty are every folder. One
// that cannot be read is no folder, never more than the owner chose.
func ScopeOf(e c.Extension) Scope {
	var s Scope
	if len(e.Scope) == 0 {
		return s
	}
	if err := json.Unmarshal(e.Scope, &s); err != nil {
		logger.Error("an extension's scope cannot be read; it sees no folder", "extension", e.ID, "err", err)
		return Scope{Folders: []c.DirID{noFolder}}
	}
	return s
}

// Switch switches the extension id on or off. One whose manifest file
// changed stays off until Agree agrees to it; one switched on is reached
// at once, and its failures start again from none.
func (x *Extensions) Switch(ctx context.Context, id string, on bool) error {
	e, err := x.store.Extension(ctx, id)
	if err != nil {
		return storeError(err)
	}
	if on {
		if err := x.notRevoked(ctx, e); err != nil { // its source revoked it (marketplace.go)
			return err
		}
	}
	if on && e.Form != c.ExtensionAddress {
		if err := x.checkFile(ctx, e); err != nil {
			return err
		}
		if err := x.switchOnRun(ctx, e); err != nil {
			return err
		}
	}
	if on {
		err = x.store.SetExtensionOn(ctx, id, true)
	} else {
		err = x.turnOff(ctx, id)
	}
	if err != nil {
		return storeError(err)
	}
	x.answerNotice(id, on)
	x.with(id, func(h *held) { h.failedOff, h.failures = false, nil })
	x.changed(nil)
	if on {
		x.look.Kick()
	}
	return nil
}

// SwitchAll is the one switch for all extensions: off, none is called.
func (x *Extensions) SwitchAll(ctx context.Context, on bool) error {
	if err := setting.Write(ctx, x.store, KeyOn, on); err != nil {
		return storeError(err)
	}
	if !on {
		x.runs.cancelOf("")
		x.dialogs.dropOf("")
		if x.tools != nil {
			x.tools.stopEvery()
		}
	}
	x.answerNotice("", on)
	x.changed(nil)
	if on {
		x.look.Kick()
	}
	return nil
}

// Grant grants the extension id the permissions ticked among those of the
// manifest agreed to (those always given are given), from its page. It
// agrees to nothing: a changed file, more asked or a changed command stay
// for the review's Agree.
func (x *Extensions) Grant(ctx context.Context, id string, ticked []string) error {
	e, err := x.store.Extension(ctx, id)
	if err != nil {
		return storeError(err)
	}
	m, err := agreedManifest(e)
	if err != nil {
		return storeError(err)
	}
	if err := x.store.SetExtensionGrant(ctx, id, grantJSON(extensions.NewGrant(m.Permissions, ticked))); err != nil {
		return storeError(err)
	}
	x.changed(nil)
	return nil
}

// SetScope sets the library folders the extension id may see; none is
// every library folder. A folder that is not one is refused (scopeOfNow).
// Its dialogs and places shown are forgotten.
func (x *Extensions) SetScope(ctx context.Context, id string, folders []c.DirID) error {
	e, err := x.store.Extension(ctx, id)
	if err != nil {
		return storeError(err)
	}
	dirs, err := x.store.LibraryDirs(ctx)
	if err != nil {
		return storeError(err)
	}
	kept, ok := scopeOfNow(folders, ScopeOf(e).Folders, dirs)
	if !ok {
		return errScope()
	}
	raw, err := json.Marshal(Scope{Folders: kept})
	if err != nil {
		return storeError(err)
	}
	if err := x.store.SetExtensionScope(ctx, id, raw); err != nil {
		return storeError(err)
	}
	x.dialogs.dropOf(id) // their files and views were checked against the folders before
	x.changed(nil)
	return nil
}

// scopeOfNow are the folders asked for that are library folders now. One of
// the scope before that is none any more (a folder taken out of the library,
// noFolder) comes back with every change of the page and is left out; any
// other is refused, false, and so are folders of which none is left: that
// would be every folder.
func scopeOfNow(asked, before []c.DirID, library []c.Dir) ([]c.DirID, bool) {
	var kept []c.DirID
	for _, f := range asked {
		switch {
		case slices.ContainsFunc(library, func(d c.Dir) bool { return d.ID == f }):
			kept = append(kept, f)
		case !slices.Contains(before, f):
			return nil, false
		}
	}
	return kept, len(kept) > 0 || len(asked) == 0
}

// Remove removes the extension id: its row, its archive unpacked, and with
// dropResults what it found, whose files' sources are then read again.
// What it answers meanwhile is not kept (writing), and no install of it
// runs at once (installing).
func (x *Extensions) Remove(ctx context.Context, id string, dropResults bool) error {
	x.installing.Lock()
	defer x.installing.Unlock()
	e, err := x.store.Extension(ctx, id)
	if err != nil {
		return storeError(err)
	}
	defer x.holdTool(e)()
	files, err := x.removeRow(ctx, id, dropResults)
	if err != nil {
		return storeError(err)
	}
	if e.Form == c.ExtensionArchive {
		if err := removeUnpacked(x.b.DataDir, id); err != nil {
			logger.Error("remove an extension's files", "extension", id, "err", err)
		}
	}
	x.mu.Lock()
	delete(x.held, id)
	x.mu.Unlock()
	if err := x.writeBackground(ctx, id, false); err != nil {
		logger.Error("switch a removed extension's background line off", "extension", id, "err", err)
	}
	if len(files) > 0 && x.Reread != nil {
		x.Reread(ctx, files)
	}
	logger.Info("an extension was removed", "extension", id, "results dropped", dropResults)
	x.changed(nil)
	return nil
}

// removeRow removes the extension id's row, and with dropResults what it
// found and its evidence, whose files it gives: no reply is being written
// meanwhile, and one that comes after finds the row gone (mayWrite).
func (x *Extensions) removeRow(ctx context.Context, id string, dropResults bool) ([]c.FileID, error) {
	x.writing.Lock()
	defer x.writing.Unlock()
	files, err := x.store.RemoveExtension(ctx, id, dropResults)
	if err != nil {
		return nil, err
	}
	if err := x.dropEvidence(ctx, id, files); err != nil {
		logger.Error("drop the evidence of an extension's results", "extension", id, "err", err)
	}
	return files, nil
}
