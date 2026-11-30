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
type SourceRead struct {
	File       FileID
	Version    string // the version of the reading and the site list it was made with
	Origin     Origin
	HasOrigin  bool    // Windows recorded an origin; without one a stored origin is removed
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
	// SiteCounts says how many files of each site there are, among the
	// files read that are neither missing nor deleted, by site.
	SiteCounts(ctx context.Context) ([]SiteCount, error)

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
	// with how many there are in all.
	BatchPage(ctx context.Context, offset, limit int) (page []Batch, total int, err error)
	// BatchOf is the batch a file is in; ok is false when it is in none.
	BatchOf(ctx context.Context, file FileID) (b Batch, ok bool, err error)
	// Batch is one batch, counted as BatchPage counts; ok is false when a
	// grouping replaced it or none of its files is in a library folder.
	Batch(ctx context.Context, id BatchID) (b Batch, ok bool, err error)
}
