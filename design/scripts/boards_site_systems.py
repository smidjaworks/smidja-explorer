# Board 252, the operating systems on the site's Features page: what runs where today and what is planned, in two
# directions, with boardkit.py:
#   python -X utf8 design/scripts/boards_site_systems.py design/canvas/project
import sys

from boardkit import board, c, cap, col, div, el, numbered, panel, questions, row, small, table

OWNER = "2026-12-16: we should also have a table with the features that are supported and not yet supported, and the OS support that is planned; create the design first"

OK, WARN, MUTE = "ok", "warn", "mute"


def st(tone, label):
    return el("Status", label, tone=tone)


SUPPORTED, UNTRIED, PLANNED, NO = st(OK, "Supported"), st(WARN, "Not tried yet"), st(MUTE, "Planned"), st(MUTE, "Won't do")
NOW, TRYING = st(OK, "In 0.1.0"), st(WARN, "Experimental")
SHARED, BUILD = st(WARN, "To be tried"), st(MUTE, "To be built")

SYSTEMS = [
    ("Windows 11, 64-bit", SUPPORTED, "The system the app is made and tested on. Everything marked In 0.1.0 works on it."),
    ("Windows 10", UNTRIED, "It may work, but nobody has checked yet, so it isn't promised."),
    ("Linux, 64-bit", PLANNED, "After the Windows release, with no date. The next table says what's left."),
    ("macOS", NO, "Decided against: the models need an NVIDIA card with CUDA, which today's Macs don't have."),
]

LINUX = [
    ("Browsing, tags, search, duplicates and sequences", SHARED, "The same code as on Windows. It builds for Linux but has never run there."),
    ("The window, tabs and the picture grid", SHARED, "The first thing to try: are they fast enough in Linux's web view?"),
    ("Recycle bin, watched folders and opening in the file manager", BUILD, "Linux has its own way for each. The recycle bin is written and tested, the other two are not. Deleting will still only move files to the bin."),
    ("The tray, and starting with the system", BUILD, "The GNOME desktop needs an extension of its own to show a tray icon."),
    ("Tags, descriptions and Find similar by models", BUILD, "With an NVIDIA card, as on Windows."),
    ("Extensions", SHARED, "They run in Docker, Node or Python. One that brings a Windows program needs a Linux one too."),
    ("An installer and updates", BUILD, "An AppImage or a .deb package."),
]

W_SYS = ["minmax(0, 3fr)", "140px", "minmax(0, 6fr)"]


def cells(rows):
    return [(a, {"text": b}, n) for a, b, n in rows]


def systems():
    return panel(c("Heading", "What you can run it on today, and what's planned. No dates: a system is here once it works.", level="2", title="Where it runs") +
                 table(["System", "Status", "What that means"], cells(SYSTEMS), "Where it runs", W_SYS), gap=12, pad=16)


def linux():
    return panel(c("Heading", "Planned; only small parts are written. There's nothing to download for Linux yet.", level="2", title="What Linux still needs") +
                 table(["Part of the app", "On Linux", "Why"], cells(LINUX), "What Linux still needs", W_SYS), gap=12, pad=16)


FEATURES = [
    ("Browsing", [
        ("Folders, tabs and pins", "Any folder on your PC, in tabs", NOW, SHARED, "Works"),
        ("Copy, move and rename", "It asks what to do when a name is taken", NOW, BUILD, "Works"),
        ("Photoshop, Clip Studio Paint, Krita, PureRef and camera raw", "Their previews, without opening the program", TRYING, SHARED, "Works"),
        ("More animated formats", "APNG, animated AVIF and JPEG XL", PLANNED, PLANNED, "—")]),
    ("Tags and review", [
        ("Tags by hand", "Your own tags, each of a kind", NOW, SHARED, "Works"),
        ("Suggested tags, answered in Review", "Models suggest; you accept or reject", NOW, BUILD, "Needs the card")]),
    ("Keeping things safe", [
        ("Undo and redo", "Almost every change can be undone", NOW, SHARED, "Works"),
        ("Deleting only to the recycle bin", "Off until you allow it", NOW, BUILD, "Works")]),
]


def feature_rows(full):
    out = []
    for g, fs in FEATURES:
        for i, (n, what, win, lin, card) in enumerate(fs):
            cells = [n, {"text": what}, {"text": win}] + ([{"text": lin}] if full else []) + [{"text": card, **({"tone": "ok"} if card == "Works" else {})}]
            out.append({"key": f"{g}{i}", "group": {"key": g, "title": g}, "cells": cells})
    return out


def features(full):
    cols = [{"key": "f", "label": "Feature", "width": "minmax(0, 3fr)"}, {"key": "w", "label": "What it does", "width": "minmax(0, 4fr)"},
            {"key": "s", "label": "Windows" if full else "Status", "width": "140px"}]
    if full:
        cols.append({"key": "l", "label": "Linux", "width": "140px"})
    cols.append({"key": "c", "label": "Without an NVIDIA card", "width": "180px"})
    return panel(c("Table", st="display: flex", aria_label="Features", columns=cols, rows=feature_rows(full), wrap=True) +
                 small("The other chapters follow, as on board 202."), gap=8, pad=16)


FILTERS = [{"value": "all", "label": "All"}, {"value": "now", "label": "In 0.1.0"}, {"value": "trying", "label": "Experimental"}, {"value": "planned", "label": "Planned"}]


def page(title, inner, w=1440):
    body = div(col(c("Heading", "What smidja explorer does today, what you can try that is still being tested, and what is planned.", level="1", title="Features") + inner, gap=24),
               "padding: 40px 24px; box-sizing: border-box")
    return col(cap(title) + div(body, f"width: {w}px; box-sizing: border-box; border-radius: 10px; background: var(--bg); box-shadow: 0 0 0 1px var(--line)"), gap=6, st="flex: none")


def filters():
    return c("SegmentedControl", st="display: inline-flex", options=FILTERS, value="all", aria_label="Show")


def facts(items):
    return panel(c("Facts", st="display: block", rows=True, items=[{"label": a, "value": b, "note": n} for a, b, n in items]), gap=8, pad=12)


def body():
    a = page("A (agreed, built). Two short tables under the features: the systems, and what Linux still needs. Status in the features stays about Windows",
             filters() + features(False) + systems() + linux())
    b = page("B. One table: a Windows and a Linux column for every feature", filters() + features(True))
    narrow = col(cap("A at 390 px: the same two tables as rows, as the features are (board 202, D7)") +
                 div(col(c("Heading", "", level="2", title="Where it runs") + facts(SYSTEMS) + c("Heading", "", level="2", title="What Linux still needs") + facts(LINUX[:3]), gap=16),
                     "width: 390px; box-sizing: border-box; padding: 24px 16px; border-radius: 10px; background: var(--bg); box-shadow: 0 0 0 1px var(--line)"), gap=6, st="flex: none")
    words = panel(cap("What each word promises") + table(["Word", "Means", "Kept true by"], [
        ("Supported", "Made and tested on it", "Download's system requirements say the same"),
        ("Not tried yet", "It may work; nobody has checked", "docs/plan.md, Windows 10 tried"),
        ("To be tried", "The code is shared and builds, but has never run there", "docs/linux-port.md, What is ready"),
        ("To be built", "Work of its own for that system", "docs/linux-port.md, Next steps"),
        ("Planned", "Decided and wanted, no date", "docs/plan.md"),
        ("Won't do", "Decided against", "docs/plan.md, Not doing")], "What each word promises", ["140px", "minmax(0, 1fr)", "minmax(0, 1fr)"]), gap=12, pad=16)
    side = col(b + row(narrow + col(words +
               numbered("Why A", [
                   "Only small parts are written for Linux, so in B its column says nothing a visitor can use yet, on every row of the long table.",
                   "What differs by system is a few parts of the app, not each feature: seven rows say it whole.",
                   "When Linux can be downloaded, B becomes the better table: the column then says what works. The change is one column."]) +
               questions([
                   ("Is this the table you meant?", "yes: “OSS support” read as the operating systems. If you meant open-source programs or libraries, say so, and it becomes another table."),
                   ("Where does it go?", "on Features, under the table of features and above What it won't do; the macOS line moves from there into Where it runs. Download's requirements link to it."),
                   ("Say what Linux still needs at all?", "yes. It answers “is it close?” honestly, without a date."),
                   ("A row for graphics cards (NVIDIA, AMD, Intel)?", "no. Without an NVIDIA card already says it for each feature."),
                   ("Windows 10 as Not tried yet, or left out?", "said. People will ask, and it is the truth.")]), gap=8, st="flex: 1"), gap=16, st="align-items: flex-start"), gap=24, st="flex: 1")
    return div(a + side, "display: flex; gap: 24px; align-items: flex-start")


if __name__ == "__main__":
    board(sys.argv[1], "UiSiteSystems", "The site: where the app runs, and what Linux still needs", 1800, OWNER,
          "A agreed 2026-12-16 and built: site/features.json holds both tables, in English and Czech; B kept for the day Linux can be downloaded", body, tone="ok", state="Agreed and built")
