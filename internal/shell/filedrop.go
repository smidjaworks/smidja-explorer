package shell

import (
	"context"
	"strconv"
	"sync"

	"reflib/internal/api"
	"reflib/internal/app"
	"reflib/internal/app/feature/browse"
	"reflib/internal/contracts"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// Files dragged in from Explorer. The web view is hosted by composition
// (ADR 0022), and a web view hosted so takes no drop itself: the window
// registers its own drop target (contracts.Desktop's TakeFileDrops) and tells the page
// each step (api.EvFileDrag). The page shows what a drop would do as for a
// drag it saw, and on the drop names the place through Wails' drop, which
// comes back as WindowFilesDropped (dropped).

// dragSteps is how many steps of a drag may wait for the page.
const dragSteps = 64

// takeFileDrops registers the window's drop target once its page runs.
func (sh *shell) takeFileDrops(win *appWindow) {
	var once sync.Once
	win.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
		once.Do(func() {
			hwnd := uintptr(win.NativeWindow())
			drag := sh.fileDrag()
			application.InvokeSync(func() {
				if _, err := sh.desk.TakeFileDrops(hwnd, drag); err != nil {
					logger.Warn("the window takes no files from Explorer", "err", err)
				}
			})
		})
	})
}

// fileDrag tells the page each step of a drag, in order, off the window's
// thread, which the system holds while the drag lasts; a move to where the
// pointer already was is not told again.
func (sh *shell) fileDrag() contracts.FileDrag {
	steps := make(chan api.FileDrag, dragSteps)
	go func() {
		for s := range steps {
			if s.Phase == api.DragEnter && sh.core != nil {
				s.Files = sh.core.LibraryFiles(context.Background(), s.Paths)
				s.Extension = sh.core.DraggedExtension(context.Background(), s.Paths).Way
				s.Unsearched = !s.Web && sh.core.DragUnsearched(context.Background(), s.Paths)
			}
			sh.send(api.EvFileDrag, s)
		}
	}()
	var last api.FileDrag
	tell := func(s api.FileDrag) {
		if s.Phase == api.DragOver && sameMove(s, last) {
			return
		}
		last = s
		if s.Phase != api.DragOver {
			steps <- s
			return
		}
		select {
		case steps <- s:
		default: // the page is behind: this move is left out, the next one says where
		}
	}
	return contracts.FileDrag{
		Enter: func(paths []string, at contracts.DragPoint) { sh.filesEntered(tell, paths, at) },
		Over:  func(at contracts.DragPoint) { tell(dragStep(api.DragOver, nil, nil, at)) },
		Leave: func() { tell(dragStep(api.DragLeave, nil, nil, contracts.DragPoint{})) },
		Drop: func(paths []string, at contracts.DragPoint) {
			tell(dragStep(api.DragDrop, paths, nil, at))
		},
		Taken: func() bool { return sh.core != nil && sh.core.DragTaken.Load() },
		EnterWeb: func(name, address string, at contracts.DragPoint) {
			sh.webEntered(tell, app.WebName(name, address), at)
		},
		DropWeb: func(p contracts.WebPicture, at contracts.DragPoint) { sh.webDropped(tell, p, at) },
	}
}

// filesEntered tells the page of files from Explorer over the window. A
// browser's picture let go where nothing takes one is still kept, as the
// page answers no such drop: it is forgotten here.
func (sh *shell) filesEntered(tell func(api.FileDrag), paths []string, at contracts.DragPoint) {
	sh.dragTaken(false)
	sh.webDrop.Store(nil)
	tell(dragStep(api.DragEnter, paths, app.DraggedTypes(paths), at))
}

// webEntered tells the page of a picture from a web browser over the
// window (board 136): one file of the name it would be saved under, an
// image, with no path.
func (sh *shell) webEntered(tell func(api.FileDrag), name string, at contracts.DragPoint) {
	sh.dragTaken(false)
	sh.webDrop.Store(nil)
	s := dragStep(api.DragEnter, []string{webShown(name)}, []string{"image/*"}, at)
	s.Web = true
	tell(s)
}

// webDropped keeps the picture let go, then tells the page, which names
// the folder under the pointer through Wails' drop (dropped).
func (sh *shell) webDropped(tell func(api.FileDrag), p contracts.WebPicture, at contracts.DragPoint) {
	sh.webDrop.Store(&p)
	s := dragStep(api.DragDrop, []string{webShown(app.WebName(p.Name, p.URL))}, nil, at)
	s.Web = true
	tell(s)
}

// isWebDrop says whether the files the page named in a drop are the
// browser's picture kept, by the name the page was given for it
// (webDropped); files from Explorer are named by their full paths.
func isWebDrop(web *app.WebPicture, files []string) bool {
	return web != nil && len(files) == 1 && files[0] == webShown(app.WebName(web.Name, web.URL))
}

// webShown is the name the page is given for a browser's picture: the
// browser's, else a stand-in, never empty, so Wails' drop carries one.
func webShown(name string) string {
	if name == "" {
		return "picture"
	}
	return name
}

// dragTaken keeps whether the place under the pointer takes the files.
func (sh *shell) dragTaken(taken bool) {
	if sh.core != nil {
		sh.core.DragTaken.Store(taken)
	}
}

// sameMove says whether a step is a move to where the last one was, with the same keys.
func sameMove(s, last api.FileDrag) bool {
	return s.Phase == last.Phase && s.X == last.X && s.Y == last.Y && s.Shift == last.Shift && s.Ctrl == last.Ctrl
}

func dragStep(phase string, paths, types []string, at contracts.DragPoint) api.FileDrag {
	return api.FileDrag{Phase: phase, Paths: paths, Types: types, Files: []int64{}, X: at.X, Y: at.Y, Shift: at.Shift, Ctrl: at.Ctrl}
}

// dropped starts the copy, or the move, of files dragged in from Explorer
// onto a folder the page marked with data-drop-dir or data-drop-path, or
// pins them where the page marked the pins with data-drop-pin, or searches
// with them where it marked the search with data-drop-similar (board 72),
// or tags those the library has where it marked a tag with data-drop-tag,
// a medium with data-drop-medium too (board 104), or opens Add's review of
// one extension let go anywhere else, where the page marked the window
// with data-drop-extension (board 189, 3).
func (sh *shell) dropped(e *application.WindowEvent) {
	files := e.Context().DroppedFiles()
	target := e.Context().DropTargetDetails()
	web := sh.webDrop.Swap(nil)
	if target == nil || len(files) == 0 || sh.core == nil {
		return
	}
	if isWebDrop(web, files) {
		sh.saveWeb(*web, target.Attributes)
		return
	}
	if target.Attributes["data-drop-similar"] == "1" {
		sh.searchWith(files)
		return
	}
	if tag, medium, ok := droppedOnTag(target.Attributes); ok {
		sh.tagWith(files, tag, medium)
		return
	}
	if target.Attributes["data-drop-extension"] == "1" {
		sh.addExtension(files)
		return
	}
	at := browse.DropTarget{
		Dir:  target.Attributes["data-drop-dir"],
		Path: target.Attributes["data-drop-path"],
		Move: target.Attributes["data-drop-move"] == "1",
		Pin:  target.Attributes["data-drop-pin"],
	}
	if _, err := sh.core.Dropped(context.Background(), files, at); err != nil {
		logger.Error("drop", "err", err)
	}
}

// addExtension tells the page to open Add's review of the extension let go
// on the window; anything else let go there is left, as on no target.
func (sh *shell) addExtension(files []string) {
	if d := sh.core.DraggedExtension(context.Background(), files); d.Way != "" {
		sh.emit(api.EvExtensionDropped, d)
	}
}

// saveWeb saves a picture from a web browser into the folder it was
// dropped on (board 136): only a folder or a folder's tab takes it, as a
// copy. It may be fetched first, so it runs on its own.
func (sh *shell) saveWeb(picture app.WebPicture, attrs map[string]string) {
	at := browse.DropTarget{Dir: attrs["data-drop-dir"], Path: attrs["data-drop-path"]}
	if at.Dir == "" && at.Path == "" {
		return
	}
	go func() {
		if _, err := sh.core.DroppedWeb(context.Background(), picture, at); err != nil {
			logger.Error("drop of a picture from a browser", "err", err)
		}
	}()
}

// droppedOnTag is the tag a drop target names with data-drop-tag, and
// whether it is a medium (data-drop-medium); not ok for any other place.
func droppedOnTag(attrs map[string]string) (tag int64, medium, ok bool) {
	tag, err := strconv.ParseInt(attrs["data-drop-tag"], 10, 64)
	if err != nil || tag <= 0 {
		return 0, false, false
	}
	return tag, attrs["data-drop-medium"] == "1", true
}

// tagWith tags the files dropped on a tag, or makes it their medium; only
// those the library has, the others left as they are.
func (sh *shell) tagWith(files []string, tag int64, medium bool) {
	if err := sh.core.DroppedOnTag(context.Background(), files, tag, medium); err != nil {
		logger.Error("drop on a tag", "err", err)
	}
}

// searchWith searches with the files dropped on the search field or its
// button; without the models to hold them the page is told why.
func (sh *shell) searchWith(files []string) {
	if sh.core.Outside == nil {
		sh.emit(api.EvOutsideImage, app.RefusedOutside(api.ReasonNoEmbedder))
		return
	}
	sh.core.Outside.Dropped(context.Background(), files)
}
