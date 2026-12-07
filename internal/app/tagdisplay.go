package app

import (
	"context"
	"encoding/json"
	"slices"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// Which tags show where (ADR 0054): per kind among the sidebar's most
// used, on the tiles and in the viewer; the tags chosen to come first in
// "Tags in this view", what follows them, and the tags left out of the most
// used (board 89).
const (
	keyTagDisplay     = "tagDisplay"
	keySidebarTags    = "sidebarTags"
	keySidebarTagsOut = "sidebarTagsOut"
	keySidebarFill    = "sidebarTagsFill"
)

// defaultTagShow is how a kind's tags show until the owner changes it:
// among the most used in the sidebar, none on the tiles, the suggested ones
// too in the viewer.
var defaultTagShow = api.TagShow{Sidebar: api.SidebarAll, Tiles: api.TagsNone, Viewer: api.TagsSuggested}

// tagDisplayDefaults is the setting until the owner changes it: every
// kind as defaultTagShow, but meta, which is not among the most used.
func tagDisplayDefaults() map[string]api.TagShow {
	out := make(map[string]api.TagShow, len(c.TagKinds))
	for _, k := range c.TagKinds {
		out[string(k)] = defaultTagShow
	}
	meta := defaultTagShow
	meta.Sidebar = api.SidebarOff
	out[string(c.TagMeta)] = meta
	return out
}

// sidebarShow, tilesShow and viewerShow are the values each place offers.
var (
	sidebarShow = []string{api.SidebarAll, api.SidebarOff}
	tilesShow   = []string{api.TagsNone, api.TagsConfirmed, api.TagsSuggested}
	viewerShow  = []string{api.TagsConfirmed, api.TagsSuggested}
)

// offeredShow says whether a kind's entry is one the settings offer.
func offeredShow(s api.TagShow) bool {
	return slices.Contains(sidebarShow, s.Sidebar) && slices.Contains(tilesShow, s.Tiles) &&
		slices.Contains(viewerShow, s.Viewer)
}

// storedShow is a kind's entry as stored. The sidebar's choice was a
// switch, then all, pinned only or off: an old on reads as all, an old off
// and pinned only as off, not among the most used (ADR 0054).
type storedShow struct {
	Sidebar json.RawMessage `json:"sidebar"`
	Tiles   string          `json:"tiles"`
	Viewer  string          `json:"viewer"`
}

// show is the entry with the sidebar's choice read as it is now; a value
// that is neither a switch nor a text is empty, which no setting offers.
func (s storedShow) show() api.TagShow {
	return api.TagShow{Sidebar: storedSidebar(s.Sidebar), Tiles: s.Tiles, Viewer: s.Viewer}
}

// storedSidebar reads the sidebar's choice, stored as a switch or a text.
func storedSidebar(raw json.RawMessage) string {
	var on bool
	if json.Unmarshal(raw, &on) == nil {
		if on {
			return api.SidebarAll
		}
		return api.SidebarOff
	}
	var choice string
	if json.Unmarshal(raw, &choice) == nil && choice == api.SidebarPinned {
		return api.SidebarOff
	}
	return choice
}

// tagDisplayIn checks the setting the UI sends: every key a kind, every
// value offered; a kind left out takes its default. nil leaves the stored
// setting as it is.
func tagDisplayIn(in map[string]api.TagShow) (map[string]api.TagShow, error) {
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
func storedTagDisplay(ctx context.Context, store c.SettingsStore) (map[string]api.TagShow, error) {
	stored, err := readSetting[map[string]storedShow](ctx, store, keyTagDisplay)
	out := tagDisplayDefaults()
	for kind, entry := range stored {
		show := entry.show()
		if _, known := out[kind]; known && offeredShow(show) {
			out[kind] = show
		}
	}
	return out, err
}

// putTagDisplay stores the setting the UI sends, if it sent one.
func (k *Core) putTagDisplay(ctx context.Context, display map[string]api.TagShow) error {
	if display == nil {
		return nil
	}
	return k.Put(ctx, keyTagDisplay, display)
}

// isFill says whether "Tags in this view" offers what follows the chosen
// tags.
func isFill(fill string) bool { return fill == api.FillTop || fill == api.FillNone }

// fillOf is what follows the chosen tags as the UI sends it; anything the
// settings do not offer is the default, the most used.
func fillOf(fill string) string {
	if isFill(fill) {
		return fill
	}
	return api.FillTop
}

// tagDisplayOut adds which tags show where to the settings: the setting
// per kind, the chosen tags and those left out still known, and what
// follows the chosen ones.
func (k *Core) tagDisplayOut(ctx context.Context, s *api.Settings) error {
	var err error
	if s.TagDisplay, err = storedTagDisplay(ctx, k.Lib); err != nil {
		return err
	}
	if s.SidebarTagsFill, err = readOffered(ctx, k.Lib, keySidebarFill, isFill, api.FillTop); err != nil {
		return err
	}
	if s.SidebarTags, err = k.storedTagList(ctx, keySidebarTags); err != nil {
		return err
	}
	s.SidebarTagsOut, err = k.storedTagList(ctx, keySidebarTagsOut)
	return err
}

// storedTagList is a stored list of tags, those the library still has, in
// the owner's order.
func (k *Core) storedTagList(ctx context.Context, key string) ([]int64, error) {
	pinned, err := readSettingOr(ctx, k.Lib, key, []int64{})
	if err != nil || len(pinned) == 0 {
		return []int64{}, err
	}
	vocab, err := k.Vocabulary(ctx)
	if err != nil {
		return []int64{}, err
	}
	return slices.DeleteFunc(pinned, func(id int64) bool { _, ok := vocab[c.TagID(id)]; return !ok }), nil
}

// SaveSidebarTags stores the tags chosen to come first in "Tags in this
// view", in order, with a call of its own like the folds. A tag the
// library does not have refuses the call; one given twice is kept once.
func (s *SettingsService) SaveSidebarTags(tags []int64) error {
	return s.saveTagList(keySidebarTags, tags)
}

// SaveSidebarTagsOut stores the tags left out of the most used of "Tags
// in this view" (board 89), as SaveSidebarTags stores the chosen ones.
func (s *SettingsService) SaveSidebarTagsOut(tags []int64) error {
	return s.saveTagList(keySidebarTagsOut, tags)
}

// saveTagList stores a list of tags in order: a tag the library does not
// have refuses the call; one given twice is kept once.
func (s *SettingsService) saveTagList(key string, tags []int64) error {
	ctx := context.Background()
	vocab, err := s.core.Vocabulary(ctx)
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
	return s.core.Put(ctx, key, out)
}

func errTagDisplaySetting(kind string, show api.TagShow) error {
	return fail(api.APIInvalid, api.ReasonTagDisplaySetting, "Tags of "+kind+" cannot show so",
		map[string]string{api.ValueKind: kind, "sidebar": show.Sidebar, "tiles": show.Tiles, "viewer": show.Viewer})
}
