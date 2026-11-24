package app

import (
	"context"
	"path/filepath"
	"slices"
	"strings"

	"reflib/internal/api"
	"reflib/internal/index"

	c "reflib/internal/contracts"
)

// Exclusions (ADR 0025, design board 19): folders chosen in the settings
// and names, stored as settings, and folders holding a .ignore file, which
// the scanner finds. The scanner follows the rules; a change to them walks
// the library folders again, which sets the marks.

const (
	keyExcludedDirs    = "excludedDirs"
	keyExcludePatterns = "excludePatterns"
)

// rules reads the stored rules.
func (k *Core) rules(ctx context.Context) (index.Rules, error) {
	dirs, err := readSetting[[]string](ctx, k.Lib, keyExcludedDirs)
	if err != nil {
		return index.Rules{}, err
	}
	patterns, err := readSetting[[]string](ctx, k.Lib, keyExcludePatterns)
	return index.Rules{Dirs: orEmpty(dirs), Patterns: orEmpty(patterns)}, err
}

func orEmpty(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}

// loadRules hands the stored rules to the scanner.
func (k *Core) loadRules(ctx context.Context) error {
	r, err := k.rules(ctx)
	if err == nil {
		k.Scan.SetRules(r)
	}
	return err
}

// putRules stores the rules, hands them to the scanner and walks the
// library folders again, so the marks follow.
func (k *Core) putRules(ctx context.Context, r index.Rules) error {
	if err := writeSetting(ctx, k.Lib, keyExcludedDirs, r.Dirs); err != nil {
		return storeError(err, errNotBuilt())
	}
	if err := writeSetting(ctx, k.Lib, keyExcludePatterns, r.Patterns); err != nil {
		return storeError(err, errNotBuilt())
	}
	k.Scan.SetRules(r)
	if err := k.ScanLibrary(ctx); err != nil {
		return storeError(err, errFolderUnknown())
	}
	return nil
}

// Exclusions lists the excluded folders, those chosen here and those with a
// .ignore file, by path, and the excluded names.
func (s *SettingsService) Exclusions() (api.Exclusions, error) {
	ctx := context.Background()
	r, err := s.core.rules(ctx)
	if err != nil {
		return api.Exclusions{}, storeError(err, errNotBuilt())
	}
	out := api.Exclusions{Dirs: []api.ExcludedDir{}, Patterns: r.Patterns}
	for _, d := range r.Dirs {
		out.Dirs = append(out.Dirs, api.ExcludedDir{Path: d, Why: c.ExcludedBySetting})
	}
	marked, err := s.core.Lib.ExcludedDirs(ctx)
	if err != nil {
		return api.Exclusions{}, storeError(err, errNotBuilt())
	}
	for _, d := range marked {
		if d.Excluded == c.ExcludedByIgnore {
			out.Dirs = append(out.Dirs, api.ExcludedDir{Path: d.Path, Why: c.ExcludedByIgnore})
		}
	}
	slices.SortFunc(out.Dirs, func(a, b api.ExcludedDir) int { return strings.Compare(c.PathKey(a.Path), c.PathKey(b.Path)) })
	return out, nil
}

// ExcludeDir leaves a folder inside a library folder out of the library.
func (s *SettingsService) ExcludeDir(path string) error {
	ctx := context.Background()
	if !filepath.IsAbs(path) {
		return errPathNotFull()
	}
	path = c.CleanDirPath(path)
	if err := s.core.inLibrary(ctx, path); err != nil {
		return err
	}
	r, err := s.core.rules(ctx)
	if err != nil {
		return storeError(err, errNotBuilt())
	}
	if slices.ContainsFunc(r.Dirs, func(d string) bool { return c.PathKey(d) == c.PathKey(path) }) {
		return nil
	}
	r.Dirs = append(r.Dirs, path)
	return s.core.putRules(ctx, r)
}

// IncludeDir takes a folder chosen here off the list. A folder with a .ignore
// file stays excluded until the file goes.
func (s *SettingsService) IncludeDir(path string) error {
	ctx := context.Background()
	r, err := s.core.rules(ctx)
	if err != nil {
		return storeError(err, errNotBuilt())
	}
	r.Dirs = slices.DeleteFunc(r.Dirs, func(d string) bool { return c.PathKey(d) == c.PathKey(c.CleanDirPath(path)) })
	return s.core.putRules(ctx, r)
}

// SetExcludePatterns replaces the excluded names. A name with a separator
// in it is refused: the names match a folder's or a file's own name.
func (s *SettingsService) SetExcludePatterns(patterns []string) error {
	clean := make([]string, 0, len(patterns))
	for _, p := range patterns {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if strings.ContainsAny(p, `\/`) {
			return errPatternHasPath(p)
		}
		if !slices.ContainsFunc(clean, func(q string) bool { return strings.EqualFold(q, p) }) {
			clean = append(clean, p)
		}
	}
	ctx := context.Background()
	r, err := s.core.rules(ctx)
	if err != nil {
		return storeError(err, errNotBuilt())
	}
	r.Patterns = clean
	return s.core.putRules(ctx, r)
}

// ShowIgnoreFile shows the .ignore file of an excluded folder in the file
// manager, so the owner can see what to remove to include the folder again.
func (s *SettingsService) ShowIgnoreFile(path string) error {
	file := filepath.Join(c.CleanDirPath(path), index.IgnoreFile)
	if err := s.core.Plat.RevealInFileManager(file); err != nil {
		return withDetail(api.APIFileSystem, api.ReasonRevealFailed, "Could not show the file", err)
	}
	return nil
}

// inLibrary refuses a folder that is not strictly inside a library folder.
func (k *Core) inLibrary(ctx context.Context, path string) error {
	marked, err := k.Lib.LibraryDirs(ctx)
	if err != nil {
		return storeError(err, errFolderUnknown())
	}
	for _, m := range marked {
		if c.PathKey(m.Path) == c.PathKey(path) {
			return errIsLibraryRoot(path)
		}
		if c.Within(path, m.Path) {
			return nil
		}
	}
	return errNotInLibrary(path)
}

func errNotInLibrary(path string) error {
	return fail(api.APIInvalid, api.ReasonNotInLibrary, path+" is not inside a library folder", map[string]string{"path": path})
}

func errIsLibraryRoot(path string) error {
	return fail(api.APIInvalid, api.ReasonIsLibraryRoot, path+" is a library folder; remove it instead", map[string]string{"path": path})
}

func errPatternHasPath(pattern string) error {
	return fail(api.APIInvalid, api.ReasonPatternHasPath, "A name cannot hold \\ or /", map[string]string{"pattern": pattern})
}
