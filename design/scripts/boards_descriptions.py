# Boards 235 to 239: the Descriptions tab looked at again, three ways it could be, and the one agreed (239).
import re

from boardkit import *

OWNER = '"we should take a deeper look at the descriptions page, it could use an improvement, or add two modes: the current lines mode and maybe a card mode or something; think and come up with options"'
W, H = 1440, 900

# The text a description model would write of each picture: what, when, what it names.
DESC = {
    "arabian": ("A grey Arabian horse stands in a courtyard, saddled with a high red saddle and a tasselled blanket, one foreleg raised. Behind it are a low wall, palms and the pale towers of a town; a second horse waits in the shade at the right. Drawn in pen and brown wash with white for the light, inside a drawn frame with corner ornaments.",
                "a saddled horse", "a courtyard in a hot country", "pen, brown wash, white heightening", "0", "11 Dec 21:44"),
    "degas": ("A rider in a top hat sits on a standing horse, both turned to the right. The horse's head and neck are worked out in black chalk with strong hatching, while the rider is only an outline, one arm on the thigh. Quick, searching lines show where the legs were tried twice.",
              "a horse and its rider", "none, bare paper", "black chalk study", "1", "11 Dec 21:40"),
    "fair": ("A crowd of horses, greys, chestnuts and blacks, trots past a fence at a fair, led by a few riders in blue smocks. The sky is bright with large white clouds. The horses' necks and legs make one rhythm from left to right. Watercolour with fine pen lines.",
             "horses led from a fair", "an open field by a fence", "watercolour and pen", "4", "11 Dec 20:02"),
    "saddled": ("A thin horse stands in profile to the left with its head lowered, carrying a wooden saddle with a high back and long straps. Light pencil lines with a little grey wash at the head; the paper is stained brown along the right edge.",
                "a saddled horse in profile", "none, stained paper", "pencil and wash", "0", "10 Dec 18:11"),
    "mound": ("A heavy working horse seen from behind stands on a low mound, its head down and its tail yellow against the grey coat. Grass at its feet and the date 1655 under it. Black chalk with grey and yellow wash.",
              "a working horse from behind", "a grassy mound", "chalk and wash", "0", "10 Dec 17:30"),
    "delacroix": ("A horse in profile to the left drawn in a few brown pen lines: the neck arched, the hindquarters cut off by the edge of the idea, the hind legs never drawn. One long line under it stands for the ground.",
                  "a horse, unfinished", "none, bare paper", "pen and brown ink", "0", "9 Dec 09:12"),
    "manhorse": ("A full suit of armour for a man and his horse stands on a wooden platform in a museum hall, red plumes on the helmet and the horse's head. Two large tapestries and crossed weapons hang on the stone walls; a second, smaller suit stands in a case at the right.",
                 "armour for a man and a horse", "a museum hall", "photograph", "0", "9 Dec 08:50"),
}
KEYS = list(DESC)
WORD = "horse"


def marked(k, **p):
    t = DESC[k][0]
    marks = [{"start": m.start(), "end": m.end()} for m in re.finditer(WORD, t, re.I)]
    return t, marks


def mk(k):
    t, marks = marked(k)
    return c("Marked", st="display: inline", text=t, marks=marks)


def clamp(inner, n, st=""):
    return div(inner, f"display: -webkit-box; -webkit-box-orient: vertical; -webkit-line-clamp: {n}; overflow: hidden; {st}")


def ell(t, st=""):
    return f'<span style="overflow: hidden; text-overflow: ellipsis; white-space: nowrap; min-width: 0; {st}">{esc(t)}</span>'


def topbar(view, views="Lines,Rows"):
    one = row(c("Heading", st="display: block; flex: none", level="1", title="Descriptions")
              + c("Field", st="display: block; flex: 0 1 320px; min-width: 200px", search=True, aria_label="Search the descriptions", value="horse", key_hint="Ctrl F")
              + c("SegmentedControl", st="display: inline-flex; flex: none", options="Words,Meaning", value="Words", aria_label="Search by")
              + c("MenuButton", st="display: flex; flex: none", label="Filter", icon="layers", items=["Model", "Described", "Folder", "Show"])
              + c("MenuButton", st="display: flex; flex: none", label="Best match", items=["Best match", "Newest", "Name"], aria_label="Sort by") + div("", "flex: 1")
              + (c("SegmentedControl", st="display: inline-flex; flex: none", options=views, value=view, aria_label="View") if views else ""), gap=8)
    two = row(c("Chip", "The last 7 days", st="display: inline-flex; flex: none", variant="filter", on_remove=J("() => {}"), remove_label="Any time") + mute('7 of 110 descriptions have "horse"') + div("", "flex: 1")
              + c("KeyHints", st="display: block; flex: none", aria_label="Keys of the descriptions", items=[{"keys": ["↑", "↓"], "text": "Choose"}, {"keys": ["Enter"], "text": "Read"}, {"keys": ["F2"], "text": "Edit"}]), gap=8, st="min-height: 24px")
    return one + two


def tab(label, body, **k):
    return window(label, ["Refs", "Descriptions"], "Descriptions", div(body, f"{PANEL}; flex: 1; min-height: 0; padding: 14px 16px; display: flex; flex-direction: column; gap: 10px; overflow: hidden"), w=W, h=H, **k)


def fields(k, n=4):
    d = DESC[k]
    return c("PropertyList", items=[{"label": a, "value": b} for a, b in [("Subject", d[1]), ("Setting", d[2]), ("Style", d[3]), ("People", d[4])][:n]])


def actions(size="sm", opened=True):
    return row((btn("Open", size=size, variant="primary") if opened else "") + btn("Edit", size=size) + btn("Describe again", size=size, variant="plain") + btn("Copy", size=size, variant="plain"), gap=8, st="flex-wrap: wrap")


def made(k):
    return small(f"Made by Qwen3.5-2B · {DESC[k][5]}")


def suggests(tags):
    return row(small("Tags it suggests") + "".join(c("Chip", t, st="display: inline-flex", variant="suggested", press_icon="check", on_click=J("() => {}")) for t in tags), gap=6, st="flex-wrap: wrap")


def sidepanel(k):
    return div(c("GridTile", src=src(k), ratio="4 / 3", title=fname(k)) + c("Heading", level="2", title=fname(k), meta=folder(k))
               + div(mk(k), "") + fields(k) + made(k) + actions(), "box-sizing: border-box; flex: 0 0 340px; padding: 12px; border-radius: 10px; background: var(--raised); display: flex; flex-direction: column; gap: 10px; overflow: hidden")


# ---- 235 today, what is weak, the options against each other -----------------------------------------------------

def today():
    cols = [{"key": "p", "label": "", "width": "40px"}, {"key": "n", "label": "Name", "width": "minmax(0, 1fr)"}, {"key": "d", "label": "Description", "width": "minmax(0, 2.6fr)"},
            {"key": "f", "label": "Folder", "width": "minmax(0, 0.9fr)"}, {"key": "m", "label": "Model", "width": "110px"}, {"key": "w", "label": "Described", "width": "110px", "align": "end", "mono": True}]
    rows = []
    for k in KEYS:
        t, marks = marked(k)
        rows.append({"key": k, "cells": [{"text": el("GridTile", src=src(k), height=24)}, fname(k), {"text": el("Marked", text=t, marks=marks)}, folder(k), "Qwen3.5-2B", {"text": DESC[k][5], "mono": True, "align": "end"}]})
    head1 = c("Heading", "What the description model wrote of each picture: 110 of the 110 images. Search the words, or a sentence by its meaning.", level="1", title="Descriptions", count="110")
    r1 = row(c("Field", st="display: block; flex: 0 1 560px", search=True, size="lg", aria_label="Search the descriptions", value="horse", key_hint="Ctrl F")
             + c("SegmentedControl", st="display: inline-flex", options="Words,Meaning", value="Words", aria_label="Search by") + c("SegmentedControl", st="display: inline-flex", options="Best match,Newest,Name", value="Best match", aria_label="Sort by"))
    r2 = row("".join(c("MenuButton", st="display: flex", label=a, value=b, items=[b]) for a, b in [("Model", "All models"), ("Described", "The last 7 days"), ("Folder", "All library folders"), ("Show", "Described")]) + div("", "flex: 1") + mute('7 descriptions with "horse"'))
    body = head1 + r1 + r2 + div(div(c("Table", st="display: flex", aria_label="Descriptions", columns=cols, rows=rows, chosen="arabian"), "flex: 1; min-width: 0") + sidepanel("arabian"), "flex: 1; min-height: 0; display: flex; gap: 12px; align-items: flex-start")
    return tab("Today, at 1,440 px", body)


def body235():
    weak = numbered("What is weak today", [
        "The pictures are 24 px high. A list of what pictures show hides the pictures.",
        "A description is about 300 characters; a line has room for some 65 of them. Four fifths is cut, and the word you searched for is often in the cut part, so the line does not show why it was found.",
        "Reading means looking away: the list at the left, the text at the far right, one at a time. The eye goes across the window for each.",
        "Four rows of heading and controls come before the first picture: about 190 px, a fifth of the window. The four menus are set rarely, and take the widest row.",
        "Name, Folder, Model and Described take more than half of the line's width, though the same model wrote nearly all of them, and names like IMG_2231 say nothing.",
        "What works and stays: the words marked, Words and Meaning, picking many rows, Edit in place, the tags a sentence suggests, the ways in."])
    cmp_ = panel(head("The three options", "Each drawn at 1,440 by 900 with the same search.") + table(["", "Today", "A. Lines and Cards (236)", "B. Reading (237)", "C. Rows (238)"], [
        ["Pictures on a screen", "About 17, at 24 px", "3 cards whole and 3 in part, at 300 px", "1 large, the next in a strip", "6, at 144 × 108; 4 with one opened"],
        ["Text you can read without a press", "A fifth of each", "Three quarters of each", "The whole of one", "Nearly all of each, the chosen one whole"],
        ["Good for", "Finding a file by name or date", "Recognising a picture, then its text", "Reading, correcting, one after another", "Comparing what was written; checking a model's work"],
        ["Weak at", "Reading", "Text in a narrow column, 45 characters a line", "Overview: which is next?", "Fewer on a screen than lines"],
        ["Like what is there", "Table", "Browse's Cards (board 115)", "The viewer and its strip", "Nothing yet: a new row"],
        ["Work", "", "Medium: the cards, in a window of rows as in Browse", "Medium: one new screen of known parts", "Small to medium: one row, the side panel goes"]],
        "The options compared", ["150px", "minmax(0, 0.8fr)", "minmax(0, 1fr)", "minmax(0, 1fr)", "minmax(0, 1fr)"]))
    rec = panel(head("The outcome: A and B together, on board 239", "The owner, 2026-12-12: Lines and Cards, and the viewing part too. What was recommended before that is kept below.") + c("Heading", level="3", flush=True, title="Recommended before: C, with today's lines kept beside it, and B behind Enter") + col(
        text('<span style="font-weight: 600">C is the tab as it opens.</span> The tab is there to read what was written and to find by it. Its row is the only one that shows the picture and nearly the whole text together, in lines long enough to read (about 100 characters).')
        + text('<span style="font-weight: 600">Lines stays as the second view.</span> It is the owner\'s first idea of two modes: dense, sorted by name or date, for thousands at once. It gains 40 px pictures and the place in the text where the word was found.')
        + text('<span style="font-weight: 600">B comes second, as what Enter does</span> in either view, in place of the look-only viewer: the large picture with the whole text, walked by the arrow keys, for correcting a model\'s work. It can be built later; C is whole without it.')
        + text('<span style="font-weight: 600">Not Cards here.</span> In Browse a card has three short facts. Here it has a paragraph, and a paragraph in a 300 px column is slow to read and makes cards of uneven worth. Who wants large pictures first has Browse\'s Cards, or B.'), gap=8), st="border: 2px solid var(--accent)")
    shared = numbered("In every option", [
        "One row of controls in place of three: the name of the tab, the search, Words or Meaning, Filter, the order, the view. The first picture starts 100 px higher.",
        "Filter holds Model, Described, Folder and Show, each with its choice; a filter that is set shows as a chip under the search, with a cross. The count stands beside it, and the sentence of introduction goes to the empty tab.",
        "The text shown starts where it helps: with words searched, the lines around the first match, with … before them; else the beginning.",
        "Folder, model and date are one quiet line; the model is named only when the list has more than one.",
        "Meaning keeps its strip of tags like the sentence, and shows how alike each one is on the picture, as Find similar does.",
        "The states (not described yet, could not be described, earlier model), picking many, the menu and the ways in stay as boards 96 and 135 have them."])
    q = questions([
        ("Which one?", "C was recommended; the owner chose A and B together (board 239)."),
        ("One row of controls in all of them?", "yes: it can be built first, by itself, and helps today's lines as much."),
        ("The side panel?", "it goes, now that Reading is behind Enter: weighed on board 239."),
        ("Is the view kept?", "yes, for the tab, as the search's own choices are."),
        ("The same rows elsewhere?", "later, if they prove good: search results with text, and Review of descriptions, would take the same row.")])
    return grid(today() + col(weak + cmp_), "1448px minmax(0, 1fr)") + grid(col(rec + q) + shared, 2) + small(CREDIT + " The descriptions are written for the boards.", "padding: 0 4px")


# ---- 236 A: Lines and Cards --------------------------------------------------------------------------------------

def card(k, chosen=False):
    t, marks = marked(k)
    inner = (c("GridTile", src=src(k), ratio="4 / 3", title=fname(k)) + div(ell(fname(k), "font-weight: 600"), "display: flex; min-width: 0")
             + clamp(mk(k), 5) + small(f"{folder(k)} · {DESC[k][5]}"))
    ring = "outline: 3px solid var(--accent); " if chosen else ""
    return div(c("Card", inner, st="display: block", aria_label=fname(k)), f"min-width: 0; border-radius: 8px; {ring}")


def lines(n=7):
    cols = [{"key": "p", "label": "", "width": "56px"}, {"key": "n", "label": "Name", "width": "220px"}, {"key": "d", "label": "Description", "width": "minmax(0, 1fr)"}, {"key": "w", "label": "Described", "width": "100px", "align": "end", "mono": True}]
    rows = []
    for k in KEYS[:n]:
        t, marks = marked(k)
        s = max(0, marks[0]["start"] - 30) if marks and marks[0]["start"] > 60 else 0
        s = t.rfind(" ", 0, s) + 1 if s else 0
        cutt = ("… " if s else "") + t[s:]
        d = [{"start": m.start(), "end": m.end()} for m in re.finditer(WORD, cutt, re.I)]
        rows.append({"key": k, "cells": [{"text": el("GridTile", src=src(k), height=40)}, fname(k), {"text": J(f"h('span', {{display: '-webkit-box', WebkitBoxOrient: 'vertical', WebkitLineClamp: 2, overflow: 'hidden', whiteSpace: 'normal'}}, {el('Marked', text=cutt, marks=d)})")}, {"text": DESC[k][5], "mono": True, "align": "end"}]})
    return c("Table", st="display: flex", aria_label="Descriptions", columns=cols, rows=rows, chosen="arabian", row_height=52, wrap=True)


def body236():
    cards = div("".join(card(k, k == "arabian") for k in KEYS[:6]), "flex: 1; min-width: 0; display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 12px; align-content: start; align-items: start; padding: 3px; overflow: hidden")
    w1 = tab("Cards: Browse's card with the text in place of the facts", topbar("Cards", "Lines,Cards") + div(cards + sidepanel("arabian"), "flex: 1; min-height: 0; display: flex; gap: 12px; align-items: flex-start"))
    w2 = tab("Lines: today's list, with larger pictures and two lines of text", topbar("Lines", "Lines,Cards") + div(div(lines(), "flex: 1; min-width: 0") + sidepanel("arabian"), "flex: 1; min-height: 0; display: flex; gap: 12px; align-items: flex-start"))
    rules = numbered("How it works", [
        "View, at the end of the row: Lines, Cards. Cards is Browse's (board 115): the same Card, gaps, ring of a picked card and keys; the tile size slider sizes them, through View's menu.",
        "A card: the picture, the name, up to five lines of the text with the words marked, then the folder and the date. The cards of a row are as high as the highest.",
        "The side panel stays in both views with the whole text, the fields and what can be done; the arrows move through the cards as in the grid.",
        "Lines: pictures at 40 px, two lines of text that start at the word found, the model's column gone unless there are several, the folder in the row's tooltip and the panel."])
    good = numbered("For and against", [
        "For: it is the owner's own idea, and it looks like Browse at once. The pictures are large enough to recognise.",
        "Against: three or four on a screen, and the end of each text is still cut; the column is about 45 characters wide, so it is slow to read.",
        "Against: the picture is now shown twice, in the card and in the side panel, and the whole text is still across the window.",
        "Work: medium. CardsView and its windowed rows can be used; the text of a whole row must be read with it."])
    return grid(w1 + w2, 2) + grid(rules + good, 2) + small(CREDIT, "padding: 0 4px")


# ---- 237 B: Reading ----------------------------------------------------------------------------------------------

def strip(cur):
    tiles = "".join(div(c("GridTile", src=src(k), height=64, title=fname(k), state="selected" if k == cur else None), f"width: {round(64 * min(max(ratio(k), .75), 1.6))}px; flex: none") for k in KEYS)
    return row(iconbtn("arrow-left", "The one before") + div(tiles, "display: flex; gap: 8px; padding: 4px; min-width: 0") + iconbtn("arrow-right", "The next one"), gap=8, st="justify-content: center; flex: none")


def reading(k, edit=False):
    w, h = PICS[k][1], PICS[k][2]
    pic = div(f'<img src="{src(k)}" alt="" style="display: block; max-width: 100%; max-height: 100%; width: {"100%" if w > h else "auto"}; height: {"auto" if w > h else "100%"}; border-radius: 6px">',
              "flex: 1 1 0; min-width: 0; height: 100%; display: flex; align-items: center; justify-content: center; background: var(--raised); border-radius: 10px; padding: 12px; box-sizing: border-box")
    if edit:
        body = c("Field", multiline=True, rows=8, aria_label="Description", value=DESC[k][0], hint="Your words are shown and searched in place of the model's. The model's stay under Earlier.") + row(btn("Save and go on", size="sm", variant="primary") + btn("Save", size="sm") + btn("Cancel", size="sm", variant="plain"))
    else:
        body = div(mk(k), "font-size: 17px; line-height: 28px") + fields(k) + suggests(["horse", "courtyard", "saddle"]) + made(k) + actions(opened=True)
    txt = div(row(c("Heading", st="display: block; flex: 1; min-width: 0", level="2", title=fname(k)) + c("MenuButton", st="display: inline-flex", variant="plain", size="sm", icon="chevron-down", icon_only=True, aria_label="More", items=["Copy"])) + mute(folder(k)) + body,
              "flex: 0 0 520px; display: flex; flex-direction: column; gap: 14px; overflow: hidden")
    top = row(btn("Back to the list", variant="plain", size="sm", icon="arrow-left") + div("", "flex: 1") + text(f"{KEYS.index(k) + 1} of 7", "font-weight: 600") + mute('with "horse", of the last 7 days, best match first') + div("", "flex: 1")
              + c("KeyHints", st="display: block", aria_label="Keys", items=[{"keys": ["←", "→"], "text": "Before, next"}, {"keys": ["F2"], "text": "Edit"}, {"keys": ["Esc"], "text": "Back"}]))
    return top + div(pic + txt, "flex: 1; min-height: 0; display: flex; gap: 24px") + strip(k)


def body237():
    w1 = tab("Reading: the picture large, the whole text beside it, the next one a key away", reading("arabian"))
    w2 = tab("F2: your words in place of the model's, and on to the next", reading("degas", True))
    rules = numbered("How it works", [
        "A view of the tab in place of the list: Enter or a double click on a row opens it, Esc goes back to the same row. It keeps the search, the filters and the order.",
        "The arrows, or J and K, show the one before and the next; the strip under it is the viewer's, with the ones around.",
        "The text is 17 px on 28, in a column of 520 px: about 65 characters a line, the width a page has.",
        "F2 edits in place. Save and go on (Ctrl Enter) saves and opens the next one for editing: correcting a hundred is a hundred short steps.",
        "A long text scrolls in its own column, by Page Down too; the picture stays.",
        "Open goes to the viewer, for zoom and tags. Today Enter opens the look-only viewer; that stays one press further."])
    good = numbered("For and against", [
        "For: the only one where a text is read in comfort, with the picture large enough to check each word against it.",
        "For: correcting a model's work gets a place. Today it is a small field in the side panel.",
        "Against: it is no list. Finding, comparing and picking many still need one beside it, so it does not stand alone.",
        "Against: it is near the viewer, which has the description in its panel. It earns its place by the text's size, the order of the search and editing one after another.",
        "Work: medium. The strip, the fields and the edit exist; the screen and its keys are new."])
    return grid(w1 + w2, 2) + grid(rules + good, 2) + small(CREDIT, "padding: 0 4px")


# ---- 238 C: Rows -------------------------------------------------------------------------------------------------

def drow(k, open_=False, n=3):
    pw = 208 if open_ else 144
    pic = div(c("GridTile", src=src(k), ratio="4 / 3", title=fname(k)), f"flex: 0 0 {pw}px")
    title = row(ell(fname(k), "font-weight: 600") + div("", "flex: 1") + small(f"{folder(k)} · {DESC[k][5]}", "flex: none"), gap=8)
    if open_:
        right = title + div(mk(k), "font-size: 15px; line-height: 24px; max-width: 820px") + grid(fields(k) + col(suggests(["courtyard", "saddle"]) + made(k), gap=8), 2, 24) + actions()
    else:
        right = title + clamp(mk(k), n, "font-size: 14px; line-height: 22px; max-width: 780px") + small(" · ".join(x for x in (DESC[k][1], DESC[k][3]) if x))
    bg = "background: var(--raised); box-shadow: inset 3px 0 0 var(--accent); " if open_ else ""
    return div(pic + col(right, gap=10 if open_ else 4, st="flex: 1"), f"box-sizing: border-box; display: flex; gap: 16px; align-items: flex-start; padding: {12 if open_ else 8}px 12px; border-radius: 8px; {bg}")


def body238():
    w1 = tab("Rows: the picture and nearly the whole text; the chosen row opens where it is", topbar("Rows") + div("".join(drow(k, k == "arabian") for k in KEYS), "flex: 1; min-height: 0; display: flex; flex-direction: column; gap: 2px; overflow: hidden"))
    w2 = tab("Lines, the second view: today's list with larger pictures, from the same switch", topbar("Lines") + div(div(lines(), "flex: 1; min-width: 0") + sidepanel("arabian"), "flex: 1; min-height: 0; display: flex; gap: 12px; align-items: flex-start"))
    menu = panel(cap("Filter, opened") + div(c("Menu", aria_label="Filter", items=[
        {"label": "Model: all models", "items": ["All models"]}, {"label": "Described: the last 7 days", "items": ["Any time"]}, {"label": "Folder: all library folders", "items": ["All library folders"]}, {"label": "Show: described", "items": ["Described"]}, "-", {"label": "Clear the filters"}]), "width: 280px")
        + small("The four menus of today in one. What is set shows as a chip under the search."), st="flex: none")
    states = panel(cap("The same row where there is no text") + div(div(c("GridTile", src=src("glass"), ratio="4 / 3", title=fname("glass")), "flex: 0 0 144px") + col(text(fname("glass"), "font-weight: 600") + mute("Not described yet") + row(btn("Describe", size="sm")), gap=6), "display: flex; gap: 16px; align-items: flex-start")
                   + div(div(c("GridTile", src=src("street"), ratio="4 / 3", title=fname("street")), "flex: 0 0 144px") + col(text(fname("street"), "font-weight: 600") + c("Status", "Could not be described", st="display: flex", tone="danger", detail="The model gave no answer twice") + row(btn("Try again", size="sm")), gap=6), "display: flex; gap: 16px; align-items: flex-start"))
    rules = numbered("How it works", [
        "View: Rows, Lines. Rows is how the tab opens.",
        "A row: the picture at 144 by 108, the name with the folder and the date at the right, three lines of text at 14 px, then the subject and the style in a quiet line. Three lines of about 105 characters hold most texts whole.",
        "The chosen row opens where it is: the picture larger, the whole text at 15 px, the fields, the tags it suggests, and Open, Edit, Describe again, Copy. So the side panel goes, and the text has the window's width.",
        "Up and Down move the choice and the opened row with it; the list stays still under the pointer, the opened row grows downwards. Space closes it, for moving fast.",
        "Ctrl and Shift pick many, as today; the bar for the picked is the same. With several picked no row is open.",
        "F2 edits in the opened row. Enter opens Reading when B is built, the viewer until then.",
        "Under 900 px the date goes under the name and the picture is 96 px wide."])
    good = numbered("For and against", [
        "For: the picture and its text are read in one look, down the page, without a press.",
        "For: the word found is seen in its sentence, and a model's habits show when ten texts stand under one another.",
        "For: no side panel, so the same thing is not drawn twice.",
        "Against: six on a screen, four with one opened, where the lines have seventeen; that is why Lines stays.",
        "Against: one row of another height in a long list. The list is windowed with even rows today; it needs one exception, at the chosen row.",
        "Work: small to medium. GridTile, Marked, PropertyList, Chip and Button as they are; the row itself is a new pattern and goes into the design system first (DescriptionRow), if this is chosen."])
    return grid(w1 + w2, 2) + grid(rules + good + col(menu + states), "minmax(0, 1.1fr) minmax(0, 1fr) minmax(0, 0.8fr)") + small(CREDIT, "padding: 0 4px")


# ---- 239 agreed: Lines, Cards and Reading as one flow --------------------------------------------------------------

# Pictures with no search: one of each state a card can have.
MORE = {"dora": ("A young woman sits sideways in a dark carved chair before a curtain of yellow silk, her chin on her hand. She wears a long blue dress; a blue vase of flowers stands behind her.", "11 Dec 21:47"),
        "kashmir": ("A wide valley at evening, a lake between dark trees in front and pale mountains behind. Small figures rest on the bank at the left; the light comes from the right.", "11 Dec 21:46"),
        "windmill": ("A windmill stands against a cloudy sky on a low hill, with a few houses and trees in shadow below it. The last light is on the clouds.", "11 Dec 21:45")}


def from_word(k):
    """The text from a little before the first word found, and the words' places in it."""
    t, marks = marked(k)
    s = t.rfind(" ", 0, marks[0]["start"] - 24) + 1 if marks and marks[0]["start"] > 40 else 0
    cutt = ("… " if s else "") + t[s:]
    return cutt, [{"start": m.start(), "end": m.end()} for m in re.finditer(WORD, cutt, re.I)]


def ring(inner, on, st=""):
    return div(inner, f"box-sizing: border-box; width: 248px; height: 312px; flex: none; border-radius: 8px; overflow: hidden; background: var(--raised); {'outline: 3px solid var(--accent); ' if on else ''}{st}")


def dcard(k, on=False, body=None, line=None, cursor=False):
    """Browse's card (board 115) at the default tile size: the picture 168 high, the name, three lines of text, one quiet line."""
    if body is None:
        t, d = from_word(k)
        body = clamp(c("Marked", st="display: inline", text=t, marks=d), 3)
    line = line or f"{PICS[k][3].split('/')[0]} · {DESC[k][5]}"
    inner = (c("GridTile", src=src(k), height=168, title=fname(k)) + div(ell(fname(k), "font-weight: 600"), "display: flex; min-width: 0") + div(body, "height: 60px; overflow: hidden")
             + div(ell(line, "font-size: 12px; line-height: 16px; color: var(--mute)"), "display: flex; min-width: 0"))
    return ring(c("Card", inner, st="display: block", aria_label=fname(k)), on, "box-shadow: 0 0 0 1px var(--line); " if cursor else "")


def wrapcards(inner):
    return div(inner, "flex: 1; min-height: 0; display: flex; flex-wrap: wrap; gap: 12px; align-content: flex-start; padding: 3px; overflow: hidden")


def top239(view, value="horse", narrow=False):
    search = c("Field", st="display: block; flex: 0 1 320px; min-width: 180px", search=True, aria_label="Search the descriptions", value=value or None, placeholder="Words in the descriptions", key_hint=None if value else "Ctrl F")
    by = c("SegmentedControl", st="display: inline-flex; flex: none", options="Words,Meaning", value="Words", aria_label="Search by")
    flt = c("MenuButton", st="display: flex; flex: none", label="Filter", icon="layers", items=["Model", "Described", "Folder", "Show"])
    order = c("MenuButton", st="display: flex; flex: none", label="Best match" if value else "Newest", items=["Best match", "Newest", "Name"], aria_label="Sort by")
    sw = c("SegmentedControl", st="display: inline-flex; flex: none", options="Lines,Cards", value=view, aria_label="View")
    name = c("Heading", st="display: block; flex: none", level="1", title="Descriptions")
    if narrow:
        one = row(name + search + by) + row(flt + order + div("", "flex: 1") + sw)
    else:
        one = row(name + search + by + flt + order + div("", "flex: 1") + sw)
    chip = ("" if not value else c("Chip", "The last 7 days", st="display: inline-flex; flex: none", variant="filter", on_remove=J("() => {}"), remove_label="Clear"))
    two = row(chip + mute('7 descriptions with "horse"' if value else "104 of 110 images described"), st="min-height: 24px")
    return one + two


def keys239(items):
    """The keys, at the foot of the panel."""
    return c("KeyHints", st="display: block; flex: none", aria_label="Keys of the descriptions", items=[{"keys": k.split(), "text": t} for k, t in items])


LISTKEYS = [("Enter", "Read"), ("F2", "Edit"), ("Ctrl F", "Find")]


def lines239(keys):
    cols = [{"key": "p", "label": "", "width": "56px"}, {"key": "n", "label": "Name", "width": "200px"}, {"key": "d", "label": "Description", "width": "minmax(0, 1fr)"},
            {"key": "f", "label": "Folder", "width": "120px"}, {"key": "w", "label": "Described", "width": "100px", "align": "end", "mono": True}]
    rows = []
    for k in keys:
        t, d = from_word(k)
        rows.append({"key": k, "cells": [{"text": el("GridTile", src=src(k), height=40)}, fname(k),
                    {"text": J(f"h('span', {{display: '-webkit-box', WebkitBoxOrient: 'vertical', WebkitLineClamp: 2, overflow: 'hidden', whiteSpace: 'normal', fontWeight: 400}}, {el('Marked', text=t, marks=d)})")},
                    PICS[k][3].split("/")[0], {"text": DESC[k][5], "mono": True, "align": "end"}]})
    return c("Table", st="display: flex", aria_label="Descriptions", columns=cols, rows=rows, chosen="arabian", wrap=True)


def strip239(cur, st=""):
    return c("Strip", st=f"display: block; flex: none; min-width: 0; {st}", items=[{"src": src(k), "height": 64, "title": fname(k), "alt": fname(k)} for k in KEYS], current=KEYS.index(cur), centred=True, aria_label="The descriptions found")


def read239(k, edit=False, narrow=False):
    w, h = PICS[k][1], PICS[k][2]
    wide = w / h > (1.5 if narrow else 1.05)
    size = "width: 100%; height: auto" if wide else "height: 100%; width: auto"
    pic = div(f'<img src="{src(k)}" alt="" style="display: block; max-width: 100%; max-height: 100%; {size}; border-radius: 6px">',
              ("flex: none; height: 300px; " if narrow else "flex: 1 1 0; min-width: 0; height: 100%; ") + "display: flex; align-items: center; justify-content: center; background: var(--raised); border-radius: 10px; padding: 12px; box-sizing: border-box")
    more = c("MenuButton", st="display: inline-flex", variant="plain", size="sm", icon="chevron-down", icon_only=True, aria_label="More", items=["Copy"])
    title = col(row(c("Heading", st="display: block; flex: 1; min-width: 0", level="2", title=fname(k)) + more) + mute(folder(k)), gap=2)
    if edit:
        body = (c("Field", multiline=True, rows=9, label="Description", value=DESC[k][0], hint="Your words are what search by meaning and the tags from descriptions read, in place of the model's; the model's stays under Earlier.")
                + row(btn("Save and go on", size="sm", variant="primary", title="Ctrl Enter") + btn("Save", size="sm") + btn("Cancel", size="sm", variant="plain")) + fields(k) + made(k))
    else:
        body = (div(mk(k), "font-size: 15px; line-height: 24px") + fields(k, 2 if narrow else 4) + suggests(["horse", "courtyard", "saddle"]) + made(k)
                + row(btn("Edit", size="sm", variant="primary") + btn("Open in the viewer", size="sm") + btn("Describe again", size="sm", variant="plain"), st="flex-wrap: wrap")
                + ("" if narrow else c("Disclosure", st="display: block", title="Earlier", count="1")))
    txt = div(title + body, ("flex: 1; min-height: 0; " if narrow else "flex: 0 0 560px; ") + "display: flex; flex-direction: column; gap: 14px; overflow: hidden")
    keys = [("Ctrl Enter", "Save and go on"), ("Esc", "Cancel")] if edit else [("← →", "Before, next"), ("F2", "Edit"), ("Enter", "Viewer"), ("Esc", "Back")]
    top = row(btn("Back to the cards", variant="plain", size="sm", icon="arrow-left") + div(text(f"{KEYS.index(k) + 1} of 7", "font-weight: 600") + mute('with "horse", of the last 7 days, best match first'), "flex: 1; display: flex; gap: 8px; justify-content: center"))
    return top + div(pic + txt, "flex: 1; min-height: 0; display: flex; gap: " + ("14px; flex-direction: column" if narrow else "24px")) + strip239(k) + keys239(keys)


def win(label, *panels, w=1440, h=820):
    """A window with the tab in it: the list under its search, two panels; Reading is one."""
    last = len(panels) - 1
    body = "".join(div(x, f"{PANEL}; {'flex: 1; min-height: 0' if i == last else 'flex: none'}; padding: 12px 16px; display: flex; flex-direction: column; gap: 10px; overflow: hidden") for i, x in enumerate(panels))
    return window(label, ["Refs", "Descriptions"], "Descriptions", body, w=w, h=h)


def arrow(lines_):
    return div("".join(div(div(text(a, "font-weight: 600") + small(b), "display: flex; flex-direction: column; align-items: center; gap: 0; text-align: center"), "") for a, b in lines_),
               "flex: 1; align-self: center; display: flex; flex-direction: column; gap: 28px; align-items: center; padding: 0 4px")


def body239():
    found = wrapcards("".join(dcard(k, k == "arabian") for k in KEYS))
    none = col(mute("Not described yet") + row(btn("Describe", size="xs")), gap=6)
    bad = col(c("Status", "Could not be described", st="display: flex", tone="danger") + row(btn("Try again", size="xs") + small("No answer twice")), gap=6)
    plain = lambda k: clamp(text(esc(MORE[k][0])), 3)
    allc = wrapcards(dcard("dora", True, plain("dora"), f"Portraits · {MORE['dora'][1]}") + dcard("kashmir", False, plain("kashmir"), f"Landscapes · {MORE['kashmir'][1]}")
                     + dcard("windmill", True, plain("windmill"), f"Landscapes · Edited by you · {MORE['windmill'][1]}") + dcard("arabian", True, clamp(text(esc(DESC["arabian"][0])), 3)) + dcard("glass", False, none, "Flowers")
                     + dcard("street", False, bad, "Photos · 11 Dec 21:50") + dcard("degas", False, clamp(mute(esc(DESC["degas"][0])), 3), "Horses · Earlier: Florence-2 · 2 Nov")
                     + dcard("delacroix", False, clamp(text(esc(DESC["delacroix"][0])), 3)) + dcard("mound", False, clamp(text(esc(DESC["mound"][0])), 3)) + dcard("fair", False, clamp(text(esc(DESC["fair"][0])), 3)))
    bar = div(c("SelectionBar", btn("Open as a tab", size="sm") + btn("Describe again", size="sm") + btn("Copy the descriptions", size="sm") + btn("Clear", size="sm", variant="primary"), summary="3 of 104 selected", aria_label="The descriptions selected"), "flex: none")
    flow = div(win("1. Lines: the dense view. The line has the window's width, so two lines hold nearly the whole text", top239("Lines"), div(lines239(KEYS), "flex: 1; min-height: 0; overflow: hidden") + keys239(LISTKEYS))
               + arrow([("⇄", "The switch, or Ctrl 1 and Ctrl 2. The same picture stays chosen and in view")])
               + win("2. Cards: how the tab opens the first time. The same cards, keys and size as in Browse", top239("Cards"), found + keys239(LISTKEYS))
               + arrow([("→", "Enter or a double click, in Lines or in Cards"), ("←", "Esc, or Back to the cards")])
               + win("3. Reading: the chosen picture large, its whole text beside it, the next one a key away", read239("arabian")), "display: flex; gap: 8px")
    second = div(win("4. Cards picked with Ctrl, and every state a card can have, put together here (in the app Show lists them apart). No search, so each text starts at its beginning", top239("Cards", ""), allc + bar + keys239(LISTKEYS))
                 + win("5. F2, from any of the three: your words in place of the model's, and on to the next", read239("degas", True))
                 + win("6. The narrowest window, 800 px: Cards", top239("Cards", narrow=True), wrapcards("".join(dcard(k, k == "arabian") for k in KEYS[:4])) + keys239(LISTKEYS), w=800)
                 + win("7. And Reading: the text under the picture", read239("arabian", narrow=True), w=800), "display: flex; gap: 8px; justify-content: space-between")
    how = numbered("How it goes", [
        "The tab opens in Cards the first time, and in the view you left after that, also after a restart. It never opens in Reading.",
        "The switch keeps the search, Words or Meaning, the filters, the order, the pictures picked and the one chosen, and scrolls it into view. Cards' size is the one size of every grid (Ctrl + and Ctrl −).",
        "Enter or a double click opens Reading at that picture. Left and Right go through the whole list in its order, past what was on the screen.",
        "Esc, Back, or the mouse's back button returns to the same view. Read on by some pictures, the last one read is the one chosen, and the list scrolls only if it is out of sight. The picked ones stay picked.",
        "Ctrl F, or Ctrl K as in the other tools, puts the cursor in the search; from Reading it goes back to the list first.",
        "F2 in Lines or Cards opens Reading with the field open. Save and go on (Ctrl Enter) saves and opens the next picture's field; on the last one it is Save. Save stays and shows the text. Esc leaves the field, a second Esc goes back. With words not saved, Esc, the arrows, Back and closing the tab ask first: Save what you wrote?",
        "While Reading is open the list does not change its order: a text corrected so that it no longer has the word stays in its place until you are back.",
        "Enter in Reading, or a double click on the picture, opens the viewer, to look closer; Esc there comes back to Reading, at the picture you ended on."])
    cardr = numbered("A card, and a line", [
        "A card: the picture, the name, three lines of text, then one quiet line: the folder and the date, with Edited by you, or Earlier and the model, or how alike (Meaning) before the date.",
        "Three lines, always the same room, so every card is the same height and a long list is drawn row by row as in Browse. The text starts a few words before the first word found, so that the mark is always in sight. Reading has the rest.",
        "Not described yet: the words and Describe. Failed: the reason in short, the whole of it as tooltip, and Try again. Reading shows the same beside the large picture, and F2 writes a text of your own there. An earlier model's text is in mute, as in Lines.",
        "Picking is Browse's: Ctrl and a click, Shift and a click or the arrows, Ctrl A; the ring goes round the whole card. The bar comes from two on, as today.",
        "A line: the picture at 40 px, two lines of text, the folder and the date; the row is 52 px. The model has its column only when the list has more than one.",
        "Meaning's strip of tags like the sentence stays over both. The empty tab, no match, no model and the list that cannot be read stay as they are."])
    flt = panel(head("The Filter menu", "Model, Described, Folder and Show, each with its choices; Model's and Show's say how many each lists. What is on is a chip beside the count, with its cross.")
                + div(c("Menu", aria_label="Filter", items=[
                    {"label": "Model", "items": ["All models"]}, {"label": "Described", "items": ["Any time"]}, {"label": "Folder", "items": ["All library folders"]},
                    {"label": "Show", "active": True, "open": True, "items": [
                        {"label": "Described", "hint": "104", "checked": True}, {"label": "By an earlier model", "hint": "4", "checked": False},
                        {"label": "Could not be described", "hint": "1", "checked": False}, {"label": "Not described yet", "hint": "1", "checked": False}]}]), "height: 240px")
                + small("Show is one of four, Described at first: by the model in use, or in your words. Not described yet and Could not be described count images, as they have no text."))
    leave = panel(head("Words not saved", "Asked before they are left. Esc stays in the field.")
                  + c("Dialog", text("The description was changed and is not saved yet."), title="Save what you wrote?", confirm="Save", cancel="Don't save", width=420))
    build = numbered("As built", [
        "One panel for the search and the filters, one for the list; Reading is one panel in place of both. The keys stand at the panel's foot, under the list or the strip.",
        "Reading's text is in the design system's reading type (Prose, 15/24) in a column of 560 px; under 1,000 px it goes below the picture. The strip's pictures are 64 px high.",
        "The list's text is 320 characters, starting up to 24 before the first word found; a card clamps it to three lines, a line to two.",
        "The view, Lines or Cards, is kept in the settings; Reading is not. No new component in the design system."])
    q = questions([
        ("Opens in Cards or Lines?", "Cards the first time: the tab is about pictures and what they show. Then the one you left."),
        ("The side panel?", "goes in both views. Without it 5 cards stand in a row in place of 3, and a line shows nearly its whole text. What it held is in Reading: the fields, the tags it suggests, who made it, Earlier, Edit, Describe again, and under More: Copy, Search with the description, Remove your words."),
        ("Enter, which opened the viewer before?", "it opens Reading; a second Enter opens the viewer. The same key goes one step closer each time."),
        ("How much text on a card?", "three lines, the same on every card. Reading has the whole.")], title="Decided with the owner, 2026-12-12", word="Decided:")
    return flow + second + grid(how + cardr + div(flt + leave, "display: grid; grid-template-columns: minmax(0, 1fr) 460px; gap: 8px; align-items: start") + col(build + q), "minmax(0, 1fr) minmax(0, 1fr) minmax(0, 1.2fr) minmax(0, 1.2fr)") + small(CREDIT + " The descriptions are written for the boards.", "padding: 0 4px")


def write(out):
    board(out, "UiDescriptionsRedesign", "The Descriptions tab looked at again: what is weak, three options, the outcome", 1410, OWNER,
          "2026-12-12: today's tab, what is weak in it, and three options on boards 236 to 238. Decided: A and B together, drawn as one flow on board 239", body235, tone="ok", state="Agreed: board 239")
    board(out, "UiDescriptionsCards", "Descriptions, option A: Lines and Cards", 1160, OWNER, "2026-12-12: option A of three (board 235), Lines and Cards as a switch. Agreed together with Reading; build from board 239, where the side panel is gone", body236, tone="ok", state="Agreed: board 239")
    board(out, "UiDescriptionsReading", "Descriptions, option B: Reading", 1210, OWNER, "2026-12-12: option B of three (board 235), one text at a time. Agreed, opened by Enter from Lines and Cards; build from board 239", body237, tone="ok", state="Agreed: board 239")
    board(out, "UiDescriptionsRows", "Descriptions, option C: Rows, with Lines beside it", 1550, OWNER, "2026-12-12: option C of three (board 235). The owner took A and B together, board 239", body238, tone="idle", state="Not chosen")
    board(out, "UiDescriptionsAgreed", "Descriptions: Lines, Cards and Reading as one flow", 2230, OWNER + ' "Lines + Cards but also the viewing part"',
          "2026-12-12: the switch Lines and Cards, and Reading behind Enter, the owner's choice of boards 235 to 238; drawn as built", body239, w=4520, tone="ok", state="Agreed and built")
