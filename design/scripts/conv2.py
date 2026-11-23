import io, re
X = '<x-import component-from-global-scope="AtelierPaper.%s"'
B, F, T, R, P = X % 'Button', X % 'Field', X % 'GridTile', X % 'SidebarRow', X % 'Picker'
def load(n): return io.open("design/project/" + n, encoding="utf-8").read()
def save(n, s):
    io.open("design/project/" + n, "w", encoding="utf-8", newline="\n").write(s)
    print(n, s.count("x-import component"), "imports; raw button:", "<button" in s, "raw input:", "<input" in s)
def between(s, a, b, new, incl_b=False):
    i = s.index(a); j = s.index(b, i) + (len(b) if incl_b else 0)
    return s[:i] + new + s[j:]
def row(label, count=None, level=0, current=False, note=None, muted=False):
    a = ' label="%s"' % label
    if count: a += ' count="%s"' % count
    if level: a += ' level="%d"' % level
    if current: a += ' current="{{yes}}"'
    if note: a += ' note="%s"' % note
    if muted: a += ' muted="{{yes}}"'
    return R + a + ' style="display: block"></x-import>'
HEAD = '<div style="padding: 4px 10px; font-size: 11px; font-weight: 600; letter-spacing: .06em; color: var(--mute)">%s</div>'
NAV = '''<div style="display: flex; gap: 2px">
%(B)s variant="plain" icon="arrow-left" icon-only="{{yes}}" aria-label="Back"></x-import>
%(B)s variant="plain" icon="arrow-right" icon-only="{{yes}}" muted="{{yes}}" aria-label="Forward"></x-import>
%(B)s variant="plain" icon="arrow-up" icon-only="{{yes}}" aria-label="Up one folder"></x-import>
</div>
''' % dict(B=B)

# ---------- UiFolder
s = load("UiFolder.dc.html")
s = between(s, '<div style="margin-left: auto; display: flex; align-items: center; gap: 8px; height: 30px;', '</div>\n', (X % 'StatusPill') + ' tone="ok" action="Pause" style="margin-left: auto; margin-bottom: 2px">Tagging 31,960 of 148,212</x-import>\n', True)
s = between(s, '<div style="display: flex; gap: 2px">\n<button aria-label="Back"', '</div>\n\n<div style="flex: 1; display: flex; flex-wrap: wrap; gap: 8px">', NAV +
 (X % 'Breadcrumbs') + ' items="This PC,Downloads,art,2026-11" style="flex: 3 1 360px; min-width: 0"></x-import>\n' +
 F + ' search="{{yes}}" placeholder="Search this folder by name" style="flex: 2 1 240px; min-width: 0"></x-import>\n' +
 (X % 'SegmentedControl') + ' options="This folder,With subfolders" default-value="This folder"></x-import>\n' +
 P + ' value="Name, A to Z"></x-import>\n' + B + ' icon="plus">New folder</x-import>\n')
side = '<div style="display: flex; flex-direction: column; gap: 1px">\n' + HEAD % 'LIBRARY FOLDERS' + "\n" + row("refs", "148,212") + "\n" + row("screenshots", "6,034") + '\n</div>\n'
side += '<div style="display: flex; flex-direction: column; gap: 1px">\n' + HEAD % 'THIS PC' + "\n" + "\n".join([row("Desktop"), row("Downloads"), row("art", level=1), row("2026-11", level=2, current=True), row("2026-10", level=2), row("installers", level=1), row("Pictures"), row("Local Disk (C:)"), row("Data (D:)"), row("Backup (E:)", note="Not connected", muted=True)]) + '\n</div>\n'
s = between(s, '<div style="display: flex; flex-direction: column; gap: 1px">\n<div style="padding: 4px 10px; font-size: 11px; font-weight: 600; letter-spacing: .06em; color: var(--mute)">LIBRARY FOLDERS', '</div>\n\n<div style="flex: 999 1 560px;', side)
s = between(s, '<div style="display: flex; flex-wrap: wrap; align-items: center; gap: 12px; padding: 10px 12px; border-radius: 8px; background: var(--raised)">', '</div>\n', (X % 'Banner') + ' action="Add to library" primary="{{yes}}" style="display: block">This folder is not in the library. It shows thumbnails only: no tags and no search by content.</x-import>\n', True)
s = between(s, '<div style="display: flex; align-items: center; gap: 10px; padding: 10px 12px; border-radius: 8px; background: var(--raised)">\n<svg', '</div>\n</div>\n', (X % 'FolderTile') + ' name="{{f.name}}" count="{{f.count}}" style="display: block"></x-import>\n', True)
s = between(s, '<div style="display: flex; flex-direction: column; gap: 6px">\n<div style="aspect-ratio: 4 / 3;', '</div>\n</div>\n', T + ' ratio="4 / 3" tone="{{t.bg}}" kind="{{t.kind}}" state="{{t.state}}" name="{{t.name}}" style="display: block"></x-import>\n', True)
s = between(s, '<div style="position: absolute; left: 46%; top: 330px; width: 220px;', '</div>\n\n<div style="margin-top: auto;', '<div style="position: absolute; left: 46%; top: 330px">' + (X % 'Menu') + ' items="{{menu}}"></x-import></div>\n\n<div style="margin-top: auto;')
s = between(s, '<div style="margin-top: auto; display: flex; flex-wrap: wrap; align-items: center; gap: 8px; padding: 8px 8px 8px 14px;', '</div>\n</div>\n', (X % 'SelectionBar') + ' summary="3 selected" detail="21.4 MB" style="display: block; margin-top: auto">' + B + ' size="sm">Move to</x-import>' + B + ' size="sm">Copy to</x-import>' + B + ' size="sm">Delete</x-import>' + B + ' size="sm" variant="primary">Clear</x-import></x-import>\n</div>\n', True)
s = s.replace("ring: sel[i] ? '0 0 0 3px #151515' : 'none' };", "state: sel[i] ? 'selected' : 'default' };")
s = s.replace("{ bg: other ? '#f2f2f2' : pal", "{ bg: other ? '' : pal")
s = s.replace("{ name: 'poses', count: '128' }, { name: 'lighting', count: '64' }, { name: 'unsorted', count: '1,930' }", "{ name: 'poses', count: '128 files' }, { name: 'lighting', count: '64 files' }, { name: 'unsorted', count: '1,930 files' }")
s = s.replace("return { folders, files };", "const menu = [{ label: 'Open', hint: 'Enter', active: true }, 'Show in Explorer', { label: 'Copy path', hint: 'Ctrl Shift C' }, '-', { label: 'Rename', hint: 'F2' }, 'Move to', 'Copy to', '-', { label: 'Move to the recycle bin', hint: 'Del', danger: true }];\nreturn { yes: true, folders, files, menu };")
s = s.replace("--on: #ffffff;", "--on: #ffffff; --on-accent: #ffffff;")
save("UiFolder.dc.html", s)

# ---------- AtelierViewer
s = load("AtelierViewer.dc.html")
s = between(s, '<a href="Atelier.dc.html" style="display: flex; align-items: center; gap: 6px; height: 32px;', '</a>', B + ' icon="chevron-left">references</x-import>', True)
s = re.sub(r'<button aria-label="Previous image"[^\n]*</button>', lambda m: B + ' shape="round" icon="chevron-left" icon-only="{{yes}}" aria-label="Previous image"></x-import>', s)
s = re.sub(r'<button aria-label="Next image"[^\n]*</button>', lambda m: B + ' shape="round" icon="chevron-right" icon-only="{{yes}}" aria-label="Next image"></x-import>', s)
s = s.replace('<div style="flex: 0 0 {{t.w}}; height: 72px; border-radius: 6px; background: {{t.bg}}; box-shadow: {{t.ring}}"></div>', T + ' height="72" tone="{{t.bg}}" state="{{t.state}}" style="flex: 0 0 {{t.w}}"></x-import>')
s = between(s, '<label style="display: flex; align-items: center; gap: 8px; height: 36px;', '</label>', F + ' icon="plus" placeholder="Add a tag" key-hint="T" style="display: block"></x-import>', True)
s = s.replace("ring: i === 3 ? '0 0 0 2px ' + accent : 'none' }", "state: i === 3 ? 'selected' : 'default' }")
s = s.replace("return { c, accent, strip };", "return { yes: true, c, accent, strip };")
s = s.replace("--on: {{c.on}};", "--on: {{c.on}}; --on-accent: {{c.on}}; --danger: {{c.danger}};")
s = s.replace("const c = pals[this.props.palette] ?? pals.graphite;", "const c = Object.assign({ danger: '#b3261e' }, pals[this.props.palette] ?? pals.graphite);")
s = s.replace("accent: '#f2f2f2', on: '#101010' }", "accent: '#f2f2f2', on: '#101010', danger: '#ff8a80' }")
s = s.replace('padding: 8px; border-radius: 10px; background: var(--panel); overflow: hidden">', 'padding: 10px; border-radius: 10px; background: var(--panel); overflow: hidden">')
save("AtelierViewer.dc.html", s)

# ---------- UiStates: whole body
s = load("UiStates.dc.html")
CARD = '<div style="min-height: 286px; box-sizing: border-box; padding: 12px; border-radius: 10px; background: var(--panel); display: flex; flex-direction: column; gap: %dpx">\n<span style="font-size: 11px; font-weight: 600; letter-spacing: .06em; color: var(--mute)">%s</span>\n%s\n</div>\n'
E, Bn, D, SP = X % 'EmptyState', X % 'Banner', X % 'Dialog', X % 'StatusPill'
mid = 'style="display: block; margin: auto 0"'
def tiles(tones, state=None):
    out = ""
    for t in tones:
        if t is None:
            out += T + ' ratio="1" state="loading" style="display: block"></x-import>'
        else:
            out += T + ' ratio="1" tone="%s"' % t + (' state="%s"' % state if state else '') + ' style="display: block"></x-import>'
    return out
pills = [
 (' tone="ok" action="Pause"', 'Tagging 31,960 of 148,212'), (' tone="warn" icon="pause" action="Run now"', 'Paused: a game is running'),
 (' tone="warn" icon="pause" action="Run now"', 'Paused: on battery'), (' tone="warn" icon="pause" action="Run now"', 'Paused until 22:00'),
 ('', 'Worker restarting'), (' tone="danger" action="Restart"', 'Worker stopped after 5 crashes'), (' tone="ok"', 'All work done')]
cards = [
 (8, "EMPTY FOLDER", E + ' plain="{{yes}}" title="This folder is empty" ' + mid + '>Files you add here appear by themselves.</x-import>'),
 (8, "FIRST LISTING OF A LARGE FOLDER", '<div style="display: grid; grid-template-columns: repeat(5, minmax(0, 1fr)); gap: 6px">' + tiles(['#6b7f93', '#8c7767'] + [None] * 8) + '</div>\n<div style="margin-top: auto; display: flex; align-items: center; gap: 10px"><span style="color: var(--mute)">Found 18,400 files so far in 212 folders</span>' + B + ' size="sm" style="margin-left: auto">Stop</x-import></div>'),
 (8, "NO RESULTS", E + ' plain="{{yes}}" title="Nothing matches these filters" action="Clear filters" ' + mid + '>character: aemeath · rating: general · "umbrella"</x-import>'),
 (8, "FOLDER THAT CANNOT BE READ", E + ' plain="{{yes}}" icon="lock" title="Windows does not allow reading this folder" ' + mid + '>C:\\System Volume Information</x-import>'),
 (8, "LIBRARY FOLDER NOT CONNECTED", '<div style="display: grid; grid-template-columns: repeat(5, minmax(0, 1fr)); gap: 6px">' + tiles(['#6b7f93', '#8c7767', '#5d7568', '#7d6a85', '#9a8d7b'], 'cut') + '</div>\n' + Bn + ' tone="warn" title="Drive E: is not connected." action="Look again" style="display: block; margin-top: auto">Thumbnails and tags are kept. Files open again when the drive is back.</x-import>'),
 (8, "THUMBNAIL STATES IN THE GRID", '<div style="display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 8px">' +
   T + ' ratio="1" label="Ready" style="display: block"></x-import>' + T + ' ratio="1" state="loading" label="Being made" style="display: block"></x-import>' +
   T + ' ratio="1" kind="PSD" label="No preview for this kind" style="display: block"></x-import>' + T + ' ratio="1" state="error" reason="Damaged" label="Failed; reason in Queue" style="display: block"></x-import></div>'),
 (10, "STATUS PILL, EVERY STATE", "\n".join('<div style="display: flex">' + SP + ' ground="raised"' + a + '>' + t + '</x-import></div>' for a, t in pills)),
 (10, "BANNERS", Bn + ' tone="danger" title="The data drive is full." action="Try again" style="display: block">Background work has stopped.</x-import>\n' +
   Bn + ' tone="danger" action="Restart" primary="{{yes}}" style="display: block">The worker has stopped. Stored thumbnails still show; new ones cannot be made.</x-import>\n' +
   Bn + ' action="Show them" style="display: block">340 files are missing from D:\\refs. They are hidden.</x-import>'),
 (10, "DIALOGS", D + ' title="Move 3 files to the recycle bin?" confirm="Move 3 files" style="display: block">Their tags and notes are kept for 30 days in case you restore them.</x-import>\n' +
   D + ' title="This library was made by a newer version" cancel="Choose another data folder" confirm="Quit" style="display: block">It needs version [X.Y] or later. Nothing was changed.</x-import>'),
]
body = "\n".join(CARD % c for c in cards)
i = s.index('<div style="min-height: 286px;'); j = s.index('</div>\n</x-dc>')
s = s[:i] + body + "\n" + s[j:]
s = s.replace("return {};", "return { yes: true };").replace("--on: #ffffff;", "--on: #ffffff; --on-accent: #ffffff;")
save("UiStates.dc.html", s)
