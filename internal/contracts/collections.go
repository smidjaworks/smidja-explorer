package contracts

import (
	"context"
	"time"
)

// Saved views, favourites and collections (ADR 0046 §1, §2). Every write
// takes the step of undo it belongs to (0: none).

type CollectionID int64

// BuiltinFavourites marks the collection the app makes: it is always there,
// first, and is neither renamed nor deleted. Its name comes from the
// message catalogue.
const BuiltinFavourites = "favourites"

// Collection is a hand-picked set of files in the owner's order.
type Collection struct {
	ID       CollectionID
	Name     string // empty for a built-in one
	Builtin  string // "" or BuiltinFavourites
	Position int    // from 0, in the owner's order; Favourites is 0
	Created  time.Time
	Files    int // files in it, deleted ones left out
	Missing  int // of those, how many are missing
}

// CollectionStore keeps the collections. Positions of collections are
// always 0 to n-1; the files in each keep their order, numbered with gaps
// where files left.
type CollectionStore interface {
	// Collections lists every collection by position, with its counts of
	// the files nsfw takes.
	Collections(ctx context.Context, nsfw NsfwChoice) ([]Collection, error)
	// CreateCollection makes a collection at the end. ErrNameTaken when
	// another has the name in any case; an empty name is ErrNoRow.
	CreateCollection(ctx context.Context, step StepID, name string) (Collection, error)
	// RenameCollection names a collection; ErrBuiltin for a built-in one.
	RenameCollection(ctx context.Context, step StepID, id CollectionID, name string) error
	// MoveCollection puts a collection at another position, held between 1
	// and the end: Favourites stays first.
	MoveCollection(ctx context.Context, step StepID, id CollectionID, to int) error
	// DeleteCollection removes a collection, never its files; ErrBuiltin
	// for a built-in one.
	DeleteCollection(ctx context.Context, step StepID, id CollectionID) error
	// AddToCollection puts files at the end, in the order given; a file in
	// it already stays where it is. It returns how many were added. Any file
	// with a row can be added; an unknown one is left out.
	AddToCollection(ctx context.Context, step StepID, id CollectionID, files []FileID) (int, error)
	// RemoveFromCollection takes files out of a collection, never off disk,
	// and returns how many went.
	RemoveFromCollection(ctx context.Context, step StepID, id CollectionID, files []FileID) (int, error)
	// ReorderCollection puts files, in the order given, at position to of
	// the collection, held between 0 and the end; files not in it are left
	// out.
	ReorderCollection(ctx context.Context, step StepID, id CollectionID, files []FileID, to int) error
	// CollectionFiles lists a collection's files in the owner's order,
	// missing ones in their place, deleted ones left out.
	CollectionFiles(ctx context.Context, id CollectionID) ([]FileID, error)
	// CollectionsOf lists the collections a file is in, by position.
	CollectionsOf(ctx context.Context, file FileID) ([]CollectionID, error)
}

type ViewID int64

// View scopes: the whole library, one folder, or a folder and below.
const (
	ScopeLibrary = "library"
	ScopeFolder  = "folder"
	ScopeBelow   = "below"
)

// SavedQuery is what a saved view keeps, as JSON (ADR 0046 §1). Tags are in
// Text by name, never by ID: a renamed tag is found through its alias.
type SavedQuery struct {
	Text  string   `json:"text"`
	Scope string   `json:"scope"`
	Kinds []string `json:"kinds"`
	Order []SortBy `json:"order"`
	// Mode is the view mode, "grid", "cards", "list" or "details", and Size the tile
	// size, as the UI names them.
	Mode string `json:"view"`
	Size string `json:"size"`
}

// SavedView is a search the owner named. Its folder, for a folder or
// below scope, follows the folder's row as a pin does: Dir is 0 when the
// row is gone, and Path is where it was last known to be.
type SavedView struct {
	ID       ViewID
	Name     string
	Query    SavedQuery
	Dir      DirID
	Path     string
	Position int // from 0, in the owner's order
	Created  time.Time
}

// ViewStore keeps the saved views in the owner's order, positions 0 to n-1.
type ViewStore interface {
	// Views lists every view by position, Path from the folder's row while
	// there is one.
	Views(ctx context.Context) ([]SavedView, error)
	// SaveView stores a new view at the end and returns it. Its folder is
	// linked to the row at Path when there is one. ErrNameTaken when another
	// view has the name in any case.
	SaveView(ctx context.Context, step StepID, v SavedView) (SavedView, error)
	// UpdateView writes a view's name, query and folder, linked again to the
	// row at Path. ErrNoRow for a view it does not know.
	UpdateView(ctx context.Context, step StepID, v SavedView) error
	// MoveView puts a view at another position, held between 0 and the end.
	MoveView(ctx context.Context, step StepID, id ViewID, to int) error
	// DeleteView removes a view.
	DeleteView(ctx context.Context, step StepID, id ViewID) error
}
