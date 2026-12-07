package base

import (
	"context"

	"reflib/internal/app/apierr"
	"reflib/internal/app/setting"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// What more than three features read or write: a setting the owner
// changed, the active embedder, the tags by ID, and the merge told that
// files are due.

// Put stores one setting the owner changed; a failed write is the error
// the UI gets.
func (k *Base) Put(ctx context.Context, key string, v any) error {
	return apierr.Store(setting.Write(ctx, k.Lib, key, v), apierr.NotBuilt())
}

// Embedder is the active model of the image embedder's role; "" for none.
func (k *Base) Embedder(ctx context.Context) (string, error) {
	roles, err := k.Lib.Roles(ctx)
	if err != nil {
		return "", err
	}
	for _, r := range roles {
		if r.Role == c.RoleEmbedderImage {
			return r.Active, nil
		}
	}
	return "", nil
}

// Vocabulary is every tag by ID, as the store has them.
func (k *Base) Vocabulary(ctx context.Context) (map[c.TagID]c.Tag, error) {
	tags, err := k.Lib.Tags(ctx, "")
	return conv.Keyed(tags, func(t c.Tag) c.TagID { return t.ID }), err
}

// MergeDue wakes the merge, if there is one: a write of evidence or an
// answer marked files due. The assembly has the merge follow it
// (OnMergeDue).
func (k *Base) MergeDue() { k.mergeDue.Call(struct{}{}) }

// OnMergeDue has f told each time files are due for the merge.
func (k *Base) OnMergeDue(f func()) { k.mergeDue.Add(func(struct{}) { f() }) }

// LibraryPaths is the library folders' paths: what the data and the
// models folder may never meet (board 160).
func (k *Base) LibraryPaths(ctx context.Context) ([]string, error) {
	dirs, err := k.Lib.LibraryDirs(ctx)
	if err != nil {
		return nil, apierr.Store(err, apierr.FolderUnknown())
	}
	return conv.Map(dirs, func(d c.Dir) string { return d.Path }), nil
}
