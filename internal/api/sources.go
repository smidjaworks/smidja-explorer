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

// BatchDTO is one batch: files saved close together, from one site, into
// one folder.
type BatchDTO struct {
	ID       int64  `json:"id"`
	Site     string `json:"site"`     // the site's ID; empty when none is known
	SiteName string `json:"siteName"` // the site's own name; empty when none is known
	DirID    int64  `json:"dirId"`
	Dir      string `json:"dir"`   // the folder's path; empty when it is no longer known
	Label    string `json:"label"` // the owner's; empty when not labelled
	StartMs  int64  `json:"startMs"`
	EndMs    int64  `json:"endMs"`
	Files    int    `json:"files"`
}

// BatchPage is part of the batches, newest first, with how many there are.
type BatchPage struct {
	Batches []BatchDTO `json:"batches"`
	Total   int        `json:"total"`
}

// FileSource is where a file came from, for the viewer's panel.
type FileSource struct {
	// Read is false until the background reading reached the file; the
	// rest is then empty.
	Read        bool        `json:"read"`
	Site        string      `json:"site"`     // the site's ID; empty when not known
	SiteName    string      `json:"siteName"` // the site's own name
	Confidence  float64     `json:"confidence"`
	Sources     []SourceDTO `json:"sources"`
	HostURL     string      `json:"hostUrl"`     // what Windows recorded at download
	ReferrerURL string      `json:"referrerUrl"` // the page it was saved from, when recorded
	Batch       *BatchDTO   `json:"batch"`       // nil when in none
}

// ReasonBatchUnknown is a batch the library no longer has: a grouping
// replaced it. Beside the reasons in doc.go, with the sources.
const ReasonBatchUnknown = "batch_unknown"

// SourceAPI is the sites and batches of the library.
type SourceAPI interface {
	// Sites lists the sites files came from with their counts, in the
	// order of the site list, then SiteUnknown; a site with no file is
	// left out.
	Sites() ([]SiteCount, error)
	// Batches returns the batches newest first, from offset, at most limit.
	Batches(offset, limit int) (BatchPage, error)
	// SetBatchLabel labels a batch; an empty label takes the label off. A
	// labelled batch is never split or merged by a later grouping.
	SetBatchLabel(id int64, label string) error
	// FileSource is where a file came from and its batch.
	FileSource(id int64) (FileSource, error)
}
