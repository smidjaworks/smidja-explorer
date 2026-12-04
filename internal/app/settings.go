package app

import (
	"context"
	"encoding/json"
	"log"
	"slices"
	"sync"

	"reflib/internal/api"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// The keys of the settings that are stored so far.
const (
	keyAllowDelete  = "allowDelete"
	keyTabs         = "tabs"
	keyPanel        = "panel"
	keyFolded       = "folded"
	keySidebarOrder = "sidebarOrder"
	keySidebarHide  = "sidebarHidden"
	keyLists        = "lists"
	keyDefaultOrder = "defaultOrder"
	keyTheme        = "theme"
	keyShowHidden   = "showHidden"
	keyShowAppFiles = "showAppFiles"
	keyDateGroups   = "dateGroups"
	keySuggestedSeq = "suggestedSequences"
	keyFoldSeq      = "foldSequences"
)

// themes are the themes the settings offer; the first is the default.
var themes = []string{"system", "paper", "graphite"}

// isTheme says whether the settings offer a theme.
func isTheme(v string) bool { return slices.Contains(themes, v) }

// themeOf is a theme the settings offer, or the default for anything else.
func themeOf(v string) string {
	if isTheme(v) {
		return v
	}
	return themes[0]
}

// readSetting returns one stored setting. A key never written, or a value
// that does not parse, gives the zero value: for a switch, off.
func readSetting[T any](ctx context.Context, store c.SettingsStore, key string) (T, error) {
	var zero T
	return readSettingOr(ctx, store, key, zero)
}

// readSettingOr returns one stored setting, or fallback for a key never
// written or a value that does not parse.
func readSettingOr[T any](ctx context.Context, store c.SettingsStore, key string, fallback T) (T, error) {
	text, ok, err := store.Setting(ctx, key)
	if err != nil || !ok {
		return fallback, err
	}
	return parsedOr(text, fallback), nil
}

// parsedOr reads a stored value; text that is not one gives fallback.
func parsedOr[T any](text string, fallback T) T {
	var v T
	if json.Unmarshal([]byte(text), &v) != nil {
		return fallback
	}
	return v
}

// readOffered returns a stored setting the settings offer, and fallback for
// one never stored or no longer offered.
func readOffered[T any](ctx context.Context, store c.SettingsStore, key string, offered func(T) bool, fallback T) (T, error) {
	v, err := readSetting[T](ctx, store, key)
	if err != nil || !offered(v) {
		return fallback, err
	}
	return v, nil
}

func writeSetting[T any](ctx context.Context, store c.SettingsStore, key string, v T) error {
	text, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return store.PutSetting(ctx, key, string(text))
}

// storedVersionIs says whether the setting at key holds version: what a
// job stores to know whether its work was done with this version.
func storedVersionIs(ctx context.Context, store c.SettingsStore, key, version string) (bool, error) {
	stored, err := readSetting[string](ctx, store, key)
	return err == nil && stored == version, err
}

// put stores one setting the owner changed; a failed write is the error
// the UI gets.
func (k *Core) put(ctx context.Context, key string, v any) error {
	return storeError(writeSetting(ctx, k.Lib, key, v), errNotBuilt())
}

// settings is what the UI gets: the defaults, with what is stored over them.
func (k *Core) settings(ctx context.Context) (api.Settings, error) {
	s := api.Settings{LibraryDirs: []string{}, ExcludedDirs: []string{}, ExcludePatterns: []string{}, Theme: "system"}
	for _, read := range []func(context.Context, *api.Settings) error{
		k.switchesOut, k.lookOut, k.scanRulesOut, k.backgroundOut, k.foldsOut, k.closingOut,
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
			level, err := FileLogReads(ctx, k.Lib)
			s.FileLog = string(level)
			return err
		},
		func() (err error) { s.ShowHidden, err = readSetting[bool](ctx, k.Lib, keyShowHidden); return err },
		func() (err error) { s.ShowAppFiles, err = readSetting[bool](ctx, k.Lib, keyShowAppFiles); return err },
		func() (err error) { s.DateGroups, err = readSettingOr(ctx, k.Lib, keyDateGroups, true); return err },
		func() (err error) {
			s.SuggestedSequences, err = readSetting[bool](ctx, k.Lib, keySuggestedSeq)
			return err
		},
		func() (err error) { s.FoldSequences, err = readSetting[bool](ctx, k.Lib, keyFoldSeq); return err },
	)
}

// lookOut adds the theme and the default order.
func (k *Core) lookOut(ctx context.Context, s *api.Settings) error {
	var err error
	if s.Theme, err = readOffered(ctx, k.Lib, keyTheme, isTheme, themes[0]); err != nil {
		return err
	}
	order, err := readOffered(ctx, k.Lib, keyDefaultOrder, isOrder, orderOut(c.DefaultOrder))
	if err != nil {
		return err
	}
	s.DefaultOrder = orderOut(orderIn(order))
	return nil
}

// scanRulesOut adds what the scans leave out, the thumbnails' settings and how
// often they are cleaned up.
func (k *Core) scanRulesOut(ctx context.Context, s *api.Settings) error {
	r, err := k.rules(ctx)
	if err != nil {
		return err
	}
	s.ExcludedDirs, s.ExcludePatterns = r.Dirs, r.Patterns
	k.thumbSettingsOut(s)
	s.ThumbCleanup, err = storedCleanupEvery(ctx, k.Lib)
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
		func() (err error) {
			if s.Lists, err = readSettingOr(ctx, k.Lib, keyLists, map[string]api.ListView{}); s.Lists == nil {
				s.Lists = map[string]api.ListView{}
			}
			return err
		},
		func() (err error) { s.TileSize, err = storedTileSize(ctx, k.Lib); return err },
		func() (err error) { s.RecentColours, err = k.storedRecentColours(ctx); return err },
		func() error { return k.tagDisplayOut(ctx, s) },
		func() (err error) { s.ItemOrders, err = storedItemOrders(ctx, k); return err },
	)
}

// storedNames is a stored list of the UI's names, such as the sidebar's
// folded headings; none when nothing is stored.
func storedNames(ctx context.Context, store c.SettingsStore, key string) ([]string, error) {
	names, err := readSettingOr(ctx, store, key, []string{})
	if names == nil {
		names = []string{}
	}
	return names, err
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
func isOrder(o []api.SortBy) bool { return len(orderIn(o)) > 0 }

// libraryDirsIn adds the library folders to the settings.
func (k *Core) libraryDirsIn(ctx context.Context, s api.Settings) (api.Settings, error) {
	marked, err := k.Lib.LibraryDirs(ctx)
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
// date groups,
// what closing the window does, where the tags of each kind show (ADR
// 0054) and what follows the chosen tags in "Tags in this view" (board 89). Starting with Windows has a call of its own.
// The folder lists have calls of their own. A thumbnail size, quality or
// clean-up interval the settings do not offer refuses the whole call before
// anything is stored.
func (s *SettingsService) Set(next api.Settings) error {
	ctx := context.Background()
	every, err := cleanupEveryIn(next.ThumbCleanup)
	if err != nil {
		return err
	}
	display, err := tagDisplayIn(next.TagDisplay)
	if err != nil {
		return err
	}
	k := s.core
	return runSteps(
		func() error { return k.putThumbSettings(ctx, next) },
		func() error { return k.putCleanupEvery(ctx, every) },
		func() error { return k.putShowHidden(ctx, next.ShowHidden) },
		func() error { return k.putShowAppFiles(ctx, next.ShowAppFiles) },
		func() error { return k.putPauses(ctx, next) },
		func() error { return k.PutBackgroundRules(ctx, rulesIn(next)) },
		func() error { return k.put(ctx, keyAllowDelete, next.AllowDelete) },
		func() error { return k.putFileLog(ctx, next.FileLog) },
		func() error { return k.put(ctx, keyTheme, themeOf(next.Theme)) },
		func() error { return k.put(ctx, keyDateGroups, next.DateGroups) },
		func() error { return k.put(ctx, keySuggestedSeq, next.SuggestedSequences) },
		func() error { return k.putFoldSequences(ctx, next.FoldSequences) },
		func() error { return k.putCloseAction(ctx, next.CloseAction) },
		func() error { return k.putTagDisplay(ctx, display) },
		func() error { return k.put(ctx, keySidebarFill, fillOf(next.SidebarTagsFill)) },
		func() error { return k.put(ctx, keyDefaultOrder, orderOut(orderIn(next.DefaultOrder))) },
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

// loadShowAppFiles reads the stored switches for the app's own metadata
// files and for folding the sequences, which the browse queries follow.
func (k *Core) loadShowAppFiles(ctx context.Context) error {
	on, err := readSetting[bool](ctx, k.Lib, keyShowAppFiles)
	if err == nil {
		k.appFiles.Store(on)
	}
	if err != nil {
		return err
	}
	fold, err := readSetting[bool](ctx, k.Lib, keyFoldSeq)
	if err == nil {
		k.foldSeq.Store(fold)
	}
	return err
}

// putFoldSequences stores the switch that folds a confirmed sequence into
// one tile, which the browse queries follow.
func (k *Core) putFoldSequences(ctx context.Context, on bool) error {
	if err := k.put(ctx, keyFoldSeq, on); err != nil {
		return err
	}
	k.foldSeq.Store(on)
	return nil
}

// putShowAppFiles stores the switch for the app's own metadata files.
func (k *Core) putShowAppFiles(ctx context.Context, on bool) error {
	if err := k.put(ctx, keyShowAppFiles, on); err != nil {
		return err
	}
	k.appFiles.Store(on)
	return nil
}

// putShowHidden stores the switch for hidden files. When it changes, the
// scanner follows it and the library folders are walked again, so turning
// it on lists what is in hidden folders.
func (k *Core) putShowHidden(ctx context.Context, on bool) error {
	if err := k.put(ctx, keyShowHidden, on); err != nil {
		return err
	}
	if on == k.showsHidden() {
		return nil
	}
	k.Scan.SetShowHidden(on)
	return storeError(k.ScanLibrary(ctx), errFolderUnknown())
}

// SaveTabs stores the UI's record of its open tabs (ADR 0022). It has a call
// of its own so that saving the tabs, which happens often, never writes an
// older copy of the other settings.
func (s *SettingsService) SaveTabs(tabs string) error {
	return s.core.put(context.Background(), keyTabs, tabs)
}

// keptPanel is the viewer's panel as the setting keeps it. A part open at
// first is kept as folded (SourceFolded, TagsFolded, ColoursFolded,
// DescriptionFolded) and the navigator as hidden (NavigatorOff), so a
// value stored before the part was kept reads as open; the rest are kept
// as open. The UI sees api.Panel, where every part is true when open.
// Order and Hidden are the parts' order and those not drawn (board 102), as
// the UI names them. Version is the last one-time step done on the record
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
	SequenceFolded    bool     `json:"sequenceFolded,omitempty"`
	Order             []string `json:"order,omitempty"`
	Hidden            []string `json:"hidden,omitempty"`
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
		Sequence: !p.SequenceFolded, Order: namesOf(p.Order), Hidden: namesOf(p.Hidden),
	}
}

// keptOf is the panel as the setting keeps it, its one-time steps done.
func keptOf(p api.Panel) keptPanel {
	return keptPanel{
		File: p.File, View: p.View, Metadata: p.Metadata, SourceFolded: !p.Source, TagsFolded: !p.Tags,
		Collections: p.Collections, ColoursFolded: !p.Colours, DescriptionFolded: !p.Description,
		NavigatorOff: !p.Navigator, Why: p.Why, MergeHelp: p.MergeHelp, Taggers: p.Taggers, Note: p.Note,
		SequenceFolded: !p.Sequence, Order: namesOf(p.Order), Hidden: namesOf(p.Hidden), Version: panelVersion,
	}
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
	return s.core.put(context.Background(), keyPanel, keptOf(p))
}

// SaveFolded stores which headings of the sidebar are folded, with a call
// of its own like the panel.
func (s *SettingsService) SaveFolded(folded []string) error {
	if folded == nil {
		folded = []string{}
	}
	return s.core.put(context.Background(), keyFolded, folded)
}

// SaveSidebarOrder stores the sidebar's sections in the owner's order
// (board 103), with a call of its own like the folds; a name given twice
// is kept once.
func (s *SettingsService) SaveSidebarOrder(order []string) error {
	return s.core.put(context.Background(), keySidebarOrder, namesOf(order))
}

// SaveSidebarHidden stores the sidebar's sections not drawn (board 103),
// as SaveSidebarOrder stores their order.
func (s *SettingsService) SaveSidebarHidden(hidden []string) error {
	return s.core.put(context.Background(), keySidebarHide, namesOf(hidden))
}

// SaveList stores how one list is shown, with a call of its own like the
// folds; the other lists are kept.
func (s *SettingsService) SaveList(name string, view api.ListView) error {
	s.lists.Lock()
	defer s.lists.Unlock()
	ctx := context.Background()
	lists, err := readSettingOr(ctx, s.core.Lib, keyLists, map[string]api.ListView{})
	if err != nil || lists == nil {
		lists = map[string]api.ListView{}
	}
	if view.Filters == nil {
		view.Filters = map[string]string{}
	}
	lists[name] = view
	return s.core.put(ctx, keyLists, lists)
}

// PickFolder opens the folder dialog of the system. Empty means cancelled.
func (s *SettingsService) PickFolder(title string) (string, error) {
	if s.core.Pick == nil {
		return "", errNotBuilt()
	}
	path, err := s.core.Pick(title)
	if err != nil {
		log.Printf("folder dialog: %v", err)
		return "", nil
	}
	return path, nil
}

func (s *SettingsService) LibraryDirs() ([]api.LibraryDir, error) {
	dirs, err := s.core.libraryDirs(context.Background())
	if err != nil {
		return nil, storeError(err, errFolderUnknown())
	}
	return dirs, nil
}

func (s *SettingsService) AddLibraryDir(path string) error {
	return s.core.addLibrary(browse(), path)
}

func (s *SettingsService) RemoveLibraryDir(path string) error {
	return s.core.removeLibrary(context.Background(), path)
}

// SetStartWithWindows has the app start with Windows, in the tray, or not.
func (s *SettingsService) SetStartWithWindows(on bool) error {
	return s.core.setStartWithSystem(on)
}
