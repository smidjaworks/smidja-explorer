package contracts

// What the library's writes changed (ADR 0051 §1, §2).

// Area is a part of library.db that counts, or a cache in the app, are
// read from (ADR 0051).
type Area uint8

const (
	AreaFiles       Area = 1 << iota // which files count
	AreaTags                         // confirmed and rejected tags; a tag merged or deleted
	AreaSuggestions                  // suggested tags on files
	AreaReview                       // review items
	AreaSites                        // the site read of each file
	AreaBatches                      // batches and their files
	AreaSequences                    // sequences, their steps and the owner's answers (ADR 0061)
	// AreaRules is the classifier's rules, which no count reads: the
	// classifier keeps them in memory and reads them again when it is
	// marked (ADR 0051 §1, 0044). It is not part of AreaAll.
	AreaRules
	AreaAll = AreaFiles | AreaTags | AreaSuggestions | AreaReview | AreaSites | AreaBatches | AreaSequences
)

// areaNames are the areas' names, in the order of their bits.
var areaNames = []string{"files", "tags", "suggestions", "review", "sites", "batches", "sequences", "rules"}

// String names the areas, joined by "|"; "none" for none.
func (a Area) String() string {
	out := ""
	for i, name := range areaNames {
		if a&(1<<i) == 0 {
			continue
		}
		if out != "" {
			out += "|"
		}
		out += name
	}
	if out == "" {
		return "none"
	}
	return out
}

// Change is one committed write: the areas it changed, and its place in
// the order of the library's writes since it was opened.
type Change struct {
	Seq   uint64
	Areas Area
}

// ChangeStore tells which areas each write changed (ADR 0051).
type ChangeStore interface {
	// OnChange sets the function told of each write after it commits; a
	// write that fails or is rolled back tells nothing. It is called on
	// the writer's goroutine, outside the store's transactions and locks;
	// it must not block or call the store.
	OnChange(fn func(Change))
	// LastMarked is the Seq of the last write told that marked any of the
	// areas, 0 when none has since the library opened. A cache that takes
	// it before reading holds every write up to it: a later mark gives
	// another value.
	LastMarked(areas Area) uint64
}

// The areas each held count is read from (ADR 0051 §5): a mark of one of
// them makes the count due.
const (
	ReviewCountAreas = AreaFiles | AreaSuggestions | AreaReview | AreaSites
	SiteCountAreas   = AreaFiles | AreaSites
	TagUseAreas      = AreaFiles | AreaTags
	SuggestedAreas   = AreaFiles | AreaSuggestions
)

// InViewAreas are the areas "Tags in this view" of the query is read from:
// the tags confirmed and suggested and the Not sure items of its files,
// the sites or batches when it lists one, and the sequences when it folds
// them (a step confirmed or taken out shows or hides files).
func InViewAreas(q Query) Area {
	a := AreaFiles | AreaTags | AreaSuggestions | AreaReview
	if q.Site != "" {
		a |= AreaSites
	}
	if q.Batch != 0 {
		a |= AreaBatches
	}
	if q.FoldSequences {
		a |= AreaSequences
	}
	return a
}
