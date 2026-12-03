# 0042: Viewer transforms: turn, flip, zoom, full screen

Status: Accepted. Drawn on board 35 of the design canvas ("Viewer: rotate, zoom, full size"), agreed by the owner with every recommendation of the board, and built in phase 1d. Adds to the viewer of phase 1a (boards 3 and 20) and to [0033](0033-deleting-is-an-option-with-guards.md).

## Context

The viewer of phase 1a showed a file fitted to the stage or at 100%, with a horizontal flip and grey as tools of the moment (Ctrl and the wheel switched between the two sizes). The owner wants quarter turns, a vertical flip, a proper zoom with steps and around the pointer, and a full-screen view. A scan or photo that lies on its side should be turned once and stay turned, without the app changing the owner's file.

## Decision

**Turns, flips, zoom and full screen change only how the viewer draws the file. A turn is remembered per file in `library.db`; the file on disk is never written.**

### Turn and flip

- **R** turns 90° right, **Shift+R** 90° left; **H** flips left to right (kept), **V** top to bottom (new). The bar has a button for each (icons `rotate-left`, `rotate-right`, `flip-horizontal`, `flip-vertical`); what is applied is said in words at the top left of the stage ("Turned 90° right · Flipped left to right") with Reset, and in the panel's View section ("Turned 90° right · Flipped left to right in this app. The file is not changed.", Reset the view). Reset puts the turn back to none and the flips off.
- **A turn is kept per file**: a column `files.turn` (`INTEGER NOT NULL DEFAULT 0`, quarter turns clockwise, 0 to 3), added by the migration pair `20261125000010_file_turn` in `internal/library/sqlitelib/migrations`, with a partial index of the turned files' folders. The file row the UI already loads carries it (`FileRow.turn`), so the viewer opens the file turned and **the grid draws its tile turned**: the stylesheet turns the thumbnail inside the tile's box, with its sides swapped for an odd turn so the turned picture covers the box as the others do, and a small mark ("90°", "180°", "270°") on the tile; the strip of the viewer does the same. The grid's cells are all of one shape, so no row is laid out again. The thumbnail itself is not made again. A file outside the library has a row too, so its turn is kept the same way, and a prune keeps the folder of a turned file as it keeps one with a note.
- **Flips and grey are for the moment**, as now: they stay on from file to file until pressed again, and never reach the grid. They are ways of checking a drawing, not of fixing a file.
- **Never written into the file.** An EXIF orientation tag would change the owner's file (its time, its MD5 and so the identity of phase 2) by looking at it, PNG and WebP have no such tag, and a lossless JPEG turn rewrites the whole file. Reset undoes a view turn at once; nothing undoes a rewritten file.
- **A file's own orientation** (EXIF, written by a camera) is applied first: the thumbnails apply it already (libvips turns on load), and the webview applies it to the original. The panel's metadata shows it ("Orientation: Rotated 90° clockwise (applied)"); the app's turn comes on top. A test image with orientation 6 checks that both agree.
- The store has `SetTurn(file, turn)` in `sqlitelib` and `memlib`, tested by `libtest`; it takes the turn modulo 4 (`contracts.TurnOf`). The UI calls `LibraryAPI.SetTurn` and changes the row at once; a refusal puts it back.

### Zoom

- **The scale is file pixels to screen pixels**: 100% draws one pixel of the file on one pixel of the screen, the display's scaling taken out (the CSS size is the natural size divided by `devicePixelRatio`). Shown as a percentage in a field in the bar that can be typed into (10% to 1600%; "Between 10% and 1600%" otherwise).
- **Fit** shows the whole picture and never enlarges past 100%; **Fill** covers the stage and may cut the edges; **100%** is actual pixels. A segmented control holds the three; with any other zoom none is chosen.
- **Steps**: + and − (and Ctrl+= and Ctrl+−, the tile size in the browser) go through 10, 25, 33, 50, 67, 100, 150, 200, 300, 400, 800 and 1600%. Ctrl and the wheel, or a pinch on a touchpad, zoom smoothly (a factor per notch) **around the pointer**: the file pixel under it stays under it.
- **Double-click** goes from Fit to 100% at the point clicked, and back.
- **Pan**: drag while the picture is larger than the stage (the pointer a hand); the wheel pans, Shift and the wheel sideways. The picture never leaves a gap at an edge it could fill, and is centred when smaller than the stage.
- **On the next file**, Fit, Fill and 100% are kept; a typed or stepped zoom goes back to Fit.
- **The navigator**: while the picture is larger than the stage, a small panel at the bottom right shows the whole picture (its thumbnail, turned and flipped like the stage) with a frame around the part on screen; a press or a drag in it pans there. N hides and shows it; the choice is kept with the folds of the panel (`Panel.Navigator`, saved by `SavePanel`; the setting keeps it as `navigatorOff`).
- **The note** is a fold of the panel too (board 20): open whenever the file shown has a note, so a note is never hidden (folding it there holds while that file is shown, its first line beside the heading); for a file without a note, closed at first and as the owner last left it (`Panel.Note`).
- The picture is drawn with one CSS transform (`frontend/src/transform.ts`): centred, translated by the pan, then scaled with the flips as signs (`scale(±s, ±s)`) after the turn, so the flips are along the screen's sides whatever the turn. The arithmetic of the zoom and the pan is in `frontend/src/zoom.ts`, its state in `viewzoom.ts`, both tested. The original comes from the `/file/` route as before; above 200% the pixels are drawn sharp (`image-rendering: pixelated`) so they can be studied.
- **The zoom field** shows the zoom as a percentage; a click selects it to type over and opens a list under it (Fit, Fill, 100%, then 10, 25, 50, 200, 400, 800 and 1600%); Enter applies a typed number, Escape leaves it as it was.

### Full screen

- **F11, Enter or the button** puts the window itself in full screen and hides all chrome: tabs, bar, strip, panel, the line of changes and the navigator. The viewer takes the Graphite colours there (`data-theme="graphite"` on the viewer; the token sheet defines Graphite for any element that carries it), so the picture is on Graphite's near-black ground. A move of the mouse shows the name at the top left and a small bar at the bottom (previous, position, next, zoom, turn, flip, leave), in the Graphite colours; both go after 2 seconds still, and while the pointer is not over the bar.
- **Esc or F11 leaves** to the viewer as it was; a second Esc goes back to the folder. Left and Right still go to the previous and next file; zoom, pan, turn and flip work the same. Leaving the viewer leaves full screen.
- **With Wails v3.1.0**: `WebviewWindow.Fullscreen()`, `UnFullscreen()`, `ToggleFullscreen()` and `IsFullscreen()` in `pkg/application/webview_window.go`; from the UI, `Window.Fullscreen()` and `Window.UnFullscreen()` of `@wailsio/runtime` 3.1.0, called from `frontend/src/api/window.ts` like every other call to Go. The window is already frameless ([0022](0022-tabs-and-window-chrome.md)); full screen also covers the taskbar.

### Keys

Kept: Left and Right, F (fit), 1 (100%), H (flip), G (grey), T (tag), Delete, Esc. New: Shift+F (fill), 0 (fit, as in other viewers), + and − (zoom; also = and Ctrl+= and Ctrl+−), R and Shift+R (turn), V (flip top to bottom), F11 and Enter (full screen), N (navigator). The viewer's map is in `keymap.ts` beside the browser's and the tabs' (`viewerCommandFor`); none clashes, and a test checks that the tabs' keys, which work over the viewer, stay theirs. The viewer reads Shift with R and F; Shift with another letter is the letter. Enter and Space on a focused button press the button. The key map in [wails.md](../wails.md#key-map) and the key help (board 13) have the new rows.

## Alternatives considered

- Writing the turn into the file's orientation tag, or turning a JPEG losslessly: rejected, see above.
- A turn for the session only: the owner would turn the same scans on their side every time.
- A sidecar file beside the image: puts the app's files among the owner's.
- Remembering flips per file: they are checks of the moment, like grey.
- The wheel alone zooming: Explorer and the browser zoom with Ctrl and the wheel; the wheel alone pans.

## Consequences

- One migration and one store method with its tests; the file row DTO gains `turn`, the panel's setting `navigatorOff` (`Panel.Navigator`).
- The grid's tile and the viewer's strip draw a turned file turned, by the stylesheet.
- The design system gains the icons of the tools (`rotate-left`, `rotate-right`, `flip-horizontal`, `flip-vertical`, `zoom-in`, `zoom-out`, `full-screen`, `exit-full-screen`), ported with tests.
- Built in phase 1d of the [plan](../plan.md).
