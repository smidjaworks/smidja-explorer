import io, re
p = "design/project/Atelier.dc.html"
s = io.open(p, encoding="utf-8").read()
X = '<x-import component-from-global-scope="AtelierPaper.%s"'
def between(a, b, new, incl_b=False):
    global s
    i = s.index(a); j = s.index(b, i) + (len(b) if incl_b else 0)
    s = s[:i] + new + s[j:]

# status pill
between('<div style="margin-left: auto; display: flex; align-items: center; gap: 8px; height: 30px;', '</div>\n</div>\n\n<div style="display: flex; flex-wrap: wrap; align-items: center; gap: 8px; padding: 8px; margin-top: -8px',
 (X % 'StatusPill') + ' tone="warn" icon="pause" action="Run now" style="margin-left: auto; margin-bottom: 2px">Tagging paused: a game is running</x-import>\n')
# toolbar
between('<div style="display: flex; gap: 2px">\n<button aria-label="Back"', '</div>\n\n<div style="flex: 1; display: flex; flex-wrap: wrap; gap: 8px">',
'''<div style="display: flex; gap: 2px">
%(B)s variant="plain" icon="arrow-left" icon-only="{{yes}}" aria-label="Back"></x-import>
%(B)s variant="plain" icon="arrow-right" icon-only="{{yes}}" muted="{{yes}}" aria-label="Forward"></x-import>
%(B)s variant="plain" icon="arrow-up" icon-only="{{yes}}" aria-label="Up one folder"></x-import>
</div>
%(Br)s items="D:,refs,references" badge="Library" style="flex: 2 1 300px; min-width: 0"></x-import>
%(F)s search="{{yes}}" aria-label="Search" placeholder="Add a tag, a name, or describe the image" key-hint="Ctrl K" style="flex: 3 1 320px; min-width: 0">%(C)s>character: aemeath</x-import>%(C)s>rating: general</x-import></x-import>
%(S)s options="This folder,With subfolders" default-value="With subfolders"></x-import>
%(Sl)s label="Size" value="55"></x-import>
%(P)s value="Newest first"></x-import>
''' % dict(B=X % 'Button', Br=X % 'Breadcrumbs', F=X % 'Field', C=X % 'Chip', S=X % 'SegmentedControl', Sl=X % 'Slider', P=X % 'Picker'))

# sidebar rows
R = X % 'SidebarRow'
def row(label, count=None, level=0, current=False, alert=False):
    a = ' label="%s"' % label
    if count: a += ' count="%s"' % count
    if level: a += ' level="%d"' % level
    if current: a += ' current="{{yes}}"'
    if alert: a += ' alert="{{yes}}"'
    return R + a + ' style="display: block"></x-import>'
HEAD = '<div style="padding: 4px 10px; font-size: 11px; font-weight: 600; letter-spacing: .06em; color: var(--mute)">%s</div>'
side = '<div style="display: flex; flex-direction: column; gap: 1px">\n' + "\n".join([row("Everything", "148,212"), row("Added this week", "611"), row("Not tagged yet", "116,252"), row("To review", "12", alert=True)]) + '\n</div>\n'
side += '<div style="display: flex; flex-direction: column; gap: 1px">\n' + HEAD % 'LIBRARY FOLDERS' + "\n" + "\n".join([row("refs", "148,212"), row("references", "41,870", 1, True), row("aemeath", "1,204", 2), row("poses", "8,930", 2), row("environments", "23,405", 1), row("lighting", "9,116", 1)]) + '\n</div>\n'
side += '<div style="display: flex; flex-direction: column; gap: 1px">\n' + HEAD % 'THIS PC' + "\n" + "\n".join([row("Downloads"), row("Pictures"), row("Local Disk (C:)"), row("Data (D:)")]) + '\n</div>\n'
between('<div style="display: flex; flex-direction: column; gap: 1px">\n<div style="display: flex; justify-content: space-between; padding: 6px 10px"><span>Everything', '<div style="display: flex; flex-direction: column; gap: 6px">\n<div style="padding: 4px 10px; font-size: 11px; font-weight: 600; letter-spacing: .06em; color: var(--mute)">TAGS IN THIS VIEW', side)
s = re.sub(r'AtelierPaper\.Chip">([a-z ]+) ([\d,]+)</x-import>', r'AtelierPaper.Chip" count="\2">\1</x-import>', s)

# grid tiles
ART = '''<div style="position: absolute; left: 30%; right: 30%; bottom: 0; height: 58%; border-radius: 999px 999px 0 0; background: {{t.fg}}"></div>
<div style="position: absolute; left: 39%; right: 39%; bottom: 54%; aspect-ratio: 1; border-radius: 50%; background: {{t.fg}}"></div>
'''
T = X % 'GridTile'
tile = T + ' height="168" tone="{{t.bg}}" state="{{t.state}}" style="flex: {{t.ar}} 1 {{t.w}}; min-width: 0">\n' + ART + '</x-import>\n'
s = re.sub(r'<div style="position: relative; height: 168px; flex: \{\{t\.ar\}\} 1 \{\{t\.w\}\};[^>]*>\n.*?\n.*?\n</div>\n', lambda m: tile, s)
between('<div style="height: 168px; flex: 0.75 1 126px; box-sizing: border-box; border: 1px dashed', '</div>\n', T + ' height="168" state="loading" style="flex: 0.75 1 126px; min-width: 0"></x-import>\n', True)
# info panel preview
between('<div style="position: relative; height: 250px; border-radius: 8px; overflow: hidden; background: #6b7f93">', '</div>\n</div>\n', T + ''' height="250" tone="#6b7f93" style="display: block">
<div style="position: absolute; left: 34%; right: 34%; bottom: 0; height: 58%; border-radius: 999px 999px 0 0; background: #c9d4de"></div>
<div style="position: absolute; left: 42%; right: 42%; bottom: 54%; aspect-ratio: 1; border-radius: 50%; background: #c9d4de"></div>
</x-import>
''', True)
s = s.replace('<span style="padding: 3px 8px; border-radius: 6px; background: var(--chip); box-shadow: inset 0 0 0 1px var(--accent)">aemeath</span>', (X % 'Chip') + '>aemeath</x-import>')
between('<button aria-label="Accept rim light"', '</div>\n', (X % 'Button') + ' size="xs" icon="check" icon-only="{{yes}}" aria-label="Accept rim light"></x-import>' + (X % 'Button') + ' size="xs" icon="close" icon-only="{{yes}}" muted="{{yes}}" aria-label="Reject rim light"></x-import></div>\n', True)
s = s.replace('<div style="padding: 8px 10px; min-height: 44px; border-radius: 8px; background: var(--raised); color: var(--mute)">Add a note</div>', (X % 'Field') + ' multiline="{{yes}}" aria-label="Note" placeholder="Add a note" style="display: block"></x-import>')
# script
s = s.replace("ring: i === selAt ? '0 0 0 3px ' + accent : 'none' };", "state: i === selAt ? 'selected' : 'default' };")
s = s.replace("return { c, accent, today", "return { yes: true, c, accent, today")
s = s.replace("--on: {{c.on}};", "--on: {{c.on}}; --on-accent: {{c.on}}; --danger: {{c.danger}};")
s = s.replace("accent: '#f2f2f2', on: '#101010' }", "accent: '#f2f2f2', on: '#101010', danger: '#ff8a80' }")
s = s.replace("const c = pals[this.props.palette] ?? pals.graphite;", "const c = Object.assign({ danger: '#b3261e' }, pals[this.props.palette] ?? pals.graphite);")
io.open(p, "w", encoding="utf-8", newline="\n").write(s)
print(s.count("x-import component"), "imports;", "<button" in s, "<input" in s)
