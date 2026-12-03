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
	keyLists        = "lists"
	keyDefaultOrder = "defaultOrder"
	keyTheme        = "theme"
	keyShowHidden   = "showHidden"
	keyDateGroups   = "dateGroups"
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
func (k *Core) settings(ctx context.Context) (api.SettingsDTO, error) {
	s := api.SettingsDTO{LibraryDirs: []string{}, ExcludedDirs: []string{}, ExcludePatterns: []string{}, Theme: "system"}
	var err error
	if s.AllowDelete, err = readSetting[bool](ctx, k.Lib, keyAllowDelete); err != nil {
		return s, err
	}
	if s.Tabs, err = readSetting[string](ctx, k.Lib, keyTabs); err != nil {
		return s, err
	}
	level, err := FileLogReads(ctx, k.Lib)
	if s.FileLog = string(level); err != nil {
		return s, err
	}
	if s.ShowHidden, err = readSetting[bool](ctx, k.Lib, keyShowHidden); err != nil {
		return s, err
	}
	if s.DateGroups, err = readSettingOr(ctx, k.Lib, keyDateGroups, true); err != nil {
		return s, err
	}
	if s.Theme, err = readOffered(ctx, k.Lib, keyTheme, isTheme, themes[0]); err != nil {
		return s, err
	}
	order, err := readOffered(ctx, k.Lib, keyDefaultOrder, isOrder, orderOut(c.DefaultOrder))
	if err != nil {
		return s, err
	}
	s.DefaultOrder = orderOut(orderIn(order))
	r, err := k.rules(ctx)
	if err != nil {
		return s, err
	}
	s.ExcludedDirs, s.ExcludePatterns = r.Dirs, r.Patterns
	k.thumbSettingsOut(&s)
	if s.ThumbCleanup, err = storedCleanupEvery(ctx, k.Lib); err != nil {
		return s, err
	}
	pauses, err := storedPauses(ctx, k.Lib)
	if err != nil {
		return s, err
	}
	pausesOut(&s, pauses)
	rules, err := storedBackgroundRules(ctx, k.Lib)
	if err != nil {
		return s, err
	}
	rulesOut(&s, rules)
	if err := k.foldsOut(ctx, &s); err != nil {
		return s, err
	}
	if err := k.closingOut(ctx, &s); err != nil {
		return s, err
	}
	return k.libraryDirsIn(ctx, s)
}

// foldsOut adds what the owner folded: the parts of the viewer's panel, the
// headings of the sidebar and how each list is shown; then the size of the
// tiles, the colours last searched by and which tags show where.
func (k *Core) foldsOut(ctx context.Context, s *api.SettingsDTO) error {
	var err error
	if s.Panel, err = storedPanel(ctx, k.Lib); err != nil {
		return err
	}
	if s.Folded, err = readSettingOr(ctx, k.Lib, keyFolded, []string{}); s.Folded == nil {
		s.Folded = []string{}
	}
	if err != nil {
		return err
	}
	if s.Lists, err = readSettingOr(ctx, k.Lib, keyLists, map[string]api.ListViewDTO{}); s.Lists == nil {
		s.Lists = map[string]api.ListViewDTO{}
	}
	if err != nil {
		return err
	}
	if s.TileSize, err = storedTileSize(ctx, k.Lib); err != nil {
		return err
	}
	if s.RecentColours, err = k.storedRecentColours(ctx); err != nil {
		return err
	}
	return k.tagDisplayOut(ctx, s)
}

// isOrder says whether an order names a key the app sorts by. Without one,
// the default order is added, newest first.
func isOrder(o []api.SortBy) bool { return len(orderIn(o)) > 0 }

// libraryDirsIn adds the library folders to the settings.
func (k *Core) libraryDirsIn(ctx context.Context, s api.SettingsDTO) (api.SettingsDTO, error) {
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
func (s *SettingsService) Set(next api.SettingsDTO) error {
	ctx := context.Background()
	every, err := cleanupEveryIn(next.ThumbCleanup)
	if err != nil {
		return err
	}
	display, err := tagDisplayIn(next.TagDisplay)
	if err != nil {
		return err
	}
	if err := s.core.putThumbSettings(ctx, next); err != nil {
		return err
	}
	if err := s.core.putCleanupEvery(ctx, every); err != nil {
		return err
	}
	if err := s.core.putShowHidden(ctx, next.ShowHidden); err != nil {
		return err
	}
	if err := s.core.putPauses(ctx, next); err != nil {
		return err
	}
	if err := s.core.PutBackgroundRules(ctx, rulesIn(next)); err != nil {
		return err
	}
	if err := s.core.put(ctx, keyAllowDelete, next.AllowDelete); err != nil {
		return err
	}
	if err := s.core.putFileLog(ctx, next.FileLog); err != nil {
		return err
	}
	if err := s.core.put(ctx, keyTheme, themeOf(next.Theme)); err != nil {
		return err
	}
	if err := s.core.put(ctx, keyDateGroups, next.DateGroups); err != nil {
		return err
	}
	if err := s.core.putCloseAction(ctx, next.CloseAction); err != nil {
		return err
	}
	if err := s.core.putTagDisplay(ctx, display); err != nil {
		return err
	}
	if err := s.core.put(ctx, keySidebarFill, fillOf(next.SidebarTagsFill)); err != nil {
		return err
	}
	return s.core.put(ctx, keyDefaultOrder, orderOut(orderIn(next.DefaultOrder)))
}

// loadShowHidden hands the stored switch for hidden files to the scanner.
func (k *Core) loadShowHidden(ctx context.Context) error {
	on, err := readSetting[bool](ctx, k.Lib, keyShowHidden)
	if err == nil {
		k.Scan.SetShowHidden(on)
	}
	return err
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

// defaultPanel is the viewer's panel until the owner folds or opens a part
// (board 88): File open, and Source, Tags and Colours, open as their
// zero value says.
var defaultPanel = api.PanelDTO{File: true}

// storedPanel is which parts of the viewer's panel are open.
func storedPanel(ctx context.Context, store c.SettingsStore) (api.PanelDTO, error) {
	return readSettingOr(ctx, store, keyPanel, defaultPanel)
}

// SavePanel stores which parts of the viewer's panel are open. Like the
// tabs, it has a call of its own, so it never writes an older copy of the
// other settings.
func (s *SettingsService) SavePanel(p api.PanelDTO) error {
	return s.core.put(context.Background(), keyPanel, p)
}

// SaveFolded stores which headings of the sidebar are folded, with a call
// of its own like the panel.
func (s *SettingsService) SaveFolded(folded []string) error {
	if folded == nil {
		folded = []string{}
	}
	return s.core.put(context.Background(), keyFolded, folded)
}

// SaveList stores how one list is shown, with a call of its own like the
// folds; the other lists are kept.
func (s *SettingsService) SaveList(name string, view api.ListViewDTO) error {
	s.lists.Lock()
	defer s.lists.Unlock()
	ctx := context.Background()
	lists, err := readSettingOr(ctx, s.core.Lib, keyLists, map[string]api.ListViewDTO{})
	if err != nil || lists == nil {
		lists = map[string]api.ListViewDTO{}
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
