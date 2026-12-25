package contracts

// Narrow is what a query keeps only some files by (Query.NarrowedBy).
type Narrow uint8

const (
	ByPlace  Narrow = 1 << iota // folders, a collection, a site, a batch, folders left out
	ByTags                      // the filters of tags, media and people
	BySearch                    // words, a description, colours, sizes, sequences, files alike
	ByState                     // missing, not read, to review, a kind, an extension
)

// NarrowedBy says what the query keeps only some files by; 0 lists every
// file, or every one of the library. What says how the others are read, and
// what is shown of what they find (Recursive, InLibrary, WholeLibrary,
// ShowHidden, AppFiles, Semantic, TagStates, OwnersOnly, FoldSequences,
// FoldGroups, Nsfw, Order), is not counted. A new field of Query is told apart here: a
// test asks it of each.
func (q Query) NarrowedBy() Narrow {
	var by Narrow
	for _, part := range []struct {
		by Narrow
		is bool
	}{
		{ByPlace, q.inPlace()}, {ByTags, q.filtersTags()}, {BySearch, q.searches()}, {ByState, q.filtersState()},
	} {
		if part.is {
			by |= part.by
		}
	}
	return by
}

func (q Query) inPlace() bool {
	return len(q.Dirs)+len(q.NotUnder) > 0 || q.Collection != 0 || q.Site != "" || q.Batch != 0
}

func (q Query) filtersTags() bool {
	return len(q.AllTags)+len(q.AnyTags)+len(q.NoTags)+len(q.TagSets)+len(q.SuggestedTags)+
		len(q.Media)+len(q.NoMedia)+len(q.MediaKinds)+len(q.NoMediaKinds)+
		len(q.People)+len(q.NoPeople)+len(q.FaceUnsure) > 0
}

func (q Query) searches() bool {
	return q.Text != "" || q.Unsized || q.SimilarTo != 0 ||
		len(q.Words)+len(q.Colours)+len(q.Sizes)+len(q.Sequences)+len(q.Only) > 0
}

func (q Query) filtersState() bool {
	return q.Missing || q.Unprobed || q.NeedsReview || len(q.Kinds)+len(q.Exts) > 0
}
