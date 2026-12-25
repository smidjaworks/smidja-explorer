package contracts

import (
	"context"
	"time"
)

// Reading where files came from (ADR 0043): the recorded origin, the name
// and the sidecar files of each library file, read against the site list
// in the background, and the batches the files were saved in.

// EvidenceSource is a producer's claim about the post a file came from;
// its payload is a SourceClaim.
const EvidenceSource EvidenceKind = "source"

// SiteUnknown, as Query.Site, matches the files whose sources were read and
// named no site: "not known" in the sidebar.
const SiteUnknown = "-"

// SourceProducers are the producers a read of a file's sources writes; a
// read replaces all of their evidence of the file.
var SourceProducers = []string{ProducerOrigin, ProducerFilename, ProducerSidecar}

// SourceClaim is what one producer says about the post a file came from,
// with how sure it is, 0 to 1 (ADR 0012). Fields it does not know are empty.
type SourceClaim struct {
	Site        string  `json:"site,omitempty"` // a site ID of the list
	PostURL     string  `json:"postUrl,omitempty"`
	MediaURL    string  `json:"mediaUrl,omitempty"`
	Artist      string  `json:"artist,omitempty"`
	Tags        string  `json:"tags,omitempty"`        // the tags a name carries, as it spells them (ADR 0045 §5)
	Tag         string  `json:"tag,omitempty"`         // the one tag a name carries whole, as it spells it
	MD5         string  `json:"md5,omitempty"`         // the hash a name carries
	HostURL     string  `json:"hostUrl,omitempty"`     // the recorded origin, as recorded
	ReferrerURL string  `json:"referrerUrl,omitempty"` // the recorded origin, as recorded
	Zone        int     `json:"zone,omitempty"`        // the recorded security zone
	Confidence  float64 `json:"confidence"`
	// Names are the names the claim states or proposes, each with its kind
	// and where it came from (ADR 0049 §5): the artists, the people shown,
	// a site's account, an artist's account proposed as another name. A
	// name's Score is its confidence, 0 when it is the claim's (the
	// producer's trust when the claim has none). The merge reads Names, not
	// Artist, which is the post's author as the source spells it.
	Names []RawTag `json:"names,omitempty"`
}

// SourceRead is what reading one file's sources found. Saving it replaces
// the file's recorded origin, its evidence of SourceProducers and the
// sources an earlier read linked (those never fetched, FetchedAt zero).
// Sources and an origin the file was given, by ImportFiles, LinkSource or
// MergeDuplicate, stay; a post stored without an author takes the read's.
type SourceRead struct {
	File       FileID
	Version    string // the version of the reading and the site list it was made with
	Origin     Origin
	HasOrigin  bool    // Windows recorded an origin; without one the origin of an earlier read is removed
	Site       string  // the site the file came from, a site ID; empty when not known
	Confidence float64 // how sure the site is, 0 to 1
	Sources    []Source
	Evidence   []Evidence
}

// FileSite is what the last read of a file's sources settled on.
type FileSite struct {
	Site       string
	Confidence float64
	Version    string
	ReadAt     time.Time
}

// SiteCount is how many files came from a site; Site is "" for the files
// read with no site found.
type SiteCount struct {
	Site  string
	Files int
}

// BatchItem is one file as the grouping into batches sees it.
type BatchItem struct {
	File     FileID
	Dir      DirID
	Created  time.Time
	Site     string
	Batch    BatchID // the batch it is in, 0 for none
	Labelled bool    // its batch has a label: the grouping leaves it as it is
}

// BatchGroup is a batch as a grouping makes it. ID is the batch it keeps,
// or 0 for a new one.
type BatchGroup struct {
	ID        BatchID
	Site      string
	Dir       DirID
	StartedAt time.Time
	EndedAt   time.Time
	Files     []FileID
}

// BatchOrder is what a list of batches is sorted by (design board 52).
type BatchOrder string

const (
	BatchByDate  BatchOrder = "date"  // the start; the zero BatchOrder is this
	BatchBySite  BatchOrder = "site"  // the site's ID, the batches with none last
	BatchByFiles BatchOrder = "files" // the files on disk in a library folder
	BatchByName  BatchOrder = "name"  // the label, else the folder's path, folded
)

// BatchQuery picks batches of the library folders for a list; each
// condition set narrows it. Ties of the order fall to the start, then the
// ID, the same way round.
type BatchQuery struct {
	// Find, folded as tagkey.Fold folds, is found in the label, in the
	// folder's path of a batch with no label, or names the site: a batch
	// of one of FindSites matches too.
	Find      string
	FindSites []string
	Site      string     // "" any; SiteUnknown: the batches with no site
	From, To  time.Time  // the start is From or later and before To; zero: no bound
	Nsfw      NsfwChoice // which files count: a batch with none of them is left out
	Order     BatchOrder
	Ascending bool
	Offset    int
	Limit     int // all for 0 or less
}

// BatchBrief is a batch as a list counts it: by its site and its month.
type BatchBrief struct {
	Site      string
	StartedAt time.Time
}

// SourceReadStore keeps what the reading of sources found and the batches.
type SourceReadStore interface {
	// SourcesUnread returns those of the files whose sources were not read
	// with this version, in the order given.
	SourcesUnread(ctx context.Context, version string, ids []FileID) ([]FileID, error)
	// SaveSourceRead stores a read in one transaction (see SourceRead).
	// ErrNoRow for an unknown file.
	SaveSourceRead(ctx context.Context, r SourceRead) error
	// ResetSourceReads marks the files as not read, so they are read again.
	ResetSourceReads(ctx context.Context, ids []FileID) error
	// SiteOf is what the last read of a file settled on; ok is false for a
	// file not read yet.
	SiteOf(ctx context.Context, file FileID) (s FileSite, ok bool, err error)
	// SitesOf is SiteOf for several files in one read: a file not read yet,
	// or unknown, is not in the map.
	SitesOf(ctx context.Context, files []FileID) (map[FileID]FileSite, error)
	// SiteCounts says how many files of each site there are, among the
	// files read that are neither missing nor deleted, by site, of those
	// nsfw takes.
	SiteCounts(ctx context.Context, nsfw NsfwChoice) ([]SiteCount, error)

	// BatchItems lists the files read, not deleted, created from from to
	// to, with every other file of the batches they are in, by creation
	// time and then ID.
	BatchItems(ctx context.Context, from, to time.Time) ([]BatchItem, error)
	// SaveBatches replaces the batches of scope by groups, in one
	// transaction: a group with the ID of a batch of scope becomes that
	// batch, one with ID 0 a new one, and a batch of scope no group keeps is
	// deleted. A batch outside scope a group takes files from is recounted,
	// and deleted once it has none. A labelled batch is never changed, nor
	// a file in one moved.
	SaveBatches(ctx context.Context, scope []BatchID, groups []BatchGroup) error
	// BatchPage returns batches newest first, from offset, at most limit,
	// with how many there are in all. The batches count the files nsfw
	// takes, here and below; one with none of them is left out.
	BatchPage(ctx context.Context, offset, limit int, nsfw NsfwChoice) (page []Batch, total int, err error)
	// BatchList returns the batches the query picks, counted as BatchPage
	// counts, in its order, from Offset, at most Limit (all for 0 or less).
	BatchList(ctx context.Context, q BatchQuery) ([]Batch, error)
	// BatchBriefs returns the site and the start of every batch the query
	// picks, in no order; its order, Offset and Limit are not read. It is
	// what a list counts: its months and its sites.
	BatchBriefs(ctx context.Context, q BatchQuery) ([]BatchBrief, error)
	// BatchPictures returns, for each of the batches, the first per of its
	// pictures on disk in a library folder, by creation time and then ID: the
	// small pictures of a row of the Batches tab (design board 57). A batch
	// with none is left out.
	BatchPictures(ctx context.Context, ids []BatchID, per int, nsfw NsfwChoice) (map[BatchID][]FileID, error)
	// BatchOf is the batch a file is in; ok is false when it is in none.
	BatchOf(ctx context.Context, file FileID, nsfw NsfwChoice) (b Batch, ok bool, err error)
	// Batch is one batch, counted as BatchPage counts; ok is false when a
	// grouping replaced it or none of its files is in a library folder.
	Batch(ctx context.Context, id BatchID, nsfw NsfwChoice) (b Batch, ok bool, err error)
}
