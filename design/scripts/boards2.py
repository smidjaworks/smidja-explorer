import io, json
P = "design/project/"
VARS = "--bg: #e7e7e7; --panel: #ffffff; --raised: #f2f2f2; --chip: #e6e6e6; --line: #c4c4c4; --text: #151515; --mute: #5a5a5a; --accent: #151515; --on: #ffffff; --on-accent: #ffffff; --warn: #8a5a00; --ok: #1f7a45; --danger: #b3261e; "
BASE = "width: 100%; min-height: 900px; box-sizing: border-box; background: var(--bg); color: var(--text); font-family: Geist, system-ui, sans-serif; font-size: 13px; "
MONO = "font-family: 'Geist Mono', monospace; font-size: 12px"
LAB = "font-size: 12px; font-weight: 600; color: var(--mute)"
PAL = ['#6b7f93', '#8c7767', '#5d7568', '#7d6a85', '#9a8d7b', '#4f5d72', '#85665c', '#5f7c80']

def X(name, attrs="", body="", style=None):
    st = ' style="%s"' % style if style else ""
    a = " " + attrs if attrs else ""
    return '<x-import component-from-global-scope="AtelierPaper.%s"%s%s>%s</x-import>' % (name, a, st, body)
def div(style, *kids): return '<div style="%s">%s</div>' % (style, "\n".join(kids))
def span(style, text): return '<span style="%s">%s</span>' % (style, text)
def lab(t): return span(LAB, t)
def mute(t): return span("color: var(--mute)", t)
def card(title, *kids, h=286): return div("min-height: %dpx; box-sizing: border-box; padding: 12px; border-radius: 10px; background: var(--panel); display: flex; flex-direction: column; gap: 10px" % h, lab(title), *kids)
def tiles(n, cols, state="default", off=0, ratio="1"):
    return div("display: grid; grid-template-columns: repeat(%d, minmax(0, 1fr)); gap: 6px" % cols,
        *[X("GridTile", 'ratio="%s" tone="%s"%s' % (ratio, PAL[(i * 3 + off) % 8], (' state="%s"' % (state[i] if isinstance(state, dict) and i in state else "default")) if isinstance(state, dict) else ' state="%s"' % state), style="display: block") for i in range(n)])
def page(title, body, data=None):
    d = json.dumps(data or {}, ensure_ascii=True)
    return ('<!doctype html>\n<html lang="en">\n<head>\n<meta charset="utf-8">\n<title>%s</title>\n<script src="./support.js"></script>\n'
      '<link rel="stylesheet" href="ds/atelier-paper/components/bundle.css">\n<script src="ds/atelier-paper/components/bundle.js"></script>\n</head>\n<body>\n<x-dc>\n<helmet>\n'
      '<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Geist:wght@400;500;600&family=Geist+Mono:wght@400;500&display=swap">\n<style>\nbody{margin:0}\n</style>\n</helmet>\n'
      '%s\n</x-dc>\n<script type="text/x-dc" data-dc-script data-props=\'{"$preview":{"width":1440,"height":900}}\'>\nclass Component extends DCLogic {\nrenderVals() {\nreturn Object.assign({ yes: true }, %s);\n}\n}\n</script>\n</body>\n</html>\n') % (title, body, d)
def sheet(cols, *cards): return div(VARS + BASE + "padding: 8px; display: grid; grid-template-columns: repeat(%d, minmax(0, 1fr)); gap: 8px; align-content: start" % cols, *cards)
def shell(*kids): return div(VARS + BASE + "padding: 0 8px 8px; display: flex; flex-direction: column; gap: 8px", *kids)
def tabstrip(items, cur, pill='tone="ok" action="Pause"', pilltext="Tagging 31,960 of 148,212"):
    return div("display: flex; flex-wrap: wrap; align-items: flex-end; gap: 4px; padding: 8px 4px 0",
        X("Tabs", 'items="%s" default-value="%s"' % (items, cur)),
        X("StatusPill", pill, pilltext, "margin-left: auto; margin-bottom: 2px"))
def sidebar():
    R = lambda l, extra="": X("SidebarRow", 'label="%s"%s' % (l, (" " + extra) if extra else ""), style="display: block")
    return div("flex: 1 1 228px; box-sizing: border-box; padding: 10px 8px; border-radius: 10px; background: var(--panel); display: flex; flex-direction: column; gap: 14px",
        div("display: flex; flex-direction: column; gap: 1px", div("padding: 4px 10px; " + LAB, "Library folders"), R("Refs", 'count="148,212"'), R("Characters", 'level="1" current="{{yes}}"'), R("Environments", 'level="1"'), R("Screenshots", 'count="6,034"')),
        div("display: flex; flex-direction: column; gap: 1px", div("padding: 4px 10px; " + LAB, "This PC"), R("Desktop"), R("Downloads"), R("Pictures"), R("Local Disk (C:)"), R("Data (D:)")))
def statusline(a, b, c="Worker ready"):
    return div("display: flex; flex-wrap: wrap; gap: 16px; padding: 0 8px; color: var(--mute); font-size: 12px", "<span>%s</span>" % a, '<span style="margin-left: auto">%s</span>' % b, '<span style="color: var(--ok)">%s</span>' % c)
def fact(k, v, mono=False): return div("display: flex; gap: 12px", span("flex: 0 0 96px; color: var(--mute)", k), span(("min-width: 0; overflow-wrap: anywhere; " + (MONO if mono else "")), v))
out = {}

# 20 Viewer: file panel (1a)
strip = [{"w": "%dpx" % w, "bg": PAL[(i * 3) % 8], "state": "selected" if i == 3 else "default"} for i, w in enumerate([50, 54, 108, 48, 72, 54, 128, 50, 58, 96, 50, 54, 108, 48, 72, 54])]
out["UiViewerInfo"] = ("Viewer with the file panel", page("Viewer with the file panel", div(VARS + BASE + "padding: 8px; display: flex; flex-direction: column; gap: 8px",
  div("display: flex; flex-wrap: wrap; align-items: center; gap: 10px; padding: 8px 10px; border-radius: 10px; background: var(--panel)",
    X("Button", 'icon="chevron-left"', "Characters"), span("font-weight: 600", "aemeath_fullbody_03.jpg"), span(MONO + "; color: var(--mute)", "4 of 1,204"),
    X("SegmentedControl", 'options="Fit,100%" default-value="Fit"', style="margin-left: auto"), X("Switch", 'label="Flip"'), X("Switch", 'label="Grey"'),
    X("Button", 'variant="quiet"', "Show in Explorer"), X("Button", 'variant="quiet"', "Delete")),
  div("flex: 1; display: flex; flex-wrap: wrap; gap: 8px",
    div("flex: 999 1 560px; min-width: 0; display: flex; flex-direction: column; gap: 8px",
      div("flex: 1; min-height: 560px; display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 16px; border-radius: 10px; background: var(--panel)",
        X("Button", 'shape="round" icon="chevron-left" icon-only="{{yes}}" aria-label="Previous image"'),
        div("position: relative; height: 560px; aspect-ratio: 0.707; border-radius: 4px; overflow: hidden; background: #6b7f93",
          div("position: absolute; left: 32%; right: 32%; bottom: 0; height: 60%; border-radius: 999px 999px 0 0; background: #c9d4de"),
          div("position: absolute; left: 41%; right: 41%; bottom: 57%; aspect-ratio: 1; border-radius: 50%; background: #c9d4de")),
        X("Button", 'shape="round" icon="chevron-right" icon-only="{{yes}}" aria-label="Next image"')),
      div("display: flex; gap: 6px; padding: 10px; border-radius: 10px; background: var(--panel); overflow: hidden",
        '<sc-for list="{{strip}}" as="t" hint-placeholder-count="16">\n' + X("GridTile", 'height="72" tone="{{t.bg}}" state="{{t.state}}"', style="flex: 0 0 {{t.w}}") + '\n</sc-for>')),
    div("flex: 1 1 360px; box-sizing: border-box; padding: 14px; border-radius: 10px; background: var(--panel); display: flex; flex-direction: column; gap: 16px",
      span("font-size: 15px; font-weight: 600", "File"),
      div("display: flex; flex-direction: column; gap: 8px",
        fact("Name", "aemeath_fullbody_03.jpg"), fact("Folder", "D:\\Refs\\Characters", True), fact("Kind", "JPEG image"), fact("Size", "2.4 MB"),
        fact("Dimensions", "2480 × 3508"), fact("Created", "12 Nov 2026, 21:04"), fact("Changed", "12 Nov 2026, 21:04")),
      div("display: flex; flex-wrap: wrap; gap: 8px", X("Button", 'size="sm"', "Copy path"), X("Button", 'size="sm"', "Open with the default program")),
      X("Field", 'multiline="{{yes}}" label="Note" value="Good reference for the coat folds. Compare with sheet 07."', style="display: block"),
      mute("Notes are saved as you type and are found by search."),
      div("margin-top: auto; display: flex; flex-direction: column; gap: 4px", lab("Keys"), mute("Left and Right: previous and next · F: flip · G: grey · Esc: back to the folder")))))
  , {"strip": strip}))

# 21 Phase 1a details
folder_menu = [{"label": "Open", "hint": "Enter", "active": True}, {"label": "Open in a new tab", "hint": "Middle click"}, "Show in Explorer", {"label": "Copy path", "hint": "Ctrl Shift C"}, "-", "Add to library", "-", {"label": "Move to the recycle bin", "hint": "Del", "danger": True}]
tree_menu = [{"label": "Open in a new tab", "active": True}, "Show in Explorer", "Copy path", "-", "Exclude from the library", "Remove from library folders", "-", "Look for changes now"]
empty_menu = [{"label": "Paste", "hint": "Ctrl V", "disabled": True}, "-", "Sort by", "Show in Explorer", {"label": "Copy path of this folder", "hint": "Ctrl Shift C"}, "-", {"label": "Look for changes now", "hint": "F5"}]
pillrow = lambda attrs, t: div("display: flex", X("StatusPill", 'ground="raised" ' + attrs, t))
out["UiDetails1a"] = ("Phase 1a details", page("Phase 1a details", sheet(3,
  card("Window buttons in the tab strip",
    div("display: flex; align-items: flex-end; gap: 4px; padding: 8px 8px 0; border-radius: 8px; background: var(--bg)",
      X("Tabs", 'items="Refs,Downloads" default-value="Refs"'), X("Button", 'variant="plain" size="sm" icon="plus" icon-only="{{yes}}" aria-label="New tab"', style="margin-bottom: 4px"),
      X("StatusPill", 'tone="ok" action="Pause"', "Thumbnails 380 of 412", "margin-left: auto; margin-bottom: 2px"),
      div("display: flex; gap: 0; margin-bottom: 2px", X("Button", 'variant="plain" size="sm" aria-label="Minimise"', "&#8211;"), X("Button", 'variant="plain" size="sm" aria-label="Maximise"', "&#9633;"), X("Button", 'variant="plain" size="sm" icon="close" icon-only="{{yes}}" aria-label="Close"'))),
    mute("The empty part of the strip drags the window; a double click on it maximises. The three buttons sit after the status pill. Close turns red under the pointer.")),
  card("Filter by kind",
    div("display: flex; flex-wrap: wrap; align-items: center; gap: 8px", X("SegmentedControl", 'options="All,Images,Video,Other" default-value="Images"'), X("Picker", 'value="Newest first"')),
    tiles(10, 5),
    span("margin-top: auto; color: var(--mute)", "1,204 images · 38 files of other kinds hidden")),
  card("Pause in phase 1a: one button",
    pillrow('tone="ok" action="Pause"', "Thumbnails 380 of 412"),
    pillrow('tone="warn" icon="pause" action="Resume"', "Paused by you"),
    pillrow('tone="warn" icon="pause"', "Paused: a game is running"),
    pillrow('tone="warn" icon="pause"', "Paused: on battery"),
    mute("Thumbnails for the folder on screen are still made while paused. An automatic pause ends by itself, so it has no button.")),
  card("Menu on a folder", div("display: flex", X("Menu", 'items="{{folderMenu}}"'))),
  card("Menu on a folder in the tree", div("display: flex", X("Menu", 'items="{{treeMenu}}"'))),
  card("Menu on the empty part of the grid", div("display: flex", X("Menu", 'items="{{emptyMenu}}"')), mute("Paste works from phase 1b.")),
  card("After a delete",
    div("display: flex", X("Toast", 'action="Open the recycle bin"', "3 files moved to the recycle bin")),
    mute("No undo in phase 1a: files are restored from the Windows recycle bin, and the app finds them again. Undo arrives in phase 3.")),
  card("Worker starting",
    pillrow("", "Worker starting"),
    div("display: grid; grid-template-columns: repeat(5, minmax(0, 1fr)); gap: 6px", *[X("GridTile", 'ratio="1" state="loading"', style="display: block") for _ in range(5)]),
    mute("Stored thumbnails show at once; new ones wait a moment until the worker answers.")),
  card("The library could not be updated",
    X("Dialog", 'title="The library could not be updated" cancel="Quit" confirm="Open the copy\'s folder"', "This version needs to change the library file and the change failed. Nothing was lost: the library was copied first to library-backup-2026-11-23.db. The details are in the log.", "display: block")),
), {"folderMenu": folder_menu, "treeMenu": tree_menu, "emptyMenu": empty_menu}))

# 22 List and details views (1b)
names = ["aemeath_fullbody_03.jpg", "aemeath_portrait_11.png", "coat_folds_study.psd", "expression_sheet_07.png", "hands_ref_pack.zip", "pose_run_cycle.gif", "turnaround_front.png", "turnaround_side.png", "weapon_callouts.pdf", "wip_lineart_02.clip"]
kinds = ["JPEG image", "PNG image", "Photoshop file", "PNG image", "ZIP archive", "GIF image", "PNG image", "PNG image", "PDF document", "Clip Studio file"]
rows = [{"selected": i in (1, 3), "cells": [n, {"text": "%.1f MB" % (0.8 + (i * 7) % 12 / 4), "mono": True}, kinds[i], {"text": ["2480 × 3508", "1600 × 1600", "4000 × 6000", "3000 × 2000", "", "640 × 640", "2048 × 2048", "2048 × 2048", "", ""][i], "mono": True}, ["Today 11:40", "Today 09:12", "Yesterday", "Yesterday", "12 Nov 2026", "12 Nov 2026", "8 Nov 2026", "8 Nov 2026", "2 Nov 2026", "28 Oct 2026"][i]]} for i, n in enumerate(names)]
COLS = "minmax(0, 1fr) 90px 150px 120px 120px"
out["UiListViews"] = ("Details view", page("Details view", shell(
  tabstrip("Refs,Downloads", "Refs"),
  div("display: flex; flex-wrap: wrap; align-items: center; gap: 8px; padding: 8px; margin-top: -8px; border-radius: 10px; background: var(--panel)",
    div("display: flex; gap: 2px", X("Button", 'variant="plain" icon="arrow-left" icon-only="{{yes}}" aria-label="Back"'), X("Button", 'variant="plain" icon="arrow-right" icon-only="{{yes}}" muted="{{yes}}" aria-label="Forward"'), X("Button", 'variant="plain" icon="arrow-up" icon-only="{{yes}}" aria-label="Up one folder"')),
    X("Breadcrumbs", 'items="Refs,Characters"', style="flex: 3 1 360px; min-width: 0"),
    X("Field", 'search="{{yes}}" placeholder="Search this folder by name"', style="flex: 2 1 240px; min-width: 0"),
    X("SegmentedControl", 'options="Grid,List,Details" default-value="Details"'),
    X("Button", 'icon="plus"', "New folder")),
  div("flex: 1; display: flex; flex-wrap: wrap; gap: 8px", sidebar(),
    div("flex: 999 1 560px; min-width: 0; box-sizing: border-box; padding: 12px 16px; border-radius: 10px; background: var(--panel); display: flex; flex-direction: column; gap: 2px",
      X("ListRow", 'header="{{yes}}" cells="{{head}}" columns="%s"' % COLS, style="display: block"),
      '<sc-for list="{{rows}}" as="r" hint-placeholder-count="10">\n' + X("ListRow", 'cells="{{r.cells}}" selected="{{r.selected}}" columns="%s"' % COLS, style="display: block") + '\n</sc-for>',
      div("margin-top: 20px; display: flex; flex-direction: column; gap: 8px", lab("List view: small thumbnails and names in columns"),
        div("display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 4px 16px",
          *[div("display: flex; align-items: center; gap: 8px; min-width: 0", X("GridTile", 'height="28" tone="%s"' % PAL[i % 8], style="flex: 0 0 28px"), span("min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap", n)) for i, n in enumerate(names[:9])])),
      X("SelectionBar", 'summary="2 selected" detail="4.3 MB"', X("Button", 'size="sm"', "Move to") + X("Button", 'size="sm"', "Copy to") + X("Button", 'size="sm"', "Rename") + X("Button", 'size="sm"', "Delete") + X("Button", 'size="sm" variant="primary"', "Clear"), "display: block; margin-top: auto"))),
  statusline("10 files", "Ctrl+1 grid · Ctrl+2 list · Ctrl+3 details")), {"head": ["Name", "Size", "Kind", "Dimensions", "Changed"], "rows": rows}))

# 23 File operations (1b)
out["UiFileOps"] = ("Copying, moving and dropping files", page("Copying, moving and dropping files", sheet(3,
  card("Files dragged in from Explorer",
    div("position: relative", tiles(10, 5, "cut"),
      div("position: absolute; inset: -4px; display: flex; align-items: center; justify-content: center; border: 2px dashed var(--text); border-radius: 8px; background: color-mix(in srgb, var(--panel) 80%, transparent)",
        div("display: flex; flex-direction: column; align-items: center; gap: 4px", span("font-size: 15px; font-weight: 600", "Copy 14 files to Characters"), mute("Hold Shift to move them instead")))),
    mute("Dropping on a folder tile, a folder in the tree or a tab copies into that folder.")),
  card("Copy in progress",
    X("Progress", 'value="62" max="140" label="Copying 62 of 140 files to Characters"', style="display: block"),
    div("display: flex; align-items: center; gap: 10px", mute("1.2 GB of 2.9 GB · about 40 seconds left"), X("Button", 'size="sm"', "Cancel", "margin-left: auto")),
    div("display: flex; margin-top: auto", X("StatusPill", 'ground="raised" tone="ok" action="Show"', "Copying 62 of 140")),
    mute("The dialog can be closed; the copy carries on and the status pill shows it.")),
  card("A file with the same name is already there",
    X("Dialog", 'title="turnaround_front.png is already in Characters" cancel="Skip" confirm="Keep both"', "The one in the folder: 2.1 MB, 8 Nov 2026. The one arriving: 2.4 MB, today. Keeping both names the new one turnaround_front (2).png.", "display: block"),
    div("display: flex; align-items: center; gap: 10px", X("Checkbox", 'default-checked="{{yes}}"'), "<span>Do the same for the other 5 clashes</span>", X("Button", 'size="sm" variant="quiet"', "Replace", "margin-left: auto"))),
  card("Finished", div("display: flex", X("Toast", 'action="Show"', "140 files copied to Characters")), div("display: flex", X("Toast", "", "3 files moved to Environments")),
    mute("Copied files in a library folder are tagged like any new file. Moved files keep their tags and notes.")),
  card("Some files could not be copied",
    X("Banner", 'tone="danger" title="3 of 140 files could not be copied." action="Show them"', "The other 137 are in Characters.", "display: block"),
    X("ListRow", 'cells="{{f1}}" columns="minmax(0, 1fr) minmax(0, 1fr)"', style="display: block"), X("ListRow", 'cells="{{f2}}" columns="minmax(0, 1fr) minmax(0, 1fr)"', style="display: block"), X("ListRow", 'cells="{{f3}}" columns="minmax(0, 1fr) minmax(0, 1fr)"', style="display: block"),
    div("display: flex; gap: 8px; margin-top: auto", X("Button", 'size="sm"', "Try these again"), X("Button", 'size="sm" variant="quiet"', "Copy the list"))),
  card("Cut, waiting for paste",
    tiles(10, 5, {2: "cut", 3: "cut", 7: "cut"}),
    span("margin-top: auto; color: var(--mute)", "Cut files are dimmed until they are pasted or Esc is pressed. Ctrl+X, Ctrl+C and Ctrl+V work inside the app only.")),
), {"f1": ["scan_0412.psd", "The file is open in another program"], "f2": ["very_long_name_final_v7.png", "The path would be longer than Windows allows"], "f3": ["notes_private.txt", "Windows does not allow reading this file"]}))

# 24 Organising (phases 2 and 3)
sr = lambda l, extra="": X("SidebarRow", 'label="%s"%s' % (l, (" " + extra) if extra else ""), style="display: block")
out["UiOrganise"] = ("Tag editor, saved views, undo and backup", page("Tag editor, saved views, undo and backup", sheet(2,
  card("Tags on a selection (phase 3)",
    X("SelectionBar", 'summary="38 selected" detail="Characters"', X("Button", 'size="sm" icon="tag"', "Tags") + X("Button", 'size="sm"', "Add to a collection") + X("Button", 'size="sm" variant="primary"', "Clear"), "display: block"),
    div("display: flex; flex-direction: column; gap: 10px; padding: 12px; border-radius: 8px; background: var(--raised)",
      X("Field", 'ground="panel" icon="plus" placeholder="Add a tag to all 38" key-hint="T"', style="display: block"),
      div("display: flex; flex-direction: column; gap: 6px", lab("On all 38"), div("display: flex; flex-wrap: wrap; gap: 6px", X("Chip", 'removable="{{yes}}"', "character: aemeath"), X("Chip", 'removable="{{yes}}"', "white hair"))),
      div("display: flex; flex-direction: column; gap: 6px", lab("On some"), div("display: flex; flex-wrap: wrap; gap: 6px", X("Chip", 'count="21" removable="{{yes}}"', "full body"), X("Chip", 'count="9" removable="{{yes}}"', "portrait"), X("Chip", 'count="4" removable="{{yes}}"', "rim light"))),
      mute("Clicking a tag under \"On some\" puts it on all 38. The cross removes it from every file that has it.")), h=430),
  card("Saved views and collections (phase 3)",
    div("display: flex; flex-wrap: wrap; gap: 12px",
      div("flex: 1 1 220px; display: flex; flex-direction: column; gap: 1px; padding: 8px; border-radius: 8px; background: var(--raised)",
        div("padding: 4px 10px; " + LAB, "Saved views"), sr("Backlit armour", 'icon="search" count="212"'), sr("Untagged this month", 'icon="search" count="1,930" current="{{yes}}"'),
        div("padding: 10px 10px 4px; " + LAB, "Collections"), sr("Coat project", 'count="64"'), sr("Favourites", 'count="318"'), sr("New collection", 'icon="plus" muted="{{yes}}"')),
      div("flex: 2 1 280px; display: flex; flex-direction: column; gap: 10px",
        div("display: flex; flex-wrap: wrap; align-items: center; gap: 6px", X("Chip", 'variant="filter" removable="{{yes}}"', "no tags"), X("Chip", 'variant="filter" removable="{{yes}}"', "added: this month"), X("Button", 'size="sm"', "Save changes", "margin-left: auto")),
        tiles(8, 4),
        mute("A saved view is a stored search and fills itself. A collection holds the files you put in it, in your order."))), h=430),
  card("Undo (phase 3)",
    div("display: flex", X("Toast", 'action="Undo"', "Added \"rim light\" to 500 files")),
    div("display: flex; flex-direction: column; gap: 2px",
      X("ListRow", 'header="{{yes}}" cells="{{uh}}" columns="110px minmax(0, 1fr) 90px"', style="display: block"),
      X("ListRow", 'cells="{{u1}}" columns="110px minmax(0, 1fr) 90px"', style="display: block"), X("ListRow", 'cells="{{u2}}" columns="110px minmax(0, 1fr) 90px"', style="display: block"), X("ListRow", 'cells="{{u3}}" columns="110px minmax(0, 1fr) 90px"', style="display: block")),
    mute("Ctrl+Z undoes the last change to tags, notes or collections. The list under Settings shows the last 50 and undoes any of them."), h=430),
  card("Backup and restore (phase 2)",
    div("display: flex; flex-wrap: wrap; align-items: center; gap: 12px; padding: 10px 12px; border-radius: 8px; background: var(--raised)",
      div("flex: 1 1 240px; display: flex; flex-direction: column; gap: 2px", span("font-weight: 600", "Backups of what you typed"), span(MONO + "; color: var(--mute)", "D:\\Backups\\reflib · 14 kept · 38 MB")),
      X("Button", 'size="sm" variant="quiet"', "Change folder"), X("Button", 'size="sm"', "Back up now")),
    div("display: flex; flex-wrap: wrap; align-items: center; gap: 12px", '<span style="flex: 1 1 200px">Back up by itself</span>', X("SegmentedControl", 'options="Every day,Every week,Never" default-value="Every day"')),
    div("display: flex; flex-direction: column; gap: 2px",
      X("ListRow", 'cells="{{b1}}" columns="150px minmax(0, 1fr) 90px"', style="display: block"), X("ListRow", 'cells="{{b2}}" columns="150px minmax(0, 1fr) 90px"', style="display: block"), X("ListRow", 'cells="{{b3}}" columns="150px minmax(0, 1fr) 90px"', style="display: block")),
    div("display: flex; align-items: center; gap: 10px", mute("A backup holds tags, notes, collections and settings. Thumbnails and model results are made again."), X("Button", 'size="sm"', "Restore the selected one", "margin-left: auto; flex: none")), h=430),
), {"uh": ["When", "What", ""], "u1": [{"text": "11:42", "mono": True}, "Added \"rim light\" to 500 files", "Undo"], "u2": [{"text": "11:30", "mono": True}, "Removed \"portrait\" from 12 files", "Undo"], "u3": [{"text": "10:58", "mono": True}, "Merged \"white_hair\" into \"white hair\"", "Undo"],
    "b1": [{"text": "Today 03:00", "mono": True}, "41,220 tags on 9,804 files · 312 notes", {"text": "2.8 MB", "mono": True}], "b2": [{"text": "Yesterday 03:00", "mono": True}, "40,870 tags on 9,761 files · 309 notes", {"text": "2.8 MB", "mono": True}], "b3": [{"text": "21 Nov 03:00", "mono": True}, "40,102 tags on 9,640 files · 301 notes", {"text": "2.7 MB", "mono": True}]}))

# 25 Similar and privacy (phases 4 and 5)
out["UiSimilarPrivacy"] = ("Find similar, and what was sent", page("Find similar, and what was sent", sheet(2,
  card("Find similar (phase 4)",
    div("display: flex; align-items: center; gap: 12px", X("GridTile", 'height="72" tone="#6b7f93" state="selected"', style="flex: 0 0 54px"),
      div("flex: 1; display: flex; flex-direction: column; gap: 2px", span("font-size: 15px; font-weight: 600", "Similar to aemeath_fullbody_03.jpg"), mute("Closest first · from the whole library")),
      X("SegmentedControl", 'options="Whole library,This folder" default-value="Whole library"')),
    div("display: flex; flex-wrap: wrap; align-items: center; gap: 12px", X("Slider", 'label="How close" value="70" min="0" max="100"', style="flex: 1 1 240px"), span(MONO + "; color: var(--mute)", "64 images")),
    div("display: grid; grid-template-columns: repeat(6, minmax(0, 1fr)); gap: 8px", *[X("GridTile", 'ratio="3 / 4" tone="%s" label="%s"' % (PAL[(i * 5) % 8], "%d%%" % (97 - i * 3)), style="display: block") for i in range(18)]),
    span("margin-top: auto; color: var(--mute)", "Opened from the viewer, or from the menu on a file. It opens as its own tab."), h=884),
  card("Privacy: what leaves this computer (phase 5)",
    div("display: flex; flex-wrap: wrap; align-items: center; gap: 12px; padding: 10px 12px; border-radius: 8px; background: var(--raised)",
      div("flex: 1 1 240px; display: flex; flex-direction: column; gap: 2px", span("font-weight: 600", "Allow servers outside this computer"), mute("Off: nothing is sent anywhere. Reverse image lookup and remote caption servers need it.")), X("Switch", 'default-checked="{{yes}}"')),
    div("display: flex; flex-direction: column; gap: 8px", lab("Never send files from"),
      div("display: flex; flex-wrap: wrap; align-items: center; gap: 6px", X("Chip", 'removable="{{yes}}"', "D:\\Refs\\_inbox\\private"), X("Chip", 'removable="{{yes}}"', "tag: personal"), X("Button", 'size="xs" icon="plus"', "Add a folder or tag"))),
    div("display: flex; flex-direction: column; gap: 8px", lab("Ask first"),
      div("display: flex; align-items: center; gap: 10px", X("Checkbox", 'default-checked="{{yes}}"'), "<span>Ask before the first image goes to a server it has not been sent to before</span>")),
    div("display: flex; flex-direction: column; gap: 2px",
      div("display: flex; align-items: baseline; gap: 10px; padding-bottom: 6px", span("font-size: 15px; font-weight: 600", "Sent"), span(MONO + "; color: var(--mute)", "212 images in the last 30 days"), X("Button", 'size="sm" variant="quiet"', "Save the list", "margin-left: auto")),
      X("ListRow", 'header="{{yes}}" cells="{{sh}}" columns="120px minmax(0, 1fr) 160px 120px"', style="display: block"),
      '<sc-for list="{{sent}}" as="r" hint-placeholder-count="8">\n' + X("ListRow", 'cells="{{r}}" columns="120px minmax(0, 1fr) 160px 120px"', style="display: block") + '\n</sc-for>'),
    span("margin-top: auto; color: var(--mute)", "The list is kept on this computer only. A server on this computer, such as your Qwen server at localhost, is not listed."), h=884),
), {"sh": ["When", "File", "To", "Why"], "sent": [[{"text": ["Today 11:40", "Today 11:40", "Today 09:02", "Yesterday", "Yesterday", "21 Nov", "21 Nov", "20 Nov"][i], "mono": True}, ["concept_sheet_14.png", "concept_sheet_15.png", "forest_path_02.png", "armour_back_light.jpg", "pose_run_cycle.gif", "turnaround_side.png", "hands_study_3.png", "city_night_wide.jpg"][i], ["saucenao.com", "saucenao.com", "saucenao.com", "danbooru.donmai.us", "saucenao.com", "saucenao.com", "[REMOTE SERVER]", "saucenao.com"][i], ["Find the source", "Find the source", "Find the source", "Read the tags", "Find the source", "Find the source", "Caption", "Find the source"][i]] for i in range(8)]}))

pos = {"UiViewerInfo": (3040, 5100, "20 Viewer: file panel (1a)"), "UiDetails1a": (4560, 5100, "21 Phase 1a details"), "UiListViews": (0, 6120, "22 List and details views (1b)"),
       "UiFileOps": (1520, 6120, "23 File operations (1b)"), "UiOrganise": (3040, 6120, "24 Tag editor, saved views, undo, backup"), "UiSimilarPrivacy": (4560, 6120, "25 Find similar and privacy")}
c = json.load(io.open(P + "canvas.json", encoding="utf-8"))
for k, (t, html) in out.items():
    f = k + ".dc.html"
    io.open(P + f, "w", encoding="utf-8", newline="\n").write(html)
    x, y, title = pos[k]
    c["boards"][f] = {"x": x, "y": y, "w": 1440, "h": 900, "title": title, "expand": "fill", "page": "ui"}
    if f not in c["order"]: c["order"].append(f)
    print(f, html.count("<div"), html.count("</div>"), html.count("<x-import"), html.count("</x-import>"))
io.open(P + "canvas.json", "w", encoding="utf-8", newline="\n").write(json.dumps(c, indent=1))
