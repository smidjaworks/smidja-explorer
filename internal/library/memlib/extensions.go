package memlib

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"time"

	c "reflib/internal/contracts"
)

// The extensions the owner registered and what they found
// (docs/design/extensions.md §14), each kept with its own copy of its
// JSON. Neither marks an area.

// resultKey is one result's file, extension and hook.
type resultKey struct {
	file      c.FileID
	extension string
	hook      string
}

// owned is an extension with copies of its JSON, so neither the caller
// nor the store changes the other's.
func owned(e c.Extension) c.Extension {
	e.Manifest = slices.Clone(e.Manifest)
	e.Granted = slices.Clone(e.Granted)
	e.Scope = slices.Clone(e.Scope)
	return e
}

func (l *Library) PutExtension(_ context.Context, e c.Extension) error {
	if !e.Valid() {
		return c.ErrBadExtension
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if was, ok := l.extensions[e.ID]; ok {
		e.Added = was.Added
	}
	l.extensions[e.ID] = owned(e.Stored())
	return nil
}

func (l *Library) InsertExtension(_ context.Context, e c.Extension) error {
	if !e.Valid() {
		return c.ErrBadExtension
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.extensions[e.ID]; ok {
		return c.ErrExists
	}
	l.extensions[e.ID] = owned(e.Stored())
	return nil
}

func (l *Library) SetExtensionAgreed(_ context.Context, id string, a c.ExtensionAgreed) error {
	if !a.Valid(a.Granted) {
		return c.ErrBadExtension
	}
	return l.editExtension(id, func(e *c.Extension) {
		setRead(e, a.ExtensionRead)
		e.Granted, e.Command = orEmptyList(a.Granted), a.Command
	})
}

func (l *Library) SetExtensionVersion(_ context.Context, id string, v c.ExtensionVersion) error {
	if !v.Valid(v.Granted) {
		return c.ErrBadExtension
	}
	return l.editExtension(id, func(e *c.Extension) {
		setRead(e, v.ExtensionRead)
		e.Path = v.Path
		if v.Granted != nil {
			e.Granted = orEmptyList(v.Granted)
		}
		if v.Signer != "" {
			e.Signer = v.Signer
		}
	})
}

// setRead sets what a manifest read writes on e.
func setRead(e *c.Extension, r c.ExtensionRead) {
	e.Name, e.Version, e.Address = r.Name, r.Version, r.Address
	e.Manifest, e.ManifestSHA256, e.ProgramSHA256 = slices.Clone(r.Manifest), r.ManifestSHA256, r.ProgramSHA256
}

// orEmptyList is a copy of a grant as the store keeps it: [] for none.
func orEmptyList(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 {
		return json.RawMessage("[]")
	}
	return slices.Clone(raw)
}

func (l *Library) Extension(_ context.Context, id string) (c.Extension, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.extensions[id]
	if !ok {
		return c.Extension{}, c.ErrNoRow
	}
	return owned(e), nil
}

func (l *Library) Extensions(context.Context) ([]c.Extension, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]c.Extension, 0, len(l.extensions))
	for _, id := range slices.Sorted(maps.Keys(l.extensions)) {
		out = append(out, owned(l.extensions[id]))
	}
	return out, nil
}

func (l *Library) SetExtensionOn(_ context.Context, id string, on bool) error {
	return l.editExtension(id, func(e *c.Extension) { e.On = on })
}

func (l *Library) SetExtensionGrant(_ context.Context, id string, granted json.RawMessage) error {
	if !json.Valid(granted) {
		return c.ErrBadExtension
	}
	return l.editExtension(id, func(e *c.Extension) { e.Granted = slices.Clone(granted) })
}

func (l *Library) SetExtensionScope(_ context.Context, id string, scope json.RawMessage) error {
	if !json.Valid(scope) {
		return c.ErrBadExtension
	}
	return l.editExtension(id, func(e *c.Extension) { e.Scope = slices.Clone(scope) })
}

func (l *Library) SetExtensionSeen(_ context.Context, id string, at time.Time) error {
	return l.editExtension(id, func(e *c.Extension) { e.Seen = at })
}

func (l *Library) SetExtensionServed(_ context.Context, id, version string, manifest json.RawMessage, name string) error {
	if manifest != nil && !json.Valid(manifest) {
		return c.ErrBadExtension
	}
	return l.editExtension(id, func(e *c.Extension) {
		e.Version = version
		if manifest != nil {
			e.Manifest, e.Name = slices.Clone(manifest), name
		}
	})
}

// editExtension changes the extension of the ID; ErrNoRow when there is
// none.
func (l *Library) editExtension(id string, fn func(*c.Extension)) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.extensions[id]
	if !ok {
		return c.ErrNoRow
	}
	fn(&e)
	l.extensions[id] = e
	return nil
}

func (l *Library) RemoveExtension(_ context.Context, id string, dropResults bool) ([]c.FileID, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.extensions, id)
	if !dropResults {
		return nil, nil
	}
	return l.dropResultsOf(id), nil
}

func (l *Library) PutExtensionResult(_ context.Context, r c.ExtensionResult) error {
	if !r.Valid() {
		return c.ErrBadExtension
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.files[r.File] == nil {
		return c.ErrNoRow
	}
	r.Payload = slices.Clone(r.Payload)
	l.extResults[resultKey{r.File, r.Extension, r.Hook}] = r
	return nil
}

func (l *Library) ExtensionResultsFor(_ context.Context, files []c.FileID) (map[c.FileID][]c.ExtensionResult, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	want := map[c.FileID]bool{}
	for _, f := range files {
		want[f] = true
	}
	out := map[c.FileID][]c.ExtensionResult{}
	for k, r := range l.extResults {
		if want[k.file] {
			out[k.file] = append(out[k.file], ownedResult(r))
		}
	}
	for file := range out {
		slices.SortFunc(out[file], c.CompareExtensionResults)
	}
	return out, nil
}

func (l *Library) ExtensionResults(_ context.Context, extension string) ([]c.ExtensionResult, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.ExtensionResult{}
	for k, r := range l.extResults {
		if k.extension == extension {
			out = append(out, ownedResult(r))
		}
	}
	slices.SortFunc(out, c.CompareExtensionResults)
	return out, nil
}

func (l *Library) DropExtensionResults(_ context.Context, extension string) ([]c.FileID, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.dropResultsOf(extension), nil
}

func (l *Library) DropExtensionResultsOf(_ context.Context, extension string, files []c.FileID) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	drop := map[c.FileID]bool{}
	for _, f := range files {
		drop[f] = true
	}
	maps.DeleteFunc(l.extResults, func(k resultKey, _ c.ExtensionResult) bool {
		return k.extension == extension && drop[k.file]
	})
	return nil
}

// dropResultsOf deletes every result of an extension and returns the
// files that had one, in order. The lock is held.
func (l *Library) dropResultsOf(extension string) []c.FileID {
	had := map[c.FileID]bool{}
	maps.DeleteFunc(l.extResults, func(k resultKey, _ c.ExtensionResult) bool {
		if k.extension == extension {
			had[k.file] = true
		}
		return k.extension == extension
	})
	return slices.Sorted(maps.Keys(had))
}

// foldExtResults gives into the results of from; into's wins a clash. The
// lock is held.
func (l *Library) foldExtResults(from, into c.FileID) {
	for k, r := range maps.Clone(l.extResults) {
		if k.file != from {
			continue
		}
		delete(l.extResults, k)
		k.file, r.File = into, into
		if _, clash := l.extResults[k]; !clash {
			l.extResults[k] = r
		}
	}
}

// ownedResult is a result with a copy of its payload.
func ownedResult(r c.ExtensionResult) c.ExtensionResult {
	r.Payload = slices.Clone(r.Payload)
	return r
}
