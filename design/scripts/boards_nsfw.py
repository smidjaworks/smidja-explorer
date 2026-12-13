# Boards 232 to 234: files and folders marked NSFW, hidden with a switch. The marked pictures are harmless stand-ins.
from boardkit import *

OWNER = ('"we should have a category NSFW and have option to tag files/images as NSFW (we will skip the specific tagger for now), '
         'and in settings an option to toggle it on/off; if off, we won\'t see nsfw stuff when browsing"; hidden everywhere in the window; '
         'files and folders; "yes window should somewhere say nsfw files are hidden, go ahead with it"')
STANDIN = CREDIT + " The pictures and the folder marked NSFW here are stand-ins: armour and studies from the same museum."

GRID = ["dora", "cuirass", "kashmir", "degas", "helmet", "glass", "tieleman", "arabian", "todenkopf", "street", "windmill", "singing",
        "couple", "halfsuit", "spring", "twilight", "lisa", "mound"]
MARKED = {"cuirass", "helmet", "todenkopf", "halfsuit"}  # by a mark of their own
STUDIES = {"singing", "hands", "thistle"}  # by the folder they are in
NSFW = MARKED | STUDIES
NOOP = J("() => {}")
HIDDEN = {"key": "nsfw", "tone": "idle", "label": "NSFW files are hidden", "title": "Files and folders marked NSFW are not listed", "onOpen": NOOP}
WORK = {"key": "q", "tone": "ok", "label": "Up to date", "detail": "last at 10:42"}


def toolbar(path="C:\\Refs", narrow=False, search=None):
    nav = row(iconbtn("arrow-left", "Back") + iconbtn("arrow-right", "Forward", muted=True) + iconbtn("arrow-up", "Up one folder"), gap=2)
    one = row(nav + c("Field", st="display: block; flex: 1 1 200px", rounded=True, aria_label="Folder path", value=path) + ("" if narrow else iconbtn("pin", "Pin this folder"))
              + c("Field", st="display: block; flex: 2 1 320px" if not narrow else "display: block; flex: 1 1 200px", search=True, aria_label="Search", placeholder="Search names, tags and text", value=search))
    if narrow:
        return div(one, f"{PANEL}; padding: 8px")
    two = row(c("MenuButton", st="display: flex", label="With subfolders", items=["This folder"]) + c("MenuButton", st="display: flex", label="Filter: All", icon="layers", items=["All"])
              + c("SegmentedControl", st="display: inline-flex", options="Added ↓,Changed,Name,Size", value="Added ↓", aria_label="Sort by") + div("", "flex: 1")
              + c("SegmentedControl", st="display: inline-flex", options="Grid,Cards,List,Details", value="Grid", aria_label="View")
              + c("MenuButton", st="display: flex", label="View options", items=["Group by date"]) + btn("More", variant="plain"))
    return div(one + two, f"{PANEL}; padding: 8px; display: flex; flex-direction: column; gap: 8px; margin-top: 0")


def folders(counts, current="Refs"):
    return "".join(c("SidebarRow", label=a, count=b, level=l, current=a == current, icon="folder", note="NSFW" if a == "Studies" else None) for a, b, l in counts)


def side(counts):
    return div(c("Heading", level="3", title="To sort out") + c("SidebarRow", label="Review", icon="eye", count="38") + c("SidebarRow", label="Duplicates", icon="images", count="12")
               + c("Heading", level="3", title="Library folders") + folders(counts), f"{PANEL}; flex: 0 0 220px; padding: 8px; display: flex; flex-direction: column; gap: 1px")


def tiles(keys, cols=6, badge=True, selected=(), **p):
    out = "".join(tile(k, badge="NSFW" if badge and k in NSFW else None, state="selected" if k in selected else None, **p) for k in keys)
    return div(out, f"display: grid; grid-template-columns: repeat({cols}, minmax(0, 1fr)); gap: 12px 10px; align-items: start")


FULL = [("Refs", "110", None), ("Armor", "22", 1), ("Flowers", "13", 1), ("Horses", "15", 1), ("Landscapes", "18", 1), ("Photos", "12", 1), ("Portraits", "17", 1), ("Studies", "13", 1)]
LESS = [("Refs", "89", None), ("Armor", "14", 1), *FULL[2:-1]]


def browser(label, hidden, w=1440, h=760):
    keys = [k for k in GRID if not (hidden and k in NSFW)]
    content = div(tiles(keys), f"{PANEL}; flex: 1; min-width: 0; padding: 12px; overflow: hidden")
    body = toolbar() + div(side(LESS if hidden else FULL) + content, "flex: 1; min-height: 0; display: flex; gap: 8px")
    pop = over(says(), "right: 58px; bottom: 34px") if hidden else ""
    return window(label, ["Refs", "Descriptions"], "Refs", body, w=w, h=h, start="6 folders, 89 files" if hidden else "7 folders, 110 files",
                  extra=pop, items=[HIDDEN, WORK] if hidden else [WORK])


def says():
    return c("Popover", text("Files and folders marked NSFW are not listed, searched or counted in this window."), title="NSFW files are hidden", closable=True, width=320,
             footer=el("Button", "Show NSFW files", size="sm", variant="primary"))


def line(inner=""):
    """The one line of every empty view while the switch is off."""
    return row(text(inner + "NSFW files are hidden.") + btn("Show them", size="xs"), gap=8, st="justify-content: center")


def quiet(label, tabs, current, top, title, body, start=None, w=716, h=380, icon=None, **p):
    main = div(c("EmptyState", body, title=title, icon=icon, **p), f"{PANEL}; flex: 1; min-height: 0; padding: 12px; display: flex; flex-direction: column; justify-content: center")
    return window(label, tabs, current, top + main, w=w, h=h, start=start, items=[HIDDEN, WORK])


# ---- 232 ---------------------------------------------------------------------------------------------------------

def filemenu(checked):
    return c("Menu", aria_label="The files", items=[
        {"label": "Open", "hint": "Enter"}, {"label": "Find similar"}, {"label": "Show in Explorer"}, "-",
        {"label": "Tags", "hint": "T"}, {"label": "Compare", "hint": "C"}, {"label": "Add to favourites", "hint": "S"}, {"label": "Add to a collection", "items": ["New collection…"]},
        {"label": "Unmark NSFW" if checked else "Mark as NSFW", "hint": "Shift N"}, "-",
        {"label": "Rename", "hint": "F2"}, {"label": "Move to the recycle bin", "hint": "Delete", "danger": True}])


def foldermenu(name, checked, reason=None):
    mark = {"label": "Unmark NSFW" if checked else "Mark as NSFW, with everything in it", "hint": "Shift N"}
    if reason:
        mark = {**mark, "label": "Unmark NSFW", "hint": None, "disabled": True, "reason": reason}
    return col(cap(name) + c("Menu", aria_label="Folder", items=[{"label": "Open in a new tab"}, {"label": "Pin this folder"}, "-", mark, "-",
               {"label": "Exclude from the library…"}, {"label": "Look for changes now"}]), gap=6, st=f"width: {300 if reason else 270}px; flex: none")


def details(key, chips, facts=(), count=None):
    base = [{"label": "Size", "value": "3.1 MB", "mono": True}, {"label": "Folder", "value": folder(key), "mono": True}]
    inner = (c("GridTile", src=src(key), ratio="4 / 3", badge="NSFW", title=fname(key)) + c("Heading", level="2", title=fname(key))
             + c("PropertyList", items=[*base, *facts]) + c("Heading", level="3", flush=True, title="Tags", count=str(len(chips)))
             + div("".join(c("Chip", t, st="display: inline-flex", on_remove=NOOP, **({"title": "Hidden when NSFW files are not shown"} if t == "NSFW" else {})) for t in chips), "display: flex; flex-wrap: wrap; gap: 4px")
             + c("Field", aria_label="Add a tag", placeholder="Add a tag"))
    return div(inner, "box-sizing: border-box; width: 300px; flex: none; padding: 12px; border-radius: 10px; box-shadow: 0 0 0 1px var(--line); display: flex; flex-direction: column; gap: 10px")


def viewer():
    pic = div(f'<img src="{src("cuirass")}" alt="" style="display: block; height: 340px">', "flex: 1; display: flex; align-items: center; justify-content: center; min-width: 0")
    panelv = div(c("Heading", level="2", title=fname("cuirass")) + mute("530 × 720 · JPEG · 64 KB", "font-size: 12px") + c("Heading", level="3", flush=True, title="Tags", count="3")
                 + div("".join(c("Chip", t, st="display: inline-flex", on_remove=NOOP) for t in ("NSFW", "armor", "steel")), "display: flex; flex-wrap: wrap; gap: 4px"),
                 f"{PANEL}; flex: 0 0 250px; padding: 12px; display: flex; flex-direction: column; gap: 10px")
    return div(div(pic, "flex: 1; display: flex; padding: 12px; min-width: 0") + panelv, "display: flex; gap: 8px; padding: 8px; border-radius: 10px; background: var(--bg); height: 380px; box-sizing: border-box")


def files232():
    return panel(head("1. One file or many", "In the menu of the files picked, with its key. The line says what it does: Mark as NSFW, or Unmark NSFW when every file picked is marked, so the same press takes the mark off.")
              + div(div(tiles(["dora", "cuirass", "kashmir", "degas", "helmet", "glass"], 3, badge=False, selected=("cuirass", "helmet")), "width: 560px; flex: none")
                    + div(cap("Two picked, none marked") + filemenu(False), "width: 250px; flex: none; display: flex; flex-direction: column; gap: 6px")
                    + div(cap("Two picked, both marked") + filemenu(True), "width: 250px; flex: none; display: flex; flex-direction: column; gap: 6px"), "display: flex; gap: 24px; align-items: flex-start")
              + div(c("SelectionBar", btn("Tags", size="sm") + btn("Compare", size="sm") + btn("Find similar", size="sm") + btn("Make a sequence of 2", size="sm") + btn("Unmark NSFW", size="sm", title="Unmark NSFW (Shift N)") + c("MenuButton", st="display: inline-flex", label="More", size="sm", items=["Suggest tags", "Write metadata files…", "Copy path"]), summary="2 of 110 selected", detail="4.2 MB"), "max-width: 900px")
              + small("The selection bar has it as a button, after the sequence buttons, with the same words: Unmark NSFW when every file picked is marked, as here, and grey with the reason when they are so only by their folder. In a narrow bar it goes under More with the rest. Some marked and some not: the press marks them all; a second press takes the mark off all. Files and folders picked together are marked by one press and are two steps in the history, the files and the folders: Undo takes back the folders first. It is also in the keyboard help and can be given another key."))


def folders232():
    tree = div(c("Heading", level="3", title="Library folders") + folders(FULL, "Studies"), "width: 230px; flex: none; padding: 8px; border-radius: 8px; box-shadow: 0 0 0 1px var(--line); display: flex; flex-direction: column; gap: 1px")
    toasts = col(cap("The toasts, switch on") + c("Toast", "Studies and everything in it is marked NSFW: 13 files.", actions=[{"label": "Undo"}]) + c("Toast", "The mark is off Studies.", actions=[{"label": "Undo"}])
                 + cap("The toast, switch off: the folder leaves the window at once") + c("Toast", "Studies is marked NSFW and hidden.", actions=[{"label": "Undo"}, {"label": "Show NSFW files"}]), gap=8, st="align-items: flex-start; flex: 1")
    return panel(head("3. A folder", "The same line and the same key in the folder's menu, in the tree, on its tile and on its pin. It means everything in it: its files, its subfolders, and what comes later.")
                 + div(tree + foldermenu("A folder, not marked", False) + foldermenu("A folder, marked", True) + foldermenu("A folder inside a marked one", True, "Because of the folder Studies"), "display: flex; gap: 20px; align-items: flex-start")
                 + toasts
                 + small("No question is asked first, however many files are in it: the mark is one line on the folder, and Undo takes it back. Any folder can be marked, in the library or not, a library folder too; a drive cannot. A subfolder is not let out of a marked folder: move it out, or mark the other subfolders instead."))


def shown232():
    grid_ = div(c("FolderTile", st="display: block; width: 200px; flex: none", name="Portraits", count="17 files") + c("FolderTile", st="display: block; width: 200px; flex: none", name="Studies", count="NSFW · 13 files", title="Studies: NSFW, with everything in it"), "display: flex; gap: 10px")
    return panel(head("2. While NSFW files are shown", "The word at the bottom left, where GIF and a video's length stand. It is there whenever the file counts as NSFW, by its own mark or by its folder's. No blur: who shows them wants to see them, and a blurred picture asks to be opened.")
              + tiles(["dora", "cuirass", "kashmir", "singing"], 4)
              + div(row(c("GridTile", src=src("halfsuit"), height=96, badge="GIF · NSFW", st="display: block; width: 150px; flex: none") + small("An animated file, a video or a comic keeps its own word first: GIF · NSFW, 0:42 · NSFW. Cards say it on the picture; List and Details have the tag in the Tags column."), gap=12, st="flex: 1")
                    + grid_, "display: flex; gap: 20px; align-items: flex-start")
              + c("Breadcrumbs", items=["C:", "Refs", "Studies"], badge="NSFW")
              + small("A marked folder: the word on its row in the tree, before the count on its tile, and after the path when it is open. A subfolder has the word on its tile and after its path, not on its row: the row above says it."))


def because232():
    fact = [{"label": "NSFW", "value": "Because of the folder Studies"}]
    own = details("helmet", ("NSFW", "armor", "helmet", "steel"))
    inh = details("singing", ("study", "boy"), fact)
    say = col(cap("Shift N on a file that is NSFW only because of its folder")
              + c("Toast", "This file is NSFW because of the folder Studies.", actions=[{"label": "Take the mark off Studies"}])
              + cap("On several files that are NSFW only because of their folder")
              + c("Toast", "3 files stay NSFW because of the folder Studies.", actions=[{"label": "Take the mark off Studies"}])
              + cap("Some marked themselves, one by its folder") + c("Toast", "The mark is off 2 files. 1 file stays NSFW because of the folder Studies.", actions=[{"label": "Undo"}])
              + cap("Files of their own mark, switch on") + c("Toast", "2 files are marked NSFW.", actions=[{"label": "Undo"}])
              + cap("The same, switch off: they leave the view at once") + c("Toast", "2 files are marked NSFW and hidden.", actions=[{"label": "Undo"}, {"label": "Show NSFW files"}])
              + small("Left: the file's own mark is a tag among its tags, first; its cross takes it off, and typing nsfw in the field puts it on. Right: no tag, so no cross that would do nothing. The line says which folder, and is a link to it. Its menu line, Unmark NSFW, is grey, with the same reason; where the screen does not know the folder, it says Because of its folder.")
              + small("A file in a marked folder can have its own mark too: type nsfw in the field. Then it stays NSFW when it leaves the folder."), gap=8, st="flex: 1; align-items: flex-start")
    return panel(head("4. Its own mark, or its folder's", "The viewer's panel says which, because the way to take it off differs.") + div(own + inh + say, "display: flex; gap: 20px; align-items: flex-start"))


def moves232():
    return panel(head("5. Moving in and out", "The mark is asked of the place the file is in now. Nothing is written to the files, so nothing is left over.") + table(["What you do", "What the files count as", "What the toast says, after its usual words"], [
        ["Move or copy files into a marked folder", "NSFW from then on, with or without a mark of their own", "They count as NSFW there."],
        ["Move or copy them out", "No longer, but for those with a mark of their own", "They are no longer NSFW. Or: 2 of them stay NSFW by their own mark."],
        ["Move a marked folder, or rename it in the app", "The mark goes with the folder", "Nothing more"],
        ["Move an unmarked folder into a marked one, or out", "As files: NSFW inside, no longer outside", "The same two lines"],
        ["Files that arrive by themselves: a download, an import, another program", "NSFW, as soon as they are listed", "None"],
        ["A marked folder renamed or moved outside the app", "The mark goes with it: a folder listed for the first time is compared with the marked ones by name, size and time of up to 20 of its files, and takes the mark before its files are listed. A marked folder renamed while empty, or with every file changed, loses it", "None"]],
        "Moving files and folders", ["minmax(0, 1fr)", "minmax(0, 1.2fr)", "minmax(0, 1fr)"])
        + small("Undo of a move puts the files back, and with the place what they count as."))


def body232():
    viewpart = panel(head("6. The viewer", "Shift N, or Mark as NSFW in its menu. With the switch off, the picture marked is left and the next one shows; the toast of section 4 says why.") + viewer())
    rules = numbered("Rules", [
        "A file counts as NSFW when it has the confirmed tag NSFW, or when a folder above it is marked. One question, asked in one place (board 234).",
        "NSFW is a tag that comes with the app. It can be given other names. Rename, merge, change of kind and delete are greyed on it, with the reason: The app uses this tag.",
        "A library that already has a tag nsfw: that tag becomes it, with its files. A tag named explicit or r18 is left alone; it can be made another name of NSFW.",
        "A suggested tag hides nothing and gives no badge.",
        "The app never decides it. A mark comes from you, or with the tags of a metadata file or an import you ran. A tagger for it is left for later.",
        "Shift N follows the focus: the files picked, or the folder whose row or tile has the focus.",
        "No new component: GridTile's badge, SidebarRow's note, FolderTile's count, Breadcrumbs' badge, Menu, Button, Chip, Toast, SelectionBar."])
    q = questions([
        ("Files only, or folders too?", "both (the owner, 2026-12-12)."),
        ("A tag, or a mark apart?", "for a file a tag that comes with the app: search, marking in bulk, undo, metadata files and the rules for assistants work the day it ships. For a folder a mark of its own, as folders have no tags. Why, and how each is kept: board 234."),
        ("Which key?", "Shift N: free everywhere; N alone shows the navigator in the viewer."),
        ("Blur them while shown?", "no. A blur is a third state to explain."),
        ("Does a marked file in a group of copies mark the others?", "no: the mark is for the file you press it on.")], title="Decided", word="Decided:")
    return (grid(files232() + shown232(), "minmax(0, 1.15fr) minmax(0, 1fr)") + grid(folders232() + because232(), "minmax(0, 1fr) minmax(0, 1.1fr)")
            + grid(moves232() + viewpart, "minmax(0, 1.3fr) minmax(0, 1fr)") + grid(rules + q, 2) + small(STANDIN, "padding: 0 4px"))


# ---- 233 ---------------------------------------------------------------------------------------------------------

def body233():
    on = browser("Shown: the four marked files and the marked folder Studies among the rest", False)
    off = browser("Hidden: the same folder. The status bar says so, in every tab; its press opens this", True)
    small_windows = div(
        quiet("A folder with nothing to list", ["Pressed"], "Pressed", toolbar("C:\\Refs\\Flowers\\Pressed", True), "Nothing to show here", col(line() + mute("Files you add here appear by themselves."), gap=6), start="0 files")
        + quiet("A search that finds nothing", ["Refs"], "Refs", toolbar("C:\\Refs", True, "harness"), "Nothing matches in Refs", col(line() + mute("Try fewer words, or a word's start with * after it, as arm* for arm and armour."), gap=6), start="0 files", action="Search the whole library")
        + quiet("A folder inside a marked one, opened by its path: the marked one is named", ["Hands"], "Hands", toolbar("C:\\Refs\\Studies\\Hands", True), "This folder is NSFW", col(line() + mute("C:\\Refs\\Studies and everything in it is marked NSFW."), gap=6))
        + quiet("A tab with no counts of its own", ["Refs", "Duplicates"], "Duplicates", "", "No duplicates in the library folders", col(line() + mute("Files are compared once the background work has read them, so more may show later."), gap=6)),
        "--caption-end: 250px; --caption-drag: 24px; display: flex; justify-content: space-between; gap: 8px")
    empties = panel(head("1. What empty views say", "Every view that could be empty for this reason has the same line, before its own words: NSFW files are hidden, and Show them. It is there whenever the switch is off, marked files or none, so it asks nothing of the library and says nothing about this folder.") + small_windows
                    + small("While the switch is off an empty folder says Nothing to show here in place of This folder is empty, which the app would not know to be true for you. The first start's words (board 177) do not come back when the only library folder is a hidden one."), gap=10)
    bars = col(cap("Wide, and a tab with no counts at the left")
               + c("StatusBar", aria_label="Status bar", items=[HIDDEN, {"key": "r", "tone": "ok", "label": "Reading files", "detail": "1,204 of 3,310"}, {"key": "f", "tone": "danger", "label": "3 failed"}], end="0.1.0")
               + cap("In a narrow window the other parts lose their details first") + div(c("StatusBar", aria_label="Status bar", start="89 files", items=[HIDDEN, {"key": "r", "tone": "ok", "label": "Reading files", "detail": "1,204 of 3,310"}], end="0.1.0"), "width: 560px"), gap=6)
    turn = panel(head("2. The one place that says it", "The status bar is the window's last line under every tab, so it is the same place everywhere: the first part right of the counts, before the background work.")
                 + bars
                 + div(says() + col(text("NSFW files are hidden. These words, no number. They speak of the switch, not of this folder.")
                                    + text("A press opens the small window above the bar; the press on Show NSFW files in it turns the switch on; Escape, a press outside or the cross closes it. Two presses, so that a slip with the mouse shows nothing.")
                                    + text("While they are shown the part is not there: the badges on the pictures say enough."), gap=8, st="flex: 1"), "display: flex; gap: 20px; align-items: flex-start"))
    menu = c("Menu", aria_label="View options", items=[
        {"label": "Group by date", "toggle": True, "checked": False}, "-", {"label": "Show suggested sequences", "toggle": True, "checked": True}, {"label": "Sequences as one tile", "toggle": True, "checked": True}, "-",
        {"label": "Show NSFW files", "hint": "Ctrl Shift H", "toggle": True, "checked": False}])
    key = panel(head("3. Turning it", "Show NSFW files is in View options and in Settings (board 234). Ctrl Shift H turns it from any tab, for when someone walks in; no toast, as the status bar says it.")
                + div(div(menu, "width: 320px; flex: none") + col(
                     text("Hiding is at once: the pictures go before anything is read again. An open viewer on a marked picture closes to the grid. Reading, in Descriptions, goes to the next picture; with text not saved it asks first, Save what you wrote? (board 239), and the picture stays until you answer.")
                     + text("A tab on a marked folder, or on one below it, goes to the nearest folder above that is shown. Showing brings it back to where it was, if the tab has not been moved since.")
                     + text("Showing puts everything back in its place, with the scroll kept."), gap=8, st="flex: 1; align-items: flex-start"), "display: flex; gap: 20px; align-items: flex-start"))
    clash = panel(head("4. When something hidden is in the way", "A copy, a move or an import meets a name that a hidden file has. The question says so and does not show the file: no size, no date.")
                  + c("Dialog", text("Something hidden here has this name. Keep both names the arriving file helmet_95817 (2).jpg."), title="helmet_95817.jpg is already in Armor", cancel="Skip", confirm="Keep both", width=520)
                  + small("Replace is not offered here: nothing you cannot see goes to the recycle bin. Skip and Keep both are, and Stop copying. A new name that a hidden file or folder has is refused under its field with: Something hidden here has this name.")
                  + small("Moving, copying and renaming a folder take the hidden files along and say nothing, as nothing is lost. The app deletes files only, never a folder, so a delete never takes one you did not pick."))
    where = panel(head("5. Hidden everywhere in the window", "Marked files, marked folders and everything in those.") + table(["Where", "While hidden"], [
        ["Browse, searches, collections, favourites, views", "Not listed, not counted"],
        ["A marked folder", "Gone from the tree, the folder tiles, the pins, the tabs, Back and Forward (which pass over it), the folder lists in Settings, and the suggestions under the address and search fields"],
        ["A marked folder opened by its path", "The tab opens on This folder is NSFW, with Show them (above). The words name the marked folder: the one typed, or the one above it"],
        ["The sidebar's counts, the dates, the tags in this view", "Counted without them. A folder not marked that holds only marked files stays in the tree with 0: the tree is the disk's"],
        ["The tag NSFW itself", "Not in the sidebar, the tag manager or the suggestions under a field. Searched whole, it finds nothing, and the empty view says why"],
        ["Duplicates, look-alikes, similar, sequences, people", "The marked file is left out; a group of one that remains is not shown. Nothing is decided about it meanwhile"],
        ["Review, Descriptions, Tag match, the Queue", "Left out; background work still does them. Its totals count every file and name none that is hidden"],
        ["History and the file log", "The line stays, as the record of what was done; in place of the name: an NSFW file, or an NSFW folder"],
        ["A tag's picture cut from one (board 230)", "The face or the icon shows"],
        ["The slideshow, comics", "Left out; a comic is one file, hidden or not as a whole"],
        ["Full screen", "No status bar there, and nothing is said: it shows the picture alone"],
        ["An assistant (MCP)", "Sees no more than the window: what is hidden here it is not given. And NSFW is on Never send from the start, so it is not given while shown either (board 234)"],
        ["The command line smidja, exports, copies of the library, metadata files", "Everything, on purpose: they are yours, and a copy that leaves out files in silence is a fault. An export lists the marked folders too, and an import marks them again"],
        ["The folder windows of Windows, the files on disk", "Not touched. The switch hides in this app only; it is no lock"]], "Where they are hidden", ["minmax(0, 1fr)", "minmax(0, 1.7fr)"]))
    q = questions([
        ("Does the window say that something is hidden?", "yes, in the status bar, whenever the switch is off (the owner, 2026-12-12)."),
        ("With the number hidden in this view?", "no. It would cost one more count for every folder opened and every search, and would tell an onlooker which folder to ask about. The words alone are the same everywhere and cost nothing."),
        ("Which words?", "NSFW files are hidden; for folders too, as what is hidden in them is files."),
        ("Ctrl Shift H for the key?", "yes: free, and beside Ctrl H, the history. It can be changed, as every key."),
        ("A password to show them?", "no: the files lie open in their folder, so a password would promise what the app cannot keep."),
        ("Hidden again at each start?", "no: the switch stays as you left it.")], title="Decided", word="Decided:")
    return grid(on + off, 2) + empties + grid(col(turn + key + clash) + col(where + q), 2) + small(STANDIN, "padding: 0 4px")


# ---- 234 ---------------------------------------------------------------------------------------------------------

def setrow(title, hint, on, **p):
    return c("SettingRow", title=title, hint=hint, control=el("Switch", checked=on, aria_label=title), **p)


def settings(on, label, h=520):
    groups = [("Library", ["Folders", "Files", "Tags", "Browsing", "Sidebar", "Viewer"]), ("Models and work", ["Models", "Background work"]), ("Data", ["Backup and transfer", "Thumbnails", "Storage"]), ("App", ["Window and tray", "Appearance", "Language", "Privacy", "Assistants (MCP)", "Extensions", "Keyboard", "Updates", "About and diagnostics"])]
    nav = div("".join(c("Heading", level="3", title=g) + "".join(c("SidebarRow", label=r, current=r == "Folders") for r in rs) for g, rs in groups), f"{PANEL}; flex: 0 0 220px; padding: 8px; display: flex; flex-direction: column; gap: 0; overflow: hidden")
    main = div(c("Heading", level="1", title="Folders") + mute("The library folders come first (board 19). Then what is listed, in every folder and view.")
               + setrow("Show hidden and system files", None, False)
               + setrow("Show NSFW files", "Files and folders you marked NSFW (Shift N). Off, they are not listed, searched or counted anywhere in the window, and the status bar says so. They stay on the disk, where anyone can open them.", on)
               + setrow("Show this app's metadata files (.reflib.json)", None, False),
               f"{PANEL}; flex: 1; min-width: 0; padding: 20px 24px; display: flex; flex-direction: column; gap: 12px")
    return window(label, ["Refs", "Settings"], "Settings", div(nav + main, "flex: 1; min-height: 0; display: flex; gap: 8px"), h=h, items=[WORK] if on else [HIDDEN, WORK])


def body234():
    files = panel(head("2. How a file's mark is kept", "A tag that comes with the app, found by its number and not by its name.") + table(["", "A built-in tag NSFW (chosen)", "A mark of its own on the file"], [
        ["Search, leaving out", "The tag search is there: nsfw, -nsfw, with every other word", "A new word of the search, and its index"],
        ["Marking thousands, undo", "There: the tag panel, Review, Tag match, undo", "To build, with its own undo"],
        ["Metadata files, XMP, exports", "Goes along today; another program reads a word it knows", "New fields that only this app reads"],
        ["Imports (a site's own tags)", "A sidecar's nsfw tag marks the file by itself", "A rule to write"],
        ["A later tagger", "Suggests it like any tag; you confirm", "A second kind of suggestion"],
        ["What it costs", "It must not be renamed, merged or deleted by mistake, and it hides with its files", "Cleaner: no tag to guard"]],
        "A tag or a mark for a file", ["180px", "minmax(0, 1fr)", "minmax(0, 1fr)"]))
    dirs = panel(head("3. How a folder's mark is kept", "Folders have no tags. They do have marks: excluded, and hidden in Windows, each on the one folder and asked of everything below it.") + table(
        ["", "A mark on the folder, worked out for what is in it (chosen)", "The tag put on every file in it", "A list of paths in the settings"], [
        ["Files added later", "Count at once", "Each listing must tag them", "Count at once"],
        ["Moved in or out", "Nothing to do", "Which tags came from the folder? Not known", "Nothing to do"],
        ["The folder renamed or moved in the app", "Its row keeps the mark", "Nothing to do", "The path must be changed too"],
        ["The same outside the app", "Known again by a few of its files, and marked before they are listed", "Each file known again by its content", "The path is lost"],
        ["Marking 40,000 files, undo", "One value on one row", "40,000 rows, and as many in the undo", "Settings have no undo"],
        ["What a query pays", "The folders below the marked ones, read once for the query, as for NotUnder today", "Nothing more", "The same, after finding the folders by path"]],
        "A mark for a folder", ["170px", "minmax(0, 1.2fr)", "minmax(0, 1fr)", "minmax(0, 1fr)"]))
    store = numbered("As built: the store (ADR 0079)", [
        "A folder's mark is dirs.nsfw, on the folder marked alone, with an index of those folders only. A file's is the tag NSFW, which tags.builtin names, never its name. A library that had a tag of that name keeps it as this one.",
        "Rename, merge, retype and delete of that tag are refused with a code. It can have other names.",
        "What counts by a folder is worked out from the path when asked and never copied to the files, so a file moved in or out begins or ceases to count at once.",
        "Query.Nsfw has three values: empty for all, hide, only. It is the one place that asks: the confirmed tag, or a folder at or below a marked one. The search's nsfw and -nsfw set it too, so a search and the switch agree about files in marked folders.",
        "A folder listed for the first time is compared with the marked folders that are gone, by the name, size and time of up to 20 of its files; with half of them the same it takes the mark before its files are written. Nothing is read while no folder is marked.",
        "A new file with the size and time of a missing one that counted as NSFW takes the tag. Each of these rules would sooner hide than show.",
        "An export has a line for each marked folder; an import marks the folders before it writes a file. A metadata file holds the file's own tag only."])
    app = numbered("As built: the app", [
        "The setting showNsfw, on from the start. Go hides, not the screens: every read for the window asks one helper for the choice, and what is asked for by its number is refused without a name.",
        "One test calls every method the window can call, over a library with a marked file and a marked folder, and fails when an answer names either. A method added later fails it until it is looked at.",
        "When the marks cannot be read, the file is hidden.",
        "Duplicates, look-alikes, sequences and faces are made over every file and filtered as they are shown. Nothing stored changes, so showing again costs nothing.",
        "An assistant sees no more than the window, whatever Never send says; with NSFW on Never send it is not given marked files while they are shown either. smidja, the owner's command line, hides nothing.",
        "Marking files is one step of undo, marking folders another: a press on both together makes two.",
        "Moves and copies answer with how many files began or ceased to count, for the toast.",
        "A tagger's own label explicit stays ignored, as before."])
    assistants = panel(head("4. Beside it in Settings › Privacy", "The rule that is there already: files an assistant is never given, by folder or by tag.")
                       + div(c("Heading", level="3", flush=True, title="Never send") + div(c("Chip", "NSFW", st="display: inline-flex", on_remove=NOOP) + c("Chip", "private", st="display: inline-flex", on_remove=NOOP) + btn("Add a tag…", size="xs", variant="plain"), "display: flex; gap: 4px; align-items: center")
                             + small("NSFW is in this list from the start, so marked files, and files in marked folders, are not sent even while they are shown. Take it out if you want them sent."), "display: flex; flex-direction: column; gap: 8px; padding: 12px; border-radius: 8px; background: var(--raised)"))
    q = questions([
        ("Hidden everywhere in the window, or while browsing only?", "everywhere (the owner, 2026-12-12)."),
        ("Files only, or folders too?", "both (the owner, 2026-12-12)."),
        ("Where is the switch?", "Settings › Folders, beside Show hidden and system files: the same question, what is listed. And in View options, where it is turned day to day (board 233)."),
        ("Shown or hidden at first?", "shown: a file marked NSFW by an import would otherwise vanish before you have heard of the switch."),
        ("A list of the marked folders in Settings?", "no: the tree has the word on each, and the mark is taken off there.")], title="Decided", word="Decided:")
    return (grid(settings(True, "1. Settings › Folders, its part on what is listed: the switch on, as it is at first") + settings(False, "The switch off"), 2)
            + grid(files + dirs, "minmax(0, 1fr) minmax(0, 1.25fr)") + grid(store + app, "minmax(0, 1.15fr) minmax(0, 1fr)") + grid(assistants + q, "minmax(0, 1fr) minmax(0, 1.4fr)"))


def write(out):
    agreed = {"tone": "ok", "state": "Built"}
    board(out, "UiNsfwMark", "NSFW files and folders: marking, and how a marked one looks", 1970, OWNER,
          "2026-12-12: you mark files and folders NSFW by hand, and one switch hides them everywhere in the window; nothing is found by a model. Drawn as built (ADR 0079). Continued on boards 233 and 234", body232, **agreed)
    board(out, "UiNsfwHidden", "NSFW files hidden: the status bar says so, and where they are left out", 2310, OWNER,
          "2026-12-12: what the window looks like with the switch off, and the one place that says it. Drawn as built (ADR 0079)", body233, **agreed)
    board(out, "UiNsfwSettings", "NSFW files: the switch in the settings, and how the marks are kept", 1440, OWNER,
          "2026-12-12: the switch beside Show hidden and system files, and how the marks are kept. Drawn as built (ADR 0079)", body234, **agreed)
