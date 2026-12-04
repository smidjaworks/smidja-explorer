package sqlitedb

import (
	"errors"
	"os"
)

// FailLastRename makes the step that puts a restored copy in the file's
// place fail, as a file held by another program makes it; the function it
// returns undoes that.
func FailLastRename() func() {
	renameInto = func(string, string) error { return errors.New("the file is in use") }
	return func() { renameInto = os.Rename }
}
