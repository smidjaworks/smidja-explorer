# Board 241: the Descriptions tab with a side of groups, descriptions alike in what they say, as the Look-alikes tab has
# its groups at the left (board 11). Drawn 2026-12-13:
#   python -X utf8 design/scripts/boards_description_groups.py design/canvas/project
import sys

from boardkit import *
import boards_descriptions as bd

OWNER = ('"wouldn\'t it also make sense for the Descriptions tab to look more like the Look-alikes page? have the sidebar on the '
         'left, and we could aggregate based on description similarity? we have those vectors right?"')

# The groups the side lists: the pictures of each, its medoid first, how alike, and the start of the medoid's description.
GROUPS = [
    (["arabian", "saddled", "mound", "degas", "delacroix", "fair"], "6 pictures · 86 % alike", "A horse stands in profile, saddled, drawn in pen and wash"),
    (["manhorse", "cuirass", "halfsuit", "helmet", "todenkopf"], "5 pictures · 84 % alike", "A full suit of armour stands in a museum hall"),
    (["dora", "lisa", "caille", "tieleman"], "4 pictures · 83 % alike", "A woman sits sideways in a carved chair before a curtain"),
    (["kashmir", "twilight", "windmill", "prater"], "4 pictures · 82 % alike", "A wide valley at evening, a lake between dark trees"),
    (["glass", "vase", "spring"], "3 pictures · 88 % alike", "Flowers in a glass on a ledge, painted close"),
    (["street", "guangzhou", "pond"], "3 pictures · 81 % alike", "A street of shop signs and posters, photographed"),
]
W = 1440


def thumbs(keys):
    tiles = "".join(c("GridTile", st="display: block; min-width: 0", ratio="1", src=src(k), alt=fname(k)) for k in keys[:3])
    return div(tiles, "flex: 0 0 120px; display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 2px")


def grow(inner, on):
    """One row of the side, as Look-alikes draws it: the chosen one on the chip colour."""
    return div(inner, f"display: flex; align-items: center; gap: 8px; padding: 6px; border-radius: 6px; {'background: var(--chip)' if on else ''}")


def what(count, hint):
    return div(f'<span style="font-family: \'Geist Mono\', monospace; font-size: 12px">{esc(count)}</span>'
               + f'<span style="color: var(--mute); overflow: hidden; text-overflow: ellipsis; white-space: nowrap">{esc(hint)}</span>',
               "flex: 1; min-width: 0; display: flex; flex-direction: column")


def allrow(on):
    """All descriptions: the list without a group, at the top of the side."""
    icon = div(c("Icon", st="display: inline-flex", name="layers", size=20), "flex: 0 0 120px; height: 40px; display: flex; align-items: center; justify-content: center; border-radius: 4px; background: var(--raised)")
    return grow(icon + what("110 described", "All descriptions"), on)


def rows(chosen=-1, n=6):
    return "".join(grow(thumbs(k) + what(cnt, hint), i == chosen) for i, (k, cnt, hint) in enumerate(GROUPS[:n]))


def bar(alike="80"):
    return row(btn("Tighter", size="sm") + btn("Looser", size="sm") + mute(f"Grouped when {alike} % alike or more"), st="flex-wrap: wrap")


def side(chosen=-1, n=6, body=None, w=340):
    """The side: the heading, Tighter and Looser, the order, All descriptions and the groups, Show more."""
    headp = c("Heading", "Descriptions that say much the same, by the text model. Choose one to list only its pictures.", level="2", title="Groups", count="38 groups · 412 pictures")
    if body is None:
        body = (bar() + c("SegmentedControl", options="Largest first,Most alike first", value="Largest first", fill=True, aria_label="Order of the groups")
                + col(allrow(chosen < 0) + rows(chosen, n), gap=4) + row(btn("Show 20 more", size="sm", variant="plain")))
    return div(headp + body, f"{PANEL}; flex: 0 0 {w}px; padding: 12px; display: flex; flex-direction: column; gap: 8px; overflow: hidden")


def top(view, chip=None, count="104 of 110 images described", narrow=False):
    search = c("Field", st="display: block; flex: 0 1 320px; min-width: 160px", search=True, aria_label="Search the descriptions", placeholder="Words in the descriptions", key_hint="Ctrl F")
    by = c("SegmentedControl", st="display: inline-flex; flex: none", options="Words,Meaning", value="Words", aria_label="Search by")
    flt = c("MenuButton", st="display: flex; flex: none", label="Filter", icon="layers", items=["Model", "Described", "Folder", "Show"])
    order = c("MenuButton", st="display: flex; flex: none", label="Newest", items=["Best match", "Newest", "Name"], aria_label="Sort by")
    sw = c("SegmentedControl", st="display: inline-flex; flex: none", options="Lines,Cards", value=view, aria_label="View")
    name = c("Heading", st="display: block; flex: none", level="1", title="Descriptions")
    one = (row(name + search) + row(by + flt + order + div("", "flex: 1") + sw)) if narrow else row(name + search + by + flt + order + div("", "flex: 1") + sw)
    ch = c("Chip", esc(chip), st="display: inline-flex; flex: none; max-width: 420px", variant="filter", on_remove=J("() => {}"), remove_label="All descriptions") if chip else ""
    return one + row(ch + mute(count), st="min-height: 24px")


def tabwin(label, left, *panels, w=W, h=820):
    """The window: the side at the left, the search and the list (or Reading) at the right."""
    last = len(panels) - 1
    right = "".join(div(x, f"{PANEL}; {'flex: 1; min-height: 0' if i == last else 'flex: none'}; padding: 12px 16px; display: flex; flex-direction: column; gap: 10px; overflow: hidden") for i, x in enumerate(panels))
    body = div(left + div(right, "flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 8px"), "flex: 1; min-height: 0; display: flex; gap: 8px")
    return window(label, ["Refs", "Descriptions"], "Descriptions", body, w=w, h=h)


def cards(keys):
    return bd.wrapcards("".join(bd.dcard(k, i == 0, clamp_text(k), f"{PICS[k][3].split('/')[0]} · 11 Dec") for i, k in enumerate(keys)))


def clamp_text(k):
    t = bd.DESC[k][0] if k in bd.DESC else bd.MORE[k][0] if k in bd.MORE else GROUP_TEXT.get(k, "")
    return bd.clamp(text(esc(t)), 3)


GROUP_TEXT = {"lisa": "A young woman in a white dress sits in a carved chair, her hands in her lap; a dark curtain behind her.",
              "caille": "A man in a dark coat sits half turned to the right before a plain brown ground, one hand on a book.",
              "tieleman": "A man in black with a white ruff, a ring on his hand, painted on a panel before a green ground.",
              "twilight": "A wide wilderness at sunset: a river among dark hills, the sky burning orange and red over them.",
              "prater": "A path through tall trees in a park, a few walkers under them and a meadow in the light beyond.",
              "glass": "Flowers in a glass on a ledge, roses, tulips and a poppy, painted close against a dark ground.",
              "vase": "A tall vase of mixed flowers on a stone ledge, a butterfly on the rim and fallen petals beside it."}


def states():
    """The side in its other states, each one panel."""
    making = side(body=col(c("Status", "Grouping the descriptions", st="display: flex", tone="warn", detail="the first time, about a minute for 100,000")
                            + small("The list at the right works all along. The groups come when they are made; after that, new descriptions join them in the background.")))
    nomodel = side(body=col(text("Groups need the text model: it reads each description into a vector, as search by meaning does.")
                             + row(btn("Open Models", size="sm"))))
    none = side(body=bar() + col(allrow(True), gap=4) + col(text("No descriptions alike enough at 80 %.") + small("Looser groups more of them; a group needs three pictures, and new descriptions join the groups in the background."), gap=2, st="padding: 8px 6px"))
    return div(col(cap("Being made, the first time") + making, st="flex: none") + col(cap("Without the text model") + nomodel, st="flex: none")
               + col(cap("No group at this likeness") + none, st="flex: none"), "display: flex; gap: 16px; align-items: flex-start")


def body241():
    horses = GROUPS[0][0]
    one = tabwin("1. The groups at the left, as in Look-alikes. All descriptions is chosen, so the list is the whole tab as today", side(),
                 top("Cards"), cards(["dora", "kashmir", "windmill", "arabian", "glass", "lisa", "twilight", "vase", "caille", "prater"]) + bd.keys239(bd.LISTKEYS))
    two = tabwin("2. A group chosen: the list holds only its pictures, in Lines or Cards; search, filters and order work inside it", side(0),
                 top("Lines", "A horse stands in profile, saddled, drawn in pen and wash", "6 descriptions in the group"), div(lines(horses), "flex: 1; min-height: 0; overflow: hidden") + bd.keys239(bd.LISTKEYS))
    narrow = tabwin("4. The narrowest window, 800 px: the side 260 px, the cards two a row", side(0, 4, w=260),
                    top("Cards", "A horse stands in profile…", "6 in the group", narrow=True), cards(horses[:4]), w=800)
    first = div(one + two, "display: flex; gap: 8px")
    second = div(col(cap("3. The side in its other states") + states(), gap=6, st="flex: none") + narrow, "display: flex; gap: 16px; align-items: flex-start")
    return first + second + grid(how() + made() + questions(QS, title="Decided by recommendation, 2026-12-13", word="Agreed by recommendation:"), "minmax(0, 1fr) minmax(0, 1fr) minmax(0, 1.2fr)") + small(CREDIT + " The descriptions are written for the board.", "padding: 0 4px")


def lines(keys):
    cols = [{"key": "p", "label": "", "width": "56px"}, {"key": "n", "label": "Name", "width": "200px"}, {"key": "d", "label": "Description", "width": "minmax(0, 1fr)"},
            {"key": "f", "label": "Folder", "width": "120px"}, {"key": "w", "label": "Described", "width": "100px", "align": "end", "mono": True}]
    rs = [{"key": k, "cells": [{"text": el("GridTile", src=src(k), height=40)}, fname(k),
                               {"text": J(f"h('span', {{display: '-webkit-box', WebkitBoxOrient: 'vertical', WebkitLineClamp: 2, overflow: 'hidden', whiteSpace: 'normal', fontWeight: 400}}, {js(bd.DESC[k][0])})")},
                               PICS[k][3].split("/")[0], {"text": bd.DESC[k][5], "mono": True, "align": "end"}]} for k in keys]
    return c("Table", st="display: flex", aria_label="Descriptions", columns=cols, rows=rs, chosen=keys[0], wrap=True)


def how():
    return numbered("How it goes", [
        "The side is Look-alikes' side, the same parts in the same places: the heading with how many groups and pictures, Tighter and Looser with the likeness they need, the order, the groups 20 at a time with Show more.",
        "Its first row is All descriptions: the list as it was before. A group's row shows three of its pictures, how many and how alike, and the first words of the description it is named by.",
        "A click or Enter on a row lists only that group's pictures at the right, in Lines or Cards, the view kept. The chip above the list names the group; its cross, or All descriptions, goes back to the whole list.",
        "Search, Words or Meaning, the filters and the order work inside the group. Ctrl A picks the group's pictures, so T tags them all, as in the list today.",
        "Reading is one panel in place of the list, as before; the side stays, and Left and Right go through the group.",
        "The group chosen is kept while the tab is open, not after a restart. A group made again under it (new descriptions, Tighter) is chosen again by its picture; when it is gone, the list goes back to All descriptions.",
        "Files marked NSFW and hidden leave the groups, as in Look-alikes."])


def made():
    return numbered("How the groups are made", [
        "From the descriptions' vectors in textvectors.db, the text model's, the ones search by meaning reads: one per described picture, your own words included.",
        "By Look-alikes' method and its code (internal/lookalike): cells, each description's ten nearest, two joined when each is among the other's nearest and they are alike enough, a group of three or more, too large a group split tighter.",
        "Kept in textvectors.db beside the vectors, under the text model, as the look-alikes are kept in vectors.db: a new text model makes them again.",
        "A background line of its own in the Queue, Description groups, held as heavy work as Look-alike groups is: a minute after the last descriptions were written it adds them to the groups.",
        "Alike from 80 % at first, the text model's cosine; Tighter and Looser move it 3 points, kept in the settings apart from the pictures'.",
        "Copies of one picture (a duplicates group) count once, as in Look-alikes, so the same picture twice makes no group.",
        "No Not alike or Take out here: a group is a way into the list, not a set to tidy."])


QS = [
    ("Groups that hold only the descriptions alike, or topics that hold every one?", "alike ones, by Look-alikes' method: the same controls, and a group says something. Topics (every description in one of some hundred) would put the odd ones with strangers."),
    ("A side in Descriptions, or a switch By description in Look-alikes?", "the side in Descriptions, as the owner asked: the group is a filter of the list there, with its search, Cards and Reading."),
    ("Named by what?", "by the first words of the description at the group's middle (its medoid), as Look-alikes names a group by its file."),
    ("Not alike and Take out?", "not here. Tighter, Looser and the search are enough to read through a group; nothing is changed by being in one."),
]


def write(out):
    board(out, "UiDescriptionGroups", "Descriptions grouped by what they say: a side of groups, as in Look-alikes", 2140, OWNER,
          "2026-12-13: the groups of descriptions alike, from the text model's vectors, at the left of the tab; the questions decided by recommendation (ADR 0080). Drawn as built", body241,
          tone="ok", state="Agreed by recommendation and built")


if __name__ == "__main__":
    write(sys.argv[1])
