# Generates boards 223 to 229 (the Extensions redesign: A chosen and built 2026-12-11, B not chosen): python design/scripts/ext_redesign.py design/canvas/project
import html, os, sys

OUT = sys.argv[1]

def esc(s):
    return html.escape(str(s), quote=True)

def imp(comp, attrs=None, children="", style="display: block"):
    a = "".join(f' {k}="{esc(v)}"' for k, v in (attrs or {}).items())
    st = f' style="{style}"' if style else ""
    return f'<x-import component-from-global-scope="AtelierPaper.{comp}"{a}{st}>{children}</x-import>'

CARD_ATTRS = ["name", "publisher", "source", "icon", "src", "summary", "level", "level-detail", "state", "state-label",
              "action", "action-state", "muted", "focus", "layout", "size", "asks", "version", "toggle"]

def camel(k):
    p = k.split("-")
    return p[0] + "".join(x.title() for x in p[1:])

def cards(listname, n, style="display: flex"):
    a = "".join(f' {k}="{{{{c.{camel(k)}}}}}"' for k in CARD_ATTRS)
    return (f'<sc-for list="{{{{{listname}}}}}" as="c" hint-placeholder-count="{n}">'
            f'<x-import component-from-global-scope="AtelierPaper.ExtensionCard"{a} style="{style}"></x-import></sc-for>')

def grid(inner, cols=3, gap=16):
    return f'<div style="display: grid; grid-template-columns: repeat({cols}, minmax(0, 1fr)); gap: {gap}px; align-items: stretch">{inner}</div>'

def col(inner, gap=8, extra=""):
    return f'<div style="display: flex; flex-direction: column; gap: {gap}px; min-width: 0{extra}">{inner}</div>'

def rowd(inner, gap=8, extra=""):
    return f'<div style="display: flex; flex-wrap: wrap; align-items: center; gap: {gap}px; min-width: 0{extra}">{inner}</div>'

def mute(t, extra=""):
    return f'<span style="color: var(--mute){extra}">{esc(t)}</span>'

def caption(t):
    return f'<span style="font-size: 12px; font-weight: 600; color: var(--mute)">{esc(t)}</span>'

YES = "{{yes}}"

def window(label, tabs, body, w=1600):
    bar = imp("StatusBar", {"aria-label": "Status bar", "items": "{{bar}}", "end": "0.1.0"})
    tools = imp("MenuButton", {"label": "Tools", "size": "sm", "items": "{{toolItems}}"}, style="display: flex")
    title = imp("TitleBar", {"aria-label": "Window", "ground": "light", "brand": "mark", "tabs": "{{" + tabs + "}}"}, tools)
    return col(caption(label) +
               f'<div style="position: relative; width: {w}px; height: 1000px; flex: none; box-sizing: border-box; overflow: hidden; border-radius: 8px; box-shadow: 0 0 0 1px var(--line); background: var(--bg); display: flex; flex-direction: column">'
               + title +
               f'<div style="flex: 1; min-height: 0; padding: 0 8px 8px; display: flex; gap: 8px">{body}</div>'
               + bar + '</div>', gap=6, extra="; flex: none")

PANEL = "box-sizing: border-box; border-radius: 10px; background: var(--panel)"

# ---- Direction A: the Extensions tab -------------------------------------------------------------

def a_nav(current, narrow=False):
    rows = [("Discover", "sparkle", "", False), ("Installed", "extension", "3", False), ("Updates", "download", "1", True)]
    r = ""
    for label, icon, count, alert in rows:
        at = {"label": label, "icon": icon}
        if count: at["count"] = count
        if alert: at["alert"] = YES
        if label == current: at["current"] = YES
        r += imp("SidebarRow", at)
    src = imp("Heading", {"level": "3", "title": "Sources"}) + \
        imp("SidebarRow", {"label": "smidja-explorer-extensions", "icon": "cloud", "note": "11:30", "title": "Read at 11:30"}) + \
        imp("SidebarRow", {"label": "smidja marketplace", "icon": "cloud", "note": "not open yet", "muted": YES})
    foot = imp("SidebarRow", {"label": "Add from a file…", "icon": "plus"}) + imp("SidebarRow", {"label": "Extension settings", "icon": "shield", "title": "Settings › Extensions: the switches"})
    return (f'<nav aria-label="Extensions" style="flex: 0 0 232px; {PANEL}; padding: 12px 8px; display: flex; flex-direction: column; gap: 2px">'
            + r + '<div style="height: 12px"></div>' + src + '<div style="flex: 1"></div>' + foot + '</nav>')

def trust_line(count=None):
    left = (f'<div style="flex: 1 1 520px; display: flex; align-items: center; gap: 8px; color: var(--mute)">'
            + imp("Icon", {"name": "shield", "size": "14"}, style="display: inline-flex")
            + '<span>Each extension runs as you, starts switched off, and gets only what you allow at its review.</span>'
            + imp("Button", {"variant": "plain", "size": "xs"}, "How they are checked", style="display: inline-flex") + '</div>')
    right = ""
    if count:
        right = (f'<div style="display: flex; align-items: center; gap: 4px; color: var(--mute)"><span>{esc(count)}</span>'
                 + imp("Button", {"variant": "plain", "size": "xs", "icon": "refresh", "icon-only": YES, "aria-label": "Read the lists again", "title": "Read the lists again"}, style="display: inline-flex") + '</div>')
    return rowd(left + right, gap=12)

def discover_head(title="Discover", count=None, search=True):
    end = ""
    if search:
        end = (imp("Field", {"search": YES, "placeholder": "Search extensions", "aria-label": "Search extensions", "key-hint": "Ctrl F"}, style="display: block; width: 360px")
               + imp("MenuButton", {"label": "Filter", "icon": "menu", "items": "{{filterItems}}", "align": "end"}, style="display: flex"))
    head = rowd(f'<div style="flex: 1 1 auto">{imp("Heading", {"level": "1", "title": title})}</div>' + end, gap=8)
    return col(head + trust_line(count), gap=10)

def a_content(inner, pad="24px 28px"):
    return f'<main style="flex: 1 1 0; min-width: 0; {PANEL}; padding: {pad}; display: flex; flex-direction: column; gap: 20px; overflow: hidden">{inner}</main>'

# ---- Settings (direction B and A's slim section) --------------------------------------------------

def settings_nav():
    return (f'<nav aria-label="Settings" style="flex: 0 0 232px; {PANEL}; padding: 12px 8px; display: flex; flex-direction: column; gap: 1px">'
            + imp("Field", {"search": YES, "placeholder": "Search settings", "aria-label": "Search settings", "key-hint": "Ctrl F"}, style="display: block; margin-bottom: 8px")
            + '<sc-for list="{{sections}}" as="g" hint-placeholder-count="4"><div style="display: flex; flex-direction: column; gap: 1px">'
            + imp("Heading", {"level": "3", "title": "{{g.title}}"})
            + '<sc-for list="{{g.rows}}" as="s" hint-placeholder-count="6">'
            + imp("SidebarRow", {"label": "{{s.label}}", "current": "{{s.current}}", "note": "{{s.note}}"})
            + '</sc-for></div></sc-for></nav>')

def b_head(seg, search):
    h = imp("Heading", {"level": "1", "title": "Extensions"})
    segc = imp("SegmentedControl", {"options": "{{segments}}", "default-value": seg, "aria-label": "Extensions"}, style="display: inline-flex")
    end = ""
    if search:
        end = (imp("Field", {"search": YES, "placeholder": "Search extensions", "aria-label": "Search extensions", "key-hint": "Ctrl F"}, style="display: block; width: 320px")
               + imp("MenuButton", {"label": "Filter", "icon": "menu", "items": "{{filterItems}}", "align": "end"}, style="display: flex"))
    return col(rowd(f'<div style="flex: 1 1 auto">{h}</div>' + "", gap=8) + rowd(f'<div style="flex: 1 1 auto">{segc}</div>' + end, gap=8), gap=12)

def b_panel(inner):
    return settings_nav() + f'<main style="flex: 1 1 0; min-width: 0; {PANEL}; padding: 24px 28px; display: flex; flex-direction: column; gap: 18px; overflow: hidden">{inner}</main>'

# ---- Shared pieces -------------------------------------------------------------------------------

def installed_list():
    return col(cards("installed3", 3), gap=6)

def more_to_discover():
    return col(imp("Heading", {"level": "4", "title": "More to discover", "action": "Open Discover"}) + grid(cards("more3", 3)), gap=10, extra="; margin-top: 12px")

def installed_summary():
    return mute("2 on, 1 off. An update waits for Source lookup.")

def empty_installed(cols=3):
    e = imp("EmptyState", {"icon": "extension", "title": "No extensions yet", "action": "Open Discover"},
            "Extensions add a command, a part in the viewer or a tab of their own. Start with one listed below, or add one from a file someone gave you.")
    starters = col(imp("Heading", {"level": "4", "title": "To start with", "note": "listed by smidja-explorer-extensions"})
                   + grid(cards("starters", 3), cols=cols), gap=10)
    foot = rowd(mute("Or add a package from a file:") + imp("Button", {"variant": "plain", "size": "sm", "icon": "plus"}, "Add from a file…", style="display: inline-flex"), gap=4)
    return e + starters + foot

def installed_states():
    """Box 3 of board 224: Installed while its list is read, when the read failed, and the empty state's other two cases, at 1:1."""
    def state(title, inner):
        return col(caption(title) + inner, gap=6)
    body = "Extensions add a command, a part in the viewer or a tab of their own. "
    return (f'<div style="{PANEL}; padding: 24px; display: flex; flex-direction: column; gap: 16px">'
            + caption("3 The other states of Installed, at 1:1")
            + state("While the list is first read: TabState loading, shown past wait-slow",
                    imp("TabState", {"state": "loading", "title": "Reading the extensions…"}))
            + state("The read failed: LoadFailed above the head, Try again reads it again",
                    imp("LoadFailed", {"title": "The extensions could not be read", "action": "Try again"},
                        "The data folder could not be read."))
            + state("None installed, no source readable: Open Sources, no starters",
                    imp("EmptyState", {"icon": "extension", "title": "No extensions yet", "action": "Open Sources"},
                        body + "No source can be read now: check them in Sources, or add one from a file someone gave you."))
            + state("None installed, the sources not read yet: Open Discover, no starters",
                    imp("EmptyState", {"icon": "extension", "title": "No extensions yet", "action": "Open Discover"},
                        body + "Start with one listed in Discover, or add one from a file someone gave you."))
            + '</div>')

def one_listed(cols=3):
    span = cols - 1
    end = (f'<div style="grid-column: span {span}; box-sizing: border-box; border-radius: 8px; border: 1px dashed var(--line); padding: 16px; display: flex; align-items: center; justify-content: center">'
           + imp("EmptyState", {"plain": YES, "icon": "cloud", "title": "That is every extension listed so far", "action": "Sources"},
                 "The sources you read list no more for now. You can add a source you trust in Extension settings, or add an extension from a file.")
           + '</div>')
    return grid(cards("one", 1) + end, cols=cols)

def item_body(back, about="What it does", signed="Who made and checked it"):
    head = rowd(
        imp("ExtensionIcon", {"name": "search", "size": "64"}, style="display: inline-flex")
        + col(imp("Heading", {"level": "1", "title": "Source lookup", "meta": "smidja · 0.2.0"})
              + '<span style="font-size: 15px; line-height: 22px">Finds where a picture came from and suggests its post and artist.</span>'
              + rowd(imp("TrustMark", {"level": "reviewed", "detail": "0.2.0", "title": "The smidja marketplace reviewed this version"}, style="display: inline-flex")
                     + mute("Listed by smidja-explorer-extensions"), gap=10), gap=6, extra="; flex: 1 1 400px")
        + col(imp("Button", {"variant": "primary", "icon": "download"}, "Install…", style="display: inline-flex") + mute("180 kB · opens the review first", "; font-size: 12px"), gap=4, extra="; align-items: flex-end"),
        gap=16, extra="; align-items: flex-start")
    left = col(imp("Heading", {"level": "2", "title": about})
               + '<p style="margin: 0; max-width: 640px">Sends a small copy of the picture you choose to SauceNAO and shows the posts it finds, with their artist and site. You pick the one that is right; its address and artist become the picture\'s source and tags. Nothing is sent until you ask, one picture at a time.</p>'
               + '<div style="height: 8px"></div>'
               + imp("Heading", {"level": "2", "title": "What it asks for"}, "You choose at the review; nothing is given before.")
               + imp("PermissionList", {"groups": "{{perms}}", "read-only": YES, "aria-label": "What it asks for"}), gap=10, extra="; flex: 3 1 0")
    right = col(imp("Heading", {"level": "2", "title": signed})
                + imp("PropertyList", {"items": "{{who}}"})
                + imp("Heading", {"level": "2", "title": "What it needs"})
                + imp("PropertyList", {"items": "{{needs}}"})
                + imp("Heading", {"level": "2", "title": "Versions", "count": "2"})
                + imp("PropertyList", {"items": "{{versions}}"}), gap=10, extra="; flex: 2 1 0")
    return (rowd(imp("Button", {"variant": "plain", "size": "sm", "icon": "arrow-left"}, back, style="display: inline-flex")
                 + '<span style="flex: 1"></span>' + mute("Alt+Left goes back"), gap=8)
            + head + f'<div style="display: flex; gap: 40px; min-width: 0">{left}{right}</div>')

def updates_body(title_level="1", with_head=True):
    head = ""
    if with_head:
        head = rowd(f'<div style="flex: 1 1 auto">{imp("Heading", {"level": title_level, "title": "Updates", "count": "1"})}</div>'
                    + imp("Button", {"icon": "refresh"}, "Check now", style="display: inline-flex"), gap=8)
    return (head
            + mute("Looked at 11:30 in 1 source. An update is looked for where it was installed from, and nothing changes until you review it.")
            + col(cards("updates", 1), gap=6)
            + col(imp("Heading", {"level": "4", "title": "Up to date", "count": "2"}) + col(cards("uptodate", 2), gap=6), gap=8)
            + mute("Looks once a day while the marketplace is on. Change it in Extension settings."))

# ---- Board shell ---------------------------------------------------------------------------------

ROOT = ("--bg: #e7e7e7; --panel: #ffffff; --raised: #f2f2f2; --chip: #e6e6e6; --line: #c4c4c4; --text: #151515; --mute: #5a5a5a; "
        "--accent: #151515; --on: #ffffff; --on-accent: #ffffff; --warn: #8a5a00; --ok: #1f7a45; --danger: #b3261e; --mark: #d4d4d4; "
        "--thumb-cool: #6b7f93; --thumb-warm: #8c7767; width: 100%; min-height: {h}px; box-sizing: border-box; background: var(--bg); color: var(--text); "
        "font-family: Geist, system-ui, sans-serif; font-size: 13px; line-height: 20px; padding: 0 8px 8px; display: flex; flex-wrap: wrap; align-items: flex-start; align-content: flex-start; gap: 8px")

# Where each board stands: direction A was chosen by the owner on 2026-12-11 and built the same day, B was not.
CHOSEN = ("ok", "check", "Built: A, the owner chose 2026-12-11")
NOT_CHOSEN = ("idle", "info", "Not chosen")
STANDING = {"UiExtRedesign": CHOSEN, "UiExtTabInstalled": CHOSEN, "UiExtTabDiscover": CHOSEN, "UiExtTabItem": CHOSEN,
            "UiExtTabNarrow": CHOSEN, "UiExtInSettings": NOT_CHOSEN, "UiExtInSettingsItem": NOT_CHOSEN}

def status_line(detail, standing):
    tone, icon, label = standing
    return ('<div style="flex: 1 1 100%; display: flex; align-items: center; gap: 8px; padding: 8px 4px 0">'
            + imp("Status", {"tone": tone, "icon": icon, "detail": detail}, label, style="display: flex") + '</div>')

def note_box(title, body, dashed=False):
    b = "; border: 1px dashed var(--line)" if dashed else ""
    return (f'<div style="{PANEL}; padding: 12px; display: flex; flex-direction: column; gap: 6px{b}">'
            + caption(title) + body + '</div>')

def para(t):
    return f'<span>{esc(t)}</span>'

def items_list(var, n):
    return (f'<sc-for list="{{{{{var}}}}}" as="r" hint-placeholder-count="{n}"><span><span style="font-family: \'Geist Mono\', monospace; font-size: 12px; color: var(--mute)">{{{{r.n}}}}</span> {{{{r.text}}}}</span></sc-for>')

def board(stem, title, h, comment, status, left, right, js_extra, preview_w=2960):
    return f'''<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>{esc(title)}</title>
<script src="./support.js"></script>
<link rel="stylesheet" href="ds/atelier-paper/components/bundle.css">
<script src="ds/atelier-paper/components/bundle.js"></script>
</head>
<body>
<x-dc>
<helmet>
<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Geist:wght@400;500;600&amp;family=Geist+Mono:wght@400;500&amp;display=swap">
<style>
body{{margin:0}}
</style>
</helmet>
<div style="{ROOT.format(h=h)}">

<!-- {comment} -->
{status_line(status, STANDING[stem])}

<div style="flex: 0 0 1600px; min-width: 0; display: flex; flex-direction: column; gap: 24px; padding-top: 8px">
{left}
</div>

<div style="flex: 1 1 600px; min-width: 0; padding-top: 30px; display: flex; flex-direction: column; gap: 8px">
{right}
</div>

</div>
</x-dc>
<script type="text/x-dc" data-dc-script data-props='{{"$preview":{{"width":{preview_w},"height":{h}}}}}'>
{JS_PRELUDE}
class Component extends DCLogic {{
renderVals() {{
const D = data();
{js_extra}
return Object.assign(D, extra);
}}
}}
</script>
</body>
</html>
'''

JS_PRELUDE = r'''// The Extensions redesign (boards 223 to 229), proposed: the same sample extensions on every board.
const gesturePic = 'data:image/svg+xml;base64,PHN2ZyB4bWxucz0naHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmcnIHZpZXdCb3g9JzAgMCA2NCA2NCc+PHJlY3Qgd2lkdGg9JzY0JyBoZWlnaHQ9JzY0JyByeD0nMTQnIGZpbGw9JyMxZjVmOGInLz48Y2lyY2xlIGN4PSczMicgY3k9JzM0JyByPScxNycgZmlsbD0nbm9uZScgc3Ryb2tlPScjZmZmJyBzdHJva2Utd2lkdGg9JzUnLz48cGF0aCBkPSdNMzIgMjR2MTBsNyA1JyBzdHJva2U9JyNmZmIzNDcnIHN0cm9rZS13aWR0aD0nNScgZmlsbD0nbm9uZScgc3Ryb2tlLWxpbmVjYXA9J3JvdW5kJy8+PHBhdGggZD0nTTI3IDEyaDEwJyBzdHJva2U9JyNmZmYnIHN0cm9rZS13aWR0aD0nNScgc3Ryb2tlLWxpbmVjYXA9J3JvdW5kJy8+PC9zdmc+';
function card(name, publisher, icon, summary, level, levelDetail, asks, more) {
  return Object.assign({ name, publisher, source: '', icon, src: name === 'Gesture timer' ? gesturePic : '', summary, level, levelDetail, state: 'none', stateLabel: '', action: 'Install', actionState: {}, muted: false, focus: false, layout: 'card', size: 'lg', asks: asks || [], version: '', toggle: null }, more || {});
}
const ask = (icon, label) => ({ icon, label });
function data() {
  const A = window.AtelierPaper;
  const R = window.React;
  const el = (c, p, ...k) => (A && A[c] ? R.createElement(A[c], p, ...k) : null);
  const tabs = (items, value) => el('Tabs', { fit: 'shrink', items, value, 'aria-label': 'Open folders and tools' });
  const catalogue = [
    card('Dead link checker', 'smidja', 'external', 'Tags the pictures whose source page is gone.', 'reviewed', '0.2.0', [ask('cloud', 'Reaches the sites they came from'), ask('tag', 'Adds tags')]),
    card('Gesture timer', 'Linework Studio', 'brush', 'Shows pictures one after another for timed gesture drawing.', 'verified-publisher', 'Linework Studio', [ask('images', 'Reads the pictures you pick'), ask('layers', 'A tab of its own')]),
    card('Palette lab', 'mapmaker', 'palette', 'Builds a study palette from the pictures you pick.', 'verified-publisher', 'mapmaker', [ask('images', 'Reads the pictures you pick'), ask('folder', 'Writes to one folder')], { state: 'needs', stateLabel: 'Needs smidja explorer 1.6', muted: true, actionState: { disabled: true, reason: 'This version is older' } }),
    card('Rule engine', 'smidja', 'layers', 'Tags new pictures by rules you write.', 'reviewed', '0.4.0', [ask('file', 'Reads file facts'), ask('tag', 'Adds tags')]),
    card('Similarity map', 'mapmaker', 'find-similar', 'Lays your library out by likeness on one map.', 'signed', 'r2hd 6yqn', [ask('eye', 'Reads image likeness'), ask('layers', 'A tab of its own')]),
    card('Source lookup', 'smidja', 'search', 'Finds where a picture came from and suggests its post and artist.', 'reviewed', '0.2.0', [ask('cloud', 'Sends a small copy to saucenao.com'), ask('tag', 'Adds tags')], { state: 'update', stateLabel: '0.2.0 to review', action: 'Update' }),
    card('Tag translator', 'Kana Works', 'book', 'Turns Japanese, Chinese and Korean raw tags into your tag names.', 'reviewed', '1.2.0', [ask('file', 'Reads sidecar tags'), ask('tag', 'Adds tags')], { state: 'installed', stateLabel: 'Installed', action: 'Open' }),
    card('Wayback', 'archive-tools', 'bookmark', 'Finds archived copies of source pages that are gone.', 'signed', 'k8pd 2wqa', [ask('cloud', 'Reaches web.archive.org')]),
  ];
  const byName = (n) => catalogue.find((c) => c.name === n);
  const one = [Object.assign({}, byName('Dead link checker'))];
  const starters = ['Dead link checker', 'Source lookup', 'Gesture timer'].map((n) => Object.assign({}, byName(n), { state: 'none', stateLabel: '', action: 'Install' }));
  const listRow = (c, more) => Object.assign({}, c, { layout: 'list', size: 'md', asks: [], level: '', levelDetail: '', action: 'Open', state: 'none', stateLabel: '' }, more || {});
  const installed3 = [
    listRow(byName('Source lookup'), { version: '0.1.0', summary: 'In the viewer and in the menus. Last used today at 10:42.', state: 'update', stateLabel: '0.2.0 waiting', toggle: { checked: true, label: 'Source lookup on' } }),
    listRow(byName('Dead link checker'), { version: '0.2.0', summary: 'In the menus and the Queue. Checked 1,204 links yesterday.', toggle: { checked: true, label: 'Dead link checker on' } }),
    listRow(byName('Tag translator'), { version: '1.2.0', summary: 'Off: its commands and its part in the viewer are hidden.', muted: true, toggle: { checked: false, label: 'Tag translator on' } }),
  ];
  const updates = [listRow(byName('Source lookup'), { version: '0.1.0', summary: 'Asks for one thing more: the facts of the picture.', state: 'update', stateLabel: '0.2.0 waiting', action: 'Review…' })];
  const uptodate = [installed3[1], installed3[2]].map((c) => Object.assign({}, c, { toggle: null, state: 'none', summary: '', action: '' }));
  const more3 = ['Gesture timer', 'Rule engine', 'Wayback'].map((n) => Object.assign({}, byName(n)));
  const rows = catalogue.map((c) => Object.assign({}, c, { layout: 'row', size: 'md', asks: [] }));
  const installedNarrow = installed3.map((c) => Object.assign({}, c, { summary: '' }));
  const sections = [
    { title: 'Library', rows: [{ label: 'Folders' }, { label: 'Files' }, { label: 'Tags' }, { label: 'Browsing' }, { label: 'Sidebar' }, { label: 'Viewer' }] },
    { title: 'Models and work', rows: [{ label: 'Models' }, { label: 'Background work' }] },
    { title: 'Data', rows: [{ label: 'Backup and transfer' }, { label: 'Thumbnails' }, { label: 'Storage' }] },
    { title: 'App', rows: [{ label: 'Window and tray' }, { label: 'Appearance' }, { label: 'Language' }, { label: 'Privacy' }, { label: 'Assistants (MCP)' }, { label: 'Extensions', current: true, note: '2 on' }] },
  ];
  const segments = [{ value: 'installed', label: 'Installed 3' }, { value: 'browse', label: 'Discover' }, { value: 'updates', label: 'Updates 1' }];
  const filterItems = [{ label: 'Sort by name', value: 'name', checked: true }, { label: 'Sort by newest version', value: 'new' }, { label: 'Sort by publisher', value: 'pub' }, '-', { label: 'Every source', value: 'all', checked: true }, { label: 'smidja-explorer-extensions', value: 'gh' }, { label: 'smidja marketplace', value: 'mk', disabled: true }, '-', { label: 'Only ones I can install', value: 'can' }];
  const toolItems = [{ label: 'Queue', hint: 'Ctrl J' }, { label: 'Review' }, { label: 'Duplicates' }, { label: 'People' }, '-', { label: 'Extensions', hint: 'Ctrl Shift X' }, { label: 'Settings', hint: 'Ctrl ,' }];
  const bar = [{ key: 'up', tone: 'ok', label: 'Up to date', detail: 'last at 11:30' }, { key: 'eng', tone: 'ok', label: 'Image engine', detail: 'ready' }];
  const extTab = 'Extensions';
  const perms = [
    { title: 'What it may read', items: [{ id: 'p', label: 'The picture you choose', line: 'A small copy, one picture at a time' }, { id: 'f', label: 'The facts of the picture', line: 'Size, date, the source already known', added: true }] },
    { title: 'What it may change', items: [{ id: 't', label: 'Tags and the source', line: 'Only the ones you accept', kind: 'write' }] },
    { title: 'Where it shows', items: [{ id: 'v', label: 'A part in the viewer', kind: 'place' }, { id: 'c', label: 'Commands in the menus', kind: 'place' }] },
    { title: 'What it reaches', items: [{ id: 'n', label: 'saucenao.com', line: 'Over HTTPS, with your key', warn: true }] },
  ];
  const who = [{ label: 'Publisher', value: 'smidja' }, { label: 'Key', value: 'ed25519: ei3j krjv 6gne voxn', mono: true }, { label: 'Listed by', value: 'smidja-explorer-extensions' }, { label: 'Checked', value: 'Manifest, files and their hashes, signature' }];
  const needs = [{ label: 'Runs as', value: 'A Go program, on this computer' }, { label: 'Reaches', value: 'saucenao.com' }, { label: 'Licence', value: 'MIT' }];
  const versions = [{ label: '0.2.0', value: 'Today. Suggests the artist too.' }, { label: '0.1.0', value: '3 Nov. The first.' }];
  const narrowSeg = [{ value: 'browse', label: 'Discover' }, { value: 'installed', label: 'Installed 3' }, { value: 'updates', label: 'Updates 1' }];
  const sw = (on, label) => el('Switch', { defaultChecked: on, 'aria-label': label });
  const levelPick = el('MenuButton', { label: 'Least level', value: 'Signed', size: 'sm', items: [{ label: 'Signed', checked: true }, { label: 'Verified publisher' }, { label: 'Reviewed' }] });
  return {
    yes: true, no: false, catalogue, one, starters, installed3, installedNarrow, more3, updates, uptodate, rows, sections, segments, filterItems, toolItems, bar, perms, who, needs, versions, narrowSeg,
    sw, levelPick, el,
    tabsA: tabs(['Refs', extTab], 'Extensions'), tabsB: tabs(['Refs', 'Settings'], 'Settings'),
    count8: '8 extensions · 2 sources · read 11:30', count1: '1 extension · 1 source · read 11:30',
  };
}'''

def ctrl(name):
    return "{{" + name + "}}"

# ---- Boards --------------------------------------------------------------------------------------

boards = {}

# 224 A Installed
a_inst = a_nav("Installed") + a_content(
    rowd(f'<div style="flex: 1 1 auto">{imp("Heading", {"level": "1", "title": "Installed", "count": "3"})}</div>'
         + imp("Button", {"icon": "plus"}, "Add from a file…", style="display: inline-flex"), gap=8)
    + trust_line()
    + installed_summary() + installed_list() + more_to_discover())
a_empty = a_nav("Installed") + a_content(
    rowd(f'<div style="flex: 1 1 auto">{imp("Heading", {"level": "1", "title": "Installed"})}</div>'
         + imp("Button", {"icon": "plus"}, "Add from a file…", style="display: inline-flex"), gap=8)
    + trust_line() + empty_installed())
left = window("1 Installed, none yet: the empty state points to Discover and shows the first extensions", "tabsA", a_empty) + \
       window("2 Installed with three: one with an update waiting, one switched off", "tabsA", a_inst)
right = (note_box("Direction A, the Extensions tab", para("Extensions is a tab of its own, as People and Duplicates are: opened from Tools (Extensions, Ctrl Shift X), from the sidebar's Extensions row, and from every notice that today opens Settings › Extensions. Its left column is its own: Discover, Installed with the count, Updates with the count as an alert, the sources with when each was read, and at the foot Add from a file… and Extension settings."))
         + note_box("1 Empty", para("An EmptyState in place of the grey box: what an extension is in one line, Open Discover as its one button, and the first three extensions of the sources read, as large cards, so the first install is one press from here. Add from a file… stays in the header and at the foot. Until the sources are read, the body says Discover in place of below; with no source readable the starters are left out and the EmptyState's button is Open Sources (box 3)."))
         + installed_states()
         + note_box("2 Three installed", para("One ExtensionCard per extension in the new list layout: the mark at 32, the name over its publisher and version, one line of where it shows and what it did last, a Status only when something waits (0.2.0 waiting, Stopped after failing, Revoked), its own switch and Open. Switched off, the row is muted and its line says what is hidden. The whole row opens its page; the switch and Open are their own Tab stops. Under the list, More to discover shows three large cards not installed yet, so a short list never leaves the page empty.") + para("The master switch, Extensions on, is in Extension settings. While it is off a warn Banner leads this list: Extensions are off, with Switch on."))
         + note_box("The short trust line", para("One line with the shield in place of the paragraph: Each extension runs as you, starts switched off, and gets only what you allow at its review. How they are checked opens a dialog of the levels and what each checked (ADR 0076). The line is the same on Discover, Installed and an extension's page."))
         + note_box("Keys", para("Ctrl Shift X opens the tab. Ctrl 1, 2, 3 go to Discover, Installed, Updates while it is open. In the list: Up and Down move between rows, Enter opens, Space switches the row's extension on or off.")))
boards["UiExtTabInstalled"] = ("A: Extensions as a tab, Installed (empty and three)", 2200, "Board 224, proposed 2026-12-11: direction A, Installed.", "Direction A, board 224: Installed in the Extensions tab, empty and with three. Drawn 2026-12-11 for the owner's word that the page needs rework; the owner chose A the same day; built 2026-12-11", left, right, "const extra = {};")

# 225 A Discover
a_d8 = a_nav("Discover") + a_content(discover_head(count="8 extensions · 2 sources · read 11:30") + grid(cards("catalogue", 8)))
a_d1 = a_nav("Discover") + a_content(discover_head(count="1 extension · 1 source · read 11:30") + one_listed())
left = window("1 Discover with one extension: the card, and what to do next beside it", "tabsA", a_d1) + \
       window("2 Discover with eight: the gallery of large cards", "tabsA", a_d8)
nosrc = (f'<div style="{PANEL}; padding: 24px; display: flex; flex-direction: column; gap: 16px">'
         + caption("3 No source can be read: in the content's place, at 1:1")
         + discover_head(count="No list read yet", search=False)
         + imp("TabState", {"state": "empty", "icon": "cloud", "title": "No list of extensions can be read yet", "action": "Open sources"},
               "Extensions are listed by sources you trust. The smidja marketplace opens later, and smidja-explorer-extensions is read once the app has its key. Installed extensions work as before, and one can be added from a file.")
         + '</div>')
right = (note_box("A large card (ExtensionCard size lg, new in the system)", para("The mark at 64; the name at 15 px over the publisher; one line of what it does; what it asks for at a glance, two or three short items with their icons, from its manifest; at the foot the level (TrustMark), its state if any, and one quiet button. The whole card opens its page; Install opens the review, never installs.") + para("Three columns at 1,600 px, two under 1,200, rows under 720 (board 227)."))
         + note_box("The header", para("Discover, then the search and one Filter menu at the right: the sort, the source and Only ones I can install are in it, each ticked when set, and a set filter shows as a chip under the search (Only ones I can install ×). The count sits at the right of the trust line, in plural forms that work: 8 extensions · 2 sources · read 11:30, 1 extension · 1 source (board 223 has the en and cs strings), with Read again as its small refresh button."))
         + note_box("One extension", para("A lone card is no longer lost in empty space: beside it a dashed box says that this is all for now and why, with Sources as its button. With two the box takes one column; with three or more it is gone."))
         + nosrc
         + note_box("Why Discover", para("Browse is the name of the app's own page of folders and pictures; Discover cannot be taken for it, and says what the place is for. Updates and Installed keep their names.")))
boards["UiExtTabDiscover"] = ("A: Discover, one extension and eight", 2200, "Board 225, proposed 2026-12-11: direction A, Discover.", "Direction A, board 225: Discover in the Extensions tab, with one extension, with eight, and with no source readable. Drawn 2026-12-11; the owner chose A the same day; built 2026-12-11", left, right, "const extra = {};")

# 226 A item and updates
a_item = a_nav("Discover") + a_content(item_body("Discover", about="About", signed="Who signed it") + "", pad="20px 28px")
a_upd = a_nav("Updates") + a_content(updates_body())
left = window("1 An extension's page, from Discover", "tabsA", a_item) + window("2 Updates: one waiting, two up to date", "tabsA", a_upd)
right = (note_box("An extension's page", para("A head that reads at a glance: the mark at 64, the name with its publisher and version, the one-line pitch, the level, where it is listed; Install… as the view's one primary button, with its size and opens the review first. Under it two columns: what it does and what it asks for (the PermissionList read only, New on what an update adds) at the left; who made and checked it, what it needs and the versions at the right. Installed, the button is Open, with the switch beside it, and the page gains Activity and Settings as on board 191."))
         + note_box("Updates", para("The same list rows as Installed: the update's row says what it asks for that is new, its Status 0.2.0 waiting and Review… as its button, which opens the update review (board 210). Up to date lists the rest, quietly, so the page is never only a sentence. Check now reads the sources once; the daily look is a switch in Extension settings, named in the last line."))
         + note_box("Kept from boards 208 to 211", para("The review before an install, the download states, levels and revocation are unchanged; only where they are opened from changes. A revoked version shows on its Installed row as a danger Status and leads the Updates list.")))
boards["UiExtTabItem"] = ("A: An extension's page and Updates", 2200, "Board 226, proposed 2026-12-11: direction A, an extension's page and Updates.", "Direction A, board 226: an extension's page and Updates in the Extensions tab. Drawn 2026-12-11; the owner chose A the same day; built 2026-12-11", left, right, "const extra = {};")

# 227 A narrow + settings slim
def a_narrow(which):
    seg = imp("SegmentedControl", {"options": "{{narrowSeg}}", "default-value": which, "aria-label": "Extensions", "fill": YES}, style="display: flex")
    if which == "browse":
        inner = (imp("Heading", {"level": "1", "title": "Discover"})
                 + rowd(f'<div style="flex: 1 1 200px">{imp("Field", {"search": YES, "placeholder": "Search extensions", "aria-label": "Search extensions"})}</div>' + imp("MenuButton", {"label": "Filter", "icon": "menu", "items": "{{filterItems}}", "align": "end"}, style="display: flex"))
                 + mute("8 extensions · 2 sources · read 11:30") + col(cards("rows", 8), gap=6))
    else:
        inner = (rowd(f'<div style="flex: 1 1 auto">{imp("Heading", {"level": "1", "title": "Installed", "count": "3"})}</div>' + imp("Button", {"icon": "plus", "size": "sm"}, "From a file…", style="display: inline-flex"))
                 + installed_summary() + col(cards("installedNarrow", 3), gap=6))
    return f'<main style="flex: 1 1 0; min-width: 0; {PANEL}; padding: 16px; display: flex; flex-direction: column; gap: 14px; overflow: hidden">{seg}{inner}</main>'

def a_settings():
    rows = (imp("SettingRow", {"title": "Extensions on", "hint": "Off stops them all at once: calls under way are cancelled, their parts and commands go. What they found stays.", "control": ctrl("swOn")})
            + imp("SettingRow", {"title": "Reach the marketplace", "hint": "Reads the lists of the sources below. Off: nothing is sent, and Discover says so.", "control": ctrl("swReach")})
            + imp("SettingRow", {"title": "Least level to install", "hint": "An extension below it can be seen, not installed.", "control": ctrl("levelPick")})
            + imp("SettingRow", {"title": "Look for updates once a day", "hint": "Only while the marketplace is on, and never at the start. Each request is in Privacy › Sent.", "control": ctrl("swDaily")}))
    srcs = (imp("Heading", {"level": "2", "title": "Sources", "count": "3", "action": "Add a source…"}, "Each source is a signed list of extensions, read only if it is signed by the key it was given.")
            + imp("SettingRow", {"title": "smidja marketplace", "hint": "Built in. Not open yet.", "control": ctrl("swSrc1")})
            + imp("SettingRow", {"title": "smidja-explorer-extensions", "hint": "Built in. Read at 11:30; lists 8.", "control": ctrl("swSrc2")})
            + imp("SettingRow", {"title": "127.0.0.1:8791", "hint": "Added by you. Off.", "control": ctrl("swSrc3")}))
    head = rowd(f'<div style="flex: 1 1 auto">{imp("Heading", {"level": "1", "title": "Extensions"}, "Programs that add to the app. Find, install and manage them in the Extensions tab; these are the switches over all of them.")}</div>'
                + imp("Button", {"icon": "arrow-right"}, "Open Extensions", style="display: inline-flex"), gap=8, extra="; align-items: flex-start")
    return settings_nav() + f'<main style="flex: 1 1 0; min-width: 0; {PANEL}; padding: 24px 28px; display: flex; flex-direction: column; gap: 10px; overflow: hidden">{head}<div style="height: 6px"></div>{rows}<div style="height: 10px"></div>{srcs}</main>'

narrow_pair = ('<div style="display: flex; gap: 24px; align-items: flex-start">'
               + window("1 Discover at 720 px: the column becomes segments, cards become rows", "tabsA", a_narrow("browse"), w=720)
               + window("2 Installed at 720 px", "tabsA", a_narrow("installed"), w=720) + '</div>')
left = narrow_pair + window("3 Settings › Extensions keeps only the switches and a way to the tab", "tabsB", a_settings())
right = (note_box("Narrow", para("Under 960 px the tab's own column folds into a SegmentedControl across the top (Discover, Installed 3, Updates 1); under 720 px Discover's cards become ExtensionCard rows (as built today, board 207) and Installed's rows drop their line. The sources and Add from a file… move into the Filter menu and the header."))
         + note_box("Settings › Extensions", para("What stays in Settings is what sets the rules for all of them: Extensions on, Reach the marketplace, Least level to install, Look for updates once a day, and the sources with their switches and Add a source… (built as the source cards of board 206, drawn short here). The app has no developer mode, so Add from a folder and by address stay in Installed's Add menu. The heading's line says where the rest went, with Open Extensions as its button. Settings' search still finds each switch, and searching extension names offers the tab."))
         + note_box("What moves out of Settings", para("The list of installed extensions, Discover, Updates, an extension's page and the review: all into the tab. The sidebar row in Settings keeps its note (2 on).")))
boards["UiExtTabNarrow"] = ("A: Narrow, and Settings with the switches only", 2200, "Board 227, proposed 2026-12-11: direction A, narrow widths and the slim Settings section.", "Direction A, board 227: the Extensions tab at 720 px, and Settings › Extensions with only the switches. Drawn 2026-12-11; the owner chose A the same day; built 2026-12-11",
                                   left, right, "const extra = { swOn: D.sw(true, 'Extensions on'), swReach: D.sw(true, 'Reach the marketplace'), swDaily: D.sw(false, 'Look for updates once a day'), swSrc1: D.sw(true, 'smidja marketplace'), swSrc2: D.sw(true, 'smidja-explorer-extensions'), swSrc3: D.sw(false, '127.0.0.1:8791') };")

# 228 B Installed + Browse
b_on = imp("SettingRow", {"title": "Extensions on", "hint": "Off stops them all at once. What they found stays.", "control": ctrl("swOn")})
b_empty = b_panel(b_head("installed", False) + b_on + empty_installed())
b_inst = b_panel(b_head("installed", False) + b_on + rowd(f'<div style="flex: 1 1 auto">{installed_summary()}</div>' + imp("Button", {"icon": "plus", "size": "sm"}, "Add from a file…", style="display: inline-flex")) + installed_list() + more_to_discover())
b_d1 = b_panel(b_head("browse", True) + trust_line("1 extension · 1 source · read 11:30") + one_listed())
b_d8 = b_panel(b_head("browse", True) + trust_line("8 extensions · 2 sources · read 11:30") + grid(cards("catalogue", 8)))
left = (window("1 Installed, none yet", "tabsB", b_empty) + window("2 Installed with three", "tabsB", b_inst)
        + window("3 Discover with one", "tabsB", b_d1) + window("4 Discover with eight", "tabsB", b_d8))
right = (note_box("Direction B, inside Settings", para("Extensions stays a section of Settings, with the same new parts as A: the list rows with their switches, the large cards with what they ask for, the empty states, the one Filter menu, the short trust line and the counts with working plurals. The long paragraph goes; the segments stay as the section's way between its three views, named Installed 3, Discover, Updates 1."))
         + note_box("What B cannot fix", para("Settings' own column takes 232 px and its search sits over everything, so the gallery has less room, and Discover still reads as a setting: a place to shop inside a page of switches. Extensions on sits over the list, where it is easy to press by mistake. Notices and the Tools menu still open Settings, so an extension's page shows Settings' column beside it."))
         + note_box("Kept as A", para("The cards, rows, empty states and counts are the same components in both directions, so choosing B now and A later costs only the move.")))
boards["UiExtInSettings"] = ("B: Inside Settings, Installed and Discover", 4300, "Board 228, proposed 2026-12-11: direction B, Installed and Discover inside Settings.", "Direction B, board 228: Settings › Extensions redesigned in place, Installed (empty, three) and Discover (one, eight). Drawn 2026-12-11; the owner chose A instead, so B is kept only as the road not taken",
                             left, right, "const extra = { swOn: D.sw(true, 'Extensions on') };")

# 229 B item, updates, narrow
b_item = b_panel(item_body("Discover"))
b_upd = b_panel(b_head("updates", False) + updates_body(with_head=False))
def b_narrow():
    seg = imp("SegmentedControl", {"options": "{{segments}}", "default-value": "browse", "aria-label": "Extensions", "fill": YES}, style="display: flex")
    inner = (rowd(imp("Button", {"variant": "plain", "size": "sm", "icon": "arrow-left"}, "Settings", style="display: inline-flex"))
             + imp("Heading", {"level": "1", "title": "Extensions"}) + seg
             + rowd(f'<div style="flex: 1 1 200px">{imp("Field", {"search": YES, "placeholder": "Search extensions", "aria-label": "Search extensions"})}</div>' + imp("MenuButton", {"label": "Filter", "icon": "menu", "items": "{{filterItems}}", "align": "end"}, style="display: flex"))
             + mute("8 extensions · 2 sources · read 11:30") + col(cards("rows", 8), gap=6))
    return f'<main style="flex: 1 1 0; min-width: 0; {PANEL}; padding: 16px; display: flex; flex-direction: column; gap: 14px; overflow: hidden">{inner}</main>'
left = window("1 An extension's page inside Settings", "tabsB", b_item) + window("2 Updates", "tabsB", b_upd) + \
       window("3 At 720 px: Settings' column gives way to a back button", "tabsB", b_narrow(), w=720)
right = (note_box("The page in B", para("The same head and columns as A, in Settings' panel: 232 px narrower, so the right column wraps sooner. Back returns to Discover inside Settings."))
         + note_box("Narrow in B", para("Under 960 px Settings' own column folds behind a Settings back button, as it does today; the segments then fill the width.")))
boards["UiExtInSettingsItem"] = ("B: Inside Settings, the page, Updates and narrow", 3250, "Board 229, proposed 2026-12-11: direction B, an extension's page, Updates and the narrow width inside Settings.", "Direction B, board 229: an extension's page, Updates and 720 px inside Settings. Drawn 2026-12-11; the owner chose A instead, so B is kept only as the road not taken",
                               left, right, "const extra = {};")

# 223 Overview and recommendation
def sidebar_inset():
    rows = (imp("Heading", {"level": "3", "title": "To sort out"}) + imp("SidebarRow", {"label": "Review", "icon": "eye", "count": "38"})
            + imp("SidebarRow", {"label": "Duplicates", "icon": "images", "count": "12"})
            + imp("Heading", {"level": "3", "title": "In the pictures"}) + imp("SidebarRow", {"label": "People", "icon": "users"})
            + imp("Heading", {"level": "3", "title": "Extensions"}) + imp("SidebarRow", {"label": "Extensions", "icon": "extension", "count": "1", "alert": YES, "title": "1 update waiting"})
            + imp("SidebarRow", {"label": "Similarity map", "icon": "find-similar", "level": "1"}))
    return f'<div style="width: 240px; {PANEL}; padding: 12px 8px; display: flex; flex-direction: column; gap: 1px">{rows}</div>'

hero = window("Direction A, chosen: Discover in the Extensions tab, eight extensions", "tabsA", a_nav("Discover") + a_content(discover_head(count="8 extensions · 2 sources · read 11:30") + grid(cards("catalogue", 8))))
left = hero
right = (note_box("Chosen: A, Extensions as a tab of its own", para("Extensions become a place, not a setting: room for a gallery, a list with switches, an item page with space, and Settings back to switches only. It matches how People, Duplicates and an extension's own tool tab already open (Tools and the sidebar), and it frees the name Browse. B is the smaller change and keeps every part of A's look, but discovery stays a page of Settings with a column of other settings beside it.") + para("Costs of A: a new tool tab (ToolKind extensions, its title and key), the notices that open Settings › Extensions retargeted to the tab, the sidebar row, and Settings' section cut to its switches. The new parts are the same in A and B, so they can be built first."))
         + note_box("The two directions", imp("Table", {"aria-label": "Direction A and B compared", "columns": "{{cmpCols}}", "rows": "{{cmpRows}}", "wrap": YES}, style="display: flex"))
         + note_box("How A is opened", rowd(sidebar_inset() + col(para("Tools › Extensions (Ctrl Shift X), today's Manage extensions….") + para("The sidebar: a section Extensions, hidden and moved as the others (board 103), with the row Extensions, its count the updates waiting as an alert, and under it each extension's tab place (board 197).") + para("Each notice, toast and the Updates pill opens the tab at its view."), gap=6, extra="; flex: 1 1 300px"), gap=16, extra="; align-items: flex-start"))
         + note_box("Plurals fixed, en and cs", para("Today one string holds two counts and pluralises only the first: 1 extension from 1 sources. Proposed: two plural strings joined by the screen, so each count takes its own form, and no Czech preposition that changes with the number.") + imp("Table", {"aria-label": "The count's strings", "columns": "{{i18nCols}}", "rows": "{{i18nRows}}", "wrap": YES}, style="display: flex"))
         + note_box("New in the design system (published first)", para("ExtensionCard size lg: the mark at 64, the name at 15 px, asks (what it asks for at a glance). ExtensionCard layout list: Installed's row with its switch, replacing the Table of board 189. States off and failed. ExtensionIcon 64. No other new component: EmptyState, TabState, SidebarRow, MenuButton, SettingRow and TrustMark as they are."))
         + note_box("Decided by the owner, 2026-12-11", items_list("questions", 5)))
js223 = r'''const extra = {
  cmpCols: '160px minmax(0, 1fr) minmax(0, 1fr)',
  cmpRows: [
    { cells: ['Where', 'A tab, from Tools and the sidebar', 'Settings › Extensions'] },
    { cells: ['Between views', 'Its own column: Discover, Installed, Updates, the sources', 'Segments under the heading'] },
    { cells: ['Room for cards', 'Three columns of 400 px', 'Three columns of 380 px; two sooner'] },
    { cells: ['Settings', 'Only the switches and the sources', 'Everything, as today'] },
    { cells: ['Notices open', 'The tab at its view', 'Settings at the section'] },
    { cells: ['Work', 'New tool tab, links moved, Settings cut', 'The section redrawn'] },
  ],
  i18nCols: '170px minmax(0, 1fr) minmax(0, 1fr)',
  i18nRows: [
    { cells: ['market.count.extensions', 'one {count} extension, other {count} extensions', 'one, few, many, other {count} rozšíření'] },
    { cells: ['market.count.sources', 'one {count} source, other {count} sources', 'one {count} zdroj, few {count} zdroje, many and other {count} zdrojů'] },
    { cells: ['market.count', '{extensions} · {sources} · read {time}', '{extensions} · {sources} · načteno {time}'] },
    { cells: ['market.count.unread', '{extensions} · {sources} · not read yet', '{extensions} · {sources} · zatím nenačteno'] },
    { cells: ['Shown', '1 extension · 1 source · read 11:30', '1 rozšíření · 1 zdroj · načteno 11:30; 8 rozšíření · 2 zdroje'] },
  ],
  questions: [
    { n: 'X1', text: 'A or B. Chosen: A, the Extensions tab.' },
    { n: 'X2', text: 'The name of the gallery: Discover, as Browse is the app\'s own page. Chosen: Discover.' },
    { n: 'X3', text: 'The sidebar: a section Extensions with the row and each extension\'s tab place. Chosen: the section.' },
    { n: 'X4', text: 'Ctrl Shift X for the tab (free today). Chosen: Ctrl Shift X.' },
    { n: 'X5', text: 'Installed\'s rows: the line says where it shows and what it did last, or the extension\'s own summary. Chosen: where it shows and what it did last.' },
  ],
};'''
boards["UiExtRedesign"] = ("The Extensions redesign: two directions and the recommendation", 2000, "Board 223, proposed 2026-12-11: the owner said the extensions page needs rework, it needs to be nicer. Two directions, A (a tab of its own) and B (inside Settings), drawn at 1,600 by 1,000 on boards 224 to 229.", "Board 223: the Extensions redesign. The owner, 2026-12-11: the extensions page needs rework, it needs to be nicer. The owner chose A on 2026-12-11, with the recommendations for X2 to X5; boards 224 to 227 draw A, 228 and 229 draw B, not chosen",
                          left, right, js223)

for stem, (title, h, comment, status, l, r, js) in boards.items():
    with open(os.path.join(OUT, stem + ".dc.html"), "w", encoding="utf-8", newline="\n") as f:
        f.write(board(stem, title, h, comment, status, l, r, js))
    print(stem, h)
