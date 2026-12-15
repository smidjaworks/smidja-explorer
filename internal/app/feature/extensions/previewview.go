package extensions

import (
	"context"
	"slices"
	"strings"

	"reflib/internal/api"
	"reflib/internal/extensions"

	c "reflib/internal/contracts"
)

// What an extension draws, as its page and its review show it (board 249).

// maxFormats is the most formats looked at in one call.
const maxFormats = 100

// drawsOf are the formats m says it draws, as it names them; never nil.
func drawsOf(m extensions.Manifest) []string {
	if m.Previews == nil || !slices.Contains(m.Hooks, extensions.HookFilePreview) {
		return []string{}
	}
	return m.Previews.Formats
}

// Formats is how the extension id stands with formats, in their order.
func (x *Extensions) Formats(ctx context.Context, id string, formats []string) ([]api.ExtensionFormat, error) {
	e, err := x.store.Extension(ctx, id)
	if err != nil {
		return nil, storeError(err)
	}
	out := []api.ExtensionFormat{}
	if x.Previews.Formats == nil {
		return out, nil
	}
	m, err := agreedManifest(e)
	if err != nil {
		return nil, storeError(err)
	}
	version := 0
	if m.Previews != nil {
		version = m.Previews.Version
	}
	for _, name := range formats[:min(len(formats), maxFormats)] {
		f := api.ExtensionFormat{Format: name}
		ext := strings.TrimPrefix(name, ".")
		if r, refused := x.Previews.Formats.Refused(id, ext); refused {
			f.Refused, f.TakenBy = string(r.Reason), r.Owner
		} else if err := x.countFormat(ctx, e, ext, version, &f); err != nil {
			return nil, storeError(err)
		}
		out = append(out, f)
	}
	return out, nil
}

// countFormat counts the files of ext that e may be given, and those it
// answered about by version of its previews, in f.
func (x *Extensions) countFormat(ctx context.Context, e c.Extension, ext string, version int, f *api.ExtensionFormat) error {
	files, err := x.Previews.Files(ctx, ScopeOf(e.Scope).Folders, []string{ext})
	if err != nil {
		return err
	}
	f.Files = len(files)
	for _, file := range files {
		switch p, ok := x.Previews.Kept.Of(e.ID, file.ID); {
		case !ok || !p.For(file) || p.Version != version:
		case p.None != "":
			f.None++
		default:
			f.Made++
		}
	}
	return nil
}

// Formats is what the extension id draws of formats.
func (s *ExtensionService) Formats(ctx context.Context, id string, formats []string) ([]api.ExtensionFormat, error) {
	return s.x.Formats(ctx, id, formats)
}
