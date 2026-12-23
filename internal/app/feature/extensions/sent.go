package extensions

import (
	"context"
	"strings"

	"reflib/internal/conv"
	"reflib/internal/extensions"
	"reflib/internal/extensions/call"

	c "reflib/internal/contracts"
)

// The Sent rows of the extensions: what a call gave of each file, written
// for source.find and for a command's calls alike, when its request went
// out.

// sent says whether a call's request went out, on its last attempt or on
// one before, so Sent records what it gave: not one the app could not
// build or found too large, one whose connection was refused each time, or
// one refused before the call (an *api.APIError).
func sent(err error) bool {
	if err == nil {
		return true
	}
	f := call.AsFailure(err)
	return f != nil && f.Went
}

// recordGiven notes in Sent what a call gave of each file: "given to"
// the extension, with the parts given. It is the one way an extension's
// Sent rows are written, for source.find and for a command's calls.
func (x *Extensions) recordGiven(ctx context.Context, id string, given []extensions.GivenFile) {
	if len(given) == 0 {
		return
	}
	at := x.now()
	rows := make([]c.SentRecord, 0, len(given))
	for _, f := range given {
		rows = append(rows, c.SentRecord{
			File: c.FileID(f.Ref), Producer: c.ProducerExtension, Host: id, What: strings.Join(partsGiven(f), ","), At: at,
		})
	}
	if err := x.store.RecordSents(context.WithoutCancel(ctx), rows); err != nil {
		logger.Error("record what an extension was given", "extension", id, "err", err)
	}
}

// partsGiven are the parts of a given file that were sent, by the names
// Sent shows: "refs" alone for a file held back.
func partsGiven(f extensions.GivenFile) []string {
	if f.Held {
		return []string{"refs"}
	}
	out := []string{"facts"}
	add := func(has bool, name string) {
		if has {
			out = append(out, name)
		}
	}
	add(f.MD5 != "", "md5")
	add(f.Origin != nil || len(f.Sources) > 0 || len(f.Sidecars) > 0, "sources")
	add(len(f.Metadata) > 0, "metadata")
	add(f.Location != nil, "location")
	add(f.Description != nil, "description")
	add(f.Note != "", "note")
	add(f.Thumbnail != nil, "thumbnail")
	add(f.Preview != nil, "preview")
	add(f.FullPath != "", "fullPath")
	return out
}

// recordNamed notes in Sent the files a press's values named by their refs
// alone, less those the dialog or the place was given: their rows are
// there already.
func (x *Extensions) recordNamed(ctx context.Context, d *dialog, files []c.FileID) {
	var named []extensions.GivenFile
	for _, f := range conv.Distinct(files) {
		if !d.gave(f) {
			named = append(named, extensions.GivenFile{Ref: int64(f), Held: true}) // "refs" alone
		}
	}
	x.recordGiven(ctx, d.ext, named)
}
