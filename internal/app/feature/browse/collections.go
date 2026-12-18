package browse

import (
	"context"
	"errors"
	"slices"
	"strings"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// CollectionService is api.CollectionAPI: favourites and the owner's
// collections (ADR 0046 §2, board 41). Every change is one step of undo and
// sends collections.changed.
type CollectionService struct {
	core *Browser
}

var _ api.CollectionAPI = (*CollectionService)(nil)

func NewCollectionService(core *Browser) *CollectionService { return &CollectionService{core: core} }

func (s *CollectionService) Collections() ([]api.Collection, error) {
	all, err := s.core.Lib.Collections(context.Background(), s.core.Nsfw())
	if err != nil {
		return nil, collectionError(err)
	}
	return listOut(all, collectionOut), nil
}

func (s *CollectionService) Create(name string, files []int64) (api.Collection, error) {
	name = spaced(name)
	if name == "" {
		return api.Collection{}, errCollectionNameless()
	}
	ctx := context.Background()
	made, err := base.AsStep(ctx, s.core.Base, base.StepOf("collection.create", len(files), "name", name), func(step c.StepID) (c.Collection, error) {
		made, err := s.core.Lib.CreateCollection(ctx, step, name)
		if err != nil {
			return made, s.nameError(err, name)
		}
		made.Files, err = s.core.Lib.AddToCollection(ctx, step, made.ID, conv.Typed[c.FileID](files))
		return made, collectionError(err)
	})
	s.core.Colls.Send()
	return collectionOut(made), err
}

func (s *CollectionService) Rename(id int64, name string) error {
	name = spaced(name)
	if name == "" {
		return errCollectionNameless()
	}
	return s.change(id, "collection.rename", 0, func(ctx context.Context, step c.StepID) error {
		return s.nameError(s.core.Lib.RenameCollection(ctx, step, c.CollectionID(id), name), name)
	}, "newName", name)
}

func (s *CollectionService) Move(id int64, to int) error {
	return s.change(id, "collection.move", 0, func(ctx context.Context, step c.StepID) error {
		return collectionError(s.core.Lib.MoveCollection(ctx, step, c.CollectionID(id), to))
	})
}

func (s *CollectionService) Delete(id int64) error {
	return s.change(id, "collection.delete", 0, func(ctx context.Context, step c.StepID) error {
		return collectionError(s.core.Lib.DeleteCollection(ctx, step, c.CollectionID(id)))
	})
}

func (s *CollectionService) Add(id int64, files []int64) (api.AddResult, error) {
	return s.core.AddToCollection(context.Background(), id, files)
}

// AddToCollection is Add, by whoever ctx names: the owner, or an
// assistant (ADR 0028).
func (k *Browser) AddToCollection(ctx context.Context, id int64, files []int64) (api.AddResult, error) {
	var added int
	err := k.changeIn(ctx, id, "collection.add", len(files), func(ctx context.Context, step c.StepID) error {
		n, err := k.Lib.AddToCollection(ctx, step, c.CollectionID(id), conv.Typed[c.FileID](files))
		added = n
		return collectionError(err)
	})
	return api.AddResult{Added: added, Already: len(slices.Compact(slices.Sorted(slices.Values(files)))) - added}, err
}

func (s *CollectionService) Remove(id int64, files []int64) (int, error) {
	var gone int
	err := s.change(id, "collection.remove", len(files), func(ctx context.Context, step c.StepID) error {
		n, err := s.core.Lib.RemoveFromCollection(ctx, step, c.CollectionID(id), conv.Typed[c.FileID](files))
		gone = n
		return collectionError(err)
	})
	return gone, err
}

func (s *CollectionService) Reorder(id int64, files []int64, to int) error {
	return s.change(id, "collection.reorder", len(files), func(ctx context.Context, step c.StepID) error {
		to, err := s.core.placeIn(ctx, c.CollectionID(id), conv.Typed[c.FileID](files), to)
		if err != nil {
			return collectionError(err)
		}
		return collectionError(s.core.Lib.ReorderCollection(ctx, step, c.CollectionID(id), conv.Typed[c.FileID](files), to))
	})
}

// Files are a collection's files in its order; a collection that is not
// there is refused as unknown, never an empty list, so the UI can tell
// one emptied from one deleted.
func (s *CollectionService) Files(id int64) ([]int64, error) {
	ctx := context.Background()
	if _, err := s.core.collection(ctx, c.CollectionID(id)); err != nil {
		return nil, err
	}
	files, err := s.core.shownIn(ctx, c.CollectionID(id))
	return conv.Plain(files), collectionError(err)
}

// placeIn is the position among a collection's files, those moved left
// out, of one among those shown.
func (k *Browser) placeIn(ctx context.Context, id c.CollectionID, moved []c.FileID, to int) (int, error) {
	if !k.HidesNsfw() {
		return to, nil
	}
	files, err := k.Lib.CollectionFiles(ctx, id)
	if err != nil {
		return 0, err
	}
	files = slices.DeleteFunc(files, func(f c.FileID) bool { return slices.Contains(moved, f) })
	hidden, err := k.HiddenFiles(ctx, files)
	return base.ShownPlace(files, func(f c.FileID) bool { return hidden[f] }, to), err
}

// shownIn are the files of a collection that are not hidden now, in its order.
func (k *Browser) shownIn(ctx context.Context, id c.CollectionID) ([]c.FileID, error) {
	files, err := k.Lib.CollectionFiles(ctx, id)
	if err != nil {
		return nil, err
	}
	return k.ShownFiles(ctx, files)
}

func (s *CollectionService) Of(file int64) ([]int64, error) {
	ctx := context.Background()
	if s.core.HidesFile(ctx, c.FileID(file)) {
		return []int64{}, nil
	}
	in, err := s.core.Lib.CollectionsOf(ctx, c.FileID(file))
	return conv.Plain(in), collectionError(err)
}

// ToggleFavourites puts the files in favourites, or takes them out when
// every one is in already.
func (s *CollectionService) ToggleFavourites(files []int64) (bool, error) {
	ctx := context.Background()
	fav, err := s.core.favourites(ctx)
	if err != nil {
		return false, err
	}
	in, err := s.core.Lib.CollectionFiles(ctx, fav.ID)
	if err != nil {
		return false, collectionError(err)
	}
	all := len(files) > 0
	for _, f := range files {
		all = all && slices.Contains(in, c.FileID(f))
	}
	if all {
		_, err = s.Remove(int64(fav.ID), files)
		return false, err
	}
	_, err = s.Add(int64(fav.ID), files)
	return true, err
}

// change runs one change of a collection as a step whose label names it,
// then says the collections changed.
func (s *CollectionService) change(id int64, action string, files int, do func(ctx context.Context, step c.StepID) error, pairs ...string) error {
	return s.core.changeIn(context.Background(), id, action, files, do, pairs...)
}

// changeIn is change, by whoever ctx names.
func (k *Browser) changeIn(ctx context.Context, id int64, action string, files int, do func(ctx context.Context, step c.StepID) error, pairs ...string) error {
	info := base.StepOf(action, files, pairs...)
	if named, err := k.collection(ctx, c.CollectionID(id)); err == nil {
		info.Args["name"], info.Args["builtin"] = named.Name, named.Builtin
	}
	err := k.InStep(ctx, info, func(step c.StepID) error { return do(ctx, step) })
	k.Colls.Send()
	return err
}

// nameError is a store error of naming a collection.
func (s *CollectionService) nameError(err error, name string) error {
	if errors.Is(err, c.ErrNameTaken) {
		return apierr.New(api.APIInvalid, api.ReasonCollectionTaken, "Another collection is called "+name, map[string]string{api.ValueName: name})
	}
	return collectionError(err)
}

// collection is one collection by ID.
func (k *Browser) collection(ctx context.Context, id c.CollectionID) (c.Collection, error) {
	return k.findCollection(ctx, func(col c.Collection) bool { return col.ID == id })
}

// favourites is the built-in collection.
func (k *Browser) favourites(ctx context.Context) (c.Collection, error) {
	return k.findCollection(ctx, func(col c.Collection) bool { return col.Builtin == c.BuiltinFavourites })
}

// findCollection is the first collection that is the one asked for.
func (k *Browser) findCollection(ctx context.Context, is func(c.Collection) bool) (c.Collection, error) {
	all, err := k.Lib.Collections(ctx, k.Nsfw())
	if err != nil {
		return c.Collection{}, collectionError(err)
	}
	for _, col := range all {
		if is(col) {
			return col, nil
		}
	}
	return c.Collection{}, errCollectionUnknown()
}

// spaced is a name the owner typed, its words joined by single spaces, as
// a tag's name is.
func spaced(name string) string { return strings.Join(strings.Fields(name), " ") }

// collectionOut is a collection as the sidebar draws it.
func collectionOut(col c.Collection) api.Collection {
	return api.Collection{ID: int64(col.ID), Name: col.Name, Builtin: col.Builtin, Files: col.Files, Missing: col.Missing}
}

// listOut maps a list for the UI; never nil.
func listOut[T, D any](in []T, out func(T) D) []D {
	if len(in) == 0 {
		return []D{}
	}
	return conv.Map(in, out)
}

// collectionError is a store error of a call about a collection.
func collectionError(err error) error {
	if errors.Is(err, c.ErrBuiltin) {
		return apierr.New(api.APIInvalid, api.ReasonCollectionBuiltin, "Favourites cannot be renamed, moved or deleted", nil)
	}
	return apierr.Store(err, errCollectionUnknown())
}

func errCollectionUnknown() error {
	return apierr.New(api.APINotFound, api.ReasonCollectionUnknown, "This collection is no longer there", nil)
}

func errCollectionNameless() error {
	return apierr.New(api.APIInvalid, api.ReasonCollectionNameless, "A collection needs a name", nil)
}
