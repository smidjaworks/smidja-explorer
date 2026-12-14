# Boards 242 and 243: the tag manager's list and its panel laid out again (the owner's list of 2026-12-13).
#   python -X utf8 design/scripts/tag_manager_layout.py design/canvas/project
from boardkit import *

OWNER = '"we should rework the tag management page, the line with tags can be too long, and its details/form too small"'

ICONS = {"General": "tag", "Subject": "target", "Medium": "image", "Person": "user", "Artist": "pencil", "Meta": "info"}

# name, kind, applies to, other names, files, suggested
TAGS = [("landscape", "General", "", "", "60", "0"),
        ("portrait", "General", "", "bust, head study", "55", "4"),
        ("horse", "Subject", "Images", "foal, horses, mare, pony, stallion", "40", "3"),
        ("hands", "Subject", "", "fingers, hand study", "33", "0"),
        ("armor", "Subject", "Images", "armour, chain mail, cuirass, helmet and visor, plate armour", "30", "12"),
        ("architecture", "General", "", "buildings, facade", "27", "0"),
        ("sketch", "Medium", "Images", "drawing, study sheet", "25", "0"),
        ("anatomy reference with muscles and bones drawn from several sides", "Subject", "", "anatomical study, écorché, muscle chart", "21", "0"),
        ("oil on canvas", "Medium", "Images", "oil painting, oils", "18", "0"),
        ("costume", "Subject", "", "clothing, dress, garments, historical costume", "15", "2"),
        ("flowers", "Subject", "", "bouquet, still life with flowers", "12", "0"),
        ("favourite pose", "Meta", "", "", "11", "0"),
        ("still life", "General", "", "", "9", "0"),
        ("Edgar Degas", "Artist", "", "Degas, Hilaire-Germain-Edgar Degas", "7", "0"),
        ("needs crop", "Meta", "", "", "5", "0"),
        ("street", "Subject", "Images", "", "4", "0"),
        ("Dora Wheeler", "Person", "", "", "3", "0"),
        ("Tieleman Roosterman", "Person", "", "", "2", "0")]

CHOSEN = "horse"


def lead(t):
    return J(f"h('span', {{width: 20, display: 'flex', justifyContent: 'center', flex: 'none'}}, {el('Icon', name=ICONS[t[1]], size=16)})")


def namecell(t):
    return {"text": J(f"h('span', {{display: 'flex', alignItems: 'center', gap: 8, minWidth: 0}}, {lead(t)}, "
                      f"h('span', {{overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap'}}, {json.dumps(t[0])}))")}


def count(n, press=False):
    return {"text": n, "mono": True, "align": "end"}


FILES = {"key": "f", "label": "Files", "width": "64px", "align": "end", "mono": True, "sortable": True}
SUGG = {"key": "s", "label": "Suggested", "width": "96px", "align": "end", "mono": True, "sortable": True}


def narrow_table(n=18, chosen=CHOSEN):
    cols = [{"key": "n", "label": "Tag", "width": "minmax(0, 1fr)", "sortable": True}, FILES, SUGG]
    rows = [{"key": t[0], "cells": [namecell(t), count(t[4]), count(t[5])]} for t in TAGS[:n]]
    return c("Table", st="display: flex", aria_label="Tags", columns=cols, rows=rows, chosen=chosen,
             sort={"key": "f", "dir": "descending"}, sticky=True)


def wide_table(n=18, chosen=CHOSEN):
    cols = [{"key": "n", "label": "Tag", "width": "minmax(16ch, 2fr)", "sortable": True},
            {"key": "k", "label": "Kind", "width": "96px", "sortable": True},
            {"key": "m", "label": "Applies to", "width": "96px", "sortable": True},
            {"key": "o", "label": "Other names", "width": "minmax(0, 1fr)"}, FILES, SUGG]
    rows = [{"key": t[0], "cells": [namecell(t), t[1], t[2], t[3], count(t[4]), count(t[5])]} for t in TAGS[:n]]
    return c("Table", st="display: flex", aria_label="Tags", columns=cols, rows=rows, chosen=chosen,
             sort={"key": "f", "dir": "descending"}, sticky=True)


def bar():
    return div(btn("Back", icon="chevron-left") + c("Heading", st="display: block", level="2", title="Tag manager")
               + c("Field", st="display: block; flex: 1 1 240px; min-width: 0; margin-left: auto", search=True, aria_label="Find a tag",
                   placeholder="Find a tag or another name", key_hint="Ctrl K")
               + c("MenuButton", st="display: flex", label="Kind: all tags", items=["All tags"])
               + c("MenuButton", st="display: flex", label="Files: any number", items=["Any number"])
               + btn("New tag", icon="plus", variant="plain"),
               f"{PANEL}; padding: 8px; display: flex; flex-wrap: wrap; align-items: center; gap: 8px")


def rail(current="All tags"):
    kinds = [("All tags", "27"), ("Character", "0"), ("Series", "0"), ("Person", "2"), ("Artist", "1"), ("Medium", "8"),
             ("Subject", "8"), ("General", "5"), ("Meta", "3")]
    att = [("Alike names", "0"), ("Other names to look at", "0"), ("Ignored names", "19"), ("On no file", "9"), ("Used often, no description", "5")]
    rows = "".join(c("SidebarRow", label=a, count=b, current=a == current) for a, b in kinds)
    arows = "".join(c("SidebarRow", label=a, count=b, muted=b == "0", current=a == current) for a, b in att)
    return div(c("Disclosure", rows, level="3", title="Kind", open=True) + c("Disclosure", arows, level="3", title="Needs attention", open=True),
               f"{PANEL}; flex: 0 0 228px; padding: 8px; display: flex; flex-direction: column; gap: 1px; overflow: hidden")


def label(t):
    return c("Heading", level="3", flush=True, title=t)


def picture_box():
    return div(c("Icon", st="display: inline-flex", name="target", size=24),
               "flex: none; width: 72px; height: 72px; box-sizing: border-box; border-radius: 4px; background: var(--raised); display: flex; align-items: center; justify-content: center")


def tag_head():
    words = col(c("Field", label="Name", value="horse") + row(c("MenuButton", st="display: inline-flex", label="Choose a picture…", size="sm", items=["Choose a picture…"])), gap=8, st="flex: 1")
    return row(picture_box() + words, gap=12, st="align-items: flex-start")


def counts():
    return row(mute("On 40 files, 3 more suggested") + btn("Review 3 suggested", size="sm", variant="plain"), gap=8, st="flex-wrap: wrap")


def kind_media():
    kind = col(mute("Kind") + row(c("MenuButton", st="display: inline-flex", value="Subject", items=["Subject"])), gap=4)
    media = col(mute("Applies to") + c("SegmentedControl", st="display: flex", aria_label="Applies to", options=["Any file", "Images", "Videos"], value="Images"), gap=4)
    return row(kind + media, gap=24, st="align-items: flex-start; flex-wrap: wrap")


def names():
    chips = "".join(c("Chip", a, st="display: inline-flex") for a in ["foal", "horses", "mare", "pony", "stallion"])
    return col(mute("Other names") + div(chips, "display: flex; flex-wrap: wrap; gap: 4px")
               + c("Field", aria_label="Add another name", placeholder="Add another name", hint="A name a site or a tagger uses for the same thing."), gap=6)


def relations():
    return c("RelationList", title="Appears with", items=[{"name": "armor", "count": "9", "detail": "Subject"}, {"name": "landscape", "count": "7", "detail": "General"},
                                                          {"name": "Edgar Degas", "count": "5", "detail": "Artist"}])


def description(rows=6):
    return c("Field", label="Description", multiline=True, rows=rows, value="Horses as the main subject: studies, riders, armour for horses. Not a horse far off in a landscape.",
             hint="What a picture with this tag shows. The description model suggests the tag from these words.")


def links():
    return col(mute("Links") + small("No links yet. Drag a tag here, or add one, to say what else the tag is about."), gap=4)


def scoring():
    return col(mute("How it is scored") + c("PropertyList", items=[{"label": "Scored", "value": "From 40 examples and 6 rejected"},
                                                                     {"label": "Fitted", "value": "Dec 13, 9:38 AM for SigLIP 2"},
                                                                     {"label": "Suggests", "value": "From 62%"}])
               + row(btn("Find images for this tag", size="sm")), gap=6)


def actions(across=True):
    left = btn("Merge into another tag", size="sm") + btn("Show its files", size="sm", variant="quiet")
    danger = btn("Delete from 40 files", size="sm", variant="danger", icon="trash")
    if across:
        return row(left + div("", "flex: 1") + danger, st="padding-top: 12px; border-top: 1px solid var(--line); flex-wrap: wrap")
    return col(row(left) + div(danger, "padding-top: 12px; border-top: 1px solid var(--line)"), gap=12)


def form_two():
    """The chosen tag in two columns: what it is and is called at the left, what it means and how it is found at the right."""
    left = col(tag_head() + counts() + kind_media() + names() + relations(), gap=16)
    right = col(description() + links() + scoring(), gap=16)
    return col(grid(left + right, "minmax(0, 1fr) minmax(0, 1fr)", 24) + actions(), gap=16)


def form_three():
    a = col(tag_head() + counts() + kind_media(), gap=16)
    b = col(names() + relations(), gap=16)
    d = col(description(4) + scoring(), gap=16)
    return col(grid(a + b + d, 3, 24) + actions(), gap=16)


def pane(inner, st=""):
    return div(inner, f"{PANEL}; padding: 12px 16px; display: flex; flex-direction: column; gap: 12px; min-width: 0; overflow: hidden; {st}")


def body_a(form=None, rail_on=True):
    lst = pane(narrow_table(), "flex: 0 0 400px; padding: 12px")
    return bar() + div((rail() if rail_on else "") + lst + pane(form or form_two(), "flex: 1"), "flex: 1; min-height: 0; display: flex; gap: 8px")


def body_b():
    top = pane(wide_table(7), "flex: 0 0 300px; padding: 12px")
    return bar() + div(rail() + col(top + pane(form_three(), "flex: 1"), gap=8, st="flex: 1; min-height: 0"), "flex: 1; min-height: 0; display: flex; gap: 8px")


def body_c():
    back = row(btn("All tags", icon="chevron-left", size="sm", variant="plain") + small("horse, 3 of 27 in the list; Up and Down go to the tag before and after"), gap=8)
    return bar() + div(rail() + pane(back + form_two(), "flex: 1"), "flex: 1; min-height: 0; display: flex; gap: 8px")


def win(label_, body, w=1440, h=900):
    return window(label_, ["pics", "Tag manager"], "Tag manager", body, w=w, h=h)


A_LINES = ["The list is a column of its own, 400 px: the name with its picture or kind's icon, Files and Suggested. A long name ends in an ellipsis and shows whole in the panel and on hover.",
           "Kind, Applies to and the other names leave the list: the panel says them, the Kind filter and the rail filter by kind.",
           "The panel takes the rest of the width, its form in two columns: what the tag is and is called at the left, what it means and how it is found at the right; the actions across the bottom.",
           "While the panel is narrower than two columns of 320 px, at about 1,400 px of window, the form folds into one column."]


def body_layouts():
    a = panel(head("A. A list at the side, the panel takes the rest", "Recommended, agreed by recommendation 2026-12-13 and drawn in full on board 243.") + win("", body_a()) + numbered("What changes", A_LINES))
    b = panel(head("B. The table on top, the panel under it", "The table keeps all its columns at the full width; the panel lies under it in three columns.") + win("", body_b())
              + numbered("Against it", ["Only seven rows show: a library of hundreds of tags is read a few at a time.",
                                        "The other names still end in an ellipsis: the table is wider, the column is not.",
                                        "The panel's three columns are short, so the description field is small again."]))
    cc = panel(head("C. The tag opens as a page of its own", "The table is as it is today, at the full width; Enter or a double click opens the tag in place, with All tags to go back.") + win("", body_c())
               + numbered("Against it", ["The list and the tag are never seen together: going through tags one by one is a step there and back each time.",
                                         "Dropping files on a tag's row (board 104) and picking several (board 74) need the list, so the page has to be left for them.",
                                         "The other names still end in an ellipsis in the table."]))
    why = questions([("Which layout?", "A. The list fits a name and its counts and nothing more, so the line is never too long; the form gets two thirds of the window. It is the layout Review, Duplicates and the file log have: a list at the side, the chosen thing large."),
                     ("Keep the table's Kind, Applies to and Other names columns as a choice?", "no: the panel shows them and the find searches the other names; one more setting for a column nobody can read at 400 px is not worth it."),
                     ("A minimum for the panel?", "no: as today, the rail, the list and the panel give up room together in a narrow window, and the form is then one column.")],
                    title="Picked by recommendation, 2026-12-13", word="Recommended:")
    return SUPERSEDED() + grid(a + b, 2, 16) + grid(cc + why, 2, 16)


def fold(title, summary, body="", open_=False):
    """A rarely used section folded: a level 2 Disclosure, its one-line summary at the right while closed."""
    return c("Disclosure", body, title=title, summary=summary, open=open_)


def links_empty():
    return col(mute("Links") + row(small("No links", "font-size: 13px; text-decoration: underline dotted; text-underline-offset: 3px")
                                   + btn("Add a link", size="sm", variant="plain", icon="plus"), gap=8), gap=4)


def names_short(chips=True):
    ch = "".join(c("Chip", a, st="display: inline-flex") for a in ["foal", "horses", "mare", "pony", "stallion"]) if chips else ""
    return col(mute("Other names") + (div(ch, "display: flex; flex-wrap: wrap; gap: 4px") if chips else "")
               + c("Field", aria_label="Add a name", placeholder="Add a name", icon="plus"), gap=6)


def scoring_body():
    return col(c("PropertyList", items=[{"label": "Scored", "value": "From 40 examples: 40 confirmed, 6 rejected"},
                                        {"label": "Fitted", "value": "Dec 13, 9:38 AM, for SigLIP 2"},
                                        {"label": "Suggests", "value": "From 62%"}])
               + row(btn("Find images for this tag", size="sm")), gap=6)


def folds(scored_open=False):
    return col(fold("How it is scored", "From 40 examples, suggests from 62%", scoring_body() if scored_open else "", scored_open)
               + fold("How it is suggested", "From descriptions, read by Qwen3 Embedding"), gap=4)


def form_folded(scored_open=False, empty=False):
    """The chosen tag in one column: what is always used open, the rarely used folded with a line each, then the actions."""
    nm = names_short(not empty)
    lk = links_empty()
    rel = "" if empty else relations()
    return col(tag_head() + counts() + kind_media() + nm + description() + lk + rel + folds(scored_open) + actions(),
               gap=16, st="max-width: 820px")


def form_wide():
    """The chosen tag from the wide breakpoint: the form and its words at the left, what the tag goes with, the folded sections and the actions beside them."""
    left = col(tag_head() + counts() + kind_media() + names_short() + description() + links_empty(), gap=16)
    right = col(relations() + folds() + actions(), gap=16)
    return grid(left + right, "minmax(0, 1fr) minmax(0, 1fr)", 24, st="align-items: start; max-width: 1664px")


def form_broad():
    """The chosen tag from the broad breakpoint: the form, its words (the description and the links), then the rest, three columns each at most the measure."""
    a = col(tag_head() + counts() + kind_media() + names_short(), gap=16)
    b = col(description(8) + links_empty(), gap=16)
    d = col(relations() + folds() + actions(), gap=16)
    return grid(a + b + d, "repeat(3, minmax(0, 1fr))", 24, st="align-items: start; max-width: 2508px")


def body_wide(form=None):
    lst = pane(narrow_table(), "flex: 0 0 560px; padding: 12px")
    return bar() + div(rail() + lst + pane(form or form_wide(), "flex: 1"), "flex: 1; min-height: 0; display: flex; gap: 8px")


def column_box(label_, h):
    return div(small(label_), f"border-radius: 4px; background: var(--raised); box-shadow: inset 0 0 0 1px var(--line); padding: 8px; height: {h}px; min-width: 0; box-sizing: border-box")


def scheme(title, lead_, cols, w):
    """One layout of the chosen tag as boxes, at a panel's width."""
    boxes = grid("".join(column_box(t, h) for t, h in cols), f"repeat({len(cols)}, minmax(0, 1fr))", 8, st="align-items: start")
    return col(text(title, "font-weight: 600") + small(lead_) + div(boxes, f"{PANEL}; width: {w}px; padding: 8px; box-sizing: border-box"), gap=6, st="flex: none")


def body_breakpoints():
    one = scheme("Under wide (1,100 px of panel)", "One column, at most the measure (820 px).",
                 [("The form, its words, what the tag goes with, the folds, the actions", 200)], 300)
    two = scheme("From wide (1,100 px) to broad (1,800 px)", "Two columns, each at most the measure.",
                 [("The form, then its words", 160), ("What it goes with, the folds, the actions", 120)], 520)
    three = scheme("From broad (1,800 px)", "Three columns, each at most the measure.",
                   [("The form", 110), ("Its words: the description, the links", 130), ("What it goes with, the folds, the actions", 120)], 760)
    return row(one + two + three, gap=24, st="align-items: flex-end")


IGNORED = ["absurdres", "bad id", "bad link", "check translation", "commentary", "duplicate", "highres", "lowres", "md5 mismatch", "tagme", "translated"]


def body_ignored():
    """Another line of the rail in a wide window: its list at most the measure, what the line is beside it."""
    rows = [{"key": n, "cells": [n, "Built in", {"text": el("Button", "Stop ignoring", size="sm", variant="plain")}]} for n in IGNORED]
    cols = [{"key": "n", "label": "Name", "width": "minmax(0, 1fr)"}, {"key": "b", "label": "Ignored by", "width": "120px"}, {"key": "a", "label": "", "width": "120px"}]
    lst = pane(c("Table", st="display: flex", aria_label="Ignored names", columns=cols, rows=rows, sticky=True)
               + c("Field", aria_label="Ignore a name", placeholder="Ignore a name", icon="plus"), "flex: 0 0 820px; padding: 12px 16px")
    about = pane(mute("The merge drops an ignored name: no file gets it suggested, and it does not wait in New names. Built-in names are site housekeeping and come with the app; “You” are the names answered “Not a tag” or added here. Stopping one merges the library again in the background.", "max-width: 680px"), "flex: 1")
    return bar() + div(rail("Ignored names") + lst + about, "flex: 1; min-height: 0; display: flex; gap: 8px")


WIDE_LINES = ["The list grows with the window, from 400 px to 560 px (a quarter of the body between them), so fewer names end in an ellipsis.",
              "The panel measures itself against the breakpoint tokens: under wide (1,100 px of panel) the chosen tag is one column (frame 1); from wide two (this frame); from broad (1,800 px, a new breakpoint token) three (frame 7). Every column is at most the measure (820 px), and the columns share the panel equally.",
              "From wide: the form and its words at the left (picture and name, the counts, Kind and Applies to, Other names, the description, the links); at the right what the tag goes with, the folded sections and the actions. Narrower, the right column goes under the form in the same order.",
              "The other lines of the rail: their list is at most 820 px wide (the measure), so a name and its action stay on one short line; what the line is takes the rest, its words at most 680 px wide.",
              "Several tags picked (board 74) and a pair of alike names keep one column, at most the measure."]

BROAD_LINES = ["The owner, 2026-12-14, on a 3,826 px screen (3,072 px of CSS): about 890 px at the right of the panel stayed empty, its fields capped at 664 px.",
               "From the broad breakpoint (1,800 px of panel, from about 2,640 px of window) the description and the links take a column of their own between the form and the rest: three columns, each at most the measure, sharing the panel.",
               "At 3,072 px each column is about 730 px, near the measure, so no field is wider than a line reads and no band is left empty.",
               "Only the panel's layout changes: the same sections, in the same order read across, and the same components."]


def body_side():
    a = panel(head("1. At 1,440 px", "The list at the side, the chosen tag large: horse is chosen. The rarely used sections are folded, each with its line; the form is one column.")
              + win("", body_a(form_folded())))
    long_ = panel(head("2. A long name", "In the list it ends in an ellipsis and shows whole on hover; the panel's name field has it whole.")
                  + div(narrow_table(9, chosen="anatomy reference with muscles and bones drawn from several sides"), f"{PANEL}; width: 400px; padding: 12px"))
    opened = panel(head("3. How it is scored opened", "Its line goes and its rows show; the fold is kept for the next tag and the next start.")
                   + div(form_folded(scored_open=True), f"{PANEL}; width: 720px; padding: 16px"))
    empty = panel(head("4. Empty sections, short", "A tag with no other names and no links: \u201cNo links\u201d and its Add button; the longer hint shows on hover, the address and title fields only after Add a link.")
                  + div(col(names_short(False) + links_empty()
                            + small("A character's Series and a person's Recognise by face fold the same way:")
                            + col(fold("Series", "No series") + fold("Recognise by face", "Off"), gap=4)
                            + small("Hover on \u201cNo links\u201d: Opens in your browser when you click it. The app never visits a link by itself: no preview, no title, no icon fetched."), gap=16),
                        f"{PANEL}; width: 720px; padding: 16px"))
    why = questions([("One column or two, now that four sections are folded?",
                      "one column, at most the measure (820 px), while the panel is narrower than the wide breakpoint (1,100 px). Folded, the form is short enough to read top to bottom without scrolling at 1,440 px; in two columns the right one was a description and four lines, and opening a fold made one column long and the other short. One column also reads in the order of use. In a wide window (frame 5) the sections after the links stand beside the form, in the same order, so the panel is not a strip at the left of an empty page."),
                     ("Which sections fold?", "How it is scored, How it is suggested, Series and Recognise by face: closed at first, each remembered with the viewer's folds. Name and picture, the counts and Review suggested, Kind and Applies to, Other names, the description and the links stay open."),
                     ("What does a folded section say?", "one line from what the app knows: how it is scored and from what score it suggests; whether the descriptions are read and by which model; the series' names or No series; Recognise by face on or off, waiting for a model, or For a person only.")],
                    title="Picked by recommendation, 2026-12-13", word="Recommended:")
    rules = numbered("Rules", A_LINES[:2] + [
        "The panel takes the rest of the width, its form in one column at most the measure (820 px): what the tag is, is called and means, then the rarely used sections, then the actions across the bottom. In a wide window: frames 5 and 7.",
        "The four rarely used sections are Disclosures at level 2, as Merge or other name? under the actions: closed at first, the summary at the right while closed, each fold kept between starts.",
        "An empty section says so in two or three words with its action beside it; the longer hint is the words' tooltip, not a line under them. Other names keeps its field, the hint on hover.",
        "The list is the same Table as before, with the same keys, picking several (board 74), dropping files on a row (board 104), the menu and the sort.",
        "The other lines of the rail (Alike names, Other names to look at, Ignored names, Names from sites) keep their tables and panels; how wide each is: frame 6.",
        "No new component: Table, Heading, Disclosure, Field, MenuButton, SegmentedControl, Chip, RelationList, PropertyList, Button."])
    wide = panel(head("5. In a wide window, 2,560 px: two columns", "The owner, 2026-12-13: “the layout for tags manager is totally broken, try to check in larger screen”. The list is wider and the chosen tag is in two columns; before, a form of 664 px stood at the left of an empty panel.")
                 + win("", body_wide(), w=2560, h=900) + numbered("In a wide window", WIDE_LINES))
    broad = panel(head("7. In a very wide window, 3,072 px: three columns", "Drawn 2026-12-14 by recommendation: the panel fills by the breakpoint tokens, not by fields fixed at 664 px. Under it, the three layouts by the panel's width.")
                  + win("", body_wide(form_broad()), w=3072, h=900) + body_breakpoints() + numbered("In a very wide window", BROAD_LINES))
    other = panel(head("6. Another line of the rail in a wide window: Ignored names at 1,920 px", "Its list keeps a width a line can be read at; before, it took all the width and what the line is was a strip at the right.")
                  + win("", body_ignored(), w=1920, h=640))
    return SUPERSEDED() + grid(a + col(long_ + why + rules), "1464px minmax(0, 1fr)", 16) + grid(opened + empty, "760px 760px", 16) + wide + other + broad


def SUPERSEDED():
    """The widths of this board, superseded 2026-12-14 by board 248 (direction D of the page Tag manager widths)."""
    return panel(cap("The widths superseded by board 248 (2026-12-14)")
                 + text("The owner chose direction D on the page Tag manager widths: under 2,400 px of window the chosen tag is one column at the measure "
                        "and the list takes the rest, gaining columns by its own width; from 2,400 px the list is a compact column, the tag the measure, and the tag's files the rest. "
                        "The list growing to a quarter (frame 5) and the panel's two and three columns (frames 5 and 7) are gone. The panel's sections, its folds and its actions stay as drawn here."),
                 gap=6, st="border: 1px solid var(--warn)")


def write(out):
    board(out, "UiTagManagerLayouts", "Tag manager: three layouts for the list and the panel", 2440, OWNER,
          "2026-12-13: A recommended and agreed by recommendation (board 243); B and C drawn for the comparison. 2026-12-14: the widths superseded by board 248", body_layouts, tone="ok", state="Decided")
    board(out, "UiTagManagerSide", "Tag manager: a list at the side, the chosen tag large", 5920, OWNER + " / folds: the rarely used sections folded, empty ones short / wide: totally broken on a larger screen / 2026-12-14: some 890 px empty at the right on a 3,826 px screen",
          "2026-12-13: layout A of board 242; the rarely used sections folded, one column, two in a wide window; agreed by recommendation. 2026-12-14: three columns from the broad breakpoint (frame 7), by recommendation; the same day the widths superseded by board 248 (D): the panel one column at the measure", body_side, w=3200, tone="ok", state="Sections agreed; widths superseded by 248")
