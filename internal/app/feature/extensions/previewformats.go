package extensions

import (
	"context"
	"maps"
	"slices"
	"strings"
	"sync"

	"reflib/internal/app/setting"
	"reflib/internal/extensions"
	"reflib/internal/formats"
	"reflib/internal/previews"

	c "reflib/internal/contracts"
)

// The formats of file.preview (ADR 0056, 0072): an extension installed,
// whose agreed manifest names previews and which is granted file.path, has
// its formats registered in internal/formats, on or off, so what it made
// stays when it is switched off. Registered, the files of a format are
// images; when its extension goes they are again what the app takes them
// for, and the pictures it made are removed. The formats registered last
// are a setting, so a change made while the app was not running is made
// good at the start, before the library folders are scanned.

// KeyPreviewFormats is the setting of the formats registered, each with
// its extension's ID: those whose files' kinds were changed.
const KeyPreviewFormats = "extensionsPreviewFormats"

// PreviewParts are what file.preview uses of the rest of the app, set by
// the assembly.
type PreviewParts struct {
	// Formats is the registry the formats go in; nil registers none.
	Formats *formats.Registry
	// Kept is where the pictures are kept.
	Kept *previews.Store
	// Files are the files of a scope (its library folders, none for all)
	// of the extensions exts (as contracts.FileExt gives them) that are not
	// held back by the never-send rules, newest first.
	Files func(ctx context.Context, scope []c.DirID, exts []string) ([]c.File, error)
	// Made is told of each file a picture, or the word that there is none,
	// was kept for.
	Made func(ctx context.Context, file c.FileID)
	// CaughtUp is told when extension made what it can of the files of
	// exts with version of its previews.
	CaughtUp func(ctx context.Context, extension string, exts []string, version int) error
	// Changed is told that files changed their kinds.
	Changed func()
}

// previewers are the formats registered and the lines that ask for their
// pictures.
type previewers struct {
	lines
	times findTimes

	mu sync.Mutex // one look at the formats at a time
	// given are the formats registered, each with its extension and what
	// takes it back; refused those not given, by extension.
	given   map[string]givenFormat
	refused map[string][]formats.Refusal
}

// givenFormat is a format registered for an extension.
type givenFormat struct {
	owner  string
	remove func()
}

// UsePreviewHold has the lines of file.preview held while held says so:
// the pause and the governor's light hold.
func (x *Extensions) UsePreviewHold(held func() bool) { x.previews.useHold(held) }

// WakePreviewers has the lines of file.preview look for files due at once:
// a scan found files. It never blocks.
func (x *Extensions) WakePreviewers() { wakeUp(x.previews.due) }

// PreviewFormats are the formats the extension id makes the pictures of,
// sorted, and those it was refused.
func (x *Extensions) PreviewFormats(id string) (given []string, refused []formats.Refusal) {
	x.previews.mu.Lock()
	defer x.previews.mu.Unlock()
	return x.formatsOf(id), slices.Clone(x.previews.refused[id])
}

// formatsOf are the formats registered for id, sorted. Call it under
// previews.mu.
func (x *Extensions) formatsOf(id string) []string {
	var out []string
	for _, ext := range slices.Sorted(maps.Keys(x.previews.given)) {
		if x.previews.given[ext].owner == id {
			out = append(out, ext)
		}
	}
	return out
}

// makesPreviews says whether e, by the manifest the owner agreed to, makes
// the pictures of formats, and may read the files.
func makesPreviews(e c.Extension, m extensions.Manifest) bool {
	return m.Previews != nil && slices.Contains(m.Hooks, extensions.HookFilePreview) &&
		extensions.Allowed(grantOf(e.Granted), extensions.PermPath)
}

// LookAtFormats registers the formats of the extensions installed and
// takes back those of the ones gone, and makes the kinds of their files
// follow. Call it before the library folders are scanned at the start; the
// lines' manager calls it at each change of the extensions.
func (x *Extensions) LookAtFormats(ctx context.Context) error {
	if x.Previews.Formats == nil {
		return nil
	}
	x.previews.mu.Lock()
	defer x.previews.mu.Unlock()
	rows, err := x.store.Extensions(ctx)
	if err != nil {
		return err
	}
	slices.SortStableFunc(rows, func(a, b c.Extension) int { return a.Added.Compare(b.Added) }) // the first added keeps a format
	want := map[string][]string{}
	for _, e := range rows {
		if m, err := agreedManifest(e); err == nil && makesPreviews(e, m) {
			for _, f := range m.Previews.Formats {
				want[e.ID] = append(want[e.ID], strings.TrimPrefix(f, "."))
			}
		}
	}
	x.registerFormats(rows, want)
	if err := x.followKinds(ctx); err != nil {
		return err
	}
	x.dropPictures(rows)
	return nil
}

// registerFormats takes back the formats no longer wanted, then registers those
// missing, in the order of rows. Call it under previews.mu.
func (x *Extensions) registerFormats(rows []c.Extension, want map[string][]string) {
	p := &x.previews
	for ext, g := range p.given {
		if !slices.Contains(want[g.owner], ext) {
			g.remove()
			delete(p.given, ext)
		}
	}
	p.refused = map[string][]formats.Refusal{}
	if p.given == nil {
		p.given = map[string]givenFormat{}
	}
	for _, e := range rows {
		for _, ext := range want[e.ID] {
			if p.given[ext].owner == e.ID {
				continue
			}
			remove, refused := x.Previews.Formats.Register(e.ID, []string{ext})
			if len(refused) > 0 {
				p.refused[e.ID] = append(p.refused[e.ID], refused...)
				continue
			}
			p.given[ext] = givenFormat{owner: e.ID, remove: remove}
		}
	}
}

// followKinds makes the files of the formats that came or went since the
// setting was written of the kind the registry says. Call it under
// previews.mu.
func (x *Extensions) followKinds(ctx context.Context) error {
	was, err := setting.Read[map[string]string](ctx, x.store, KeyPreviewFormats)
	if err != nil {
		return err
	}
	now := map[string]string{}
	for ext, g := range x.previews.given {
		now[ext] = g.owner
	}
	if maps.Equal(was, now) {
		return nil
	}
	changed := 0
	for _, ext := range slices.Sorted(maps.Keys(union(was, now))) {
		n, err := x.store.SetKindByExtension(ctx, []string{ext}, x.Previews.Formats.KindOf("x."+ext))
		if err != nil {
			return err
		}
		changed += n
		if _, drawn := now[ext]; !drawn {
			// What the extension said of a file went with it: its failed
			// thumbnail goes back, and is done with nothing to make.
			if _, err := x.store.RetryFailedByExtension(ctx, []string{ext}); err != nil {
				return err
			}
		}
	}
	logger.Info("the formats extensions make pictures of changed", "formats", len(now), "files", changed)
	if changed > 0 && x.Previews.Changed != nil {
		x.Previews.Changed()
	}
	return setting.Write(ctx, x.store, KeyPreviewFormats, now) // last: cut short, it is all done again
}

// union is every key of a and b.
func union(a, b map[string]string) map[string]string {
	out := maps.Clone(b)
	maps.Copy(out, a)
	return out
}

// dropPictures removes the pictures of the extensions no longer installed.
func (x *Extensions) dropPictures(rows []c.Extension) {
	for _, owner := range x.Previews.Kept.Owners() {
		if !slices.ContainsFunc(rows, func(e c.Extension) bool { return e.ID == owner }) {
			x.Previews.Kept.Drop(owner)
		}
	}
}
