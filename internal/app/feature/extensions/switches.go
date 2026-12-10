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

// ScopeOf reads a stored scope; one that does not parse is every folder.
func ScopeOf(raw json.RawMessage) Scope {
	var s Scope
	_ = json.Unmarshal(raw, &s) // {} and the empty are every folder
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
		if err := x.notRevoked(ctx, e); err != nil { // its source revoked it (marketrevoked.go)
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
	if err := x.store.SetExtensionOn(ctx, id, on); err != nil {
		return storeError(err)
	}
	if !on {
		x.stopTool(id)
		x.dialogs.dropOf(id)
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
	if !on && x.tools != nil {
		x.tools.stopEvery()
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

// Agree is the review's: it grants the extension id the permissions ticked
// among those its manifest asks now (those always given are given), and
// agrees to that manifest: a changed file's, or what its tool serves
// beyond the agreed; and for a tool the app starts, to its program and the
// command it starts with now, when its runtime is ready (consent.go).
func (x *Extensions) Agree(ctx context.Context, id string, ticked []string) error {
	e, err := x.store.Extension(ctx, id)
	if err != nil {
		return storeError(err)
	}
	next, found, err := x.agreed(ctx, e)
	if err != nil {
		return err
	}
	m, err := agreedManifest(next)
	if err != nil {
		return storeError(err)
	}
	next.Granted = grantJSON(extensions.NewGrant(m.Permissions, ticked))
	next = x.agreeCommand(ctx, next)
	if err := x.putAgreed(ctx, next); err != nil {
		return storeError(err)
	}
	x.with(id, func(h *held) {
		h.changed, h.asksMore = false, nil
		if found != nil {
			h.warnings = warnings(found)
		}
	})
	x.changed(nil)
	return nil
}

// agreed is the row with the manifest as it is now, which the owner agrees
// to: a folder's or an archive's read again, or what an address served at
// the last handshake. found are the folder's findings, nil for an address.
func (x *Extensions) agreed(ctx context.Context, e c.Extension) (c.Extension, []extensions.Finding, error) {
	if e.Form == c.ExtensionAddress {
		var served *extensions.Manifest
		var raw []byte
		x.with(e.ID, func(h *held) { served, raw = h.served, h.servedRaw })
		if served != nil {
			e.Manifest, e.Version, e.Name = raw, served.Version, english(served.Name)
		}
		return e, nil, nil
	}
	r, err := readFolder(ctx, x.b.Files, e.Path)
	if err != nil {
		return e, nil, errRefused(extensions.CodeFileMissing, e.Path, err.Error())
	}
	if r.checked.Refused() {
		return e, nil, errFindings(r.checked.Findings)
	}
	row := x.rowOf(r, e.Form, e.Path)
	e.Manifest, e.ManifestSHA256, e.ProgramSHA256 = row.Manifest, row.ManifestSHA256, row.ProgramSHA256
	e.Version, e.Name, e.Address = row.Version, row.Name, row.Address
	return e, r.checked.Findings, nil
}

// SetScope sets the library folders the extension id may see; none is
// every library folder. A folder that is not one is refused. Its dialogs
// and places shown are forgotten.
func (x *Extensions) SetScope(ctx context.Context, id string, folders []c.DirID) error {
	dirs, err := x.store.LibraryDirs(ctx)
	if err != nil {
		return storeError(err)
	}
	for _, f := range folders {
		if !slices.ContainsFunc(dirs, func(d c.Dir) bool { return d.ID == f }) {
			return errScope()
		}
	}
	raw, err := json.Marshal(Scope{Folders: slices.Clone(folders)})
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

// Remove removes the extension id: its row, its archive unpacked, and with
// dropResults what it found, whose files' sources are then read again.
func (x *Extensions) Remove(ctx context.Context, id string, dropResults bool) error {
	e, err := x.store.Extension(ctx, id)
	if err != nil {
		return storeError(err)
	}
	x.stopToolOf(e)
	files, err := x.store.RemoveExtension(ctx, id, dropResults)
	if err != nil {
		return storeError(err)
	}
	if e.Form == c.ExtensionArchive {
		if err := removeUnpacked(x.b.DataDir, id); err != nil {
			logger.Error("remove an extension's files", "extension", id, "err", err)
		}
	}
	x.dialogs.dropOf(id)
	x.mu.Lock()
	delete(x.held, id)
	x.mu.Unlock()
	if err := x.writeBackground(ctx, id, false); err != nil {
		logger.Error("switch a removed extension's background line off", "extension", id, "err", err)
	}
	if err := x.dropEvidence(ctx, id, files); err != nil {
		logger.Error("drop the evidence of an extension's results", "extension", id, "err", err)
	}
	if len(files) > 0 && x.Reread != nil {
		x.Reread(ctx, files)
	}
	logger.Info("an extension was removed", "extension", id, "results dropped", dropResults)
	x.changed(nil)
	return nil
}
