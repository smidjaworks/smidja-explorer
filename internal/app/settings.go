package app

import (
	"context"
	"slices"
	"strings"
	"sync"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"
	"reflib/internal/app/feature/palettes"
	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/app/feature/undo"
	"reflib/internal/conv"
	"reflib/internal/subtitles"

	c "reflib/internal/contracts"
)

// The keys of the settings that are stored so far.
const (
	keyFetchDropped = "fetchDropped"
	keyTabs         = browse.KeyTabs
	keyPanel        = "panel"
	keyFolded       = "folded"
	keySidebarOrder = "sidebarOrder"
	keySidebarHide  = "sidebarHidden"
	keyNotInLibrary = "notInLibraryHidden"
	keyLists        = "lists"
	keyDefaultOrder = "defaultOrder"
	keyTheme        = "theme"
	keyShowHidden   = "showHidden"
	keyShowAppFiles = "showAppFiles"
	keyShowNsfw     = "showNsfw"
	keyDateGroups   = "dateGroups"
	keyPlayAnims    = "playAnimations"
	keyPlayVideos   = "playVideos"
	keyVideoVolume  = "videoVolume"
	keySubtitleLang = "subtitleLanguage"
	keySubtitlesOff = "subtitlesOff"
	keySuggestedSeq = "suggestedSequences"
	keyFoldSeq      = "foldSequences"
	keyFoldGroups   = "foldGroups"
)

// themes are the themes the settings offer; the first is the default.
var themes = []string{"system", "paper", "graphite"}

// fullVolume is the loudest a video plays, in per cent of the system's own
// level, and how loud one plays until the owner moves the slider.
const fullVolume = 100

func volumeOf(v int) int { return min(max(v, 0), fullVolume) }

// isTheme says whether the settings offer a theme.
func isTheme(v string) bool { return slices.Contains(themes, v) }

// themeOf is a theme the settings offer, or the default for anything else.
func themeOf(v string) string {
	if isTheme(v) {
		return v
	}
	return themes[0]
}

// settings is what the UI gets: the defaults, with what is stored over them.
func (k *Core) settings(ctx context.Context) (api.Settings, error) {
	s := api.Settings{LibraryDirs: []string{}, ExcludedDirs: []string{}, ExcludePatterns: []string{}, Theme: "system"}
	for _, read := range []func(context.Context, *api.Settings) error{
		k.switchesOut, k.lookOut, k.scanRulesOut, k.backgroundOut, k.foldsOut, k.ClosingOut,
	} {
		if err := read(ctx, &s); err != nil {
			return s, err
		}
	}
	return k.libraryDirsIn(ctx, s)
}

// settingsStep is one part of the settings read or written.
type settingsStep func() error

// runSteps runs the steps in order, up to the first that fails.
func runSteps(steps ...settingsStep) error {
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

// switchesOut adds the switches: deleting, the tabs, the reads in the file
// log, hidden files, the date groups and the suggested sequences' badges.
func (k *Core) switchesOut(ctx context.Context, s *api.Settings) error {
	return runSteps(
		func() (err error) { s.AllowDelete, err = readSetting[bool](ctx, k.Lib, keyAllowDelete); return err },
		func() (err error) { s.Tabs, err = readSetting[string](ctx, k.Lib, keyTabs); return err },
		func() error {
			level, err := undo.FileLogReads(ctx, k.Lib)
			s.FileLog = string(level)
			return err
		},
		func() (err error) { s.ShowHidden, err = readSetting[bool](ctx, k.Lib, keyShowHidden); return err },
		func() (err error) { s.ShowAppFiles, err = readSetting[bool](ctx, k.Lib, keyShowAppFiles); return err },
		func() (err error) { s.ShowNsfw, err = readSettingOr(ctx, k.Lib, keyShowNsfw, true); return err },
		func() (err error) { s.DateGroups, err = readSettingOr(ctx, k.Lib, keyDateGroups, true); return err },
		func() (err error) { s.PlayAnimations, err = readSettingOr(ctx, k.Lib, keyPlayAnims, true); return err },
		func() (err error) { s.PlayVideos, err = readSettingOr(ctx, k.Lib, keyPlayVideos, true); return err },
		func() (err error) {
			s.VideoVolume, err = readSettingOr(ctx, k.Lib, keyVideoVolume, fullVolume)
			s.VideoVolume = volumeOf(s.VideoVolume)
			return err
		},
		func() (err error) {
			s.SubtitleLanguage, err = readSetting[string](ctx, k.Lib, keySubtitleLang)
			return err
		},
		func() (err error) { s.SubtitlesOff, err = readSetting[bool](ctx, k.Lib, keySubtitlesOff); return err },
		func() (err error) {
			s.SuggestedSequences, err = readSetting[bool](ctx, k.Lib, keySuggestedSeq)
			return err
		},
		func() (err error) { s.FetchDropped, err = readSettingOr(ctx, k.Lib, keyFetchDropped, true); return err },
		func() (err error) { s.FoldSequences, err = readSetting[bool](ctx, k.Lib, keyFoldSeq); return err },
		func() error { return k.groupingOut(ctx, s) },
	)
}

// lookOut adds the theme and the default order.
func (k *Core) lookOut(ctx context.Context, s *api.Settings) error {
	var err error
	if s.Theme, err = readOffered(ctx, k.Lib, keyTheme, isTheme, themes[0]); err != nil {
		return err
	}
	order, err := readOffered(ctx, k.Lib, keyDefaultOrder, isOrder, browse.OrderOut(c.DefaultOrder))
	if err != nil {
		return err
	}
	s.DefaultOrder = browse.OrderOut(browse.OrderIn(order))
	return nil
}

// scanRulesOut adds what the scans leave out, the thumbnails' settings and how
// often they are cleaned up.
func (k *Core) scanRulesOut(ctx context.Context, s *api.Settings) error {
	r, err := k.Rules(ctx)
	if err != nil {
		return err
	}
	s.ExcludedDirs, s.ExcludePatterns = k.shownPaths(ctx, r.Dirs), r.Patterns
	k.ThumbSettingsOut(s)
	s.ThumbCleanup, err = thumbwork.StoredCleanupEvery(ctx, k.Lib)
	return err
}

// backgroundOut adds the pauses of the background work and the heavy
// work's rules.
func (k *Core) backgroundOut(ctx context.Context, s *api.Settings) error {
	pauses, err := storedPauses(ctx, k.Lib)
	if err != nil {
		return err
	}
	pausesOut(s, pauses)
	rules, err := storedBackgroundRules(ctx, k.Lib)
	if err != nil {
		return err
	}
	rulesOut(s, rules)
	return nil
}

// foldsOut adds what the owner folded: the parts of the viewer's panel, the
// headings of the sidebar and how each list is shown; then the size of the
// tiles, the colours last searched by, which tags show where and the
// order of the rows of each list.
func (k *Core) foldsOut(ctx context.Context, s *api.Settings) error {
	return runSteps(
		func() (err error) { s.Panel, err = storedPanel(ctx, k.Lib); return err },
		func() (err error) { s.Folded, err = storedNames(ctx, k.Lib, keyFolded); return err },
		func() (err error) { s.SidebarOrder, err = storedNames(ctx, k.Lib, keySidebarOrder); return err },
		func() (err error) { s.SidebarHidden, err = storedNames(ctx, k.Lib, keySidebarHide); return err },
		func() (err error) { s.NotInLibraryHidden, err = storedNames(ctx, k.Lib, keyNotInLibrary); return err },
		func() (err error) {
			if s.Lists, err = readSettingOr(ctx, k.Lib, keyLists, map[string]api.ListView{}); s.Lists == nil {
				s.Lists = map[string]api.ListView{}
			}
			return err
		},
		func() (err error) { s.TileSize, err = thumbwork.StoredTileSize(ctx, k.Lib); return err },
		func() (err error) {
			s.GridSpacing, err = storedOneOf(ctx, k.Lib, keyGridSpacing, GridSpacings)
			return err
		},
		func() (err error) {
			s.DescriptionsView, err = storedOneOf(ctx, k.Lib, keyDescriptionsView, descriptionsViews)
			return err
		},
		func() (err error) { s.RecentColours, err = palettes.StoredRecentColours(ctx, k.Lib); return err },
		func() error { return k.tagDisplayOut(ctx, s) },
		func() (err error) { s.ItemOrders, err = storedItemOrders(ctx, k); return err },
	)
}

// storedOneOf is a setting that is one of the values offered, the first of
// them when none is stored or what is stored is not offered.
func storedOneOf(ctx context.Context, store c.SettingsStore, key string, offered []string) (string, error) {
	return readOffered(ctx, store, key, func(v string) bool { return slices.Contains(offered, v) }, offered[0])
}

// saveOffered stores a setting that is one of the values offered; another
// is refused with the error given.
func (s *SettingsService) saveOffered(key, value string, offered []string, refused error) error {
	if !slices.Contains(offered, value) {
		return refused
	}
	return s.core.Put(context.Background(), key, value)
}

// namesOf is a list of names as it is stored: never nil, each name once,
// in the order first given.
func namesOf(names []string) []string {
	out := []string{}
	for _, n := range names {
		if !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out
}

// isOrder says whether an order names a key the app sorts by. Without one,
// the default order is added, newest first.
func isOrder(o []api.SortBy) bool { return len(browse.OrderIn(o)) > 0 }

// libraryDirsIn adds the library folders to the settings.
func (k *Core) libraryDirsIn(ctx context.Context, s api.Settings) (api.Settings, error) {
	marked, err := k.ShownLibraryDirs(ctx)
	s.LibraryDirs = conv.Map(marked, func(d c.Dir) string { return d.Path })
	return s, err
}

// SettingsService is api.SettingsAPI.
type SettingsService struct {
	core  *Core
	lists sync.Mutex // one SaveList at a time: each writes every list
}

var _ api.SettingsAPI = (*SettingsService)(nil)

func NewSettingsService(core *Core) *SettingsService { return &SettingsService{core: core} }

// Set stores the settings that are built so far: the thumbnail size and
// quality, how often the thumbnails are cleaned up, the switch for
// deleting, the default order, the theme, the switch for hidden files, the
// switches that pause the background work and the heavy work's mode, hours
// and programs, the level of reads in the file log, the switch for the
// date groups, the switch for playing animations on the tiles,
// what closing the window does, where the tags of each kind show (ADR
// 0054) and what follows the chosen tags in "Tags in this view" (board 89). Starting with Windows has a call of its own.
// The folder lists have calls of their own. A thumbnail size, quality or
// clean-up interval the settings do not offer refuses the whole call before
// anything is stored.
func (s *SettingsService) Set(next api.Settings) error {
	ctx := context.Background()
	every, err := thumbwork.CleanupEveryIn(next.ThumbCleanup)
	if err != nil {
		return err
	}
	display, err := tagDisplayIn(next.TagDisplay)
	if err != nil {
		return err
	}
	k := s.core
	return runSteps(
		func() error { return k.PutThumbSettings(ctx, next) },
		func() error { return k.PutCleanupEvery(ctx, every) },
		func() error { return k.putShowHidden(ctx, next.ShowHidden) },
		func() error { return k.putShowAppFiles(ctx, next.ShowAppFiles) },
		func() error { return k.putShowNsfw(ctx, next.ShowNsfw) },
		func() error { return k.putPauses(ctx, next) },
		func() error { return k.PutBackgroundRules(ctx, rulesIn(next)) },
		func() error { return k.Put(ctx, keyAllowDelete, next.AllowDelete) },
		func() error { return k.PutFileLog(ctx, next.FileLog) },
		func() error { return k.Put(ctx, keyTheme, themeOf(next.Theme)) },
		func() error { return k.Put(ctx, keyDateGroups, next.DateGroups) },
		func() error { return k.Put(ctx, keyPlayAnims, next.PlayAnimations) },
		func() error { return k.Put(ctx, keyPlayVideos, next.PlayVideos) },
		func() error { return k.Put(ctx, keyVideoVolume, volumeOf(next.VideoVolume)) },
		func() error { return k.Put(ctx, keySubtitleLang, subtitles.LanguageOf(next.SubtitleLanguage)) },
		func() error { return k.Put(ctx, keySubtitlesOff, next.SubtitlesOff) },
		func() error { return k.Put(ctx, keySuggestedSeq, next.SuggestedSequences) },
		func() error { return k.Put(ctx, keyFetchDropped, next.FetchDropped) },
		func() error { return k.putFoldSequences(ctx, next.FoldSequences) },
		func() error { return k.putGrouping(ctx, next) },
		func() error { return k.PutCloseAction(ctx, next.CloseAction) },
		func() error { return k.putTagDisplay(ctx, display) },
		func() error { return k.Put(ctx, keySidebarFill, fillOf(next.SidebarTagsFill)) },
		func() error { return k.Put(ctx, keyDefaultOrder, browse.OrderOut(browse.OrderIn(next.DefaultOrder))) },
	)
}

// loadShowHidden hands the stored switch for hidden files to the scanner.
func (k *Core) loadShowHidden(ctx context.Context) error {
	on, err := readSetting[bool](ctx, k.Lib, keyShowHidden)
	if err == nil {
		k.Scan.SetShowHidden(on)
	}
	return err
}

// LoadShowNsfw reads the stored switch for files marked NSFW, on at
// first. The shell calls it before the window asks for anything; a switch
// that cannot be read hides them.
func (k *Core) LoadShowNsfw(ctx context.Context) error {
	on, err := readSettingOr(ctx, k.Lib, keyShowNsfw, true)
	k.ShowNsfw(on && err == nil)
	return err
}

// putShowNsfw stores the switch for files marked NSFW. When it changes,
// every count is counted again for the files now shown (ADR 0079).
func (k *Core) putShowNsfw(ctx context.Context, on bool) error {
	turned := on == k.HidesNsfw()
	if !on {
		k.ShowNsfw(false) // hidden even when the setting cannot be kept
	}
	err := k.Put(ctx, keyShowNsfw, on)
	if err == nil {
		k.ShowNsfw(on)
	}
	if turned {
		k.Counts.Switched()
		k.NsfwChanged.Send()
	}
	return err
}

// loadShowAppFiles reads the stored switches for the app's own metadata
// files and for folding the sequences, which the browse queries follow.
func (k *Core) loadShowAppFiles(ctx context.Context) error {
	on, err := readSetting[bool](ctx, k.Lib, keyShowAppFiles)
	if err == nil {
		k.AppFiles.Store(on)
	}
	if err != nil {
		return err
	}
	fold, err := readSetting[bool](ctx, k.Lib, keyFoldSeq)
	if err == nil {
		k.FoldSeq.Store(fold)
	}
	return err
}

// putFoldSequences stores the switch that folds a confirmed sequence into
// one tile, which the browse queries follow.
func (k *Core) putFoldSequences(ctx context.Context, on bool) error {
	if err := k.Put(ctx, keyFoldSeq, on); err != nil {
		return err
	}
	k.FoldSeq.Store(on)
	return nil
}

// putShowAppFiles stores the switch for the app's own metadata files.
func (k *Core) putShowAppFiles(ctx context.Context, on bool) error {
	if err := k.Put(ctx, keyShowAppFiles, on); err != nil {
		return err
	}
	k.AppFiles.Store(on)
	return nil
}

// putShowHidden stores the switch for hidden files. When it changes, the
// scanner follows it and the library folders are walked again, so turning
// it on lists what is in hidden folders.
func (k *Core) putShowHidden(ctx context.Context, on bool) error {
	if err := k.Put(ctx, keyShowHidden, on); err != nil {
		return err
	}
	if on == k.ShowsHidden() {
		return nil
	}
	k.Scan.SetShowHidden(on)
	return storeError(k.ScanLibrary(ctx), errFolderUnknown())
}

// SaveTabs stores the UI's record of its open tabs (ADR 0022). It has a call
// of its own so that saving the tabs, which happens often, never writes an
// older copy of the other settings.
func (s *SettingsService) SaveTabs(tabs string) error {
	return s.core.Put(context.Background(), keyTabs, tabs)
}

// keptPanel is the viewer's panel as the setting keeps it. A part open at
// first is kept as folded (SourceFolded, TagsFolded, ColoursFolded,
// DescriptionFolded, SequenceFolded, LocationFolded, FacesFolded,
// GroupFolded) and the navigator as hidden (NavigatorOff), so a
// value stored before the part was kept reads as open; the rest are kept
// as open. The UI sees api.Panel, where every part is true when open.
// Order and Hidden are the parts' order and those not drawn (board 102), as
// the UI names them. Extensions are the extensions' parts open
// (partKeysOf). Version is the last one-time step done on the record
// (foldOnce); a record without it is from before the first.
type keptPanel struct {
	File              bool     `json:"file"`
	View              bool     `json:"view"`
	Metadata          bool     `json:"metadata"`
	SourceFolded      bool     `json:"sourceFolded"`
	TagsFolded        bool     `json:"tagsFolded"`
	Collections       bool     `json:"collections"`
	ColoursFolded     bool     `json:"coloursFolded"`
	DescriptionFolded bool     `json:"descriptionFolded"`
	NavigatorOff      bool     `json:"navigatorOff"`
	Why               bool     `json:"why"`
	MergeHelp         bool     `json:"mergeHelp"`
	Taggers           bool     `json:"taggers"`
	Note              bool     `json:"note"`
	TagScoring        bool     `json:"tagScoring,omitempty"`
	TagSuggested      bool     `json:"tagSuggested,omitempty"`
	TagSeries         bool     `json:"tagSeries,omitempty"`
	TagFaces          bool     `json:"tagFaces,omitempty"`
	SequenceFolded    bool     `json:"sequenceFolded,omitempty"`
	LocationFolded    bool     `json:"locationFolded,omitempty"`
	FacesFolded       bool     `json:"facesFolded,omitempty"`
	FaceBoxes         bool     `json:"faceBoxes,omitempty"`
	GroupFolded       bool     `json:"groupFolded,omitempty"`
	Order             []string `json:"order,omitempty"`
	Hidden            []string `json:"hidden,omitempty"`
	Extensions        []string `json:"extensions,omitempty"`
	Version           int      `json:"version,omitempty"`
}

// panelVersion is the record's version once every one-time step is done:
// 2 folds Source and Colours once (board 102).
const panelVersion = 2

// defaultPanel is the viewer's panel until the owner folds or opens a part
// (boards 88 and 102): File, Description and Tags open as their values
// say, every other part folded.
var defaultPanel = keptPanel{File: true, SourceFolded: true, ColoursFolded: true, Version: panelVersion}

// open is the kept panel as the UI sees it: every part true when open.
func (p keptPanel) open() api.Panel {
	return api.Panel{
		File: p.File, View: p.View, Metadata: p.Metadata, Source: !p.SourceFolded, Tags: !p.TagsFolded,
		Collections: p.Collections, Colours: !p.ColoursFolded, Description: !p.DescriptionFolded,
		Navigator: !p.NavigatorOff, Why: p.Why, MergeHelp: p.MergeHelp, Taggers: p.Taggers, Note: p.Note,
		TagScoring: p.TagScoring, TagSuggested: p.TagSuggested, TagSeries: p.TagSeries, TagFaces: p.TagFaces,
		Sequence: !p.SequenceFolded, Location: !p.LocationFolded,
		Faces: !p.FacesFolded, FaceBoxes: p.FaceBoxes, Group: !p.GroupFolded,
		Order: namesOf(p.Order), Hidden: namesOf(p.Hidden), Extensions: partKeysOf(p.Extensions),
	}
}

// keptOf is the panel as the setting keeps it, its one-time steps done.
func keptOf(p api.Panel) keptPanel {
	return keptPanel{
		File: p.File, View: p.View, Metadata: p.Metadata, SourceFolded: !p.Source, TagsFolded: !p.Tags,
		Collections: p.Collections, ColoursFolded: !p.Colours, DescriptionFolded: !p.Description,
		NavigatorOff: !p.Navigator, Why: p.Why, MergeHelp: p.MergeHelp, Taggers: p.Taggers, Note: p.Note,
		TagScoring: p.TagScoring, TagSuggested: p.TagSuggested, TagSeries: p.TagSeries, TagFaces: p.TagFaces,
		SequenceFolded: !p.Sequence, LocationFolded: !p.Location,
		FacesFolded: !p.Faces, FaceBoxes: p.FaceBoxes, GroupFolded: !p.Group,
		Order: namesOf(p.Order), Hidden: namesOf(p.Hidden), Extensions: partKeysOf(p.Extensions),
		Version: panelVersion,
	}
}

// The most extensions' parts kept open, and the longest key kept.
const (
	maxPartKeys = 256
	maxPartKey  = 256
)

// partKeysOf is the extensions' parts open as kept: each "<extension>/<place>"
// once, neither side empty, at most maxPartKey bytes, at most maxPartKeys.
func partKeysOf(keys []string) []string {
	out := []string{}
	for _, k := range keys {
		ext, place, ok := strings.Cut(k, "/")
		if !ok || ext == "" || place == "" || len(k) > maxPartKey || slices.Contains(out, k) {
			continue
		}
		if out = append(out, k); len(out) == maxPartKeys {
			break
		}
	}
	return out
}

// storedPanel is which parts of the viewer's panel are open, in which
// order and which are hidden; a record from before a one-time step has it
// done first.
func storedPanel(ctx context.Context, store c.SettingsStore) (api.Panel, error) {
	kept, err := readSettingOr(ctx, store, keyPanel, defaultPanel)
	if err != nil {
		return kept.open(), err
	}
	kept, err = foldOnce(ctx, store, kept)
	return kept.open(), err
}

// foldOnce folds Source and Colours in a record kept before board 102, as
// the owner asked, and marks it done; after that every fold is the owner's.
// A fold kept since board 88 cannot tell a choice from the old default.
func foldOnce(ctx context.Context, store c.SettingsStore, kept keptPanel) (keptPanel, error) {
	if kept.Version >= panelVersion {
		return kept, nil
	}
	kept.SourceFolded, kept.ColoursFolded, kept.Version = true, true, panelVersion
	return kept, writeSetting(ctx, store, keyPanel, kept)
}

// SavePanel stores which parts of the viewer's panel are open. Like the
// tabs, it has a call of its own, so it never writes an older copy of the
// other settings.
func (s *SettingsService) SavePanel(p api.Panel) error {
	return s.core.Put(context.Background(), keyPanel, keptOf(p))
}

// SaveFolded stores which headings of the sidebar are folded, with a call
// of its own like the panel.
func (s *SettingsService) SaveFolded(folded []string) error {
	if folded == nil {
		folded = []string{}
	}
	return s.core.Put(context.Background(), keyFolded, folded)
}

// SaveSidebarOrder stores the sidebar's sections in the owner's order
// (board 103), with a call of its own like the folds; a name given twice
// is kept once.
func (s *SettingsService) SaveSidebarOrder(order []string) error {
	return s.core.Put(context.Background(), keySidebarOrder, namesOf(order))
}

// SaveSidebarHidden stores the sidebar's sections not drawn (board 103),
// as SaveSidebarOrder stores their order.
func (s *SettingsService) SaveSidebarHidden(hidden []string) error {
	return s.core.Put(context.Background(), keySidebarHide, namesOf(hidden))
}

// SaveNotInLibraryHidden stores the folders outside the library whose
// Not in the library banner the owner closed (board 168), by path, as
// SaveSidebarHidden stores the sections not drawn.
func (s *SettingsService) SaveNotInLibraryHidden(paths []string) error {
	return s.core.Put(context.Background(), keyNotInLibrary, namesOf(paths))
}

// SaveList stores how one list is shown, with a call of its own like the
// folds; the other lists are kept.
func (s *SettingsService) SaveList(name string, view api.ListView) error {
	s.lists.Lock()
	defer s.lists.Unlock()
	ctx := context.Background()
	lists, err := readSettingOr(ctx, s.core.Lib, keyLists, map[string]api.ListView{})
	if err != nil {
		return storeError(err, errNotBuilt()) // writing now would drop the other lists
	}
	if lists == nil {
		lists = map[string]api.ListView{}
	}
	if view.Filters == nil {
		view.Filters = map[string]string{}
	}
	lists[name] = view
	return s.core.Put(ctx, keyLists, lists)
}

// PickFolder opens the folder dialog of the system. Empty means cancelled.
func (s *SettingsService) PickFolder(title string) (string, error) {
	if s.core.Pick == nil {
		return "", errNotBuilt()
	}
	path, err := s.core.Pick(title)
	if err != nil {
		logger.Error("folder dialog", "err", err)
		return "", nil
	}
	return path, nil
}

func (s *SettingsService) LibraryDirs() ([]api.LibraryDir, error) {
	dirs, err := s.core.LibraryDirs(context.Background())
	if err != nil {
		return nil, storeError(err, errFolderUnknown())
	}
	return dirs, nil
}

func (s *SettingsService) AddLibraryDir(path string) error {
	return s.core.AddLibrary(s.core.Browse(), path)
}

// FolderFiles is how many files of the library a folder holds, with its
// subfolders: the count the questions of Remove from library and Leave
// out name (board 170).
func (s *SettingsService) FolderFiles(path string) (int, error) {
	return s.core.FolderFiles(s.core.Browse(), path)
}

// RemoveLibraryDir takes a folder out of the library as one step of undo;
// its files and what is stored of them stay (board 170).
func (s *SettingsService) RemoveLibraryDir(path string) error {
	return s.core.RemoveLibraryStep(s.core.Browse(), path)
}

// SetStartWithWindows has the app start with Windows, in the tray, or not.
func (s *SettingsService) SetStartWithWindows(on bool) error {
	return s.core.SetStartWithSystem(on)
}
