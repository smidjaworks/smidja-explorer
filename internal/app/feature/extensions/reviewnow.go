package extensions

import (
	"context"
	"strings"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/extensions"

	c "reflib/internal/contracts"
)

// The review before the owner agrees (docs/design/extensions.md §4.3;
// board 190): ReviewNow shows the extension as it is now, a changed
// folder's manifest and the command it would start with, and Agree agrees
// to exactly that and nothing that changed since it was shown.

// ReviewNow is the extension id as it is now, as Agree would keep it, and
// the name of that (agreeingOf) which Agree takes.
func (x *Extensions) ReviewNow(ctx context.Context, id string) (api.ExtensionNow, error) {
	e, err := x.store.Extension(ctx, id)
	if err != nil {
		return api.ExtensionNow{}, storeError(err)
	}
	next, found, err := x.current(ctx, e)
	if err != nil {
		return api.ExtensionNow{}, err
	}
	m, err := agreedManifest(next)
	if err != nil {
		return api.ExtensionNow{}, storeError(err)
	}
	var h held
	x.with(id, func(held *held) { h = *held })
	if found != nil {
		h.warnings = warnings(found)
	}
	out := x.viewAs(next, m, h, x.backgroundOn(ctx))
	out.Run.Agreed = e.Command // the one agreed before: next has the one it would start with now
	if run, ok := runOf(next); ok {
		before := next
		before.Command = e.Command
		out.Run.Agreed = agreedShown(before, run, h)
	}
	return api.ExtensionNow{Extension: x.marketView(ctx, next, out), Agreeing: agreeingOf(next)}, nil
}

// agreeingOf names what the owner agrees to with the row next: its
// manifest with the texts, the manifest file's and the program's hashes,
// and the command.
func agreeingOf(next c.Extension) string {
	return sum([]byte(strings.Join([]string{string(next.Manifest), next.ManifestSHA256, next.ProgramSHA256, next.Command}, "\x00")))
}

// Agree is the review's: it grants the extension id the permissions ticked
// among those its manifest asks now (those always given are given), and
// agrees to that manifest: a changed file's, or what its tool serves
// beyond the agreed; and for a tool the app starts, to its program and the
// command it starts with now, when its runtime is ready (consent.go).
// agreeing is what ReviewNow named: anything changed since is refused, for
// the owner to review again. What a folder's or a package's tool served
// before is forgotten, and a tool still running as it was is stopped: the
// manifest agreed to counts until the next handshake.
func (x *Extensions) Agree(ctx context.Context, id string, ticked []string, agreeing string) error {
	x.installing.Lock() // no version is swapped in meanwhile
	defer x.installing.Unlock()
	e, err := x.store.Extension(ctx, id)
	if err != nil {
		return storeError(err)
	}
	next, found, err := x.current(ctx, e)
	if err != nil {
		return err
	}
	if agreeingOf(next) != agreeing {
		return errChanged(id)
	}
	m, err := agreedManifest(next)
	if err != nil {
		return storeError(err)
	}
	next.Granted = grantJSON(extensions.NewGrant(m.Permissions, ticked))
	if err := x.putAgreed(ctx, next); err != nil {
		return storeError(err)
	}
	if agreeingOf(e) != agreeing {
		x.stopTool(id)
	}
	x.with(id, func(h *held) {
		h.changed, h.asksMore = false, nil
		if e.Form != c.ExtensionAddress {
			h.served, h.servedRaw = nil, nil
		}
		if found != nil {
			h.warnings = warnings(found)
		}
	})
	x.changed(nil)
	return nil
}

// current is the row as it is now, its manifest and its command.
func (x *Extensions) current(ctx context.Context, e c.Extension) (c.Extension, []extensions.Finding, error) {
	next, found, err := x.agreed(ctx, e)
	if err != nil {
		return next, nil, err
	}
	return x.agreeCommand(ctx, next), found, nil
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
		return e, nil, apierr.ExtensionRefused(extensions.CodeFileMissing, e.Path, err.Error())
	}
	if r.checked.Refused() {
		return e, nil, errFindings(r.checked.Findings)
	}
	row := x.rowOf(r, e.Form, e.Path)
	e.Manifest, e.ManifestSHA256, e.ProgramSHA256 = row.Manifest, row.ManifestSHA256, row.ProgramSHA256
	e.Version, e.Name, e.Address = row.Version, row.Name, row.Address
	return e, r.checked.Findings, nil
}
