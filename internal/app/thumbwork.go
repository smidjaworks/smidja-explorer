package app

import c "reflib/internal/contracts"

// StartThumbWork wires the thumbnails and their backlog, in the order the
// app starts them: the thumbnails over store, made by the worker host; the
// core's events when emit is set (the measuring tool has none); the
// backlog, kicked when the worker changes, sending through the core's
// events; and what the scans find handed to it. Nothing runs yet: the
// backlog starts with Start.
func (k *Core) StartThumbWork(store c.ThumbStore, host *WorkerHost, files c.Files, emit Emit) *Backlog {
	k.Thumbs = NewThumbs(store, host, k.Lib, files)
	k.Thumbs.StandIns = NewStandIns(k.ScratchDir(), files)
	if k.Palettes != nil { // made first: UsePalettes hands them on when made after
		k.Thumbs.Coloured = k.Palettes.Made
	}
	if emit != nil {
		k.UseEvents(emit)
	}
	b := NewBacklog(k.Lib, k.Thumbs, host.Available, k.Run)
	host.Changed = b.Kick
	k.UseBacklog(b)
	return b
}
