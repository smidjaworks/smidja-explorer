package models

import (
	"context"
	"errors"
	"net/http"

	c "reflib/internal/contracts"
)

// The downloader lent to the app's own update (ADR 0058, board 120): the
// same part file, resumed with an HTTP range, checked by size and SHA-256
// and named only when whole, as a model's file.

// FetchFile makes path the file f, resuming the part a download left, and
// tells progress the bytes so far. A cancelled ctx keeps the part for the
// next call; a SHA-256 wrong twice abandons it (WrongHash).
func FetchFile(ctx context.Context, client *http.Client, f File, path string, progress func(done int64)) error {
	d := &fetcher{client: client, progress: progress}
	return d.fetch(ctx, f, path)
}

// WrongHash says a download's bytes were not the SHA-256 it was given,
// or a file with other bytes was in its place: the SHA-256 wanted and the
// one got.
func WrongHash(err error) (want, got string, ok bool) {
	var bad *hashError
	if !errors.As(err, &bad) {
		return "", "", false
	}
	return bad.want, bad.got, true
}

// PartName is the name of the part a download of path writes to.
func PartName(path string) string { return path + partSuffix }

// ExternalClient is the client of the internet the downloads use, through
// the system's proxy.
func ExternalClient(plat c.Platform) *http.Client { return externalClient(plat) }
