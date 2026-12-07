# In-page drag and drop in the built app

## Verdict

**Every in-page drag is broken**, not only Settings: reordering in Settings (ReorderList), dragging tiles or rows
onto folders, tabs, pins, collections, tags or media. Only drags from Explorer work, through the app's own relay.
The UI code is not the cause. The cause is the window setup: WebView2 composition hosting plus a drop target that
does not pass drags on to the web view.

Confirmed: the code paths and Microsoft's documented contract (below). Inferred, not seen live: the failure itself,
because no safe experiment exists (see the end of this file).

## Evidence

1. `window.go`: `Windows.WebView2CompositionHosting: true` (ADR 0022, needed for the frameless caption and edges),
   `EnableFileDrop: true`.
2. Microsoft Learn, `ICoreWebView2CompositionController3` (DragEnter/DragOver/DragLeave/Drop): "The hosting
   application must register as an IDropTarget and implement and forward DragEnter calls to this function" (the same
   for the other three), with the point turned into the web view's client coordinates. In visual hosting the web view
   has no drop target of its own.
3. Microsoft Learn, `ICoreWebView2CompositionController5.DragStarting`: "WebView2's default drag behavior is to
   synchronously call DoDragDrop when it detects drag." So an in-page drag (page to page) is an ordinary OLE drag:
   OLE finds the window under the pointer, which is the app's top-level HWND, and calls *its* IDropTarget. The page
   only gets dragenter/dragover/drop if that target forwards to the controller.
4. Wails v3.1.0 forwards nothing: `internal/webview2/pkg/webview2/ICoreWebView2CompositionController3.go` declares
   DragEnter/DragOver/Drop wrappers, but no code in `pkg/application` or `pkg/edge` calls them, and Wails registers
   no drop target on Windows (the c6cd1ee2 message says so too). The composition controller is an unexported field
   of `edge.Chromium` in a Wails `internal` package: the app cannot reach it.
5. The app's target (`internal/platform/windows/filedrop_windows.go`, registered on `win.NativeWindow()`, the
   top-level HWND, by `filedrop.go`): `droppedPaths` asks only for CF_HDROP. The page's own drags carry
   `text/plain` (ReorderList, `useRowDrag`) or the app's own MIME type (`dragging.ts`), no CF_HDROP, so `paths` is
   nil, `effect()` answers DROPEFFECT_NONE, Enter/Over/Drop tell the page nothing, and nothing is forwarded.
   Result: "no drop" cursor over the whole window; the page sees `dragstart` then `dragend`, never `dragover`/`drop`.
6. Before c6cd1ee2 (2026-12-03) there was no drop target at all, which is the same outcome: OLE finds no target.
   So the drop target did not *cause* the bug; it just does not fix it for in-page drags.
7. History: composition hosting came in 1d5760b4 (2026-11-24 15:31); every in-page drag feature came after it
   (6d7b9f71 drag between folders, 19:50 the same day; cee74fa1 drop on tags; 8b610ef5 sidebar order). No commit
   message, doc or test records a live in-page drag working; 1d5760b4's live check covered the caption, buttons and
   edges only; c6cd1ee2's covered Explorer drops. Inferred: in-page drag has never worked in the built app, and
   ReorderList never worked live by dragging. The unit tests (Vitest, jsdom) fire synthetic events and cannot see this.

## The UI itself (checked, no fault found)

- `ReorderList.tsx`: rows `draggable` when `onMove` is given; `dragstart` sets `effectAllowed` and
  `setData("text/plain", label)`; `dragover` calls `preventDefault`; `drop` prevents default and moves.
- Settings uses it: `PartsOrder.tsx` (Settings › Sidebar, Settings › Viewer) and `ChooseTags.tsx` `ShownFirst`
  (Settings › Tags, sidebar rows) pass `onMove`.
- `dragging.ts` sets data (`setData(TYPE, …)`, `effectAllowed = "copyMove"`).
- `user-select: none` in `style.css` does not stop HTML5 drag; no `-webkit-user-drag: none` found.
- Ctrl+Shift+Up/Down on a ReorderList row does not use drag at all, so it should work: a useful contrast.

## Fix, with sizes

A. **Forward non-file drags to WebView2 (recommended, small Go change, needs a Wails patch).** In
   `dtDragEnter/Over/Leave/Drop`, when the drag carries no files, call
   `ICoreWebView2CompositionController3.DragEnter/DragOver/DragLeave/Drop` with the point in client coordinates
   (the web view fills the client area, so ScreenToClient is enough) and return its effect. Files keep the
   existing relay (filedrag.ts), so nothing else changes. Optionally an `IDropTargetHelper` for the drag image.
   The blocker is reaching the controller: Wails keeps it unexported in an internal package. Options: a `replace`
   of `github.com/wailsapp/wails/v3` with a patched copy that exports the controller pointer (about 10 lines) or
   that forwards in Wails itself; and a report upstream. App side about 60-100 lines plus a test of the
   forward/relay split (`filedrop_windows_test.go` already drives the target). Size: half a day, plus the cost of
   carrying a patched Wails until upstream takes it. Later option: forward every drag and drop the relay, letting
   Wails' own JS file-drop path work as on the other systems; bigger, separate decision.
B. **Leave HTML5 drag for in-page drags: a pointer-event drag in the UI.** One shared module (press, threshold,
   `elementFromPoint`, the same data-drop marks and DragHint), then ReorderList and `dragging.ts` users moved to it
   (tiles, list rows, tree, tabs, pins, collections, tags, media). Mouse input already reaches the page through
   Wails' SendMouseInput, so no OLE is involved and no Wails patch is needed. Size: medium, roughly 500-800 lines
   with tests, 1-2 days; touches many screens; drags out to Explorer stay impossible (as now).
C. Turn composition hosting off: native drop works, but ADR 0022's caption, snap layouts and edge resizing break.
   Not recommended.

## What the owner can try in 30 seconds

1. In the app, drag a picture tile onto a folder in the tree. Expected if this analysis is right: the "no drop"
   cursor all the way, nothing happens.
2. Settings › Sidebar: drag a row of a section. Same "no drop" cursor, no drop line.
3. Same row: focus it and press Ctrl+Shift+Down. It moves: the list works, only the drag does not.
4. Drag a file from Explorer onto a folder in the tree: it works (the relay), which shows the difference.
If (1) works, the verdict is wrong and the fault is local to Settings; re-check then.

## Experiment

None run. An in-page drag needs a real mouse press-and-move inside the window (OLE's DoDragDrop runs in the
browser process); producing one means SendInput or moving the cursor, which is not allowed, and no DevTools/CDP
path reproduces the OLE route faithfully. Building and starting the app off screen would show nothing without the drag.
