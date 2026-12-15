package extensions

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"

	"reflib/internal/app/apierr"
	"reflib/internal/extensions"
	"reflib/internal/extensions/call"
	"reflib/internal/extensions/pack"

	c "reflib/internal/contracts"
)

// The three ways in (docs/design/extensions.md §4.1): a folder, left where
// it is; a package, unpacked into the data folder; an address, a tool the
// owner runs. Each manifest is checked, nothing runs, and the extension is
// added off, with only the permissions always given: the owner grants the
// rest and switches it on.

// AddFolder adds the extension in the folder at path.
func (x *Extensions) AddFolder(ctx context.Context, path string) (c.Extension, error) {
	r, err := readFolder(ctx, x.b.Files, path)
	if err != nil {
		return c.Extension{}, apierr.Disk(path, err)
	}
	if r.checked.Refused() {
		return c.Extension{}, errFindings(r.checked.Findings)
	}
	x.installing.Lock()
	e, err := x.register(ctx, x.rowOf(r, c.ExtensionFolder, path), r.checked.Findings)
	x.installing.Unlock()
	if err == nil && e.Address != "" {
		_ = x.handshake(ctx, e.ID) // a tool not running yet is no reason to refuse
	}
	return e, err
}

// AddPackage adds the .smidja-extension at path: checked as the family's
// container, then unpacked into extensions\<id>\<version>\ of the data
// folder. An ID added already is refused: ReviewFile tells an update.
// One add at a time: a second of the same ID never touches the files of
// the first.
func (x *Extensions) AddPackage(ctx context.Context, path string) (c.Extension, error) {
	return x.addPackage(ctx, path, "", "")
}

// addPackage is AddPackage of a version from a market source, at the level
// it lists (both "" for a file, whose level is its signature's), held to
// the least level to install.
func (x *Extensions) addPackage(ctx context.Context, path, source, listed string) (c.Extension, error) {
	v, err := x.readVerdict(ctx, path)
	if err != nil {
		return c.Extension{}, err
	}
	id := v.Manifest.Manifest.ID
	if err := x.atLeast(ctx, id, v.Manifest.Manifest.Version, verdictLevel(v, listed)); err != nil {
		return c.Extension{}, err
	}
	x.installing.Lock()
	defer x.installing.Unlock()
	if err := x.packageNotRevoked(ctx, v); err != nil {
		return c.Extension{}, err
	}
	if err := x.free(ctx, id); err != nil {
		return c.Extension{}, err
	}
	if err := removeUnpacked(x.b.DataDir, id); err != nil { // what an earlier install left
		return c.Extension{}, apierr.Disk(path, err)
	}
	r, dir, err := x.unpackRead(ctx, path, v, "")
	if err != nil {
		return c.Extension{}, err
	}
	row := x.rowOf(r, c.ExtensionArchive, dir)
	row.Signer, row.Source, row.Level = v.Key, source, listed
	e, err := x.register(ctx, row, r.checked.Findings)
	if err != nil {
		removeQuietly(x.b.DataDir, dir)
	}
	return e, err
}

// AddAddress adds the tool listening at address: its handshake must answer
// with a manifest for this app.
func (x *Extensions) AddAddress(ctx context.Context, address string) (c.Extension, error) {
	key := newKey()
	client, err := call.New(call.Options{Address: address, Key: key, AppVersion: x.b.Version, Timeouts: x.Timeouts, Backoff: x.Backoff})
	if err != nil {
		return c.Extension{}, errAddress(address)
	}
	kept := false
	defer func() {
		if !kept {
			client.CloseIdle() // not the extension's: dropped
		}
	}()
	start := x.now()
	hello, err := client.Handshake(ctx)
	if err != nil {
		return c.Extension{}, errUnreachable(err)
	}
	m := hello.Manifest
	defer x.logCall(Call{At: start, Extension: m.ID, Hook: extensions.Handshake, Result: resultOK, Ms: x.now().Sub(start).Milliseconds(), Got: int64(len(hello.Raw))})
	findings := extensions.CheckAddressed(m)
	if extensions.Refusing(findings) {
		return c.Extension{}, errFindings(findings)
	}
	row := c.Extension{
		ID: m.ID, Name: english(m.Name), Version: m.Version, Form: c.ExtensionAddress, Address: address,
		Manifest: json.RawMessage(hello.Raw), ManifestSHA256: sum(hello.Raw), Granted: grantJSON(extensions.NewGrant(m.Permissions, nil)),
		CallKey: key, Added: x.now(),
	}
	x.installing.Lock()
	e, err := x.register(ctx, row, findings)
	x.installing.Unlock()
	if err == nil {
		kept = true
		x.with(e.ID, func(h *held) { h.client, h.clientFor = client, address })
		if err = x.compare(ctx, e, hello); err == nil {
			return x.store.Extension(ctx, e.ID)
		}
	}
	return e, err
}

// rowOf is the row of a folder read: its manifest with the texts resolved.
func (x *Extensions) rowOf(r read, form c.ExtensionForm, dir string) c.Extension {
	m := resolved(r.checked.Manifest, r.checked.Locales)
	raw, err := json.Marshal(m)
	if err != nil {
		raw = r.raw // a manifest read is always written again; never here
	}
	return c.Extension{
		ID: m.ID, Name: english(m.Name), Version: m.Version, Form: form, Path: dir, Address: m.Address,
		Manifest: raw, ManifestSHA256: r.sha, ProgramSHA256: r.program,
		Granted: grantJSON(extensions.NewGrant(m.Permissions, nil)), CallKey: newKey(), Added: x.now(),
	}
}

// free refuses an id an extension has already.
func (x *Extensions) free(ctx context.Context, id string) error {
	_, err := x.store.Extension(ctx, id)
	switch {
	case err == nil:
		return errExists(id)
	case errors.Is(err, c.ErrNoRow):
		return nil
	}
	return storeError(err)
}

// register adds the row, refused when its ID has one, and holds the
// manifest's warnings.
func (x *Extensions) register(ctx context.Context, e c.Extension, findings []extensions.Finding) (c.Extension, error) {
	if err := x.store.InsertExtension(ctx, e); errors.Is(err, c.ErrExists) {
		return c.Extension{}, errExists(e.ID)
	} else if err != nil {
		return c.Extension{}, storeError(err)
	}
	x.with(e.ID, func(h *held) { *h = held{reach: h.reach, warnings: warnings(findings)} })
	x.changed(nil)
	logger.Info("an extension was added", "extension", e.ID, "form", e.Form, "version", e.Version)
	return x.store.Extension(ctx, e.ID)
}

// readPackage reads the package at path, the owner's file, within the
// package's limit.
func readPackage(ctx context.Context, files c.Files, path string) ([]byte, error) {
	r, err := files.Open(ctx, path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = r.Close() }()
	return io.ReadAll(io.LimitReader(r, pack.DefaultLimits.MaxSize+1)) // past the limit, pack.Read refuses it
}

// newKey is a new caller's key: 32 random bytes in hex.
func newKey() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b) // never fails (crypto/rand)
	return hex.EncodeToString(b)
}

// grantJSON is a grant as the store keeps it.
func grantJSON(g extensions.Grant) json.RawMessage {
	if g == nil {
		g = extensions.Grant{}
	}
	b, _ := json.Marshal(g) // a list of strings
	return b
}

// errText is err's text; "" for none.
func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
