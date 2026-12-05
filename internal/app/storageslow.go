package app

import (
	"context"
	"maps"
	"slices"

	"reflib/internal/api"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// The slow part of Settings › Storage: each reads every page of a
// database, so it runs in the background (board 70, rule 2).

// slowPart is what the slow part measured; a field left nil was not.
type slowPart struct {
	tables     []api.StorageTable
	thumbs     *c.ThumbBytes
	vectors    map[string]int64
	held       []string // the models whose vectors a role keeps; nil keeps every one
	duplicates *api.StorageDuplicates
}

// slowTables is library.db by table.
func (k *Core) slowTables(ctx context.Context, slow *slowPart) error {
	tables, err := k.Lib.TableSpace(ctx)
	if err != nil {
		return err
	}
	slow.tables = conv.Map(tables, func(t c.TableSpace) api.StorageTable { return api.StorageTable(t) })
	return nil
}

// slowThumbs is thumbs.db by size.
func (k *Core) slowThumbs(ctx context.Context, slow *slowPart) error {
	if k.Thumbs == nil || k.Thumbs.Store == nil {
		return nil
	}
	b, err := k.Thumbs.Store.Bytes(ctx)
	if err != nil {
		return err
	}
	slow.thumbs = &b
	return nil
}

// slowVectors is vectors.db and textvectors.db by model, and which models a role keeps.
func (k *Core) slowVectors(ctx context.Context, slow *slowPart) error {
	if k.Vectors == nil {
		return nil
	}
	if k.Cleanup != nil && len(k.Cleanup.vectors) > 0 && k.Cleanup.vectors[0].keep != nil {
		held, err := k.Cleanup.vectors[0].keep(ctx)
		if err != nil {
			return err
		}
		slow.held = append([]string{}, held...)
	}
	by, err := k.Vectors.ModelBytes(ctx)
	if err != nil {
		return err
	}
	if k.Texts != nil { // the text model's, in textvectors.db, by model too
		texts, err := k.Texts.ModelBytes(ctx)
		if err != nil {
			return err
		}
		if by == nil {
			by = map[string]int64{}
		}
		maps.Copy(by, texts)
	}
	slow.vectors = by
	return nil
}

// slowDuplicates is the bytes exact duplicates take beyond one copy each,
// the groups the owner answered left out, as Duplicates shows them.
func (k *Core) slowDuplicates(ctx context.Context, slow *slowPart) error {
	hashes, err := k.Lib.DuplicateHashes(ctx)
	if err != nil {
		return err
	}
	size := make(map[c.FileID]int64, len(hashes))
	for _, h := range hashes {
		size[h.ID] = h.Size
	}
	groups, err := k.duplicateGroups(ctx)
	if err != nil {
		return err
	}
	d := api.StorageDuplicates{Ready: true}
	for _, g := range groups {
		if g.Exact && len(g.Files) > 1 {
			d.Groups++
			d.Bytes += size[g.Files[0]] * int64(len(g.Files)-1)
		}
	}
	slow.duplicates = &d
	return nil
}

// into puts the slow part into a measurement: the tables and duplicates,
// and in place of thumbs.db and vectors.db their parts, what is left of
// each file its own item.
func (p *slowPart) into(s api.Storage) api.Storage {
	if p.tables != nil {
		s.Tables = p.tables
	}
	if p.duplicates != nil {
		s.Duplicates = *p.duplicates
	}
	data := make([]api.StorageItem, 0, len(s.Data)+8)
	for _, it := range s.Data {
		switch {
		case it.Kind == api.StorageThumbs && p.thumbs != nil:
			data = append(data, p.thumbParts(it)...)
		case it.Kind == api.StorageVectorsFile && p.vectors != nil:
			data = append(data, p.vectorParts(it)...)
		default:
			data = append(data, it)
		}
	}
	s.Data = sortedItems(itemsByKey(data))
	return s
}

// itemsByKey is the items by kind and name, for sortedItems.
func itemsByKey(items []api.StorageItem) map[string]*api.StorageItem {
	out := make(map[string]*api.StorageItem, len(items))
	for i := range items {
		out[items[i].Kind+"/"+items[i].Name] = &items[i]
	}
	return out
}

// thumbParts is thumbs.db as its sizes, its previews, its animations and
// the rest.
func (p *slowPart) thumbParts(file api.StorageItem) []api.StorageItem {
	b := *p.thumbs
	where := thumbsFile
	return []api.StorageItem{
		{Kind: api.StorageThumbsNormal, Where: where, Bytes: b.Normal},
		{Kind: api.StorageThumbsLarge, Where: where, Bytes: b.Large},
		{Kind: api.StoragePreviews, Where: where, Bytes: b.Previews},
		{Kind: api.StorageAnimations, Where: where, Bytes: b.Animations},
		{Kind: api.StorageThumbsRest, Where: file.Where, Bytes: max(0, file.Bytes-b.Normal-b.Large-b.Previews-b.Animations), Files: file.Files},
	}
}

// vectorParts is vectors.db as each model's vectors and the rest.
func (p *slowPart) vectorParts(file api.StorageItem) []api.StorageItem {
	out := []api.StorageItem{}
	var sum int64
	for model, bytes := range p.vectors {
		held := p.held == nil || slices.Contains(p.held, model)
		out = append(out, api.StorageItem{Kind: api.StorageVectors, Name: model, Where: vectorsFile, Bytes: bytes, Held: held})
		sum += bytes
	}
	return append(out, api.StorageItem{Kind: api.StorageVectorsRest, Where: file.Where, Bytes: max(0, file.Bytes-sum), Files: file.Files})
}
