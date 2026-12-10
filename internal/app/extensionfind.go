package app

import (
	"context"

	c "reflib/internal/contracts"
)

// extensionFindFiles are the files an extension's background line of
// source.find asks about (step 3.4; docs/design/extensions/hooks.md §5):
// the images of its scope's library folders whose sources were read and
// settled no site, newest first. Give holds back what the never-send rules
// hold and passes over what is outside the scope, as for any call.
func (k *Core) extensionFindFiles(ctx context.Context, scope []c.DirID) ([]c.FileID, error) {
	s, err := k.scope(ctx, false)
	if err != nil {
		return nil, err
	}
	dirs, some := extensionDirs(s, scope)
	if !some {
		return nil, nil // none of its folders is a library folder now
	}
	return k.Lib.QueryIDs(ctx, c.Query{
		Dirs: dirs, Recursive: true, InLibrary: true, Kinds: []c.MediaKind{c.KindImage}, Site: c.SiteUnknown,
	})
}
