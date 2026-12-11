package contracts

import "context"

// Seen is a change to a file of a library folder that the app did not
// make and saw (ADR 0050 §12): the listing of a folder found it, or the
// file's content told it was one that went; or a file gone from a folder
// outside every library, whose row the listing forgot (SeenForgotten).
// The file log records each as an entry of the kind outside, by ByOutside.
type Seen struct {
	Op   string // SeenAppeared, SeenChanged, SeenGone, SeenBack, SeenMoved or SeenForgotten
	Path string // the file, full; for SeenMoved where it is now
	From string // SeenMoved: where it was
	Size int64  // the size the listing found; 0 for SeenGone and SeenForgotten
	Was  int64  // SeenChanged: the size before
	// Kept counts what the row a file moved outside the app took kept:
	// "tags", "notes", "sources". Empty for the other ops.
	Kept map[string]int
}

// The ops of a change seen outside the app.
const (
	SeenAppeared = "outside.appeared" // a file the library did not list there
	SeenChanged  = "outside.changed"  // its size or modified time is not what was listed
	SeenGone     = "outside.gone"     // listed before and no longer there: marked missing
	SeenBack     = "outside.back"     // a missing file found at its path again
	SeenMoved    = "outside.moved"    // a new file known by its content as one that went (ADR 0043)
	// SeenForgotten is a file gone from a folder outside every library:
	// its row and what was stored for it were dropped, not kept as missing
	// (ADR 0024).
	SeenForgotten = "outside.forgotten"
)

// ByOutside is the caller of a change seen outside the app: never a part
// of the app, which cannot tell which program did it.
const ByOutside = "outside"

// How a change outside the app was seen.
const (
	SeenByWatch   = "watch"   // a library folder's watch, while the app ran
	SeenAtStart   = "start"   // the first walk of a library folder in this run
	SeenByAgain   = "again"   // a later walk: Look again, a rescan
	SeenByListing = "listed"  // a folder listed when it was opened
	SeenByContent = "content" // its MD5 matched a missing file's
)

type seenKey struct{}

// SeeingBy is ctx saying how the listings under it see a change: one of
// the SeenBy constants.
func SeeingBy(ctx context.Context, how string) context.Context {
	return context.WithValue(ctx, seenKey{}, how)
}

// SeenHow is how the listings under ctx see a change: as SeeingBy said,
// else by the actor's caller: a watch's, or a listing's.
func SeenHow(ctx context.Context) string {
	if how, ok := ctx.Value(seenKey{}).(string); ok {
		return how
	}
	if a, _ := ActorOf(ctx); a.By == ByWatch {
		return SeenByWatch
	}
	return SeenByListing
}
