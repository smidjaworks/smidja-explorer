package api

// Saved views, favourites and collections (ADR 0046 §1, §2, boards 40 and
// 41). Every change is one step of undo and sends its event and
// undo.changed.

// Events of the sidebar's sections: the UI reads the list again.
const (
	EvViewsChanged       = "views.changed"       // Rev
	EvCollectionsChanged = "collections.changed" // Rev
)

// The collection the app makes (CollectionDTO.Builtin); the UI names it.
const BuiltinFavourites = "favourites"

// CollectionDTO is one collection as the sidebar draws it. Name is empty for
// a built-in one. Files leaves out the files deleted in the app; Missing
// counts those of them that are missing ("64 · 2 missing").
type CollectionDTO struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Builtin string `json:"builtin"`
	Files   int    `json:"files"`
	Missing int    `json:"missing"`
}

// AddResult says how many files an add put in a collection, and how many
// were in it already ("3 were in it already").
type AddResult struct {
	Added   int `json:"added"`
	Already int `json:"already"`
}

// CollectionAPI keeps favourites and the owner's collections. Any file the
// library has a row for can be added; a file is never touched on disk.
type CollectionAPI interface {
	// Collections lists Favourites, then the owner's in their order.
	Collections() ([]CollectionDTO, error)
	// Create makes a collection at the end with the files in it, as one
	// step ("New collection…").
	Create(name string, files []int64) (CollectionDTO, error)
	// Rename names a collection; Favourites is ReasonCollectionBuiltin.
	Rename(id int64, name string) error
	// Move puts a collection at another position; Favourites stays first.
	Move(id int64, to int) error
	// Delete removes a collection, never its files.
	Delete(id int64) error
	// Add puts files at the end; one in it already stays in its place.
	Add(id int64, files []int64) (AddResult, error)
	// Remove takes files out of a collection and says how many went.
	Remove(id int64, files []int64) (int, error)
	// Reorder puts files, in the order given, at position to ("Your order").
	Reorder(id int64, files []int64, to int) error
	// Files lists a collection's files in the owner's order, missing ones
	// in their place, deleted ones left out.
	Files(id int64) ([]int64, error)
	// Of lists the collections a file is in, by position.
	Of(file int64) ([]int64, error)
	// ToggleFavourites (key S) adds the files to favourites, or takes them
	// out when all of them are in, and says whether they are in now.
	ToggleFavourites(files []int64) (bool, error)
}

// SavedQueryDTO is what a saved view keeps: the search line as typed, tags
// by name, the scope (a Scope constant), the kinds, the order, and the view
// mode with the tile size as the UI names them.
type SavedQueryDTO struct {
	Text  string   `json:"text"`
	Scope string   `json:"scope"`
	Kinds []string `json:"kinds"`
	Order []SortBy `json:"order"`
	View  string   `json:"view"`
	Size  string   `json:"size"`
}

// ViewDTO is one saved view. Dir is the folder of a folder or below view, 0
// when its row is gone or for the whole library; Path is where it is, or
// was last known to be. Away is UnreachableFolder when the folder is gone
// ("Not found").
type ViewDTO struct {
	ID    int64         `json:"id"`
	Name  string        `json:"name"`
	Query SavedQueryDTO `json:"query"`
	Dir   int64         `json:"dir"`
	Path  string        `json:"path"`
	Away  string        `json:"away"`
}

// ViewInput is a view as the owner saves it: its folder by the library's
// row, 0 for the whole library.
type ViewInput struct {
	Name  string        `json:"name"`
	Query SavedQueryDTO `json:"query"`
	Dir   int64         `json:"dir"`
}

// ViewAPI keeps the saved views in the owner's order.
type ViewAPI interface {
	Views() ([]ViewDTO, error)
	// Save stores a new view at the end. A name another view has, in any
	// case, is ReasonViewTaken; a folder outside the library is
	// ReasonViewNotLibrary.
	Save(v ViewInput) (ViewDTO, error)
	// Update writes a view again ("Save changes", Rename).
	Update(id int64, v ViewInput) error
	Move(id int64, to int) error
	Delete(id int64) error
}
