package counts

import (
	"context"
	"encoding/json"

	c "reflib/internal/contracts"
)

// "Tags in this view" and the tag manager's suggested uses, held by the
// count service (ADR 0051 §5, step 4). A view is held only when its query
// reads nothing outside the areas: the whole library, a folder with or
// without its subfolders, a site, a batch. Any other view is counted at
// each read, as it is narrow and cheap.

// viewKey is the key a view's tags are held by: its query, written out,
// and the areas it is read from.
type viewKey struct {
	query string
	areas c.Area
}

// heldView is the key of a view held, or false for a view counted at each
// read: one narrowed by more than its place (Query.NarrowedBy), such as a
// search or a filter, a collection, and one with folders left out.
func heldView(q c.Query) (viewKey, bool) {
	if q.NarrowedBy()&^c.ByPlace != 0 || q.Collection != 0 || len(q.NotUnder) > 0 {
		return viewKey{}, false
	}
	q.Order = nil
	b, err := json.Marshal(q)
	if err != nil {
		return viewKey{}, false
	}
	return viewKey{query: string(b), areas: c.InViewAreas(q)}, true
}

// countView counts the tags of a held view.
func countView(lib c.TagStore) func(context.Context, viewKey) (map[c.TagID]c.TagUse, error) {
	return func(ctx context.Context, key viewKey) (map[c.TagID]c.TagUse, error) {
		var q c.Query
		if err := json.Unmarshal([]byte(key.query), &q); err != nil {
			return nil, err
		}
		return lib.CountTagUsesIn(ctx, q)
	}
}

// InView is the tags of the files a query matches with their uses: held for
// the views held, at once; any other counted now. The map is shared: it is
// not to be changed.
func (k *Counts) InView(ctx context.Context, q c.Query) (map[c.TagID]c.TagUse, error) {
	key, ok := heldView(q)
	if !ok {
		return k.lib.CountTagUsesIn(ctx, q)
	}
	v, _, err := k.inView.get(ctx, key)
	return v, err
}

// Suggested is how many library files have each tag only suggested, held,
// at once. The map is shared: it is not to be changed.
func (k *Counts) Suggested(ctx context.Context) (map[c.TagID]int, error) {
	v, _, err := k.suggested.get(ctx, k.Nsfw())
	return v, err
}
