# 0022: Tabs in the window's caption row

Status: Accepted; built in phase 1a.

## Context

The design ([design/README.md](../../design/README.md)) has no menu bar and no system title bar: one row of the app's own at the top of the window (board 180), holding the tabs: folders and the tool screens (Queue, Settings, Review, Tags, Duplicates, Look-alikes, Models, History, the file log and the others).

## Decision

### A tab is a view, and views are UI state

| Kind of tab      | Holds                                                                                                                |
|------------------|----------------------------------------------------------------------------------------------------------------------|
| Folder           | Its own back and forward history, current folder, folder or expanded view, sort, filter, scroll position, selection  |
| Search (phase 3) | A query and its results; otherwise like a folder tab                                                                 |
| Tool             | One tool screen (Clusters is titled "Groups"). At most one tab per tool: opening Settings again goes to the open one |

The viewer is not a tab; it opens over its tab and returns to it. Opening a tab closes the viewer.

Tabs live in the UI ([wails.md](../wails.md#state)); Go does not know about them, since every call names its folder or query. The on-screen set that drives thumbnail priority ([0004](0004-thumbnail-cache-and-asset-handler.md)) comes from the active tab only.

**State by swapping.** The browser's state modules (`state.ts` for the folder, its list and history, `sorting.ts`, `filtering.ts`, `viewmode.ts`, `problem.ts`) keep one set of signals, always holding the active tab. A tab that is left keeps its part as a `TabState` (`tabstate.ts`: folder, list of files, order, filter, history, selection, scroll position, error, an open under way); the tab shown gets its own back and reads its folder again from the disk, so a hidden tab needs no stale mark. An answer from Go for a tab that was left is dropped. `tabs.ts` keeps the list of tabs; it knows no tool's screen: each registers with it what its tab does when shown, hidden, stored and closed (`tabs.screen`).

### Keys and limits

No hard limit; tabs shrink to 72 pixels, then scroll. "+" and `Ctrl+T` open a tab in the open folder; `Ctrl+W` and the close button close it, going back to the tab shown before; `Ctrl+Tab` and `Ctrl+Shift+Tab` go round; a middle click on a folder (files or tree) opens it in a new tab. `Ctrl+click` adds to the selection. Closing the last tab opens one at the start location; it does not close the window.

### Pinned tabs and a tab's menu

A right click on a tab, or the menu key or `Shift+F10` on the focused one, opens its menu (board 148): Pin tab or Unpin tab, Close tab, Close other tabs, Close tabs to the left, Close tabs to the right. The items keep their places; one with nothing to do is greyed.

- **Pin is one idea: the tab stays open and in its place.** A pinned tab moves to the left end, after the tabs already pinned, and shows a pin before its name; unpinned, it goes to the first place after the pinned ones. A new tab never opens among the pinned ones.
- **Nothing closes a pinned tab until it is unpinned**: it has no close button, and a middle click, `Ctrl+W` and the three closes of another tab's menu leave it. A tool's own way out (Escape, the Back button of Tags) closes its tab; when that tab is pinned it stays and the tab shown before it comes back.
- **The closes count from the tab the menu is on**, not from the tab shown. When the tab shown is among those closed, the tab the menu is on is shown.
- **Pin does not lock what the tab shows**: going to another folder in a pinned tab changes that tab, as in a browser. A lock that opens every way out of the folder in a new tab is not built; it would put one gate before every way of going somewhere (`state.ts`).

### Kept between runs

Each tab's folder path, name, order and pin, and which tab is shown, as JSON in the setting `tabs`, saved half a second after a change through `SettingsAPI.SaveTabs` (its own call, so it never writes an older copy of other settings). History is not saved. Only the shown tab opens at start; others open when first shown. A folder that is gone opens its nearest existing parent; a record that does not read gives one tab at the start folder.

### One row: the mark, the tabs, the window's items and buttons

The window is created with `Frameless` and `Windows.WebView2CompositionHosting`, and draws its own top (the design system's `TitleBar` with `tabs` and `brand` `mark`, board 180): one row of 42 pixels on the window's ground, with no line under it, the tabs 34 pixels on an 8-pixel margin. In order:

- **The mark**, 16 pixels (a `Wordmark` `xs`'s, at 1x of its grid), 12 pixels from the left edge. No name beside it: its tooltip and its name for a screen reader are smidja explorer.
- **The tabs and "+"**, which shrink to 72 pixels, then scroll.
- **The empty part**, never under 120 pixels (`caption-drag`): the tabs shrink and scroll before they eat it.
- **The window's own items**: the pills of the work going on and the Tools menu (board 130), at the right end of an area at least 360 pixels wide (`caption-end`), so a pill that comes or goes never changes a tab's width. Only items wider than the area, two pills at once, widen it.
- **Minimise, maximise and close**, each 46 by 36 pixels, flush top right, risen into the margin over the tabs.

What belongs to one tab (the toolbar, Settings, Help, the search) stays in the tab. A title bar of its own with the name and the tabs on a row under it was built and dropped on 2026-12-08: it took 28 pixels from the grid for a name the mark's tooltip gives.

Wails reads the CSS property `--wails-non-client-region` and answers Windows' hit test from it:

| Part                                                 | Mark                            | Windows sees                                               |
|------------------------------------------------------|---------------------------------|------------------------------------------------------------|
| The empty part after the tabs and "+"                | `caption`                       | The title bar: drag, double-click to maximise, system menu |
| The empty part of the items' area                    | `caption`                       | The same                                                   |
| Minimise, maximise, close                            | `minimize`, `maximize`, `close` | Its own buttons, so maximise shows the snap layouts        |
| The mark, the tabs, the pills, Tools                 | none                            | The page: the mark keeps its tooltip                       |

The mark is inherited, so it never goes on a box that holds something to click: the items' area has an empty part of its own that carries it.

The maximise button is named Restore while the window is maximised, its face two boxes (the page asks the window on every resize). Edges resize; a maximised window fills the work area and keeps the row at its top. The viewer's full screen covers the row with the rest of the chrome ([0042](0042-viewer-transforms.md)); the look-only viewer opens over its tab and leaves it, so the window can still be moved and closed. Composition hosting must stay on: without it the drag area and edges fail.

A web view hosted by composition takes no drop of its own: the system hands a drag from Explorer to the window, and Wails registers no drop target for it, so Explorer would show "no drop" over the whole window. The window registers its own (`contracts.Desktop`'s `TakeFileDrops`, on Windows `internal/platform/windows/filedrop_windows.go`; the shell's `internal/shell/filedrop.go`): it reads the paths the drag carries and sends each step to the page (`window.filedrag`), which turns it into the drag events it would have had on the element under the pointer (`frontend/src/filedrag.ts`). Every drop target then says what a drop would do as for any drag, the page tells Go whether the place takes the files (`FileDragTaken`, for the pointer's "no drop"), and on the drop Wails names the place and reports it as a drop it saw. The page hands Wails the point in whole CSS pixels: Wails' Go side reads it into ints, and a point between pixels, as on a scaled screen, would fail to decode and lose the drop without a word.

### A drag inside the page never uses the system's drag

For the same reason a drag the browser starts inside the page goes nowhere: Chromium hands it to Windows (OLE), the window's target takes only files, and nothing hands it back to the web view, so the page sees the start and the end and nothing between. Microsoft's contract says so: in composition hosting the web view has no drop target of its own, and the host must forward `DragEnter`, `DragOver`, `DragLeave` and `Drop` to `ICoreWebView2CompositionController3`, which Wails v3.1.0 never calls. So no element starts the browser's own drag (`style.css`: `-webkit-user-drag: none` on drag sources, pictures and links; `touch-action: none` on sources), and the page drags by the pointer itself (`frontend/src/pagedrag.ts`):

- A press on a drag source (`draggable="true"`) that moves 4 pixels starts it. The source is asked what it carries by a `dragstart` with a fresh `DataTransfer`, read by its own handler as for any drag; then `dragenter`, `dragover`, `dragleave` and `drop` go to the element under the pointer and `dragend` to the source, through the same dispatch as Explorer's files (`dragevents.ts`). Their `DataTransfer` keeps `effectAllowed` and `dropEffect` as plain fields: Chromium's `new DataTransfer()` is a clipboard's and keeps both "none" whatever is written, so every drop would be refused and Go would be told no file is taken. No source or drop target knows the difference.
- Every event carries the live Ctrl and Shift; pressing or letting go of one sends `dragover` again, so copy or move follows the keys.
- Escape cancels the drag and is stopped before every other key handler, so it does not also close the viewer or a tab; other keys wait until the drag ends. The release after a drag clicks nothing.
- The drag ends without a drop on `pointercancel`, `lostpointercapture`, the window's `blur`, or a move with no button held.
- A list scrolls while the pointer is within 32 pixels of its edge; the cursor says what a drop would do; the label by the pointer is the design system's DragHint, as the targets set it.

Files dragged in from Explorer keep their relay through Go above; dragging out of the app to Explorer stays impossible.

Rejected: forwarding the window's drags to the web view (`ICoreWebView2CompositionController3`'s `DragEnter`, `DragOver`, `Drop`). Wails keeps the composition controller unexported in an internal package, so it needs a patched Wails carried until upstream takes it. Turning composition hosting off breaks the caption, the snap layouts and the edges.

## Consequences

- The viewer, selection and keyboard map act on the active tab; dragging a file between tabs is cut and paste.
- One window: dragging a tab out is not planned.
