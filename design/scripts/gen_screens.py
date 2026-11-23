import io
X = '<x-import component-from-global-scope="AtelierPaper.%s"'
B, F, T, R, P, C = X % 'Button', X % 'Field', X % 'GridTile', X % 'SidebarRow', X % 'Picker', X % 'Chip'
TOK = "--bg: #e7e7e7; --panel: #ffffff; --raised: #f2f2f2; --chip: #e6e6e6; --line: #c4c4c4; --text: #151515; --mute: #5a5a5a; --accent: #151515; --on: #ffffff; --on-accent: #ffffff; --warn: #8a5a00; --ok: #1f7a45; --danger: #b3261e;"
HEADER = '''<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>%(title)s</title>
<script src="./support.js"></script>
<link rel="stylesheet" href="ds/atelier-paper/components/bundle.css">
<script src="ds/atelier-paper/components/bundle.js"></script>
</head>
<body>
<x-dc>
<helmet>
<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Geist:wght@400;500;600&family=Geist+Mono:wght@400;500&display=swap">
<style>
body{margin:0}
a{color:inherit}
.cap{font-size:11px;font-weight:600;letter-spacing:.06em;text-transform:uppercase;color:var(--mute)}
.mono{font-family:'Geist Mono',monospace;font-size:12px}
.mute{color:var(--mute)}
</style>
</helmet>
<div style="%(tok)s width: 100%%; min-height: 900px; box-sizing: border-box; %(root)s background: var(--bg); color: var(--text); font-family: Geist, system-ui, sans-serif; font-size: 13px; line-height: 20px">
%(body)s
</div>
</x-dc>
<script type="text/x-dc" data-dc-script data-props='{"$preview":{"width":1440,"height":900}}'>
class Component extends DCLogic {
renderVals() {
%(js)s
}
}
</script>
</body>
</html>
'''
def page(name, title, root, body, js="return { yes: true };"):
    s = HEADER % dict(title=title, tok=TOK, root=root, body=body, js=js)
    io.open("design/project/" + name, "w", encoding="utf-8", newline="\n").write(s)
    print(name, len(s))

def row(label, count=None, level=0, current=False, note=None, muted=False, alert=False):
    a = ' label="%s"' % label
    if count: a += ' count="%s"' % count
    if level: a += ' level="%d"' % level
    if current: a += ' current="{{yes}}"'
    if note: a += ' note="%s"' % note
    if muted: a += ' muted="{{yes}}"'
    if alert: a += ' alert="{{yes}}"'
    return R + a + ' style="display: block"></x-import>'
HEAD = '<div class="cap" style="padding: 4px 10px">%s</div>'
NAV = '''<div style="display: flex; gap: 2px">
%(B)s variant="plain" icon="arrow-left" icon-only="{{yes}}" muted="{{yes}}" aria-label="Back"></x-import>
%(B)s variant="plain" icon="arrow-right" icon-only="{{yes}}" muted="{{yes}}" aria-label="Forward"></x-import>
%(B)s variant="plain" icon="arrow-up" icon-only="{{yes}}" aria-label="Up one folder"></x-import>
</div>
''' % dict(B=B)
def shell(tabs, active, pill, toolbar, sidebar, main, footer):
    return ('<div style="display: flex; flex-wrap: wrap; align-items: flex-end; gap: 4px; padding: 8px 4px 0">\n' + (X % 'Tabs') + ' items="%s" default-value="%s"></x-import>\n' % (tabs, active) + pill + '\n</div>\n'
      + '<div style="display: flex; flex-wrap: wrap; align-items: center; gap: 8px; padding: 8px; margin-top: -8px; border-radius: 0 10px 10px 10px; background: var(--panel)">\n' + toolbar + '</div>\n'
      + '<div style="flex: 1; display: flex; flex-wrap: wrap; gap: 8px">\n<div style="flex: 1 1 228px; box-sizing: border-box; padding: 10px 8px; border-radius: 10px; background: var(--panel); display: flex; flex-direction: column; gap: 14px">\n' + sidebar + '</div>\n'
      + '<div style="flex: 999 1 560px; min-width: 0; box-sizing: border-box; padding: 12px 16px; border-radius: 10px; background: var(--panel); display: flex; flex-direction: column; gap: 16px">\n' + main + '</div>\n</div>\n'
      + '<div class="mute" style="display: flex; flex-wrap: wrap; gap: 16px; padding: 0 8px; font-size: 12px">' + footer + '</div>')
SHELL_ROOT = "padding: 0 8px 8px; display: flex; flex-direction: column; gap: 8px;"
def pill(attrs, text):
    return (X % 'StatusPill') + attrs + ' style="margin-left: auto; margin-bottom: 2px">' + text + '</x-import>'

# ---------------- 13 Keyboard help
body = '''<div style="width: 100%; max-width: 1040px; max-height: 100%; box-sizing: border-box; padding: 20px; border-radius: 10px; background: var(--panel); box-shadow: 0 0 0 1px var(--line), 0 16px 40px rgba(0,0,0,.18); display: flex; flex-direction: column; gap: 16px">
<div style="display: flex; flex-wrap: wrap; align-items: center; gap: 12px">
<span style="font-size: 20px; line-height: 28px; font-weight: 600">Keyboard</span>
<span class="mute">Press <x-import component-from-global-scope="AtelierPaper.Badge" variant="key">?</x-import> anywhere to open this, <x-import component-from-global-scope="AtelierPaper.Badge" variant="key">Esc</x-import> to close it.</span>
''' + F + ''' search="{{yes}}" placeholder="Find a shortcut" focused="{{yes}}" style="flex: 1 1 240px; min-width: 0; margin-left: auto; max-width: 320px"></x-import>
</div>
<div style="display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 20px 32px">
<sc-for list="{{groups}}" as="g" hint-placeholder-count="6">
<div style="display: flex; flex-direction: column; gap: 2px">
<span class="cap" style="padding-bottom: 6px">{{g.title}}</span>
<sc-for list="{{g.keys}}" as="k" hint-placeholder-count="6">
<div style="display: flex; align-items: center; justify-content: space-between; gap: 12px; min-height: 28px"><span>{{k.what}}</span><x-import component-from-global-scope="AtelierPaper.Badge" variant="key">{{k.key}}</x-import></div>
</sc-for>
</div>
</sc-for>
</div>
<span class="mute">The keys are fixed in the first version. Where Windows Explorer has a key for the same thing, this is the same key.</span>
</div>'''
js = '''const G = (title, rows) => ({ title, keys: rows.map(r => ({ what: r[0], key: r[1] })) });
const groups = [
G('Move around', [['Open the folder or the image', 'Enter'], ['Up one folder', 'Alt Up'], ['Back, forward', 'Alt Left, Alt Right'], ['Type a path', 'Ctrl L'], ['Search', 'Ctrl K'], ['Refresh', 'F5']]),
G('Tabs', [['New tab in this folder', 'Ctrl T'], ['Close the tab', 'Ctrl W'], ['Next tab, previous tab', 'Ctrl Tab, Ctrl Shift Tab'], ['Open a folder in a new tab', 'Middle click']]),
G('Select', [['Move the focus', 'Arrow keys'], ['Select or clear one', 'Space'], ['Extend the selection', 'Shift Arrow'], ['Select everything', 'Ctrl A'], ['Clear the selection', 'Esc']]),
G('Files', [['Rename', 'F2'], ['Copy, cut, paste', 'Ctrl C, Ctrl X, Ctrl V'], ['Move to the recycle bin', 'Del'], ['New folder', 'Ctrl Shift N'], ['Copy the path', 'Ctrl Shift C'], ['Show in Explorer', 'Ctrl E']]),
G('Viewer', [['Previous, next image', 'Left, Right'], ['Fit, actual size', 'F, 1'], ['Flip, greyscale', 'H, G'], ['Zoom', 'Ctrl wheel'], ['Add a tag', 'T'], ['Back to the grid', 'Esc']]),
G('View', [['Grid, list, details', 'Ctrl 1, Ctrl 2, Ctrl 3'], ['Bigger, smaller thumbnails', 'Ctrl +, Ctrl -'], ['Show or hide the info panel', 'Ctrl I'], ['Settings', 'Ctrl ,']])
];
return { yes: true, groups };'''
page("UiKeys.dc.html", "Keyboard help", "padding: 40px; display: flex; align-items: center; justify-content: center;", body, js)

# ---------------- 14 First run
toolbar = NAV + (X % 'Breadcrumbs') + ' items="This PC,Pictures" style="flex: 3 1 360px; min-width: 0"></x-import>\n' + F + ' search="{{yes}}" placeholder="Search this folder by name" style="flex: 2 1 240px; min-width: 0"></x-import>\n' + (X % 'SegmentedControl') + ' options="Grid,List,Details"></x-import>\n' + P + ' value="Name, A to Z"></x-import>\n'
sidebar = ('<div style="display: flex; flex-direction: column; gap: 1px">\n' + HEAD % 'Library folders' + '\n<span class="mute" style="padding: 4px 10px">None yet</span>\n<div style="padding: 4px 10px">' + B + ' size="sm" icon="plus">Add a folder</x-import></div>\n</div>\n'
  + '<div style="display: flex; flex-direction: column; gap: 1px">\n' + HEAD % 'This PC' + "\n" + "\n".join([row("Desktop"), row("Downloads"), row("Pictures", current=True), row("Local Disk (C:)"), row("Data (D:)")]) + '\n</div>\n')
main = ('<div style="display: flex; flex-wrap: wrap; align-items: center; gap: 16px; padding: 16px; border-radius: 8px; background: var(--raised)">\n'
  '<div style="flex: 1 1 360px; display: flex; flex-direction: column; gap: 4px"><span style="font-size: 15px; line-height: 22px; font-weight: 600">This works like a file explorer everywhere</span><span class="mute">To tag pictures and search by what is in them, add the folder that holds your references to the library. The files stay where they are.</span></div>\n'
  + B + ' variant="primary">Add this folder</x-import>' + B + '>Choose another folder</x-import>' + B + ' variant="plain">Not now</x-import>\n</div>\n'
  '<div style="display: flex; flex-direction: column; gap: 8px"><div style="display: flex; align-items: baseline; gap: 10px"><span style="font-size: 15px; font-weight: 600">Folders</span><span class="mono mute">3</span></div>\n'
  '<div style="display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 8px"><sc-for list="{{folders}}" as="f" hint-placeholder-count="3">' + (X % 'FolderTile') + ' name="{{f.name}}" count="{{f.count}}" style="display: block"></x-import></sc-for></div></div>\n'
  '<div style="display: flex; flex-direction: column; gap: 8px"><div style="display: flex; align-items: baseline; gap: 10px"><span style="font-size: 15px; font-weight: 600">Files</span><span class="mono mute">58</span></div>\n'
  '<div style="display: grid; grid-template-columns: repeat(7, minmax(0, 1fr)); gap: 12px 8px"><sc-for list="{{files}}" as="t" hint-placeholder-count="14">' + T + ' ratio="4 / 3" tone="{{t.bg}}" name="{{t.name}}" style="display: block"></x-import></sc-for></div></div>\n')
js = '''const pal = ['#6b7f93', '#8c7767', '#5d7568', '#7d6a85', '#9a8d7b', '#4f5d72', '#85665c', '#5f7c80'];
const folders = [{ name: 'Camera Roll', count: '212 files' }, { name: 'Screenshots', count: '1,406 files' }, { name: 'Saved Pictures', count: '37 files' }];
const files = Array.from({ length: 14 }, (_, i) => ({ bg: pal[(i * 3 + (i >> 1)) % pal.length], name: 'IMG_' + (2041 + i * 3) + '.jpg' }));
return { yes: true, folders, files };'''
page("UiFirstRun.dc.html", "First run", SHELL_ROOT, shell("Pictures", "Pictures", pill('', 'Nothing to do'), toolbar, sidebar, main, '<span>3 folders, 58 files</span><span style="margin-left: auto">Thumbnails ready</span>'), js)

# ---------------- 15 Rename
CARD = '<div style="min-height: 286px; box-sizing: border-box; padding: 12px; border-radius: 10px; background: var(--panel); display: flex; flex-direction: column; gap: 10px">\n<span class="cap">%s</span>\n%s\n</div>\n'
LR = X % 'ListRow'
cols = 'columns="minmax(0, 3fr) minmax(0, 1fr) minmax(0, 1fr)"'
grid_rename = ('<div style="display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 12px 8px">'
  + T + ' ratio="4 / 3" tone="#8c7767" name="concept_sheet_12.png" style="display: block"></x-import>'
  + '<div style="display: flex; flex-direction: column; gap: 6px">' + T + ' ratio="4 / 3" state="selected" style="display: block"></x-import>' + F + ' aria-label="New name" value="concept_sheet_13" focused="{{yes}}" style="display: block"></x-import></div>'
  + T + ' ratio="4 / 3" tone="#5d7568" name="concept_sheet_14.png" style="display: block"></x-import>'
  + T + ' ratio="4 / 3" tone="#7d6a85" name="concept_sheet_15.png" style="display: block"></x-import></div>\n'
  '<span class="mute" style="margin-top: auto">The name is selected without its ending, so typing replaces only the name. <x-import component-from-global-scope="AtelierPaper.Badge" variant="key">Enter</x-import> saves, <x-import component-from-global-scope="AtelierPaper.Badge" variant="key">Esc</x-import> cancels, <x-import component-from-global-scope="AtelierPaper.Badge" variant="key">Tab</x-import> saves and renames the next file.</span>')
list_rename = ('<div>' + LR + ' header="{{yes}}" cells="{{head}}" ' + cols + ' style="display: block"></x-import>'
  + LR + ' cells="{{r1}}" ' + cols + ' style="display: block"></x-import>'
  + '<div style="display: grid; grid-template-columns: minmax(0, 3fr) minmax(0, 1fr) minmax(0, 1fr); gap: 12px; align-items: center; height: 36px; padding: 0 10px 0 4px; border-radius: 6px; background: var(--chip)">' + F + ' aria-label="New name" value="aemeath_fullbody_03" focused="{{yes}}" ground="panel" style="display: block"></x-import><span class="mono mute">2.4 MB</span><span class="mute">Today</span></div>'
  + LR + ' cells="{{r3}}" ' + cols + ' style="display: block"></x-import></div>\n'
  '<span class="mute" style="margin-top: auto">Works the same in the folder tree, on a folder.</span>')
bad = ('<div style="max-width: 320px">' + F + ' label="New name" value="ref:final?" error="A name cannot contain : or ?" style="display: block"></x-import></div>\n'
  '<span class="mute" style="margin-top: auto">Checked while typing. Enter does nothing until the name is allowed. Also refused: an empty name, a name ending in a dot or a space, and names Windows reserves, such as CON.</span>')
taken = ('<div style="max-width: 320px">' + F + ' label="New name" value="concept_sheet_14" error="A file with this name is already in this folder" style="display: block"></x-import></div>\n'
  '<span class="mute" style="margin-top: auto">A rename never replaces another file. Pick another name or cancel.</span>')
ending = ((X % 'Dialog') + ' title="Change the ending from .png to .jpg?" cancel="Keep .png" confirm="Change it" style="display: block">The file itself is not converted. It may stop opening.</x-import>\n'
  '<span class="mute" style="margin-top: auto">Asked only when the ending changes.</span>')
failed = ((X % 'Banner') + ' tone="danger" action="Try again" style="display: block">"concept_sheet_13.png" is open in another program, so it was not renamed.</x-import>\n'
  + (X % 'Toast') + ' action="Undo" style="align-self: flex-start">Renamed to "pose_turnaround.png"</x-import>\n'
  '<span class="mute" style="margin-top: auto">In a library folder the tags, notes and source stay with the file.</span>')
body = "\n".join(CARD % c for c in [("In the grid", grid_rename), ("In the list", list_rename), ("Name not allowed", bad), ("Name already taken", taken), ("Changing the ending", ending), ("After the rename", failed)])
js = '''const head = ['Name', 'Size', 'Changed'];
const r1 = ['forest_path_02.png', { text: '3.1 MB', mono: true }, 'Today'];
const r3 = ['notes.txt', { text: '2 KB', mono: true }, '12 Oct 2026'];
return { yes: true, head, r1, r3 };'''
page("UiRename.dc.html", "Rename", "padding: 8px; display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 8px; align-content: start;", body, js)

# ---------------- 16 Start-up dialogs
D = X % 'Dialog'
def stage(cap, dialog, note):
    return ('<div style="display: flex; flex-direction: column; gap: 12px; align-items: center; justify-content: center; padding: 24px; border-radius: 10px; background: var(--chip)">\n<span class="cap" style="align-self: flex-start">' + cap + '</span>\n<div style="flex: 1; display: flex; align-items: center; justify-content: center; width: 100%">' + dialog + '</div>\n<span class="mute" style="align-self: flex-start; max-width: 520px">' + note + '</span>\n</div>\n')
body = (stage("Database newer than the app", D + ' title="This library was made by a newer version" cancel="Choose another data folder" confirm="Quit" style="display: block; width: 440px"><span style="display: flex; flex-direction: column; gap: 8px"><span>It needs version [X.Y] or later. This is version [A.B]. Nothing was changed.</span><span class="mono">D:\\RefLibrary\\library.db</span></span></x-import>',
    "Shown before the main window. The app never opens or changes a database newer than itself.")
  + stage("Data folder cannot be reached", D + ' title="The data folder cannot be reached" cancel="Choose another data folder" confirm="Try again" style="display: block; width: 440px"><span style="display: flex; flex-direction: column; gap: 8px"><span>The drive may be unplugged. Your tags and notes are in this folder, so the app waits for it and does not start an empty library.</span><span class="mono">E:\\RefLibrary</span><a href="#quit">Quit</a></span></x-import>',
    "Choosing another folder that has no library asks once more before it starts a new, empty one.")
  + stage("Chose a folder with no library", D + ' title="Start a new library in this folder?" cancel="Back" confirm="Start a new library" style="display: block; width: 440px"><span style="display: flex; flex-direction: column; gap: 8px"><span>There is no library here. A new one starts empty: no tags, no notes. The old one is not touched and opens again when its drive is back.</span><span class="mono">D:\\NewData</span></span></x-import>',
    "The only way a second, empty library can come about, so it is never done without asking.")
  + stage("Database needs an update", D + ' title="Updating the library" cancel="none" style="display: block; width: 440px"><span style="display: flex; flex-direction: column; gap: 12px"><span>A copy of the database was saved first. This takes a moment for a large library.</span><x-import component-from-global-scope="AtelierPaper.Progress" value="40" label="Step 2 of 5" style="display: block"></x-import></span></x-import>',
    "After an app update. If it fails, the copy is put back and the reason is shown with the log location."))
page("UiStartup.dc.html", "Start-up dialogs", "padding: 8px; display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 8px;", body)

# ---------------- 17 About and diagnostics
def kv(k, v, mono=True, status=None):
    val = ((X % 'Status') + ' tone="%s">%s</x-import>' % (status, v)) if status else '<span class="%s" style="overflow-wrap: anywhere">%s</span>' % ("mono" if mono else "", v)
    return '<div style="display: grid; grid-template-columns: 180px minmax(0, 1fr); gap: 12px; align-items: baseline; min-height: 28px"><span class="mute">' + k + '</span>' + val + '</div>'
def card(title, rows, extra=""):
    return '<div style="padding: 16px; border-radius: 8px; background: var(--raised); display: flex; flex-direction: column; gap: 4px">\n<span style="font-size: 15px; line-height: 22px; font-weight: 600; padding-bottom: 6px">' + title + '</span>\n' + "\n".join(rows) + extra + '\n</div>\n'
snav = ['Library folders', 'Data folder', 'Files and thumbnails', 'Appearance', 'Background work', 'Keyboard', 'About and diagnostics']
sidebar = '<div style="flex: 1 1 228px; box-sizing: border-box; padding: 10px 8px; border-radius: 10px; background: var(--panel); display: flex; flex-direction: column; gap: 1px">\n' + HEAD % 'Settings' + "\n" + "\n".join(row(n, current=(n == snav[-1])) for n in snav) + '\n</div>\n'
main = ('<div style="flex: 999 1 560px; min-width: 0; box-sizing: border-box; padding: 20px 24px; border-radius: 10px; background: var(--panel); display: flex; flex-direction: column; gap: 12px">\n'
  '<div style="display: flex; flex-wrap: wrap; align-items: center; gap: 8px"><span style="font-size: 20px; line-height: 28px; font-weight: 600">About and diagnostics</span><span style="margin-left: auto; display: flex; gap: 8px">' + B + ' variant="primary">Copy details</x-import>' + B + '>Open the log folder</x-import></span></div>\n'
  '<span class="mute">Everything a bug report needs. Nothing here is sent anywhere; Copy details puts this page on the clipboard as text.</span>\n'
  '<div style="display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px; align-items: start">\n'
  + card("App", [kv("Version", "[A.B.C], built [DATE]"), kv("Database format", "7"), kv("Windows", "11, build 26200"), kv("WebView2", "[VERSION]"), kv("Started", "Today 09:02, running 3 h 14 min", False)])
  + card("Worker", [kv("State", "Ready", status="ok"), kv("Version", "[A.B.C], protocol 1"), kv("Restarts this run", "0"), kv("Image decoders", "JPEG, PNG, WebP, GIF, BMP, AVIF"), kv("Last failure", "None", False)])
  + card("Data", [kv("Data folder", "D:\\RefLibrary"), kv("Database", "library.db, 412 MB"), kv("Thumbnails", "148,212 files, 9.6 GB"), kv("Free on this drive", "212 GB"), kv("Last copy of the database", "Today 09:02, before start", False)])
  + card("Library", [kv("Library folders", "2, both connected", False), kv("Files", "154,246"), kv("Missing", "340"), kv("Jobs waiting", "116,252"), kv("Jobs failed", "3", status="danger")])
  + '</div>\n'
  + card("Recent problems", [], '<div style="display: flex; flex-direction: column">' + "".join((X % 'ListRow') + ' cells="{{%s}}" columns="120px 140px minmax(0, 1fr)" style="display: block"></x-import>' % r for r in ("p1", "p2", "p3")) + '</div>')
  + '</div>\n')
js = '''const p1 = [{ text: 'Today 11:40', mono: true }, 'Thumbnail', 'scan_0412.psd: this kind of file has no preview'];
const p2 = [{ text: 'Today 10:02', mono: true }, 'Thumbnail', 'broken_upload.jpg: the file is damaged'];
const p3 = [{ text: 'Yesterday', mono: true }, 'Folder scan', 'E:\\\\backup: the drive is not connected'];
return { yes: true, p1, p2, p3 };'''
body = ('<div style="display: flex; flex-wrap: wrap; align-items: flex-end; gap: 4px; padding: 8px 4px 0">\n' + (X % 'Tabs') + ' items="references,Settings" default-value="Settings"></x-import>\n' + pill(' tone="ok" action="Pause"', 'Tagging 31,960 of 148,212') + '\n</div>\n'
  '<div style="flex: 1; display: flex; flex-wrap: wrap; gap: 8px; margin-top: -8px">\n' + sidebar + main + '</div>')
page("UiAbout.dc.html", "About and diagnostics", SHELL_ROOT, body, js)

# ---------------- 18 Missing files
toolbar = NAV.replace(' muted="{{yes}}" aria-label="Back"', ' aria-label="Back"') + (X % 'Breadcrumbs') + ' items="D:,refs" badge="Library" style="flex: 2 1 300px; min-width: 0"></x-import>\n' + F + ' search="{{yes}}" aria-label="Search" placeholder="Add a tag or a name" key-hint="Ctrl K" style="flex: 3 1 320px; min-width: 0">' + C + ' variant="filter" removable="{{yes}}">Missing files</x-import></x-import>\n' + (X % 'SegmentedControl') + ' options="Grid,List,Details" default-value="Details"></x-import>\n' + P + ' label="Sort" value="Last seen"></x-import>\n'
sidebar = ('<div style="display: flex; flex-direction: column; gap: 1px">\n' + "\n".join([row("Everything", "148,212"), row("Added this week", "611"), row("Not tagged yet", "116,252"), row("Missing files", "340", current=True)]) + '\n</div>\n'
  + '<div style="display: flex; flex-direction: column; gap: 1px">\n' + HEAD % 'Library folders' + "\n" + "\n".join([row("refs", "148,212"), row("references", "41,870", 1), row("environments", "23,405", 1), row("lighting", "9,116", 1), row("screenshots", "6,034")]) + '\n</div>\n')
mcols = 'columns="20px minmax(0, 2fr) minmax(0, 3fr) 110px 90px"'
main = ((X % 'Banner') + ' tone="warn" title="340 files are no longer where they were." style="display: block">They were moved, renamed or deleted outside the app. Their tags and notes are kept until you remove them here.</x-import>\n'
  '<div>' + (X % 'ListRow') + ' header="{{yes}}" cells="{{head}}" ' + mcols + ' style="display: block"></x-import>\n'
  '<sc-for list="{{rows}}" as="r" hint-placeholder-count="12">' + (X % 'ListRow') + ' cells="{{r.cells}}" selected="{{r.selected}}" ' + mcols + ' style="display: block"></x-import></sc-for></div>\n'
  + (X % 'SelectionBar') + ' summary="3 selected" detail="of 340" style="display: block; margin-top: auto">' + B + ' size="sm">Select all 340</x-import>' + B + ' size="sm">Look again</x-import>' + B + ' size="sm">Remove from the library</x-import>' + B + ' size="sm" variant="primary">Clear</x-import></x-import>\n')
js = '''const head = ['', 'Name', 'Where it was', 'Last seen', 'Tags'];
const names = ['aemeath_sketch_07.png', 'aemeath_turnaround.jpg', 'pose_run_014.jpg', 'pose_run_015.jpg', 'pose_sit_002.png', 'forest_path_02.png', 'forest_path_03.png', 'rim_light_study.jpg', 'night_street_11.webp', 'night_street_12.webp', 'armour_backlit_01.jpg', 'armour_backlit_02.jpg'];
const dirs = ['references\\\\aemeath', 'references\\\\aemeath', 'references\\\\poses', 'references\\\\poses', 'references\\\\poses', 'environments', 'environments', 'lighting', 'environments', 'environments', 'lighting', 'lighting'];
const seen = ['21 Nov 2026', '21 Nov 2026', '19 Nov 2026', '19 Nov 2026', '19 Nov 2026', '12 Nov 2026', '12 Nov 2026', '12 Nov 2026', '3 Nov 2026', '3 Nov 2026', '28 Oct 2026', '28 Oct 2026'];
const sel = { 2: 1, 3: 1, 4: 1 };
const rows = names.map((n, i) => ({ selected: !!sel[i], cells: [sel[i] ? '\\u2713' : '', n, { text: 'D:\\\\refs\\\\' + dirs[i], mono: true }, seen[i], { text: String((i * 7) % 12 + 2), mono: true }] }));
return { yes: true, head, rows };'''
page("UiMissing.dc.html", "Missing files", SHELL_ROOT, shell("references,Missing files", "Missing files", pill(' tone="ok" action="Pause"', 'Tagging 31,960 of 148,212'), toolbar, sidebar, main, '<span>340 missing files, 3 selected</span><span style="margin-left: auto">Removing keeps nothing: tags, notes and source go with the row</span>'), js)

# ---------------- Components board: new section + icon list
p = "design/project/UiComponents.dc.html"
s = io.open(p, encoding="utf-8").read()
if "AtelierPaper.StatusPill" not in s:
    new = ('<section class="cs">\n<span class="cl">Breadcrumbs, Picker, Slider</span>\n' + (X % 'Breadcrumbs') + ' items="D:,refs,references" badge="Library" style="display: block"></x-import>\n'
      '<div class="cr">' + P + ' value="Newest first"></x-import>' + P + ' label="Sort" value="Name, A to Z"></x-import>' + (X % 'Slider') + ' label="Size" value="55"></x-import></div>\n'
      '<span class="cl">FolderTile</span>\n<div style="display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 8px">' + (X % 'FolderTile') + ' name="environments" count="640 images" style="display: block"></x-import>' + (X % 'FolderTile') + ' name="sketches" count="88 images" selected="{{yes}}" style="display: block"></x-import></div>\n</section>\n\n'
      '<section class="cs">\n<span class="cl">StatusPill</span>\n<div class="cr" style="padding: 10px; border-radius: 8px; background: var(--bg)">' + (X % 'StatusPill') + ' tone="ok" action="Pause">Tagging 62 of 140</x-import>' + (X % 'StatusPill') + ' tone="warn" icon="pause" action="Run now">Paused while you work</x-import>' + (X % 'StatusPill') + '>Nothing to do</x-import></div>\n'
      '<span class="cl">SelectionBar</span>\n' + (X % 'SelectionBar') + ' summary="3 selected" detail="7.9 MB" style="display: block">' + B + ' size="sm">Move to</x-import>' + B + ' size="sm">Delete</x-import>' + B + ' size="sm" variant="primary">Clear</x-import></x-import>\n</section>\n\n')
    s = s.replace('<section class="cs">\n<span class="cl">Menu</span>', new + '<section class="cs">\n<span class="cl">Menu</span>')
    s = s.replace("['search', 'close', 'folder', 'check', 'chevron-down', 'chevron-right', 'plus', 'tag', 'image', 'trash']", "['search', 'close', 'folder', 'check', 'chevron-down', 'chevron-right', 'chevron-left', 'arrow-left', 'arrow-right', 'arrow-up', 'plus', 'pause', 'lock', 'tag', 'image', 'trash']")
    s = s.replace('hint-placeholder-count="10"', 'hint-placeholder-count="16"')
    s = s.replace('label="characters" count="2,104"', 'label="references" count="2,104"').replace('label="sketches" count="88" nested="{{yes}}"', 'label="sketches" count="88" level="1"')
    io.open(p, "w", encoding="utf-8", newline="\n").write(s)
p = "design/project/UiDuplicates.dc.html"
s = io.open(p, encoding="utf-8").read().replace("D:\\refs\\characters\\", "D:\\refs\\references\\")
io.open(p, "w", encoding="utf-8", newline="\n").write(s)
print("done")
