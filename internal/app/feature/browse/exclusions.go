package browse

import (
	"context"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/setting"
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

// Rules reads the stored Rules.
func (k *Browser) Rules(ctx context.Context) (index.Rules, error) {
	dirs, err := setting.Read[[]string](ctx, k.Lib, keyExcludedDirs)
	if err != nil {
		return index.Rules{}, err
	}
	patterns, err := setting.Read[[]string](ctx, k.Lib, keyExcludePatterns)
	return index.Rules{Dirs: append([]string{}, dirs...), Patterns: append([]string{}, patterns...)}, err
}

// StoreRules stores the rules and hands them to the scanner; the library
// folders are walked again by the caller, so the marks follow.
func (k *Browser) StoreRules(ctx context.Context, r index.Rules) error {
	if err := k.Put(ctx, keyExcludedDirs, r.Dirs); err != nil {
		return err
	}
	if err := k.Put(ctx, keyExcludePatterns, r.Patterns); err != nil {
		return err
	}
	k.Scan.SetRules(r)
	return nil
}

// LoadRules hands the stored rules to the scanner.
func (k *Browser) LoadRules(ctx context.Context) error {
	r, err := k.Rules(ctx)
	if err == nil {
		k.Scan.SetRules(r)
	}
	return err
}

// InLibrary refuses a folder that is not strictly inside a library folder.
func (k *Browser) InLibrary(ctx context.Context, path string) error {
	marked, err := k.Lib.LibraryDirs(ctx)
	if err != nil {
		return apierr.Store(err, apierr.FolderUnknown())
	}
	for _, m := range marked {
		if c.PathKey(m.Path) == c.PathKey(path) {
			return errIsLibraryRoot(path)
		}
		if c.Within(path, m.Path) {
			return nil
		}
	}
	return apierr.NotInLibrary(path)
}

func errIsLibraryRoot(path string) error {
	return apierr.New(api.APIInvalid, api.ReasonIsLibraryRoot, path+" is a library folder; remove it instead", map[string]string{api.ValuePath: path})
}
