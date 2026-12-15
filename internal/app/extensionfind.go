package app

import (
	"context"

	c "reflib/internal/contracts"
)

// extensionFindFiles are the files an extension's background line of
// source.find asks about (step 3.4; docs/design/extensions/hooks.md §5):
// the images of its scope's library folders whose sources were read and
// settled no site, newest first, less those the never-send rules hold
// back (hidden, under a never-send folder, with a never-send tag), so the
// line spends no call's turn on them. Give checks each file again, as
// for any call.
func (k *Core) extensionFindFiles(ctx context.Context, scope []c.DirID) ([]c.FileID, error) {
	s, err := k.extensionScope(ctx)
	if err != nil {
		return nil, err
	}
	dirs, some := extensionDirs(s, scope)
	if !some {
		return nil, nil // none of its folders is a library folder now
	}
	return k.Lib.QueryIDs(ctx, s.limited(c.Query{
		Dirs: dirs, Recursive: true, Kinds: []c.MediaKind{c.KindImage}, Site: c.SiteUnknown,
	}))
}
