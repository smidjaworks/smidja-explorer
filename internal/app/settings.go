package app

import (
	"context"
	"encoding/json"
	"log"
	"slices"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// The keys of the settings that are stored so far.
const (
	keyAllowDelete  = "allowDelete"
	keyTabs         = "tabs"
	keyDefaultOrder = "defaultOrder"
	keyTheme        = "theme"
	keyShowHidden   = "showHidden"
)

// themes are the themes the settings offer; the first is the default.
var themes = []string{"system", "paper", "graphite"}

// themeOf is a theme the settings offer, or the default for anything else.
func themeOf(v string) string {
	if slices.Contains(themes, v) {
		return v
	}
	return themes[0]
}

// readSetting returns one stored setting. A key never written, or a value
// that does not parse, gives the zero value: for a switch, off.
func readSetting[T any](ctx context.Context, store c.SettingsStore, key string) (T, error) {
	text, ok, err := store.Setting(ctx, key)
	if err != nil || !ok {
		var zero T
		return zero, err
	}
	return parsed[T](text), nil
}

// parsed reads a stored value; text that is not one gives the zero value.
func parsed[T any](text string) T {
	var v T
	if json.Unmarshal([]byte(text), &v) != nil {
		var zero T
		return zero
	}
	return v
}

func writeSetting[T any](ctx context.Context, store c.SettingsStore, key string, v T) error {
	text, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return store.PutSetting(ctx, key, string(text))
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
	if s.ShowHidden, err = readSetting[bool](ctx, k.Lib, keyShowHidden); err != nil {
		return s, err
	}
	theme, err := readSetting[string](ctx, k.Lib, keyTheme)
	if err != nil {
		return s, err
	}
	s.Theme = themeOf(theme)
	stored, err := readSetting[[]api.SortBy](ctx, k.Lib, keyDefaultOrder)
	if err != nil {
		return s, err
	}
	s.DefaultOrder = orderOut(defaultOrder(stored))
	r, err := k.rules(ctx)
	if err != nil {
		return s, err
	}
	s.ExcludedDirs, s.ExcludePatterns = r.Dirs, r.Patterns
	k.thumbSettingsOut(&s)
	if s.ThumbCleanup, err = storedCleanupEvery(ctx, k.Lib); err != nil {
		return s, err
	}
	return k.libraryDirsIn(ctx, s)
}

// defaultOrder is the stored default order, or added, newest first.
func defaultOrder(stored []api.SortBy) []c.SortBy {
	if order := orderIn(stored); len(order) > 0 {
		return order
	}
	return c.DefaultOrder
}

// libraryDirsIn adds the library folders to the settings.
func (k *Core) libraryDirsIn(ctx context.Context, s api.SettingsDTO) (api.SettingsDTO, error) {
	marked, err := k.Lib.LibraryDirs(ctx)
	s.LibraryDirs = mapSlice(marked, func(d c.Dir) string { return d.Path })
	return s, err
}

// SettingsService is api.SettingsAPI.
type SettingsService struct{ core *Core }

var _ api.SettingsAPI = (*SettingsService)(nil)

func NewSettingsService(core *Core) *SettingsService { return &SettingsService{core: core} }

func (s *SettingsService) Get() (api.SettingsDTO, error) {
	got, err := s.core.settings(context.Background())
	if err != nil {
		return got, storeError(err, errNotBuilt())
	}
	return got, nil
}

// Set stores the settings that are built so far: the thumbnail size and
// quality, how often the thumbnails are cleaned up, the switch for
// deleting, the default order, the theme and the switch for hidden files.
// The folder lists have calls of their own. A thumbnail size, quality or
// clean-up interval the settings do not offer refuses the whole call before
// anything is stored.
func (s *SettingsService) Set(next api.SettingsDTO) error {
	ctx := context.Background()
	every, err := cleanupEveryIn(next.ThumbCleanup)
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
	if err := writeSetting(ctx, s.core.Lib, keyAllowDelete, next.AllowDelete); err != nil {
		return storeError(err, errNotBuilt())
	}
	if err := writeSetting(ctx, s.core.Lib, keyTheme, themeOf(next.Theme)); err != nil {
		return storeError(err, errNotBuilt())
	}
	order := orderOut(orderIn(next.DefaultOrder))
	if err := writeSetting(ctx, s.core.Lib, keyDefaultOrder, order); err != nil {
		return storeError(err, errNotBuilt())
	}
	return nil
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
	if err := writeSetting(ctx, k.Lib, keyShowHidden, on); err != nil {
		return storeError(err, errNotBuilt())
	}
	if on == k.showsHidden() {
		return nil
	}
	k.Scan.SetShowHidden(on)
	if err := k.ScanLibrary(ctx); err != nil {
		return storeError(err, errFolderUnknown())
	}
	return nil
}

// SaveTabs stores the UI's record of its open tabs (ADR 0022). It has a call
// of its own so that saving the tabs, which happens often, never writes an
// older copy of the other settings.
func (s *SettingsService) SaveTabs(tabs string) error {
	if err := writeSetting(context.Background(), s.core.Lib, keyTabs, tabs); err != nil {
		return storeError(err, errNotBuilt())
	}
	return nil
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
	return s.core.addLibrary(context.Background(), path)
}

func (s *SettingsService) RemoveLibraryDir(path string) error {
	return s.core.removeLibrary(context.Background(), path)
}
