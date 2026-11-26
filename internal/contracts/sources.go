package contracts

import "time"

// Sources and batches (ADR 0009)

// Origin is what the operating system recorded about a download. On Windows it
// comes from the Zone.Identifier stream. It is read by a background job after
// the scan, because it means opening a stream per file.
type Origin struct {
	Zone        int    // the security zone: 0 this computer, 1 intranet, 2 trusted, 3 internet, 4 restricted
	HostURL     string // the URL the bytes came from
	ReferrerURL string // the page it was downloaded from, when recorded
}

// Source is the post a file came from. Captured sources are not rebuildable:
// the post may be gone by the time anyone looks again.
type Source struct {
	ID           SourceID
	Site         string // "x.com", "pixiv.net", ...
	PostURL      string
	MediaURL     string
	Author       string // display name
	AuthorHandle string // stable handle or user id
	Caption      string
	Hashtags     []string
	SiteTags     []RawTag // tags the site itself attaches, with its own type hints
	PostedAt     time.Time
	FetchedAt    time.Time
}

// Batch groups files saved close together from the same site. The owner labels
// a batch once instead of tagging each file.
type Batch struct {
	ID        BatchID
	Site      string
	Dir       DirID // the folder its files are in
	Label     string
	StartedAt time.Time
	EndedAt   time.Time
	FileCount int
}
