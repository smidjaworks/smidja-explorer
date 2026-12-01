package app

import (
	"context"
	"slices"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// Which tags show where (ADR 0054): per kind in the sidebar, on the tiles
// and in the viewer, the tags pinned to the top of "Tags in this view",
// and the kinds the sidebar hides.
const (
	keyTagDisplay         = "tagDisplay"
	keySidebarTags        = "sidebarTags"
	keySidebarHiddenKinds = "sidebarHiddenKinds"
)

// defaultTagShow is how a kind's tags show until the owner changes it:
// as before the setting, listed in the sidebar, none on the tiles, the
// suggested ones too in the viewer.
var defaultTagShow = api.TagShowDTO{Sidebar: true, Tiles: api.TagsNone, Viewer: api.TagsSuggested}

// tagDisplayDefaults is the setting until the owner changes it: every
// kind as before.
func tagDisplayDefaults() map[string]api.TagShowDTO {
	out := make(map[string]api.TagShowDTO, len(c.TagKinds))
	for _, k := range c.TagKinds {
		out[string(k)] = defaultTagShow
	}
	return out
}

// tilesShow and viewerShow are the values each place offers.
var (
	tilesShow  = []string{api.TagsNone, api.TagsConfirmed, api.TagsSuggested}
	viewerShow = []string{api.TagsConfirmed, api.TagsSuggested}
)

// offeredShow says whether a kind's entry is one the settings offer.
func offeredShow(s api.TagShowDTO) bool {
	return slices.Contains(tilesShow, s.Tiles) && slices.Contains(viewerShow, s.Viewer)
}

// tagDisplayIn checks the setting the UI sends: every key a kind, every
// value offered; a kind left out takes its default. nil leaves the stored
// setting as it is.
func tagDisplayIn(in map[string]api.TagShowDTO) (map[string]api.TagShowDTO, error) {
	if in == nil {
		return nil, nil
	}
	out := tagDisplayDefaults()
	for kind, show := range in {
		if !slices.Contains(c.TagKinds, c.TagType(kind)) {
			return nil, errTagKindUnknown(kind)
		}
		if !offeredShow(show) {
			return nil, errTagDisplaySetting(kind, show)
		}
		out[kind] = show
	}
	return out, nil
}

// storedTagDisplay is the stored setting over the defaults; an entry of a
// kind no longer known, or with a value no longer offered, is left out.
func storedTagDisplay(ctx context.Context, store c.SettingsStore) (map[string]api.TagShowDTO, error) {
	stored, err := readSetting[map[string]api.TagShowDTO](ctx, store, keyTagDisplay)
	out := tagDisplayDefaults()
	for kind, show := range stored {
		if _, known := out[kind]; known && offeredShow(show) {
			out[kind] = show
		}
	}
	return out, err
}

// putTagDisplay stores the setting the UI sends, if it sent one.
func (k *Core) putTagDisplay(ctx context.Context, display map[string]api.TagShowDTO) error {
	if display == nil {
		return nil
	}
	return k.put(ctx, keyTagDisplay, display)
}

// tagDisplayOut adds which tags show where to the settings: the setting
// per kind, the pinned tags still known, the hidden kinds still known.
func (k *Core) tagDisplayOut(ctx context.Context, s *api.SettingsDTO) error {
	var err error
	if s.TagDisplay, err = storedTagDisplay(ctx, k.Lib); err != nil {
		return err
	}
	if s.SidebarTags, err = k.storedSidebarTags(ctx); err != nil {
		return err
	}
	s.SidebarHiddenKinds, err = storedHiddenKinds(ctx, k.Lib)
	return err
}

// storedSidebarTags are the pinned tags the library still has, in the
// owner's order.
func (k *Core) storedSidebarTags(ctx context.Context) ([]int64, error) {
	pinned, err := readSettingOr(ctx, k.Lib, keySidebarTags, []int64{})
	if err != nil || len(pinned) == 0 {
		return []int64{}, err
	}
	vocab, err := k.vocabulary(ctx)
	if err != nil {
		return []int64{}, err
	}
	return slices.DeleteFunc(pinned, func(id int64) bool { _, ok := vocab[c.TagID(id)]; return !ok }), nil
}

// storedHiddenKinds are the hidden kinds still known, in the kind order.
func storedHiddenKinds(ctx context.Context, store c.SettingsStore) ([]string, error) {
	hidden, err := readSettingOr(ctx, store, keySidebarHiddenKinds, []string{})
	out := []string{}
	for _, k := range c.TagKinds {
		if slices.Contains(hidden, string(k)) {
			out = append(out, string(k))
		}
	}
	return out, err
}

// SaveSidebarTags stores the tags pinned to the top of "Tags in this
// view", in order, with a call of its own like the folds. A tag the
// library does not have refuses the call; one given twice is kept once.
func (s *SettingsService) SaveSidebarTags(tags []int64) error {
	ctx := context.Background()
	vocab, err := s.core.vocabulary(ctx)
	if err != nil {
		return storeError(err, errNotBuilt())
	}
	out := []int64{}
	for _, id := range tags {
		if _, ok := vocab[c.TagID(id)]; !ok {
			return errTagUnknown()
		}
		if !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return s.core.put(ctx, keySidebarTags, out)
}

// SaveSidebarHiddenKinds stores the kinds the sidebar hides, with a call
// of its own like the folds. A kind not known refuses the call.
func (s *SettingsService) SaveSidebarHiddenKinds(kinds []string) error {
	out := []string{}
	for _, k := range c.TagKinds {
		if slices.Contains(kinds, string(k)) {
			out = append(out, string(k))
		}
	}
	for _, k := range kinds {
		if !slices.Contains(c.TagKinds, c.TagType(k)) {
			return errTagKindUnknown(k)
		}
	}
	return s.core.put(context.Background(), keySidebarHiddenKinds, out)
}
