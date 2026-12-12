# Boards 230 and 231: a picture for any tag.
import json

from boardkit import *

OWNER = '"add option to add tag image for a tag; currently some tags have the picture of the found person, this is great, keep it, but also add option to add custom image"'

# name, kind's word, applies to, other names, files, the picture
TAGS = [("armor", "Subject", "Photo, Art", "armour, plate", "22", "helmet"),
        ("horse", "Subject", "Art", "horses", "19", "degas"),
        ("landscape", "General", "Art", "", "17", "kashmir"),
        ("portrait", "General", "Art", "", "17", None),
        ("Dora Wheeler", "Person", "Art", "", "1", "dora"),
        ("Tieleman Roosterman", "Person", "Art", "", "2", "tieleman"),
        ("flowers", "Subject", "Art", "bouquet", "13", "glass"),
        ("still life", "General", "Art", "", "12", None),
        ("street", "Subject", "Photo", "", "4", "street"),
        ("sketch", "Medium", "Art", "", "2", None)]


def icon_of(t):
    return "image" if t[1] == "Medium" else "tag"


def lead(t):
    """The picture at 20 px, or the kind's icon in the middle of the same 20 px, so the names line up."""
    inner = cutel(t[5], 20) if t[5] else el("Icon", name=icon_of(t), size=16)
    return J(f"h('span', {{width: 20, display: 'flex', justifyContent: 'center', flex: 'none'}}, {inner})")


def namecell(t):
    return {"text": J(f"h('span', {{display: 'flex', alignItems: 'center', gap: 8}}, {lead(t)}, {json.dumps(t[0])})")}


def tagtable():
    cols = [{"key": "n", "label": "Tag", "width": "minmax(0, 1.5fr)"}, {"key": "k", "label": "Kind", "width": "90px"},
            {"key": "m", "label": "Applies to", "width": "100px"}, {"key": "o", "label": "Other names", "width": "minmax(0, 1fr)"},
            {"key": "f", "label": "Files", "width": "60px", "align": "end", "mono": True}]
    rows = [{"key": t[0], "cells": [namecell(t), t[1], t[2], t[3], {"text": t[4], "mono": True, "align": "end"}]} for t in TAGS]
    return c("Table", st="display: flex", aria_label="Tags", columns=cols, rows=rows, chosen="horse")


def tagpanel():
    pic = row(cut("degas", 72, aria_label="The picture of horse")
              + col(c("Field", aria_label="Name", value="horse", ground="panel") + row(c("MenuButton", st="display: inline-flex", label="Change the picture", size="sm", items=["Choose…"])), gap=6, st="flex: 1"), gap=12)
    inner = (pic + row(text("On 19 files") + btn("Review 2 suggested", size="xs", variant="plain"), gap=8)
             + row(mute("Kind") + c("MenuButton", st="display: inline-flex", label="Subject", items=["Subject"], size="sm") + mute("Applies to") + c("MenuButton", st="display: inline-flex", label="Art", items=["Art"], size="sm"))
             + c("Heading", level="3", flush=True, title="Other names") + row(c("Chip", "horses", st="display: inline-flex"))
             + c("Heading", level="3", flush=True, title="Description") + mute("Horses as the main subject: studies, riders, armour for horses.")
             + row(btn("Merge into another tag", size="sm") + btn("Show its files", size="sm"), st="flex-wrap: wrap"))
    return div(inner, "box-sizing: border-box; flex: 0 0 340px; padding: 12px; display: flex; flex-direction: column; gap: 12px; background: var(--raised); border-radius: 8px")


def manager():
    kinds = [("All kinds", "86"), ("Person", "9"), ("Subject", "31"), ("General", "34"), ("Medium", "12")]
    rail = div(c("Heading", level="3", title="Kind") + "".join(c("SidebarRow", label=a, count=b, current=a == "All kinds") for a, b in kinds)
               + c("Heading", level="3", title="Needs attention") + c("SidebarRow", label="No files", count="3") + c("SidebarRow", label="Look alike", count="2"),
               "flex: 0 0 180px; display: flex; flex-direction: column; gap: 1px")
    top = row(c("Heading", st="display: block", level="1", title="Tags", count="86") + div("", "flex: 1")
              + c("Field", st="display: block; width: 300px", search=True, aria_label="Find a tag", placeholder="Find a tag", key_hint="Ctrl K")
              + c("MenuButton", st="display: flex", label="Files: any", items=["Any"]) + btn("New tag", icon="plus"))
    body = div(top + div(rail + div(tagtable(), "flex: 1; min-width: 0") + tagpanel(), "display: flex; gap: 16px; align-items: flex-start; min-width: 0"),
               f"{PANEL}; flex: 1; min-height: 0; padding: 16px; display: flex; flex-direction: column; gap: 12px; overflow: hidden")
    return window("At 1,440 px: rows at 20 px, the chosen tag's picture at 72 px beside its name", ["Refs", "Tags"], "Tags", body, h=600)


def tagrow(t, **p):
    """A tag's row as the sidebar has it, its picture at 20 px in the icon's place."""
    return c("SidebarRow", label=t[0], lead=lead(t), **p)


def sidebar():
    rows = "".join(tagrow(t, count=t[4], pressed=t[0] == "horse") for t in TAGS[:8])
    return div(c("Disclosure", rows, level="3", title="Tags in this view", open=True),
               "width: 260px; flex: none; box-sizing: border-box; padding: 8px; border-radius: 10px; box-shadow: 0 0 0 1px var(--line)")


def tagmenu():
    return c("Menu", aria_label="Tag horse", items=[
        {"label": "About this tag"}, {"label": "Show files with this tag"}, {"label": "Find images like these"}, "-",
        {"label": "Edit description"},
        {"label": "Picture", "active": True, "open": True, "items": [
            {"label": "Choose another picture…"}, {"label": "Change the square…"}, {"label": "Open the file it is from"}, "-", {"label": "Remove the picture"}]},
        {"label": "Manage this tag"}, {"label": "Show first in the sidebar", "toggle": True, "checked": False},
        {"label": "Leave out of the most used", "toggle": True, "checked": False}])


def about():
    body = div(row(cut("glass", 72, aria_label="The picture of flowers") + col(text("flowers", "font-size: 15px; font-weight: 600") + mute("Subject · on 13 files"), gap=2), gap=12)
               + text("Cut flowers and bouquets, as the subject or a clear part of the picture."), "display: flex; flex-direction: column; gap: 10px")
    return div(c("Popover", body, width=340, aria_label="About this tag", closable=True, footer=el("Button", "Manage this tag", size="sm")), "flex: 0 0 340px")


def state(title, pic, name, lines, menu):
    return col(cap(title) + row(pic + col(text(name, "font-weight: 600") + small(lines), gap=0), gap=10, st="min-height: 72px")
               + c("Menu", aria_label="Picture of " + name, items=menu), gap=8)


GONE, DISK = "The file is gone", "Not in the library"


def body230():
    empty = div(c("Icon", st="display: inline-flex", name="tag", size=16), "flex: none; width: 72px; height: 72px; box-sizing: border-box; border-radius: 4px; background: var(--raised); display: flex; align-items: center; justify-content: center")
    s1 = panel(head("1. The tag manager", "Every tag of every kind can have a picture: a person, a subject, an artist, a medium. The panel begins with it; the rows show it in the place of the kind's icon, as a recognised face was before.") + manager())
    s2 = panel(head("2. The tag's menu and the sidebar", "The same menu wherever a tag is right-clicked: the sidebar, a chip, the tag manager's rows.")
               + div(sidebar() + div(tagmenu(), "padding-top: 8px; width: 290px; height: 330px"), "display: flex; gap: 16px; align-items: flex-start")
               + small("On a tag without a picture of yours the line is Choose a picture…; it is a submenu only when there is something to change."))
    s3 = panel(head("3. Which picture shows", "Yours first, then the face, then the kind's icon.") + grid(
        state("Yours", cut("dora", 72), "Dora Wheeler", "Your picture. It wins over the face.", [{"label": "Choose another picture…"}, {"label": "Change the square…"}, {"label": "Open the file it is from"}, "-", {"label": "Back to the face"}])
        + state("The face", cut("tieleman", 72), "Tieleman Roosterman", "A face it is recognised by.", [{"label": "Choose a picture…"}, {"label": "Open the file it is from"}])
        + state("The kind's icon", empty, "still life", "No picture yet.", [{"label": "Choose a picture…"}])
        + state("The file is gone", cut("degas", 72), "horse", "The file it was cut from is gone; the picture stays.", [{"label": "Choose another picture…"}, {"label": "Change the square…", "disabled": True, "reason": GONE}, {"label": "Open the file it is from", "disabled": True, "reason": GONE}, "-", {"label": "Remove the picture"}])
        + state("From a file on disk", cut("helmet", 72), "armor", "Only the copy is kept; the file is not the library's.", [{"label": "Choose another picture…"}, {"label": "Change the square…"}, {"label": "Open the file it is from", "disabled": True, "reason": DISK}, "-", {"label": "Remove the picture"}]),
        "260px 260px 250px minmax(0, 1fr) minmax(0, 1fr)", 12))
    places = table(["Place", "Size", "Before", "As built"], [
        ["The tag manager's panel", "72", "The name alone", "The picture beside the name, with Change the picture"],
        ["About this tag", "72", "Words alone", "The picture beside the name"],
        ["The tag manager's rows", "20", "Face at 16, or the icon", "Picture, face or icon, at 20"],
        ["The sidebar's tags", "20", "Face at 16, or the icon", "The same, at 20"],
        ["The list under the tag field, adding a tag", "20", "The icon", "Picture, face or icon"],
        ["A chip", "none", "Words", "Words: a chip is read, and a page can hold thirty"],
        ["Review, tag match, exports", "none", "Words", "Words"]], "Where a tag's picture shows", ["minmax(0, 1.5fr)", "60px", "minmax(0, 1fr)", "minmax(0, 1.6fr)"])
    s4 = panel(head("4. Where it is worth showing larger", "About this tag has it at 72 px. A subject's picture says what the tag means faster than its words.")
               + div(about() + div(places, "flex: 1; min-width: 0"), "display: flex; gap: 16px; align-items: flex-start"))
    rules = numbered("Rules", [
        "One picture for each tag. A choice replaces the one before it.",
        "The panel's button under the name has the same lines as the menu: Choose a picture… where the tag has nothing but its icon, else Change the picture.",
        "Yours wins over the face. Back to the face, or Remove the picture on a tag without one, takes it away. Each change is one step of undo.",
        "Round at 20 px, in the icon's place, the icon in the middle of the same 20 px so the names line up; square at 72 px, where the whole cut is worth seeing. The same cut in both.",
        "The app keeps a small copy of the cut (256 px, 10 to 20 KB), so the picture stays when the file is moved, its drive is away, or it is gone. Your file is only read.",
        "The face is not copied: it is still cut from the file's thumbnail, as today, and follows the faces you correct.",
        "Two tags merged: the tag that stays keeps its picture, and takes the other's when it has none.",
        "A tag deleted takes its picture along; undo brings both back.",
        "The picture is decoration beside the name, so a screen reader hears the name alone. In the panel it is a button named The picture of horse: it opens Change the square…, or Choose a picture… where there is none of yours or its file is gone."])
    go = numbered("On the Go side, as built (ADR 0078)", [
        "A table tag_pictures in library.db: the tag, the copy as a WebP picture, the file or the path on disk, and the square it was cut from, with the turn. Each change is one step of undo.",
        "The copy is cut from the whole picture, so a small face stays sharp at 72 px on a dense screen; a thumbnail is too small for that. It is served beside the thumbnails, named by the tag and its change.",
        "One component draws it everywhere: yours, then the face, then the icon.",
        "The copies of the library have it, as part of library.db. The export, the metadata files, the MCP server and smidja leave it out."])
    q = questions([
        ("Keep a copy of the cut, or cut it from the file each time?", "a copy. The picture outlives its file, it loads without the drive, and a picture from outside the library (Q2) then needs nothing more. It costs 10 to 20 KB for each tag that has one."),
        ("May the picture come from a file outside the library?", "yes: from the library and from a file on disk. Board 231 has its button, From a file on disk…. Only the copy is kept, so the app never depends on that file."),
        ("Rows at 20 px in place of 16?", "yes: at 16 px only a face can be told; a horse or a bouquet cannot. The row's height does not change; ReorderList is at 20 too."),
        ("A picture on a chip?", "no: it makes every chip wider, and is too small to tell."),
        ("Should the app offer a picture for a tag that has none?", "not now: every tag would get one nobody chose. The kind's icon says honestly that none was.")], title="Decided with the owner, 2026-12-12", word="Decided:")
    return grid(s1 + col(s2 + s3), "1464px minmax(0, 1fr)") + grid(s4 + q, "1464px minmax(0, 1fr)") + grid(rules + go, 2) + small(CREDIT, "padding: 0 4px")


# ---- 231 ---------------------------------------------------------------------------------------------------------

def cropstage(k, sq, w=470):
    pw, ph = PICS[k][1], PICS[k][2]
    x, y, s = sq
    f = min(w / pw, w / ph, 2)
    w = round(pw * f)
    box = c("FaceBox", st="display: contents", x=round(x / pw, 4), y=round(y / ph, 4), width=round(s / pw, 4), height=round(s / ph, 4), look="none", active=True, aria_label="The square")
    shade = div("", f"position: absolute; left: {x * f:.1f}px; top: {y * f:.1f}px; width: {s * f:.1f}px; height: {s * f:.1f}px; border-radius: 4px; box-shadow: 0 0 0 2000px rgba(21, 21, 21, 0.45)")
    return div(f'<img src="{src(k)}" alt="" style="display: block; width: 100%; height: 100%">' + shade + box, f"position: relative; flex: none; width: {w}px; height: {round(ph * f)}px; border-radius: 6px; overflow: hidden")


def previews(k, sq, name):
    return col(cap("As it will look") + row(cut(k, 72, sq=sq) + col(text(name, "font-weight: 600") + small("In the panel and in About this tag"), gap=0), gap=10)
               + row(cut(k, 20, "round", sq=sq) + text(name) + small("In the sidebar and lists"), gap=8), gap=10)


def stripof(strip, k=None):
    tiles = "".join(div(c("GridTile", src=src(t), height=64, title=fname(t), state="selected" if t == k else None), f"width: {round(64 * min(max(ratio(t), .75), 1.5))}px; flex: none") for t in strip)
    return div(tiles, "display: flex; gap: 8px; padding: 4px; overflow: hidden")


def sources(finding=False):
    return row(btn("Files with this tag" if finding else "Another file of the library…", size="sm", icon="images") + btn("From a file on disk…", size="sm", variant="plain", icon="folder"))


def finder(value=None):
    return c("Field", search=True, aria_label="Find in the library", placeholder="Find in the library", value=value)


def dialog(name, k, sq, strip, count, w=820, find=None):
    size = round(100 * sq[2] / min(PICS[k][1], PICS[k][2]))
    right = col(previews(k, sq, name) + c("Slider", label="Size", value=size, min=10, max=100, value_text=f"The square is {size}% of the picture", fill=True)
                + small("Drag the square, or move it with the arrow keys. The wheel over it, or Ctrl+ and Ctrl−, size it."), gap=14, st="flex: 1")
    inner = col(div(cropstage(k, sq, 440) + right, "display: flex; gap: 20px; align-items: flex-start")
                + col((finder(find) if find else "") + row(cap("Found in the library" if find else "Files with this tag") + small(count), gap=6) + stripof(strip, k), gap=6)
                + sources(bool(find)), gap=14)
    return c("Dialog", inner, title=f"The picture of {name}", confirm="Use this picture", cancel="Cancel", width=w)


def body231():
    imgmenu = c("Menu", aria_label="The file", items=[
        {"label": "Open", "hint": "Enter"}, {"label": "Find similar"}, {"label": "Like this palette"}, {"label": "Show in Explorer"}, "-",
        {"label": "Tags", "hint": "T"}, {"label": "Add to favourites", "hint": "S"}, {"label": "Add to a collection", "items": ["New collection…"]},
        {"label": "Use as the picture of a tag…", "active": True}, "-",
        {"label": "Rename", "hint": "F2"}, {"label": "Move to the recycle bin", "hint": "Delete", "danger": True}])
    picktag = c("Popover", col(c("Field", search=True, aria_label="Which tag", placeholder="Which tag") + cap("On this file")
                + div(tagrow(TAGS[4], note="its face", current=True) + tagrow(TAGS[3]) + tagrow(TAGS[6], note="yours"))
                + small("The file's own tags first; typing finds any tag. A tag that is not on the file can have its picture too, and the file does not get the tag."), gap=8),
                title="The picture of a tag", width=320, closable=True)
    viewmenu = c("Menu", aria_label="The picture in the viewer", items=[
        {"label": "Find similar", "hint": "Shift S"}, {"label": "Like this palette", "hint": "Shift C"}, "-",
        {"label": "Add a tag", "hint": "T"}, {"label": "Add to favourites", "hint": "S"}, {"label": "Use as the picture of a tag…", "active": True}])
    viewer = div(f'<img src="{src("dora")}" alt="" style="display: block; height: 100%; width: 100%; object-fit: cover">' + div(viewmenu, "position: absolute; left: 40px; top: 56px; width: 280px"),
                 "position: relative; width: 420px; height: 330px; border-radius: 8px; overflow: hidden; background: #151515")
    a = panel(head("1. From an image", "In the menu of one picked image in the browser, and in the full viewer's own small menu on a right click. The picture is chosen already, so only the tag is asked, then the square.")
              + div(col(cap("In the browser") + div(imgmenu, "width: 300px"), st="flex: none") + col(cap("In the full viewer: what the bar does with the picture, and this") + viewer, st="flex: none")
                    + col(cap("Which tag, where the menu was") + div(picktag, "width: 320px"), st="flex: none"), "display: flex; gap: 24px; align-items: flex-start")
              + cap("Then the square, in the dialog of both ways") + dialog("Dora Wheeler", "dora", (425, 78, 165), ["dora"], "1"))
    b = panel(head("2. From the tag", "Choose a picture… in the tag's menu or its panel offers the tag's own files, the most recent first. The strip has up to 40 of them, the count says how many there are.")
              + dialog("horse", "degas", (270, 50, 290), ["degas", "arabian", "saddled", "mound", "delacroix", "fair", "manhorse"], "19")
              + cap("Another file of the library… turns the strip into a search of the library; the button then leads back")
              + dialog("still life", "glass", (90, 70, 420), ["glass"], "1", find="flowers")
              + cap("After it, and after Back to the face")
              + div(c("Toast", "horse has a new picture.", actions=[{"label": "Undo"}]), "width: 420px")
              + div(c("Toast", "Dora Wheeler shows its face again.", actions=[{"label": "Undo"}]), "width: 420px"))
    d = panel(head("3. Where the square starts", "So that most pictures need no touch.") + div(
        col(cropstage("couple", (365, 35, 165), 360) + small("Faces were found: the square is on the largest, a little wider than it. For a tag recognised by face, on the face that is that person."), st="width: 360px")
        + col(cropstage("windmill", (100, 1, 517), 360) + small("No face: the largest square in the middle, the cut a tile has in the grid."), st="width: 360px")
        + col(cropstage("twilight", (135, 1, 448), 360) + small("The square never leaves the picture and is at least 64 px of it a side; a smaller picture is used whole."), st="width: 360px"), "display: flex; gap: 16px; align-items: flex-start"))
    e = panel(head("4. From a file on disk", "The picture may come from outside the library too. The app keeps its own small copy, never the file.")
              + text("From a file on disk… opens the system's file dialog, Choose a picture for the tag, on images only; then the same square. The file is not added to the library and can be deleted after.")
              + text("Open the file it is from is greyed for such a picture: Not in the library. Change the square… reads the file again from where it was; when it is no longer there the same dialog asks for it, and the line below says why.")
              + c("InlineError", "armour-study.jpg is no longer there. Choose the file again."))
    none = panel(head("5. The strip when it is empty", "The rest of the dialog stays as it is.") + grid(
        col(cap("The search, before anything is typed") + finder() + cap("Found in the library") + sources(True), gap=8)
        + col(cap("Nothing found") + finder("zeppelin") + cap("Found in the library") + small("No picture of the library is found.") + sources(True), gap=8), 2, 24)
        + cap("A tag no picture has: no square yet, so Use this picture is greyed, Choose a picture first")
        + c("Dialog", col(c("EmptyState", "Take one from the rest of the library or from a file on disk.", plain=True, icon="image", title="No picture has this tag") + sources(), gap=14),
            title="The picture of sketch", confirm="Use this picture", confirm_disabled=True, confirm_reason="Choose a picture first", cancel="Cancel", width=820)
        + small("Once the library search found pictures and none is chosen, the same place says: No picture chosen yet. Choose one from the strip below.")
        + cap("Which tag, when there is none to show") + grid(
            div(c("Popover", col(c("Field", search=True, aria_label="Which tag", placeholder="Which tag") + cap("On this file") + small("This file has no tag yet.")), title="The picture of a tag", width=320, closable=True))
            + div(c("Popover", col(c("Field", search=True, aria_label="Which tag", value="zeppelin") + cap("Tags found") + small("No tag has this name.")), title="The picture of a tag", width=320, closable=True)), 2, 24))
    rules = numbered("Rules", [
        "One image at a time. With several picked the line is greyed: Pick one picture.",
        "The picture is drawn at most 440 px wide and 440 px high, a small one at most twice its size. The arrows move the square by a hundredth of the largest one, with Shift by a tenth.",
        "The dialog remembers the square: Change the square… opens it where it was left.",
        "The picture is drawn turned when you turned it (ADR 0042), and the square is of what you see.",
        "Only an image that is there and that the app can draw has the line; a video or another file has none.",
        "Choosing does not tag the file and does not change it. A wrong choice is undone by Ctrl Z or the toast.",
        "Once files can be marked NSFW (boards 232 to 234, still to be built): while they are hidden, a picture cut from one is hidden too, and the tag shows its face or its icon.",
        "No new component: the square is FaceBox with move, the previews are FaceCutout; with Strip, Slider, GridTile, Dialog, Popover and Menu as they are."])
    q = questions([
        ("A square, or any rectangle?", "a square: every place that shows it is square or round, and one shape keeps the lists even."),
        ("Handles on the square's corners?", "no: the slider, the wheel and two keys size it, as they size the viewer's picture."),
        ("One picture for several tags at once?", "no: a picture that stands for two tags tells neither apart."),
        ("Where in the image's menu?", "after Add to a collection, in the viewer last: it is one more thing the picture is used for. No key: it is done rarely.")], title="Decided with the owner, 2026-12-12", word="Decided:")
    return grid(col(a + d + q) + b + col(e + none + rules), 3) + small(CREDIT, "padding: 0 4px")


def write(out):
    board(out, "UiTagPicture", "A picture for a tag: the tag manager, the menu, where it shows", 1530, OWNER,
          "2026-12-12: any tag can have a picture of yours; the recognised face stays, and shows when there is none. Drawn as built. Continued on board 231", body230, tone="ok", state="Agreed and built")
    board(out, "UiTagPicturePick", "A picture for a tag: choosing it, the square, changing and removing", 1840, OWNER,
          "2026-12-12: choosing the picture from an image or from the tag, and the square part of it. It may come from the library or from a file on disk; the app keeps its own small copy. Drawn as built", body231, w=4480, tone="ok", state="Agreed and built")
