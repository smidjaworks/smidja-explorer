# Boards 244 to 248: the tag manager in a wide window, four directions each drawn at 1,280, 1,920, 2,560 and
# 3,072 px of window (the owner, 2026-12-14: "still total shit", the tag list about 450 px of a 3,072 px window).
#   python -X utf8 design/scripts/tag_manager_widths.py design/canvas/project
from boardkit import *

OWNER = '"still total shit": on a large display the tag list is too narrow and the form beside it looks out of place (2026-12-14, a 3,826 px screen at 125 %)'

WIDTHS = [1280, 1920, 2560, 3072]
WIN_H = 960
PAD, GAP, RAIL = 8, 8, 228
MEASURE, LIST_MIN, LIST_XL = 820, 400, 560
# D, chosen 2026-12-14 with the owner's change: from the broad breakpoint (2,400 px of window) the list is a fixed
# compact column (column-xl) and the files take everything past the panel.
BROAD = 2400
CHOSEN_D = "the case with 3070 width should have smaller list of tags, and larger list of items"

ICONS = {"General": "tag", "Subject": "target", "Medium": "brush", "Person": "user", "Artist": "pencil", "Meta": "info",
         "Character": "mask", "Series": "book"}

# name, kind, applies to, other names, description, last added, files, suggested
TAGS = [("photo", "Medium", "Images", "photograph, real life", "A photograph of real people or things, not a drawing or a render.", "Dec 14", "4,812", "0"),
        ("cosplay", "General", "", "cosplayer, costume play", "A person dressed and made up as a character.", "Dec 14", "3,920", "211"),
        ("1girl", "General", "Images", "one girl, solo female", "", "Dec 14", "3,511", "0"),
        ("Genshin Impact", "Series", "", "genshin, 原神", "Characters, places and things from the game Genshin Impact.", "Dec 14", "2,204", "64"),
        ("long hair", "General", "", "very long hair", "Hair past the shoulders.", "Dec 13", "1,980", "37"),
        ("Yae Miko", "Character", "", "yae miko (genshin impact), 八重神子, Guuji Yae", "Pink hair, fox ears, the red and white clothes of a shrine maiden; often with a gohei or a fan.", "Dec 14", "1,204", "38"),
        ("Raiden Shogun", "Character", "", "raiden shogun (genshin impact), Ei, 雷電将軍", "A long purple braid, a violet kimono, a sword drawn from the chest.", "Dec 12", "1,022", "17"),
        ("Ganyu", "Character", "", "ganyu (genshin impact), 甘雨", "Blue hair with dark curled horns, a white and black outfit with a golden bell.", "Dec 14", "988", "25"),
        ("pink hair", "General", "", "", "", "Dec 14", "870", "41"),
        ("hsin-cosplay", "Artist", "", "hsin, hsin_cos", "A cosplayer; photos from her own shoots.", "Dec 11", "642", "0"),
        ("fox ears", "General", "", "kitsune ears, fox girl", "Fox ears, worn or drawn.", "Dec 14", "611", "12"),
        ("kimono", "Subject", "Images", "yukata, furisode", "A kimono or yukata as the main clothing.", "Dec 10", "590", "8"),
        ("outdoors", "General", "", "outside", "", "Dec 13", "544", "0"),
        ("Honkai: Star Rail", "Series", "", "star rail, HSR, 崩壊：スターレイル", "Characters from the game Honkai: Star Rail.", "Dec 9", "520", "9"),
        ("blue hair", "General", "", "", "", "Dec 14", "498", "22"),
        ("Kafka", "Character", "", "kafka (honkai: star rail)", "Dark red hair, round glasses on the head, a long coat.", "Dec 9", "301", "6"),
        ("studio lighting", "General", "Images", "softbox, studio shot", "Lit in a studio: a plain ground, soft even light.", "Dec 8", "288", "0"),
        ("portrait", "General", "", "bust, head shot", "The face and shoulders fill the picture.", "Dec 12", "250", "4"),
        ("Hoshilily", "Artist", "", "hoshilily cos", "", "Dec 6", "212", "0"),
        ("holding fan", "Subject", "", "folding fan, uchiwa", "", "Dec 7", "201", "3"),
        ("Nekokoyoshi", "Artist", "", "nekokoyoshi_cos", "", "Dec 5", "190", "0"),
        ("shrine maiden clothes", "Subject", "", "miko outfit, hakama", "The red hakama and white kosode of a shrine maiden.", "Dec 14", "166", "3"),
        ("favourite pose", "Meta", "", "", "Poses to draw from first.", "Dec 12", "75", "0"),
        ("Furina", "Character", "", "furina (genshin impact)", "", "Dec 3", "29", "2"),
        ("needs crop", "Meta", "", "", "", "Nov 30", "31", "0")]

CHOSEN = "Yae Miko"


# ---- the list ----

def lead(t):
    return J(f"h('span', {{width: 20, display: 'flex', justifyContent: 'center', flex: 'none'}}, {el('Icon', name=ICONS[t[1]], size=16)})")


def namecell(t):
    return {"text": J(f"h('span', {{display: 'flex', alignItems: 'center', gap: 8, minWidth: 0}}, {lead(t)}, "
                      f"h('span', {{overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap'}}, {json.dumps(t[0])}))")}


def count(n):
    return {"text": n, "mono": True, "align": "end"}


# key: (column, cell from a tag)
COLUMNS = {
    "n": ({"key": "n", "label": "Tag", "width": "minmax(18ch, 2fr)", "sortable": True}, namecell),
    "k": ({"key": "k", "label": "Kind", "width": "104px", "sortable": True}, lambda t: t[1]),
    "m": ({"key": "m", "label": "Applies to", "width": "96px", "sortable": True}, lambda t: t[2] or "Any file"),
    "o": ({"key": "o", "label": "Other names", "width": "minmax(0, 1.5fr)"}, lambda t: t[3]),
    "d": ({"key": "d", "label": "Description", "width": "minmax(0, 2fr)"}, lambda t: t[4]),
    "l": ({"key": "l", "label": "Last added", "width": "104px", "sortable": True}, lambda t: t[5]),
    "f": ({"key": "f", "label": "Files", "width": "72px", "align": "end", "mono": True, "sortable": True}, lambda t: count(t[6])),
    "s": ({"key": "s", "label": "Suggested", "width": "96px", "align": "end", "mono": True, "sortable": True}, lambda t: count(t[7])),
}

# The list's columns by the list's own width (a container query, the breakpoint tokens).
SETS = [(1800, "nkmodlfs"), (1100, "nkmodfs"), (640, "nkofs"), (0, "nfs")]


def keys_for(w):
    return next(k for at, k in SETS if w >= at)


# D as built: Last added needs a field the tag list does not have yet, so it is left out; in the three regions the
# list is the compact set whatever its width.
SETS_D = [(1100, "nkmodfs"), (640, "nkofs"), (0, "nfs")]
COMPACT = "nkfs"


def keys_d(w, three):
    return COMPACT if three else next(k for at, k in SETS_D if w >= at)


def taglist(w, n=len(TAGS), chosen=CHOSEN, ks=None):
    ks = ks or keys_for(w)
    cols = [dict(COLUMNS[k][0]) for k in ks]
    if ks == "nfs":
        cols[0]["width"] = "minmax(0, 1fr)"
    rows = [{"key": t[0], "cells": [COLUMNS[k][1](t) for k in ks]} for t in TAGS[:n]]
    return c("Table", st="display: flex", aria_label="Tags", columns=cols, rows=rows, chosen=chosen,
             sort={"key": "f", "dir": "descending"}, sticky=True)


def colnames(w, ks=None):
    return ", ".join(COLUMNS[k][0]["label"] for k in (ks or keys_for(w)))


# ---- the bar and the rail ----

def bar(attention=False):
    menus = c("MenuButton", st="display: flex", label="Kind: all tags", items=["All tags"]) \
        + c("MenuButton", st="display: flex", label="Files: any number", items=["Any number"])
    if attention:
        menus += c("MenuButton", st="display: flex", label="Needs attention: 84", items=["Alike names", "Other names to look at", "Ignored names", "On no file", "Used often, no description"])
    return div(btn("Back", icon="chevron-left") + c("Heading", st="display: block", level="2", title="Tag manager", count="2,431")
               + c("Field", st="display: block; flex: 1 1 240px; min-width: 0; max-width: 560px; margin-left: auto", search=True, aria_label="Find a tag",
                   placeholder="Find a tag or another name", key_hint="Ctrl K")
               + menus + btn("New tag", icon="plus", variant="plain"),
               f"{PANEL}; padding: 8px; display: flex; flex-wrap: wrap; align-items: center; gap: 8px")


def rail():
    kinds = [("All tags", "2,431"), ("Character", "412"), ("Series", "38"), ("Person", "9"), ("Artist", "164"), ("Medium", "6"),
             ("Subject", "220"), ("General", "1,540"), ("Meta", "42")]
    att = [("Alike names", "3"), ("Other names to look at", "12"), ("Ignored names", "19"), ("On no file", "9"), ("Used often, no description", "41")]
    rows = "".join(c("SidebarRow", label=a, count=b, current=a == "All tags") for a, b in kinds)
    arows = "".join(c("SidebarRow", label=a, count=b) for a, b in att)
    return div(c("Disclosure", rows, level="3", title="Kind", open=True) + c("Disclosure", arows, level="3", title="Needs attention", open=True),
               f"{PANEL}; flex: 0 0 {RAIL}px; padding: 8px; display: flex; flex-direction: column; gap: 1px; overflow: hidden")


def pane(inner, w=None, st=""):
    size = f"flex: 0 0 {w}px" if w else "flex: 1"
    return div(inner, f"{PANEL}; {size}; padding: 12px; display: flex; flex-direction: column; gap: 12px; min-width: 0; overflow: hidden; {st}")


# ---- the chosen tag ----

def picture_box():
    return div(c("Icon", st="display: inline-flex", name="mask", size=24),
               "flex: none; width: 72px; height: 72px; box-sizing: border-box; border-radius: 4px; background: var(--raised); display: flex; align-items: center; justify-content: center")


def tag_head():
    words = col(c("Field", label="Name", value=CHOSEN) + row(c("MenuButton", st="display: inline-flex", label="Choose a picture…", size="sm", items=["Choose a picture…"])), gap=8, st="flex: 1")
    return row(picture_box() + words, gap=12, st="align-items: flex-start")


def counts():
    return row(mute("On 1,204 files, 38 more suggested") + btn("Review 38 suggested", size="sm", variant="plain", st="display: inline-flex; flex: none; margin-left: auto"), gap=8, st="flex-wrap: wrap")


def kind_media():
    kind = col(mute("Kind") + row(c("MenuButton", st="display: inline-flex", value="Character", items=["Character"])), gap=4)
    media = col(mute("Applies to") + c("SegmentedControl", st="display: flex", aria_label="Applies to", options=["Any file", "Images", "Videos"], value="Any file"), gap=4)
    return row(kind + media, gap=24, st="align-items: flex-start; flex-wrap: wrap")


def names():
    chips = "".join(c("Chip", a, st="display: inline-flex") for a in ["yae miko (genshin impact)", "八重神子", "Guuji Yae"])
    return col(mute("Other names") + div(chips, "display: flex; flex-wrap: wrap; gap: 4px")
               + c("Field", aria_label="Add a name", placeholder="Add a name", icon="plus"), gap=6)


def description(rows=4):
    return c("Field", label="Description", multiline=True, rows=rows, value=TAGS[5][4],
             hint="What a picture with this tag shows. The description model suggests the tag from these words.")


def links():
    return col(mute("Links") + row(small("No links", "font-size: 13px; text-decoration: underline dotted; text-underline-offset: 3px")
                                   + btn("Add a link", size="sm", variant="plain", icon="plus"), gap=8), gap=4)


def relations():
    return c("RelationList", title="Appears with", items=[{"name": "Genshin Impact", "count": "1,180", "detail": "Series"},
                                                          {"name": "fox ears", "count": "602", "detail": "General"},
                                                          {"name": "cosplay", "count": "588", "detail": "General"}])


def fold(title, summary):
    return c("Disclosure", title=title, summary=summary, open=False)


def folds():
    return col(fold("Series", "Genshin Impact") + fold("Recognise by face", "Off")
               + fold("How it is scored", "From 1,204 examples, suggests from 58%") + fold("How it is suggested", "From descriptions, read by Qwen3 Embedding"), gap=4)


def actions():
    left = btn("Merge into another tag", size="sm") + btn("Show its files", size="sm", variant="quiet")
    danger = btn("Delete from 1,204 files", size="sm", variant="danger", icon="trash", st="display: inline-flex; flex: none; margin-left: auto")
    return row(left + danger, st="padding-top: 12px; border-top: 1px solid var(--line); flex-wrap: wrap")


def form_one(top=""):
    return col(top + tag_head() + counts() + kind_media() + names() + description() + links() + relations() + folds() + actions(),
               gap=16, st=f"max-width: {MEASURE}px")


def form_two():
    left = col(tag_head() + counts() + kind_media() + names() + description() + links(), gap=16)
    right = col(relations() + folds() + actions(), gap=16)
    return grid(left + right, "minmax(0, 1fr) minmax(0, 1fr)", 24, st=f"max-width: {MEASURE * 2 + 24}px")


def sheet_top():
    return row(c("Heading", st="display: block; flex: 1", level="2", title=CHOSEN, meta="Character")
               + small("Up and Down: the tag before and after")
               + iconbtn("close", "Close the tag (Esc)"), gap=8)


# ---- the third region: the tag's files ----

FILES = ["yae-miko_shrine_0412.jpg", "yae-miko_fan_0398.jpg", "hsin_yae_017.jpg", "yae-miko_0377.jpg", "yae_studio_12.jpg",
         "yae-miko_sakura_0350.jpg", "nekoko_yae_04.jpg", "yae-miko_0344.jpg", "yae-miko_night_0331.jpg", "hoshi_yae_22.jpg",
         "yae-miko_0318.jpg", "yae-miko_0302.jpg", "yae_garden_08.jpg", "yae-miko_0297.jpg", "yae-miko_0290.jpg", "hsin_yae_009.jpg",
         "yae-miko_0285.jpg", "yae-miko_0279.jpg", "yae_red_03.jpg", "yae-miko_0266.jpg"]


def files_region(w):
    per = max(3, (w - 24) // 180)
    tiles = "".join(c("GridTile", st="display: block; min-width: 0", ratio="3 / 4", tone=("var(--thumb-warm)" if i % 3 else "var(--thumb-cool)"),
                      name=f, title=f, medium="Photo") for i, f in enumerate(FILES[:per * 3]))
    top = row(c("Heading", st="display: block; flex: 1", level="2", title="Its files", count="1,204")
              + c("SegmentedControl", st="display: flex", aria_label="Which files", options=["On the tag 1,204", "Suggested 38"], value="On the tag 1,204")
              + btn("Show all", size="sm", variant="plain"), gap=8, st="flex-wrap: wrap")
    return top + grid(tiles, per, 12) + small("Newest first, as many rows as fit, scrolled like every grid; a double click or Enter opens the file in the viewer; Show all opens the files view filtered by the tag.")


# ---- the directions: widths at a window's width ----

def avail(W):
    """What the list and the panel share beside the rail."""
    return W - 2 * PAD - RAIL - GAP


def widths_a(W):
    lst = max(LIST_MIN, avail(W) - GAP - MEASURE)
    return {"rail": RAIL, "list": lst, "panel": avail(W) - GAP - lst}


def widths_b(W):
    share = 0.5 if W >= 1600 else 0.4
    lst = round((avail(W) - GAP) * share)
    return {"rail": RAIL, "list": lst, "panel": avail(W) - GAP - lst}


def widths_c(W):
    body = W - 2 * PAD
    sheet = min(MEASURE, (body - GAP) // 2)
    return {"list": body - GAP - sheet, "sheet": sheet}


def widths_d(W):
    if W < BROAD:
        return widths_a(W)
    a = avail(W)
    return {"rail": RAIL, "list": LIST_XL, "panel": MEASURE, "files": a - 2 * GAP - LIST_XL - MEASURE}


def widths_d_drawn(W):
    """D as first drawn: the list a quarter, at least 560 px."""
    if W < BROAD:
        return widths_a(W)
    a = avail(W)
    lst = max(LIST_XL, round(a * 0.25))
    return {"rail": RAIL, "list": lst, "panel": MEASURE, "files": a - 2 * GAP - lst - MEASURE}


def body_a(W):
    w = widths_a(W)
    return bar() + div(rail() + pane(taglist(w["list"]), w["list"]) + pane(form_one(), w["panel"]), "flex: 1; min-height: 0; display: flex; gap: 8px")


def body_b(W):
    w = widths_b(W)
    form = form_two() if w["panel"] >= 1100 else form_one()
    return bar() + div(rail() + pane(taglist(w["list"]), w["list"]) + pane(form, w["panel"]), "flex: 1; min-height: 0; display: flex; gap: 8px")


def body_c(W):
    w = widths_c(W)
    return bar(attention=True) + div(pane(taglist(w["list"]), w["list"]) + pane(form_one(sheet_top()), w["sheet"], "box-shadow: -1px 0 0 var(--line)"),
                                     "flex: 1; min-height: 0; display: flex; gap: 8px")


def body_d(W):
    w = widths_d(W)
    three = "files" in w
    third = pane(files_region(w["files"]), w["files"]) if three else ""
    return bar() + div(rail() + pane(taglist(w["list"], ks=keys_d(w["list"], three)), w["list"]) + pane(form_one(), w["panel"]) + third,
                       "flex: 1; min-height: 0; display: flex; gap: 8px")


def px(n):
    return f"{n:,} px"


def rules_a(W):
    w = widths_a(W)
    return [f"Rail {px(RAIL)}; list {px(w['list'])}; panel {px(w['panel'])}" + (" (the measure)" if w["panel"] == MEASURE else ", the rest under the measure"),
            f"List columns: {colnames(w['list'])}",
            "Panel: one column, at most the measure; never two or three",
            "Rule: panel = min(measure, what is left after a list of 400 px); the list takes the rest"]


def rules_b(W):
    w = widths_b(W)
    ratio = "1 : 1 (from 1,600 px of window)" if W >= 1600 else "2 : 3 (under 1,600 px of window)"
    return [f"Rail {px(RAIL)}; list {px(w['list'])}; panel {px(w['panel'])}: list to panel {ratio}",
            f"List columns: {colnames(w['list'])}",
            "Panel: " + ("two columns (the panel is 1,100 px or wider, the wide breakpoint)" if w["panel"] >= 1100 else "one column, at most the measure"),
            "Rule: a fixed share per window breakpoint; the panel's columns by its own width, as today"]


def rules_c(W):
    w = widths_c(W)
    return [f"No rail; table {px(w['list'])}; the tag docked at the right {px(w['sheet'])}" + (" (the measure)" if w["sheet"] == MEASURE else " (half the body, under the measure)"),
            f"Table columns: {colnames(w['list'])}",
            f"Closed (Esc or the cross): the table takes all {px(W - 2 * PAD)} and gains columns",
            "Kinds in the Kind menu, Needs attention a menu in the bar with its count"]


def rules_d(W):
    w = widths_d(W)
    if "files" not in w:
        return [f"Under 2,400 px of window (the broad breakpoint): as A. Rail {px(RAIL)}; list {px(w['list'])}; panel {px(w['panel'])}",
                f"List columns: {colnames(w['list'], keys_d(w['list'], False))} (Last added left out: the tag list has no such field yet)",
                "Panel: one column, at most the measure; no third region yet",
                "Rule: panel = min(measure, what is left after a list of 400 px); the list takes the rest"]
    return [f"Rail {px(RAIL)}; list {px(w['list'])} (column-xl, fixed); panel {px(MEASURE)} (the measure); its files {px(w['files'])}, the largest",
            f"List columns: {colnames(w['list'], COMPACT)}, the compact set",
            f"Its files: about {max(3, (w['files'] - 24) // 180)} tiles across at the tile size, scrolled; Show all opens the files view",
            "Rule: from 2,400 px of window: list column-xl, panel the measure, the files everything else"]


def frame(W, body, rules):
    return col(win_(W, body(W)) + div(numbered(f"{W:,} px", rules(W)), f"width: {W}px"), gap=8, st="flex: none")


def win_(W, body):
    return window(f"{W:,} px of window, {WIN_H} px high", ["pics", "Tag manager"], "Tag manager", body, w=W, h=WIN_H)


def direction(title, lead_, body, rules):
    return panel(head(title, lead_) + row("".join(frame(W, body, rules) for W in WIDTHS), gap=24, st="align-items: flex-start"), gap=12)


# ---- the note ----

def box(label_, w, scale, shade=False):
    bg = "var(--chip)" if shade else "var(--raised)"
    return div(small(f"{label_}<br>{w:,}", "font-size: 11px; line-height: 14px"),
               f"flex: 0 0 {w * scale:.0f}px; height: 44px; box-sizing: border-box; border-radius: 3px; background: {bg}; box-shadow: inset 0 0 0 1px var(--line); padding: 4px 6px; overflow: hidden; min-width: 0")


NAMES = {"rail": "Rail", "list": "List", "panel": "Tag", "sheet": "Tag, docked", "files": "Its files"}


def widthmap(fn, W, scale=0.125):
    w = fn(W)
    boxes = "".join(box(NAMES[k], v, scale, k in ("panel", "sheet")) for k, v in w.items())
    return col(small(f"{W:,}") + div(boxes, f"display: flex; gap: 1px; width: {W * scale:.0f}px"), gap=2, st="flex: none")


def maprow(name, fn):
    return row(text(name, "font-weight: 600; width: 220px; flex: none") + row("".join(widthmap(fn, W) for W in WIDTHS), gap=24, st="align-items: flex-end"),
               gap=16, st="align-items: flex-end")


def today(W):
    body = W - 2 * PAD
    lst = min(LIST_XL, max(LIST_MIN, round(body * 0.25)))
    return {"rail": RAIL, "list": lst, "panel": avail(W) - GAP - lst}


DIRECTIONS = [
    ("A. The list grows, the tag stays at a reading width", "Board 245",
     "The panel stops at the measure (820 px), one column; every pixel past that goes to the list, which gains columns by its own width: Kind and Other names from 640 px, Applies to and Description from 1,100, Last added from 1,800.",
     "The list is the part that gets better with room: more names whole, more to read without choosing a tag. The form never stretches. The panel's two and three column layouts go away: less code.",
     "At 3,072 px the list is very wide (about 2,000 px); the Description column is an excerpt. Last added needs a new field in the tag list."),
    ("B. List and tag share the width", "Board 246",
     "A fixed share per window breakpoint: 2 : 3 under 1,600 px, 1 : 1 from 1,600 px. Both grow; the panel's form goes into two columns from 1,100 px of panel, as today.",
     "Simple to say and to build; looks balanced; the panel keeps its two-column layout.",
     "Neither side is at its best: the list never reaches the width for all its columns, and the two-column form is the wide, sparse panel the owner disliked."),
    ("C. The table first, the tag docked beside it", "Board 247",
     "No rail: the kinds go into the Kind menu, Needs attention becomes a menu in the bar. The table takes the window; the chosen tag opens docked at the right, the measure wide, with a cross; Esc closes it and the table takes all the width.",
     "The widest table; reads like Explorer's details with its preview pane; the tag is out of the way while sorting and comparing.",
     "The kinds' counts and the Needs attention lines are a click away instead of always in view; a new habit (open, close) for a page used every day; at 1,280 px the table is half the window."),
    ("D. List, tag, and the tag's files (chosen)", "Board 248",
     "As A under 2,400 px of window. From 2,400 px a third region: the chosen tag's files and its suggested files as tiles, newest first. Chosen with the owner's change: the list a fixed compact column (560 px: Tag, Kind, Files, Suggested), the panel the measure, the files everything else.",
     "Uses a very wide window for what a reference library is about, the pictures: you see what the tag means while editing it.",
     "The list stays narrow-ish (560 to 700 px), so the owner's complaint is only half met; loading thumbnails for every tag chosen costs; the files are already one click away (Show its files)."),
]

CHOSEN_WHY = ["Under 2,400 px of window it is A: the panel one column at the measure, the list takes the rest and gains columns by its own width (Kind and Other names from 640 px, Applies to and Description from 1,100). Last added is left out until the tag list has the field.",
              "From 2,400 px (the broad breakpoint, moved there from 1,800): the list is a fixed compact column, column-xl (560 px), with Tag, Kind, Files and Suggested; the panel the measure (820 px); the chosen tag's files take everything else.",
              "At 3,072 px: list 560, tag 820, its files 1,424 px, the largest of the three (drawn: list 705, files 1,279).",
              "The files: On the tag and Suggested, each with its count, in a SegmentedControl; Show all opens the files view filtered by the tag; the grid is the one every result screen uses, its tiles at the tile size, read as they come on screen; NSFW files follow the same filter as every grid.",
              "The panel's two and three column layouts of board 243 (frames 5 to 7) are gone."]

PROBLEM = ("On a large display the tag list keeps to 400 to 560 px while the window is about 3,072 px, so the list cuts names and shows two counts, and the chosen tag's form spreads into wide sparse columns beside it.")

WHY = ["A. It answers the owner's words directly: the list is what grows, so on a 3,072 px window the tags read with their kind, other names, where they apply and what they mean, and many can be compared without choosing each one.",
       "The form stays one column at the measure everywhere, as in Review and the file log; it never looks stretched or out of place, and the panel's two and three column layouts (and their breakpoints) are removed.",
       "It needs no new component: the same Table with columns by its own width (a container query on the breakpoint tokens), the same panel. Kind, Applies to, Other names and Description are in the tag list's data already; Last added is the only new field and can come later.",
       "D can be added on top of A later if a third region is wanted; C changes the page's habits more than the problem asks."]


def body_note():
    tbl = table(["Direction", "What changes", "For", "Against"], [(f"{t} ({b})", w, p, a) for t, b, w, p, a in DIRECTIONS],
                "The four directions", widths=["260px", "minmax(0, 1.4fr)", "minmax(0, 1fr)", "minmax(0, 1fr)"])
    maps = col(cap("The widths at each window, an eighth of their size (the tag shaded)")
               + maprow("Today (board 243)", today) + maprow("A. The list grows", widths_a) + maprow("B. Shared 2 : 3, then 1 : 1", widths_b)
               + maprow("C. Table first, tag docked", widths_c) + maprow("D as first drawn", widths_d_drawn)
               + maprow("D, chosen: list compact, files larger", widths_d), gap=12)
    chosen = panel(cap("Chosen 2026-12-14: D, with the owner's change") + text(f"The owner: \u201c{CHOSEN_D}\u201d.")
                   + "".join(text(f"{num(i + 1)} {t}") for i, t in enumerate(CHOSEN_WHY)), gap=6, st="border: 1px solid var(--ok)")
    rec = panel(cap("Recommended before the choice: A, the list grows and the tag stays at a reading width") + "".join(text(f"{num(i + 1)} {t}") for i, t in enumerate(WHY)),
                gap=6, st="border: 1px dashed var(--line)")
    common = numbered("The same in every direction", [
        "Windows are drawn at their true widths: 1,280, 1,920, 2,560 and 3,072 px (the owner's 3,826 px screen at 125 %); heights cut to 960 px to save room.",
        "The data is a cosplay and game library like the owner's: photo, Yae Miko, Ganyu, hsin-cosplay; Yae Miko is chosen.",
        "Breakpoint tokens: narrow 640, medium 900, wide 1,100, broad 2,400 (1,800 when these were drawn; moved for D); sizes: rail 228, column-lg 400, column-xl 560, measure 820.",
        "The list's columns follow the list's own width in every direction: under 640 px Tag, Files, Suggested; from 640 Kind and Other names; from 1,100 Applies to and Description; from 1,800 Last added.",
        "Only existing components: Table, SidebarRow, Disclosure, Field, MenuButton, SegmentedControl, Chip, RelationList, Button, Heading, GridTile."])
    intro = panel(head("Tag manager widths: four directions for a large display", PROBLEM)
                  + mute("Each direction is drawn at the same four widths on its own board, one under the other, so a width can be compared down the page. Pick by recommendation, or name another.", "max-width: 980px"))
    return intro + panel(tbl) + grid(panel(maps) + col(chosen + rec + common, gap=8), "minmax(0, 1.25fr) minmax(0, 1fr)", 16)


BOARD_W = sum(WIDTHS) + 24 * 3 + 2 * 12 + 2 * 8 + 16
BOARD_H = WIN_H + 520

BOARDS = [
    ("UiTagWidthsNote", "244 Tag manager widths: the problem, four directions, D chosen", 2200, 2960, body_note),
    ("UiTagWidthsGrow", "245 Tag manager widths A: the list grows, the tag at a reading width", BOARD_H, BOARD_W,
     lambda: direction("A. The list grows, the tag stays at a reading width", DIRECTIONS[0][2], body_a, rules_a)),
    ("UiTagWidthsShare", "246 Tag manager widths B: list and tag share the width", BOARD_H, BOARD_W,
     lambda: direction("B. List and tag share the width", DIRECTIONS[1][2], body_b, rules_b)),
    ("UiTagWidthsDock", "247 Tag manager widths C: the table first, the tag docked beside it", BOARD_H, BOARD_W,
     lambda: direction("C. The table first, the tag docked beside it", DIRECTIONS[2][2], body_c, rules_c)),
    ("UiTagWidthsFiles", "248 Tag manager widths D: list, tag and the tag's files", BOARD_H, BOARD_W,
     lambda: direction("D. List, tag, and the tag's files: chosen, the list compact and the files larger", DIRECTIONS[3][2], body_d, rules_d)),
]


DECIDED = "2026-12-14: the owner chose D, with the tag list smaller and the files larger in the three regions (board 248)"


def write(out):
    for stem, title, h, w, body in BOARDS:
        if stem in ("UiTagWidthsNote", "UiTagWidthsFiles"):
            board(out, stem, title.split(" ", 1)[1], h, OWNER + f" / 2026-12-14: \"{CHOSEN_D}\"", DECIDED + "; built", body, w=w, tone="ok",
                  state="Decided and built")
        else:
            board(out, stem, title.split(" ", 1)[1], h, OWNER, "2026-12-14: drawn for the comparison; D chosen (board 248)", body, w=w,
                  tone="idle", state="Not chosen")
