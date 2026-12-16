# Board 250, one border for a picked item and the cursor, and board 251, the window while the app starts, with
# boardkit.py:
#   python -X utf8 design/scripts/boards_ring_and_start.py design/canvas/project
import sys

from boardkit import CREDIT, board, c, cap, col, div, grid, numbered, panel, questions, row, small, text, tile, window

OWNER = "2026-12-16: there is a bug when selecting items in the view, two borders, sometimes each is visible; add some loading bar when opening the application"
NAMES = ["dora", "tieleman", "lisa", "caille", "singing", "arabian"]
CELL = "outline: 2px solid var(--accent); outline-offset: -2px; border-radius: 6px"


def tiles(states, cells=()):
    """Six tiles; cells are the places ringed round the whole cell, as built before this board."""
    return grid("".join(div(tile(k, state=states.get(i, "default")), "padding: 4px; min-width: 0; " + (CELL if i in cells else ""))
                        for i, k in enumerate(NAMES)), 6, gap=8)


def card(k, ring=""):
    words = col(text(k + ".jpg", "font-weight: 500") + small("1,600 × 1,200 · JPEG · 412 KB") + small("Added today"), gap=0)
    return div(c("Card", tile(k, name=None) + words, st="display: block"), f"border-radius: 10px; {ring}")


PICKED = "box-shadow: 0 0 0 3px var(--accent)"
CURSOR = "box-shadow: 0 0 0 2px var(--panel), 0 0 0 4px var(--accent)"


def shown(title, inner, words):
    return panel(cap(title) + inner + small(words), gap=12, pad=16)


def ring_body():
    left = col(
        shown("Before: a click draws two borders, one round the picture and one round the picture with its name", tiles({1: "selected"}, {1}),
              "The inner border means picked. The outer one means the keys are here, and it goes when the focus leaves the grid, so now one shows and now both.") +
        shown("1 One picked: one border, round the picture. It stays the same wherever the focus is", tiles({1: "selected"}),
              "The picked item is where the keys are, so nothing more is drawn.") +
        shown("2 Several picked, the cursor on the fourth: the same border with a gap", tiles({1: "selected", 2: "selected", 3: "focus"}),
              "The gap marks the cursor while the grid has the focus. Without the focus all three look alike.") +
        shown("3 The cursor on an item that is not picked", tiles({1: "selected", 4: "focus"}),
              "Moved there with the keys while another stays picked, and in grids where a tick picks: Tag match, a tag's files."), gap=8, st="flex: 1 1 1700px")
    cards = grid(card("dora") + card("lisa", PICKED) + card("caille", PICKED) + card("arabian", CURSOR), 4, gap=20)
    right = col(
        panel(cap("4 Cards: the border is round the card, never round its picture") + div(cards, "padding: 6px") +
              small("Two picked, the cursor on the last card."), gap=12, pad=16) +
        panel(cap("5 Folders: the same two borders, round the folder's tile") +
              grid(div(c("FolderTile", name="Anatomy", count="214 files", selected=True), "min-width: 0") +
                   div(c("FolderTile", name="Costumes", count="1,032 files"), f"min-width: 0; border-radius: 8px; {CURSOR}"), 2, gap=20, st="padding: 6px")) +
        numbered("Rules", [
            "An item has one border at a time, always on the same box: the picture in a grid, the card in Cards, the tile of a folder.",
            "Picked is 3px accent. The cursor is a 2px gap and 2px accent (the ring token), as on a face's cut-out.",
            "The cursor is drawn only while the grid has the focus, and not on the only picked item.",
            "List and Details keep the picked row's fill and bar. The cursor's line inside the row is left out when that row is the only one picked.",
            "The grid itself is never ringed, as before.",
        "A sticky date heading ends space-1 above its first row, so it covers no border.",
            "The same in Browse, Find similar, look-alikes, Tag match, a tag's files and Descriptions."]) +
        questions([
            ("Should the only picked item show that the grid has the focus?", "no. A border that changes when the focus moves is what looked like a bug. The arrow keys still start from it."),
            ("Round the picture, or round the picture with its name?", "the picture: that is the border of every other grid, and it does not grow with the tags under a tile.")]) +
        small(CREDIT), gap=8, st="flex: 1 1 1000px")
    return div(left + right, "display: flex; gap: 16px; align-items: flex-start")


def starting():
    return div(col(c("Wordmark", st="display: flex", size="lg") +
                   div(c("Progress", aria_label="Starting"), "width: 240px; --chip: var(--line)"), gap=24, st="align-items: center"),
               "flex: 1; display: flex; align-items: center; justify-content: center")


DARK = "--bg: #101010; --panel: #1a1a1a; --raised: #232323; --chip: #2d2d2d; --line: #474747; --text: #eeeeee; --mute: #a6a6a6; --accent: #f2f2f2; color: var(--text); "


def frame(title, inner, st=""):
    return col(cap(title) + div(inner, "width: 100%; height: 600px; box-sizing: border-box; border-radius: 8px; box-shadow: 0 0 0 1px var(--line); background: var(--bg); "
                                "display: flex; flex-direction: column; overflow: hidden; " + st), gap=6)


def start_body():
    browser = div(div("", "width: 240px; border-radius: 10px; background: var(--panel)") +
                  div(grid("".join(tile(k) for k in NAMES), 3, gap=12), "flex: 1; min-width: 0; border-radius: 10px; background: var(--panel); padding: 16px; box-sizing: border-box; overflow: hidden"),
                  "flex: 1; min-height: 0; padding: 8px; display: flex; gap: 8px")
    top = grid(frame("1 From the window's first paint: the app's name and a bar that moves", starting()) +
               frame("2 While Windows is dark", starting(), DARK) +
               frame("3 The first folder is read: the window, at once, with no fade", browser), 3, gap=16)
    low = grid(numbered("Rules", [
        "The name and the bar are in the page itself, so they show before any of the app's code has run.",
        "The bar is the Progress of unknown length: no percentage, as none is known. Its track is line here, as chip cannot be seen on the window's ground. With reduced motion it stands still.",
        "They stay until the first folder is there, or a tool's tab, or why there is none. A folder that is slow to read shows its tiles still to come in the window, with Stop.",
        "The colours are Windows' light or dark until the app's own theme is read, as the window has them today.",
        "No words under the bar, so nothing has to wait for the language. A screen reader hears “Starting”.",
        "The window can be moved by its top edge and closed from the taskbar meanwhile.",
        "Opening the window from the tray shows it too, as its page starts again.",
        "The start-up window (board 16) does not show it: it has its own dialog and bar."]) +
        questions([
            ("The bare frame of the window, with empty places, instead?", "no. An empty toolbar and tree look like a library with nothing in it."),
            ("Show it only after a short wait, as a folder's tiles still to come?", "no. The wait at a start is always longer than that, and the window would open blank first."),
            ("A window of its own before the app's?", "not now. The log now says how long each step before the window takes; a wait seen there decides it.")]), 2, gap=8)
    return col(top + low + small(CREDIT), gap=16)


def write(out):
    board(out, "UiOneBorder", "One border for a picked item and the cursor", 1440, OWNER,
          "2026-12-16: the ring of VirtualGrid, GridTile and the cards; agreed by recommendation, built 2026-12-16", ring_body, tone="ok", state="Built")
    board(out, "UiStarting", "The window while the app starts", 980, OWNER,
          "2026-12-16: a bar while the app opens; agreed by recommendation, built 2026-12-16", start_body, tone="ok", state="Built")


if __name__ == "__main__":
    write(sys.argv[1])
