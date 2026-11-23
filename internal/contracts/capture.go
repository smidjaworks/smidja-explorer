package contracts

import "context"

// Capture (ADR 0009)

// OriginReader reads what the OS recorded about a download. One
// implementation per operating system.
type OriginReader interface {
	ReadOrigin(path string) (o Origin, ok bool, err error)
}

// FilenameHint is what a filename pattern recovered.
type FilenameHint struct {
	Site    string
	PostURL string // rebuilt from an ID in the name, when possible
	MD5     string // when the name is a hash
}

// FilenameParser recognises site-specific filename patterns.
type FilenameParser interface {
	Parse(name string) (h FilenameHint, ok bool)
}

// FetchedFile is one downloaded file with the post it belongs to.
type FetchedFile struct {
	Path   string
	Source Source
}

// Fetcher wraps gallery-dl. It contacts the post's site, so it is a remote
// producer; what it sends is a URL and the owner's cookies for that site.
type Fetcher interface {
	Locality() Locality
	// Download saves every image of a post or artist URL into dir.
	Download(ctx context.Context, url, dir string) ([]FetchedFile, error)
	// Metadata fetches post metadata only, for enriching existing files.
	Metadata(ctx context.Context, postURL string) ([]Source, error)
}

// ReverseLookup finds the post an image came from (SauceNAO, Danbooru). It is
// a remote producer and subject to the privacy policy.
type ReverseLookup interface {
	Locality() Locality
	ByMD5(ctx context.Context, md5 string) (src Source, ok bool, err error)
	ByImage(ctx context.Context, path string) (src Source, ok bool, err error)
}
