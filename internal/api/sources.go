package api

// Sources and batches (ADR 0043, design board 36). Files of one batch or
// one site are listed through LibraryAPI.Query with Filter.Batch or
// Filter.Site; SiteUnknown there lists the files with no site found.

// SiteUnknown is the site of the files whose sources were read and named
// no site: "not known" in the sidebar.
const SiteUnknown = "-"

// SiteCount is one site of the sidebar with how many files came from it.
type SiteCount struct {
	Site  string `json:"site"`  // the site's ID in the list, or SiteUnknown
	Name  string `json:"name"`  // the site's own name, shown as it is; empty for SiteUnknown
	Files int    `json:"files"` // files on disk read with this site
}

// Batch is one batch: files saved close together, from one site, into
// one folder.
type Batch struct {
	ID       int64  `json:"id"`
	Site     string `json:"site"`     // the site's ID; empty when none is known
	SiteName string `json:"siteName"` // the site's own name; empty when none is known
	Dir      int64  `json:"dir"`
	DirPath  string `json:"dirPath"` // the folder's path; empty when it is no longer known
	// Place is the folder inside its library folder: the library folder's
	// name and the path below it (Refs\Armor). The whole path when it is in
	// none; empty when the folder is no longer known.
	Place   string `json:"place"`
	Label   string `json:"label"` // the owner's; empty when not labelled
	StartMs int64  `json:"startMs"`
	EndMs   int64  `json:"endMs"`
	Files   int    `json:"files"`
	// Pictures are the first BatchPictures pictures of the batch by
	// creation time, for the row's small pictures (design board 57); only
	// SourceAPI.BatchList fills them.
	Pictures []int64 `json:"pictures"`
}

// BatchPictures is how many small pictures a row of the Batches tab shows.
const BatchPictures = 4

// BatchPage is part of the batches, newest first, with how many there are.
type BatchPage struct {
	Batches []Batch `json:"batches"`
	Total   int     `json:"total"`
}

// BatchListQuery picks and sorts the batches of the Batches tab (design
// board 52). An unknown When or Sort is taken as its default.
type BatchListQuery struct {
	// Find is found in the label, in the folder of a batch with no label,
	// and in the site's name, folded as search folds them; empty finds all.
	Find      string `json:"find"`
	Site      string `json:"site"` // a site's ID, SiteUnknown, or empty for every site
	When      string `json:"when"` // a When constant; empty is WhenAll
	Sort      string `json:"sort"` // a BatchSort constant; empty is BatchSortDate
	Ascending bool   `json:"ascending"`
}

// When a batch started (BatchListQuery.When): in local time, from the
// start of today, of this week (Monday), of this month, of this year.
const (
	WhenAll   = "all"
	WhenToday = "today"
	WhenWeek  = "week"
	WhenMonth = "month"
	WhenYear  = "year"
)

// What the batches are sorted by (BatchListQuery.Sort).
const (
	BatchSortDate  = "date"  // the start
	BatchSortSite  = "site"  // the site, the batches with none last
	BatchSortFiles = "files" // the files on disk
	BatchSortName  = "name"  // the label, else the folder
)

// BatchMonth is a month the batches of a list sorted by date start in.
type BatchMonth struct {
	StartMs int64 `json:"startMs"` // its first moment, local time
	Batches int   `json:"batches"` // the batches of the list in it
}

// BatchSiteCount is a site with how many batches came from it.
type BatchSiteCount struct {
	Site    string `json:"site"` // the site's ID, or SiteUnknown
	Name    string `json:"name"` // the site's own name; empty for SiteUnknown
	Batches int    `json:"batches"`
}

// BatchSummary is what a list of batches counts, read once per query; its
// rows are read in pages with SourceAPI.BatchList.
type BatchSummary struct {
	Total int `json:"total"` // the batches the query picks
	All   int `json:"all"`   // every batch of the library folders
	// Sites are the sites of every batch, in the order of the site list,
	// then SiteUnknown; a site with none is left out.
	Sites []BatchSiteCount `json:"sites"`
	// Months are, sorted by date, the months the batches picked start in,
	// in the list's order, adding up to Total; empty for any other sort.
	Months []BatchMonth `json:"months"`
}

// FileSource is where a file came from, for the viewer's panel.
type FileSource struct {
	// Read is false until the background reading reached the file; the
	// rest is then empty.
	Read        bool     `json:"read"`
	Site        string   `json:"site"`     // the site's ID; empty when not known
	SiteName    string   `json:"siteName"` // the site's own name
	Confidence  float64  `json:"confidence"`
	Sources     []Source `json:"sources"`
	HostURL     string   `json:"hostUrl"`     // what Windows recorded at download
	ReferrerURL string   `json:"referrerUrl"` // the page it was saved from, when recorded
	// Found is what named the site, Found constants in this order: the
	// "Found from" of the panel. Empty when no site is known.
	Found []string `json:"found"`
	// FoundBy are the extensions whose kept answer claims a source of the
	// file (board 196, the Found by chip), by ID; none for a file no
	// extension found a source for.
	FoundBy []FoundBy `json:"foundBy"`
	Batch   *Batch    `json:"batch"` // nil when in none
}

// FoundBy is an extension's claim of a file's source as the merge weighs
// it: its strongest claim, capped (docs/design/extensions.md §11).
type FoundBy struct {
	Extension string `json:"extension"` // the extension's ID
	Version   string `json:"version"`   // the version that answered
	// Older says the version that answered is not the one installed now
	// ("found by an older version"); false for an extension removed with
	// what it found kept.
	Older      bool    `json:"older"`
	Site       string  `json:"site"` // its site's ID; empty when it names none
	PostURL    string  `json:"postUrl"`
	Artist     string  `json:"artist"`
	Confidence float64 `json:"confidence"` // capped, at most 0.9
	AtMs       int64   `json:"atMs"`       // when its answer was kept
}

// What named a file's site (FileSource.Found): the producers of the
// reading whose claim is the site settled on.
const (
	FoundOrigin   = "origin"   // the download record Windows kept
	FoundFilename = "filename" // the file's name
	FoundSidecar  = "sidecar"  // a file beside it with the same name
	// FoundExtension: an extension's claim; FileSource.FoundBy names it.
	FoundExtension = "extension"
)

// EvSourcesChanged says the sites, the batches or a file's source may have
// changed: a pass of the reading stored what it read and grouped it, or a
// batch was labelled. Always a reset; the UI reads its sites, batches and
// the viewer's source again.
const EvSourcesChanged = "sources.changed" // IDsChanged

// ReasonBatchUnknown is a batch the library no longer has: a grouping
// replaced it. Beside the reasons in doc.go, with the sources.
const ReasonBatchUnknown = "batch_unknown"

// Why a choice of file identity could not be made (ADR 0043, board 36).
const (
	ReasonChoiceUnknown = "choice_unknown" // the choice was made already, or the candidate is no longer listed
	ReasonNotMissing    = "not_missing"    // the candidate came back meanwhile
)

// SourceAPI is the sites and batches of the library.
type SourceAPI interface {
	// Sites lists the sites files came from with their counts, in the
	// order of the site list, then SiteUnknown; a site with no file is
	// left out.
	Sites() ([]SiteCount, error)
	// Batches returns the batches newest first, from offset, at most limit:
	// 500 for 0 or less, 500 at most.
	Batches(offset, limit int) (BatchPage, error)
	// BatchSummary counts the batches a query picks: in all, by site, and
	// by month (design board 52).
	BatchSummary(q BatchListQuery) (BatchSummary, error)
	// BatchList returns the batches a query picks, in its order, from
	// offset, at most limit (500 at most).
	BatchList(q BatchListQuery, offset, limit int) ([]Batch, error)
	// Batch is one batch by its ID, for a batch shown that the list does
	// not hold; ReasonBatchUnknown when a grouping replaced it.
	Batch(id int64) (Batch, error)
	// SetBatchLabel labels a batch; an empty label takes the label off. A
	// labelled batch is never split or merged by a later grouping.
	SetBatchLabel(id int64, label string) error
	// FileSource is where a file came from and its batch.
	FileSource(id int64) (FileSource, error)
	// OpenURL opens a web address, such as a file's post, in the browser
	// the system has. Only http and https are opened; anything else is
	// ReasonURLRefused.
	OpenURL(url string) error
}

// Why OpenURL opened nothing. Beside the reasons in doc.go, with the
// sources.
const (
	ReasonURLRefused    = "url_refused"     // not an http or https address
	ReasonURLOpenFailed = "url_open_failed" // values: detail; the system did not open it
)
