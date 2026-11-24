package app

import (
	"context"
	"encoding/json"
	"log"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// The keys of the settings that are stored so far.
const (
	keyAllowDelete = "allowDelete"
	keyTabs        = "tabs"
)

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

// Set stores the settings that are built so far: the switch for deleting.
// The other fields are not read yet.
func (s *SettingsService) Set(next api.SettingsDTO) error {
	if err := writeSetting(context.Background(), s.core.Lib, keyAllowDelete, next.AllowDelete); err != nil {
		return storeError(err, errNotBuilt())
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
