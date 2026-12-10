package extensions

import (
	"reflib/internal/api"
	"reflib/internal/extensions"
)

// A command's replies (step 3.2 writes them): for now the last call's
// toast, open and view are kept.

// answer takes in call i's reply: the last call's is kept.
func (x *Extensions) answer(r *commandRun, i int, _ []extensions.GivenFile, rep extensions.FilesCommandReply) {
	if i == len(r.batches)-1 {
		r.last = rep
	}
}

// recordSent notes in Sent what a call gave.
func (x *Extensions) recordSent(*commandRun, []extensions.GivenFile) {}

// closeWrite ends the run's writes.
func (x *Extensions) closeWrite(*commandRun) {}

// written puts into out what the run wrote.
func (x *Extensions) written(*commandRun, *api.ExtensionRan) {}
