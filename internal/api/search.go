package api

// Search (ADR 0045, board 37). The text of Filter is parsed in Go; Query
// says in QueryResult.Search what it searched for, Matches where each row
// on screen matched, SearchIndex how much of the library the index covers.

// Where a search looks: Filter.Scope.
const (
	ScopeFolder  = "folder"  // the open folder
	ScopeBelow   = "below"   // the open folder and every folder below it; the default
	ScopeLibrary = "library" // every library folder
)

// ScopeQuery is where a search for files like some looks, and how many it
// returns: the part SimilarQuery, OutsideQuery and PaletteQuery share. Its
// fields sit beside the query's own in JSON.
type ScopeQuery struct {
	// Scope is where to look, a Scope constant; empty is ScopeLibrary.
	// ScopeFolder and ScopeBelow need Dir, the open folder.
	Scope string `json:"scope"`
	Dir   int64  `json:"dir"`
	// Limit is how many files at most: 0 is 200, 1000 at most.
	Limit int `json:"limit"`
}

// SortMatch is the order key "Best match": offered while words, a
// sentence, a colour or a person found by face are searched
// (SearchState.Words, Sentence.Asked, Colours, People), and only as the
// first key. With a sentence it is the sentence's order; with colours and
// no words, how much of each image the colours cover, the most first; with
// a person alone, the files tagged first, then those found by face by
// their score (board 159).
const SortMatch = "match"

// SortPosition is "Your order", the owner's order of a collection's files
// (ADR 0046 §2): only first, and only with Filter.Collection.
const SortPosition = "position"

// SearchState is what the text of a filter searched for.
type SearchState struct {
	// Active says the filter is a search: the scope strip shows.
	Active bool `json:"active"`
	// Words says words are searched: "Best match" is offered.
	Words bool `json:"words"`
	// Colours says a colour a file must have is searched (ADR 0057):
	// "Best match" is offered, by how much of each image the colours cover
	// when no words are searched, and the tiles show their palettes.
	Colours bool `json:"colours"`
	// Scope is the scope used, a Scope constant; empty when none is.
	Scope string `json:"scope"`
	// What the text names that the library does not have: tags (tag:,
	// artist:, ...), batch labels and kinds, as typed. Any of them makes
	// the search find nothing; the field shows an error.
	UnknownTags    []string `json:"unknownTags"`
	UnknownBatches []string `json:"unknownBatches"`
	UnknownKinds   []string `json:"unknownKinds"`
	// UnknownColours are color: values that are not hex codes, as typed
	// (ADR 0057); they too make the search find nothing.
	UnknownColours []string `json:"unknownColours"`
	// UnknownSizes are size terms whose value cannot be read (board 114),
	// each with a code; they too make the search find nothing.
	UnknownSizes []BadSize `json:"unknownSizes"`
	// Size is what a search by a picture's size left out (board 114).
	Size SizeState `json:"size"`
	// Sentence is search by a sentence, like:"…" (ADR 0059, board 73).
	Sentence SentenceState `json:"sentence"`
	// People are the people the search asks for by person:, cosplayer:
	// or model: (board 159), in the order typed; one without a minus only.
	People []PersonSearch `json:"people"`
	// UnknownPeople are the names of those terms no person tag has, as
	// typed: the field says "No person is named …"; they too make the
	// search find nothing.
	UnknownPeople []string `json:"unknownPeople"`
	// UnknownSites is the site of site: when no file comes from it, and
	// UnknownSequences the names of sequence: no sequence has, as typed;
	// they too make the search find nothing.
	UnknownSites     []string `json:"unknownSites"`
	UnknownSequences []string `json:"unknownSequences"`
	// NoMinus are the terms with a minus whose key takes none, as typed
	// ("-site:pixiv", ADR 0045); they too make the search find nothing.
	NoMinus []string `json:"noMinus"`
}

// How a person searched is found (PersonSearch.Faces, board 159).
const (
	// PersonFacesOn: tagged, or recognised by face.
	PersonFacesOn = "on"
	// PersonFacesOff: by the tag alone, Recognise by face is off for the
	// person.
	PersonFacesOff = "off"
	// PersonNoModels: by the tag alone, the face models are not there.
	PersonNoModels = "models"
)

// PersonSearch is a person the search asks for (board 159): the tag the
// name names (the one recognised by face, when one is), its name, how it
// is found, a PersonFaces constant, and while it is found by face, of the
// files found, how many are tagged and how many by face alone; Unsure is
// how many more files have a Not sure item of the person by face, Looking
// how many photos the face models have still to look at or read.
type PersonSearch struct {
	Tag     int64  `json:"tag"`
	Name    string `json:"name"`
	Faces   string `json:"faces"`
	Tagged  int    `json:"tagged"`
	ByFace  int    `json:"byFace"`
	Unsure  int    `json:"unsure"`
	Looking int    `json:"looking"`
}

// PersonMatch is how a row on screen was found by the first person
// searched (board 159): Tagged when the tag is confirmed on it, Face when
// the face match suggests it, with the face's score, 0 to 1, and its box.
type PersonMatch struct {
	ID     int64   `json:"id"`
	Tagged bool    `json:"tagged"`
	Face   bool    `json:"face"`
	Score  float64 `json:"score"`
	Box    FaceBox `json:"box"`
}

// The codes of a size term that cannot be read (BadSize.Code): a size in
// pixels, a ratio, an orientation. The UI words them (ADR 0030).
const (
	BadSizePixels      = "size"
	BadSizeRatio       = "ratio"
	BadSizeOrientation = "orientation"
)

// BadSize is a size term's value that cannot be read, as typed.
type BadSize struct {
	Code  string `json:"code"`
	Value string `json:"value"`
}

// SizeState is a search by a picture's size (board 114): whether one is
// asked, and how many files it leaves out because their size is not known.
type SizeState struct {
	// Asked says a size term is searched: the tiles say their sizes.
	Asked bool `json:"asked"`
	// Unknown is how many files the scope and the other terms allow whose
	// size is not known: left out, the strip says how many.
	Unknown int `json:"unknown"`
	// Unread is how many of Unknown the worker has not read yet: the
	// banner says they are read in the background.
	Unread int `json:"unread"`
	// Others is, when no file has the sizes, how many files the scope and
	// the other terms allow: the empty state's count. 0 otherwise.
	Others int `json:"others"`
}

// SentenceLimit is how many files a sentence finds at most: the best that
// fit it in the scope.
const SentenceLimit = 200

// SentenceState is what a search by a sentence did, and whether one can be
// done. Reasons are codes; the UI words them.
type SentenceState struct {
	// Ready says a model that reads a sentence in its image space is in
	// use: the field's list offers the line. Given with every query.
	Ready bool `json:"ready"`
	// Asked says the text holds like:"…": Best match is its order.
	Asked bool `json:"asked"`
	// Reason is why nothing was searched: ReasonNoEmbedder while no model
	// reads a sentence; empty otherwise. The field shows an error.
	Reason string `json:"reason"`
	// TooLong says the model reads only the start of the sentence: a hint,
	// not an error.
	TooLong bool `json:"tooLong"`
	// Images is how many images the scope and the other terms allow; Read
	// how many of them the model has read, the only ones that can be found.
	Images int `json:"images"`
	Read   int `json:"read"`
	// Sources are the sources a sentence is searched by, FitImage then
	// FitCaption, those in use; empty when none is (board 86).
	Sources []string `json:"sources"`
	// Described is how many of Images the text model has read the
	// descriptions of: the ones the descriptions' source can find. Read
	// is the image similarity model's count, or Described's without it.
	Described int `json:"described"`
}

// RowMatch is where one row matched the words searched.
type RowMatch struct {
	ID int64 `json:"id"`
	// Field is where the text came from: "name", "note", "tag", "caption",
	// "author", "hashtag", "site_tag", "title", "description", "keyword",
	// "creator", "comment", "prompt", "sidecar_tag", "sidecar_artist". The
	// UI names it.
	Field string `json:"field"`
	// Excerpt is a short piece of the field's text, on one line; CutStart
	// and CutEnd say text was left out before or after it.
	Excerpt  string `json:"excerpt"`
	CutStart bool   `json:"cutStart"`
	CutEnd   bool   `json:"cutEnd"`
	// Marks are the words found in Excerpt, by UTF-16 offsets as a
	// JavaScript string counts them, in order.
	Marks []TextSpan `json:"marks"`
}

// TextSpan is a piece of a text: Start included, End not.
type TextSpan struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

// EvSearchIndex says how much of the library the index covers, while the
// indexer works and when it is done. It carries the whole state.
const EvSearchIndex = "search.index" // SearchIndex

// SearchIndex is how many library files there are, on disk, and how many
// of them the search index covers: "the index covers N of M files".
type SearchIndex struct {
	Rev
	Files   int `json:"files"`
	Indexed int `json:"indexed"`
}
