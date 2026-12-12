# Boards 232 to 234: files marked NSFW, hidden with a switch. The marked pictures are harmless stand-ins.
from boardkit import *

OWNER = ('"we should have a category NSFW and have option to tag files/images as NSFW (we will skip the specific tagger for now), '
         'and in settings an option to toggle it on/off; if off, we won\'t see nsfw stuff when browsing"')
STANDIN = CREDIT + " The pictures marked NSFW here are stand-ins: armour from the same museum."

GRID = ["dora", "cuirass", "kashmir", "degas", "helmet", "glass", "tieleman", "arabian", "todenkopf", "street", "windmill", "singing",
        "couple", "halfsuit", "spring", "twilight", "lisa", "mound"]
MARKED = {"cuirass", "helmet", "todenkopf", "halfsuit"}


def toolbar():
    nav = row(iconbtn("arrow-left", "Back") + iconbtn("arrow-right", "Forward", muted=True) + iconbtn("arrow-up", "Up one folder"), gap=2)
    one = row(nav + c("Field", st="display: block; flex: 1 1 200px", rounded=True, aria_label="Folder path", value="C:\\Refs") + iconbtn("pin", "Pin this folder")
              + c("Field", st="display: block; flex: 2 1 320px", search=True, aria_label="Search", placeholder="Search names, tags and text", key_hint="Ctrl K"))
    two = row(c("MenuButton", st="display: flex", label="With subfolders", items=["This folder"]) + c("MenuButton", st="display: flex", label="Filter: All", icon="layers", items=["All"])
              + c("SegmentedControl", st="display: inline-flex", options="Added ↓,Changed,Name,Size", value="Added ↓", aria_label="Sort by") + div("", "flex: 1")
              + c("SegmentedControl", st="display: inline-flex", options="Grid,Cards,List,Details", value="Grid", aria_label="View")
              + c("MenuButton", st="display: flex", label="View options", items=["Group by date"]) + btn("More", variant="plain"))
    return div(one + two, f"{PANEL}; padding: 8px; display: flex; flex-direction: column; gap: 8px; margin-top: 0")


def side(counts):
    rows = "".join(c("SidebarRow", label=a, count=b, level=l, current=a == "Refs", icon="folder") for a, b, l in counts)
    return div(c("Heading", level="3", title="To sort out") + c("SidebarRow", label="Review", icon="eye", count="38") + c("SidebarRow", label="Duplicates", icon="images", count="12")
               + c("Heading", level="3", title="Library folders") + rows, f"{PANEL}; flex: 0 0 220px; padding: 8px; display: flex; flex-direction: column; gap: 1px")


def tiles(keys, cols=6, badge=True, selected=(), **p):
    out = "".join(tile(k, badge="NSFW" if badge and k in MARKED else None, state="selected" if k in selected else None, **p) for k in keys)
    return div(out, f"display: grid; grid-template-columns: repeat({cols}, minmax(0, 1fr)); gap: 12px 10px; align-items: start")


FULL = [("Refs", "110", None), ("Armor", "22", 1), ("Flowers", "13", 1), ("Horses", "15", 1), ("Landscapes", "18", 1), ("Photos", "12", 1), ("Portraits", "17", 1), ("Studies", "13", 1)]
LESS = [("Refs", "102", None), ("Armor", "14", 1), *FULL[2:]]


def browser(label, hidden, w=1440, h=760, extra="", above=""):
    keys = [k for k in GRID if not (hidden and k in MARKED)]
    n = "102" if hidden else "110"
    content = div(above + div(tiles(keys), ""), f"{PANEL}; flex: 1; min-width: 0; padding: 12px; display: flex; flex-direction: column; gap: 10px; overflow: hidden")
    body = toolbar() + div(side(LESS if hidden else FULL) + content, "flex: 1; min-height: 0; display: flex; gap: 8px")
    return window(label, ["Refs", "Descriptions"], "Refs", body, w=w, h=h, start=f"7 folders, {n} files", extra=extra)


# ---- 232 ---------------------------------------------------------------------------------------------------------

def filemenu(checked):
    return c("Menu", aria_label="The files", items=[
        {"label": "Open", "hint": "Enter"}, {"label": "Find similar"}, {"label": "Show in Explorer"}, "-",
        {"label": "Tags", "hint": "T"}, {"label": "Compare", "hint": "C"}, {"label": "Add to favourites", "hint": "S"}, {"label": "Add to a collection", "items": ["New collection…"]},
        {"label": "NSFW", "hint": "Shift N", "toggle": True, "checked": checked}, "-",
        {"label": "Rename", "hint": "F2"}, {"label": "Move to the recycle bin", "hint": "Delete", "danger": True}])


def details():
    facts = [{"label": "Pixels", "value": "2,310 × 3,400", "mono": True}, {"label": "Size", "value": "3.1 MB", "mono": True}, {"label": "Folder", "value": "C:\\Refs\\Armor", "mono": True}]
    inner = (c("GridTile", src=src("helmet"), ratio="4 / 3", badge="NSFW", title=fname("helmet")) + c("Heading", level="2", title=fname("helmet"))
             + c("PropertyList", items=facts) + c("Heading", level="3", flush=True, title="Tags", count="4")
             + div(c("Chip", "NSFW", st="display: inline-flex", on_remove=J("() => {}"), remove_label="Take NSFW off", title="Hidden when NSFW files are not shown") + "".join(c("Chip", t, st="display: inline-flex", on_remove=J("() => {}")) for t in ("armor", "helmet", "steel")), "display: flex; flex-wrap: wrap; gap: 4px")
             + c("Field", aria_label="Add a tag", placeholder="Add a tag"))
    return div(inner, "box-sizing: border-box; width: 300px; padding: 12px; border-radius: 10px; box-shadow: 0 0 0 1px var(--line); display: flex; flex-direction: column; gap: 10px")


def viewer():
    pic = div(f'<img src="{src("cuirass")}" alt="" style="display: block; height: 400px">', "flex: 1; display: flex; align-items: center; justify-content: center; min-width: 0")
    panelv = div(c("Heading", level="2", title=fname("cuirass")) + mute("530 × 720 · JPEG · 64 KB", "font-size: 12px") + c("Heading", level="3", flush=True, title="Tags", count="3")
                 + div("".join(c("Chip", t, st="display: inline-flex", on_remove=J("() => {}")) for t in ("NSFW", "armor", "steel")), "display: flex; flex-wrap: wrap; gap: 4px"),
                 f"{PANEL}; flex: 0 0 250px; padding: 12px; display: flex; flex-direction: column; gap: 10px")
    return div(div(pic, "flex: 1; display: flex; padding: 16px; min-width: 0") + panelv, "display: flex; gap: 8px; padding: 8px; border-radius: 10px; background: var(--bg); height: 440px; box-sizing: border-box")


def body232():
    a = panel(head("1. One file or many", "In the menu of the files picked, with its key. The line is a switch: pressed in when every file picked is marked, so the same press takes the mark off.")
              + div(div(tiles(["dora", "cuirass", "kashmir", "degas", "helmet", "glass"], 3, badge=False, selected=("cuirass", "helmet")), "width: 560px; flex: none")
                    + div(cap("Two picked, none marked") + filemenu(False), "width: 250px; flex: none; display: flex; flex-direction: column; gap: 6px")
                    + div(cap("Two picked, both marked") + filemenu(True), "width: 250px; flex: none; display: flex; flex-direction: column; gap: 6px"), "display: flex; gap: 24px; align-items: flex-start")
              + div(c("SelectionBar", btn("Tags", size="sm") + btn("Compare", size="sm") + btn("Find similar", size="sm") + c("MenuButton", st="display: inline-flex", label="More", size="sm", items=[{"label": "NSFW", "hint": "Shift N", "toggle": True}, {"label": "Suggest tags"}, {"label": "Metadata files…"}]), summary="2 of 110 selected", detail="4.2 MB"), "max-width: 900px")
              + small("The selection bar has it under More, with the same key. Some marked and some not: the press marks them all; a second press takes the mark off all. It is also in the keyboard help and can be given another key."))
    b = panel(head("2. While NSFW files are shown", "The word at the bottom left, where GIF and a video's length stand. No blur: who shows them wants to see them, and a blurred picture asks to be opened.")
              + tiles(["dora", "cuirass", "kashmir", "helmet", "glass", "degas", "todenkopf", "windmill"], 4)
              + div(row(c("GridTile", src=src("halfsuit"), height=96, badge="GIF · NSFW", st="display: block; width: 150px; flex: none") + small("An animated file, a video or a comic keeps its own word first: GIF · NSFW, 0:42 · NSFW. Cards say it on the picture; List and Details have the tag in the Tags column."), gap=12), ""))
    d = panel(head("3. The details panel", "NSFW is a tag among the file's tags, always first. Its cross takes it off; typing nsfw in the field puts it on, as any tag.") + div(details() + div(
        cap("The toasts, switch on") + c("Toast", "2 files are marked NSFW.", actions=[{"label": "Undo"}]) + c("Toast", "The mark is off 2 files.", actions=[{"label": "Undo"}])
        + cap("The toast, switch off: they leave the view at once") + c("Toast", "2 files are marked NSFW and hidden.", actions=[{"label": "Undo"}, {"label": "Show NSFW files"}])
        + small("The second button turns the switch on: the only place where the app offers it unasked, right after your own press. The cursor goes to the next file, as after a delete."),
        "flex: 1; min-width: 0; display: flex; flex-direction: column; align-items: flex-start; gap: 8px"), "display: flex; gap: 20px; align-items: flex-start"))
    e = panel(head("4. The viewer", "Shift N, or NSFW in its menu. With the switch off, the picture marked is left and the next one shows; the toast of section 3 says why.") + viewer())
    why = panel(head("5. How the mark is kept: a tag of the app's own, or a mark apart") + table(["", "A built-in tag NSFW (recommended)", "A mark of its own on the file"], [
        ["Search, leaving out", "Works today: nsfw, -nsfw, with every other word", "A new word of the search, and its index"],
        ["Marking thousands, undo", "Works today: the tag panel, Review, Tag match, undo", "To build, with its own undo"],
        ["Metadata files, XMP, exports", "Goes along today; another program reads a word it knows", "New fields that only this app reads"],
        ["Imports (a site's own tags)", "A sidecar's nsfw tag marks the file by itself", "A rule to write"],
        ["Never send to an assistant", "Works today: Settings › Privacy leaves out files by a tag", "To build"],
        ["A later tagger", "Suggests it like any tag; you confirm", "A second kind of suggestion"],
        ["Leaving them out of a view", "Query.NoTags, in both stores today", "A new column and filter in every query"],
        ["What it costs", "It must not be renamed, merged or deleted by mistake, and it hides with its files", "Cleaner: no tag to guard"]],
        "A tag or a mark", ["190px", "minmax(0, 1fr)", "minmax(0, 1fr)"])
        + small("Read for this: internal/contracts/tags.go, internal/search (tag: and -tag:, and the names that ship with the app), internal/exchange, contracts.Query. The tag is one the app ships, as the medium tags are, of the kind Meta, found by its number and not by its name."))
    rules = numbered("Rules", [
        "NSFW is a tag that comes with the app. It can be given other names, and its Czech name is NSFW too. Rename, merge, change of kind and delete are greyed on it, with the reason: The app uses this tag.",
        "A library that already has a tag nsfw: that tag becomes it, with its files. A tag named explicit or r18 is left alone; it can be made another name of NSFW.",
        "Only a confirmed tag counts. A suggested one hides nothing and gives no badge.",
        "The app never decides it. A mark comes from you, or with the tags of a metadata file or an import you ran. A tagger for it is left for later.",
        "Files only. A folder is marked by picking what is in it: Ctrl A, Shift N, with its subfolders shown.",
        "No new component: GridTile's badge, Menu, Chip, Toast, SelectionBar."])
    q = questions([
        ("A built-in tag, or a mark of its own?", "the built-in tag: search, marking in bulk, undo, exports, metadata files and the rules for assistants work the day it ships. The price is one tag to guard and to hide with its files."),
        ("Shift N for the key?", "yes: free everywhere; N alone shows the navigator in the viewer."),
        ("Blur them while shown?", "no: the switch is the way to hide. A blur is a third state to explain."),
        ("Does a marked file in a group of copies mark the others?", "no: the mark is for the file you press it on. Copies are found by Duplicates, where all can be picked at once."),
        ("Folders too? Asked of the owner.", "files only for now. A folder marked NSFW would need a rule for every file that enters or leaves it, and the folder itself hidden from the tree; board 234 has what would differ.")])
    return grid(a + b, "minmax(0, 1.15fr) minmax(0, 1fr)") + grid(d + e, "minmax(0, 1fr) minmax(0, 1.15fr)") + grid(why + col(rules + q), "minmax(0, 1fr) minmax(0, 1fr)") + small(STANDIN, "padding: 0 4px")


# ---- 233 ---------------------------------------------------------------------------------------------------------

def body233():
    on = browser("Shown: the four marked files among the rest", False)
    off = browser("Hidden: the same folder. Nothing in the window says that something is missing", True)
    menu = c("Menu", aria_label="View options", items=[
        {"label": "Group by date", "toggle": True, "checked": False}, "-", {"label": "Show suggested sequences", "toggle": True, "checked": True}, {"label": "Sequences as one tile", "toggle": True, "checked": True}, "-",
        {"label": "Show NSFW files", "hint": "Ctrl Shift H", "toggle": True, "checked": False, "active": True}])
    turn = panel(head("1. Turning it, and the key", "Show NSFW files is always in View options, marked files or none, so the line itself tells nothing. Ctrl Shift H turns it from any tab, for when someone walks in.")
                 + div(div(menu, "width: 320px; flex: none") + col(
                     c("Toast", "NSFW files are hidden.", actions=[{"label": "Undo"}]) + small("Only after the key or the menu, for five seconds, and never when the app starts.")
                     + text("Hiding is at once: the pictures go before anything is read again. An open viewer on a marked picture closes to the grid; a tab that shows nothing else (the search nsfw) stays and says No files.")
                     + text("Showing brings back what was there, in its place, with the scroll kept."), gap=8, st="flex: 1; align-items: flex-start"), "display: flex; gap: 20px; align-items: flex-start"))
    ask = panel(head("2. When the app does say it", "Only when you ask for them by name, or when an action would reach them.")
                + cap("The search nsfw, while they are hidden") + div(c("Field", st="display: block; width: 360px", search=True, aria_label="Search", value="nsfw") + text("8 files found are hidden: NSFW files are not shown.") + btn("Show NSFW files", size="sm"), "display: flex; align-items: center; gap: 12px; padding: 8px; border-radius: 8px; background: var(--raised)")
                + cap("Deleting a folder that holds some; moving, copying and renaming a folder say nothing, as nothing is lost")
                + c("Dialog", div(text("Armor and everything in it: 22 files. 8 of them are hidden: NSFW files are not shown.") + mute("You can put them back from the Windows recycle bin. Their tags and notes are kept."), "display: flex; flex-direction: column; gap: 6px"), title="Move the folder Armor to the recycle bin?", confirm="Move 22 files", cancel="Cancel", width=520)
                + small("A delete that takes files you cannot see must say so: this is the one place where being safe comes before being quiet."))
    weigh = panel(head("3. Should the window say that something is hidden?", "Weighed, as asked.") + table(["", "What you gain", "What an onlooker learns"], [
        ["Nothing at all (recommended)", "A window that is the same for a library with such files and without. You know your own switch; View options shows it.", "Nothing"],
        ["A count in the status bar: 8 hidden", "You notice at once why a file is missing", "That there are such files, how many, and in which folder: the very thing hidden"],
        ["A quiet mark: an icon with no number", "A reminder of the switch", "That there is something to ask about"],
        ["A count that is there for every reason: 8 not shown, with hidden and system files", "A reminder that does not name the reason", "Less, yet it changes from folder to folder; and the press that explains it names it"]],
        "What the window says", ["minmax(0, 1fr)", "minmax(0, 1.3fr)", "minmax(0, 1.3fr)"])
        + small("The risk of saying nothing is a file you believe lost. Three things answer it: the search names the reason when you search for nsfw; the file's own address opens its folder and says it is hidden; and the default is shown, so nobody's files vanish by themselves."))
    where = panel(head("4. Hidden everywhere in the window", "Drawn so; the owner is asked whether browsing alone is enough.") + table(["Where", "While hidden"], [
        ["Browse, searches, collections, favourites, views", "Not listed, not counted"],
        ["The sidebar's counts, the dates, the tags in this view", "Counted without them. A folder that holds only marked files stays in the tree with 0"],
        ["The tag NSFW itself", "Not in the sidebar, the tag manager or the suggestions under a field. Typed whole, it is found (section 2)"],
        ["Duplicates, look-alikes, similar, sequences, people", "The marked file is left out; a group of one that remains is not shown. Nothing is decided about it meanwhile"],
        ["Review, Descriptions, Tag match, the Queue's names", "Left out; background work still does them, counted without a name"],
        ["A tag's picture cut from one (board 230)", "The face or the icon shows"],
        ["The story of a folder, the slideshow, comics", "Left out; a comic is one file, hidden or not as a whole"],
        ["An assistant (MCP)", "Follows the switch: what the window hides, an assistant is not given"],
        ["The command line smidja, exports, backups, metadata files", "Everything: they are yours, and a backup that leaves out files in silence is a fault"],
        ["Windows Explorer, the files on disk", "Not touched. The switch hides in this app only; it is no lock"]], "Where they are hidden", ["minmax(0, 1fr)", "minmax(0, 1.5fr)"]))
    q = questions([
        ("Say that something is hidden?", "no. Only when asked by name, and before a delete that takes hidden files."),
        ("Ctrl Shift H for the key?", "yes: free, and beside Ctrl H, the history. It can be changed, as every key."),
        ("Ask for a password to show them?", "no: the files lie open in their folder, so a password would promise what the app cannot keep. The setting's hint says it plainly."),
        ("Hidden again at each start?", "no: the switch stays as you left it. A switch that moves by itself is trusted by nobody."),
        ("A folder with only hidden files: shown with 0, or left out?", "shown: the tree is the disk's, and a missing folder looks like a fault.")])
    return grid(on + off, 2) + grid(turn + ask, 2) + grid(col(weigh + q) + where, 2) + small(STANDIN, "padding: 0 4px")


# ---- 234 ---------------------------------------------------------------------------------------------------------

def setrow(title, hint, on, **p):
    return c("SettingRow", title=title, hint=hint, control=el("Switch", checked=on, aria_label=title), **p)


def settings(on, label, h=560):
    groups = [("Library", ["Folders", "Files", "Tags", "Browsing", "Viewer"]), ("Models and work", ["Models", "Background work"]), ("Data", ["Data and thumbnails", "Storage"]), ("App", ["Appearance", "Privacy", "Keyboard"])]
    nav = div("".join(c("Heading", level="3", title=g) + "".join(c("SidebarRow", label=r, current=r == "Folders") for r in rs) for g, rs in groups), f"{PANEL}; flex: 0 0 220px; padding: 8px; display: flex; flex-direction: column; gap: 0; overflow: hidden")
    main = div(c("Heading", level="1", title="What is listed") + mute("In every folder and every view. Nothing on the disk changes.")
               + setrow("Show hidden and system files", "Files Windows marks as hidden.", False)
               + setrow("Show this app's metadata files (.reflib.json)", "The small files beside your pictures that hold their tags.", False)
               + setrow("Show NSFW files", "Files you marked NSFW (Shift N). Off, they are not listed, searched or counted anywhere in the window. They stay on the disk, where anyone can open them." , on),
               f"{PANEL}; flex: 1; min-width: 0; padding: 20px 24px; display: flex; flex-direction: column; gap: 12px")
    return window(label, ["Refs", "Settings"], "Settings", div(nav + main, "flex: 1; min-height: 0; display: flex; gap: 8px"), h=h)


def body234():
    scope = panel(head("2. What the owner is asked, and what would differ") + table(["The answer", "What is drawn", "What would differ"], [
        ["Hidden everywhere in the window", "Boards 232 to 234", "Nothing"],
        ["Hidden while browsing only", "", "Browse, its searches and collections hide; Duplicates, Review, People, Similar and Descriptions list them. Less work, yet the first Duplicates tab opened before a guest shows what the switch promised to hide. The setting's hint then names the places"],
        ["Files only", "Boards 232 to 234", "Nothing"],
        ["Folders too", "", "NSFW in a folder's menu as well. What is in it counts as marked, what is moved in too, what is moved out no longer; the tree and the address leave the folder out while hidden. A mark for folders to store (they have no tags), and every query asks about the folder as well as the file"]],
        "The owner's questions", ["220px", "150px", "minmax(0, 1fr)"]))
    assistants = panel(head("3. Beside it in Settings › Privacy", "The rule that is there already: files an assistant is never given, by folder or by tag.")
                       + div(c("Heading", level="3", flush=True, title="Never send") + div(c("Chip", "NSFW", st="display: inline-flex", on_remove=J("() => {}")) + c("Chip", "private", st="display: inline-flex", on_remove=J("() => {}")) + btn("Add a tag…", size="xs", variant="plain"), "display: flex; gap: 4px; align-items: center")
                             + small("NSFW is in this list from the start, so marked files are not sent even while they are shown. Take it out if you want them sent."), "display: flex; flex-direction: column; gap: 8px; padding: 12px; border-radius: 8px; background: var(--raised)"))
    go = numbered("From the Go side", [
        "The tag: a migration of library.db adds it (or takes the tag that has the name), with the kind Meta and a fixed mark that the app ships it; rename, merge, retype and delete refuse it with a code.",
        "The setting showNsfw, on by default. One function adds the tag to Query.NoTags for every list the window asks for, so no service decides by itself; the tests name each service that reads files.",
        "The counts that are kept ready (ADR 0051: folders, tags, dates) need the marked files taken off: a second count for each folder, marked by the same writes.",
        "Duplicates, look-alikes, sequences and faces filter their groups as they are read; nothing stored changes, so showing again costs nothing.",
        "The assistants' scope takes the tag when the switch is off, or when it is in Never send. smidja, the owner's command line, does not.",
        "A tagger's own label explicit stays ignored in merge/models.go, as today.",
        "docs/plan.md: the line under Not doing (2026-12-07) is about finding such pictures by a model; that stays. An ADR for the switch and the tag, when it is agreed."])
    q = questions([
        ("Where is the switch?", "Settings › Folders, beside Show hidden and system files: the same question, what is listed. And in View options, where it is turned day to day (board 233)."),
        ("Shown or hidden at first?", "shown: a file marked NSFW by an import would otherwise vanish before you have heard of the switch."),
        ("The word: NSFW, Private, Sensitive?", "NSFW, the owner's word and the one sites use, so imported tags fit. Private is another need (a document is private, and safe)."),
        ("NSFW in Never send from the start?", "yes: a marked file is the last one to send by accident, and the list shows it.")])
    return (grid(settings(True, "1. Settings › Folders, its part on what is listed: the switch on, as it is at first") + settings(False, "The switch off"), 2)
            + grid(scope + assistants, "minmax(0, 1.5fr) minmax(0, 1fr)") + grid(go + q, 2))


def write(out):
    board(out, "UiNsfwMark", "NSFW files: marking one or many, how a marked file looks", 1830, OWNER,
          "2026-12-12: you mark files NSFW by hand, and one switch hides them; nothing is found by a model. Drawn with hidden everywhere in the window, and files only. Continued on boards 233 and 234", body232)
    board(out, "UiNsfwHidden", "NSFW files hidden: the window says nothing, and where they are left out", 1810, OWNER,
          "2026-12-12: what the window looks like with the switch off, and when it says so", body233)
    board(out, "UiNsfwSettings", "NSFW files: the switch in the settings, and what the owner is asked", 1170, OWNER,
          "2026-12-12: the switch beside Show hidden and system files; the two questions asked of the owner, with what would differ", body234)
