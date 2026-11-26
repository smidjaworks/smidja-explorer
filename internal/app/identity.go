package app

import (
	"context"
	"log"

	"reflib/internal/index"

	c "reflib/internal/contracts"
)

// matchNew gives a new file, once its probe is stored, the row it had
// before it was moved or renamed outside the app (ADR 0043). When it takes
// one, its folder is named as changed: the file shows with its tags, and
// the missing-files list reads itself again. A tie left to the owner
// changes nothing on screen yet; the screen to choose comes with its board.
func (k *Core) matchNew(ctx context.Context, id c.FileID) {
	got, err := index.Identity{Store: k.Lib}.Match(ctx, id)
	if err != nil {
		log.Printf("identity of file %d: %v", id, err)
		return
	}
	if got.Kept != 0 {
		k.movedHere(ctx, got.Kept)
	}
	if got.Kept != 0 && k.Scans != nil {
		k.Scans.changed([]c.DirID{got.Dir}, false)
	}
}
