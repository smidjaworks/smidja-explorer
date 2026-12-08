package contracts

// Desktop is what the app's window asks of the system's desktop, beside
// the machine (Platform) and the owner's files (Files): the window the
// system's own questions belong to, and the files dragged in from the file
// manager. The interface is the same on every operating system; the shell
// holds the one internal/platform gives. A handle is the system's own
// number for a window, as the window toolkit hands it out.
type Desktop interface {
	// SetOwnerWindow tells the system the handle of the app's window, once
	// it exists; 0 when it is closed. A question of the system's own (the
	// shell's, while it moves files to the recycle bin) is then put in
	// front of it, not behind the app. A system that does not use it
	// ignores it.
	SetOwnerWindow(handle uintptr)
	// TakeFileDrops has the window take the files dragged over it from the
	// system's file manager and tells drag each step, where the system
	// does not hand them to the web view itself; stop gives the window's
	// drop target up. Where the web view takes them itself it does nothing.
	// It is called on the thread that owns the window.
	TakeFileDrops(window uintptr, drag FileDrag) (stop func(), err error)
	// KeepBehind keeps the app out of the owner's way while it runs out of
	// sight for a check (REFLIB_BACKGROUND): the foreground a window of the
	// app's process or of a process it started (the web view's) takes is
	// handed back at once to the window that had it before, where the
	// system allows it (always for the app's own windows). stop ends it. A
	// system without one does nothing.
	KeepBehind() (stop func(), err error)
}

// FileDrag is told of files dragged from the file manager over the app's
// window (Desktop.TakeFileDrops). Each part may be nil.
type FileDrag struct {
	// Enter: files came over the window, with their paths.
	Enter func(paths []string, at DragPoint)
	// Over: the pointer moved, or the keys changed.
	Over func(at DragPoint)
	// Leave: they left the window, not dropped.
	Leave func()
	// Drop: they were let go there.
	Drop func(paths []string, at DragPoint)
	// Taken says whether the place under the pointer takes them, as the page
	// last said; the pointer shows "no drop" where it does not.
	Taken func() bool
	// EnterWeb: a picture dragged from a web browser came over the window
	// (board 136). It has no path: name is the file name the browser gives
	// it and address the address, either of them "". Over and Leave follow
	// as for files.
	EnterWeb func(name, address string, at DragPoint)
	// DropWeb: the picture was let go there, with what the browser carries.
	DropWeb func(p WebPicture, at DragPoint)
}

// WebPicture is what a web browser's drag of a picture carries: the
// picture's bytes when it hands them over as a file without a path, its
// address, and the HTML of what was dragged. Any of them may be empty.
type WebPicture struct {
	Name string
	Data []byte
	URL  string
	// HTML is the system's "HTML Format" as it is: a header (with the
	// address of the page it came from) before the HTML dragged.
	HTML string
}

// DragPoint is where the pointer is in the window, in the window's pixels,
// and whether Shift or Ctrl is held.
type DragPoint struct {
	X, Y        int
	Shift, Ctrl bool
}
