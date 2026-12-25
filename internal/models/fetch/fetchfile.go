package fetch

import (
	"context"
	"errors"
	"net/http"
)

// The downloader lent to the app's own update (ADR 0058, board 120): the
// same part file, resumed with an HTTP range, checked by size and SHA-256
// and named only when whole, as a model's file.

// File is one download: its name, for the errors and the sent list, its
// address, and the size and SHA-256 it must have. A model's file is a
// models.File, made one of these by the manager.
type File struct {
	Name   string
	URL    string
	Size   int64
	SHA256 string
}

// FetchFile makes path the file f, resuming the part a download left, and
// tells progress the bytes so far. A cancelled ctx keeps the part for the
// next call; a SHA-256 wrong twice abandons it (WrongHash).
func FetchFile(ctx context.Context, client *http.Client, f File, path string, progress func(done int64)) (Ended, error) {
	var end Ended
	d := &Fetcher{Client: client, Progress: progress}
	d.Sent = func(_, from, _ string, got Outcome) { end = Ended{Outcome: got, Asked: true, Answered: from} }
	err := d.Fetch(ctx, f, path)
	switch {
	case err == nil:
	case FileError(err): // before the first request, or after the last
		end.Outcome = OutcomeDisk
	case !end.Asked:
		end.Outcome = OutcomeUnreachable
	}
	return end, err
}

// Ended is how a download ended, beside its error.
type Ended struct {
	// Outcome is what the last request got, or OutcomeDisk when the file
	// could not be written.
	Outcome Outcome
	// Asked says a request was made, for the sent list: a part that was
	// whole already asks for nothing.
	Asked bool
	// Answered is the address the last answer came from after redirects,
	// "" when none came.
	Answered string
}

// WrongHash says a download's bytes were not the SHA-256 it was given,
// or a file with other bytes was in its place: the SHA-256 wanted and the
// one got.
func WrongHash(err error) (want, got string, ok bool) {
	var bad *HashError
	if !errors.As(err, &bad) {
		return "", "", false
	}
	return bad.Want, bad.Got, true
}

// PartName is the name of the part a download of path writes to.
func PartName(path string) string { return path + PartSuffix }
