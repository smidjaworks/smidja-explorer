import io, json
P = "design/project/"
s = io.open(P + "UiSettings.dc.html", encoding="utf-8").read()
X = '<x-import component-from-global-scope="AtelierPaper.%s"'
MONO = "font-family: 'Geist Mono', monospace; font-size: 12px"
ROW = 'display: flex; flex-wrap: wrap; align-items: center; gap: 12px; padding: 10px 12px; border-radius: 8px; background: var(--raised)'
def row(path, note):
    return ('<div style="%s"><span style="flex: 1 1 240px; %s">%s</span><span style="color: var(--mute)">%s</span>' % (ROW, MONO, path, note)
            + (X % 'Button') + ' variant="quiet" size="sm">Include again</x-import></div>\n')
excl = (
 '<div id="exclusions" style="max-width: 820px; display: flex; flex-direction: column; gap: 10px">\n'
 '<div style="display: flex; align-items: center; gap: 12px"><span style="font-size: 20px; font-weight: 600">Left out of the library</span>' + (X % 'Button') + ' style="margin-left: auto">Leave out a folder</x-import></div>\n'
 '<span style="color: var(--mute)">Folders inside a library folder that are not tagged or searched. They can still be browsed, with thumbnails.</span>\n'
 + row("D:\\Refs\\_inbox\\private", "Chosen here")
 + row("D:\\Refs\\Environments\\raw-scans", "Has a .ignore file")
 + '<div style="display: flex; flex-direction: column; gap: 6px; padding-top: 6px">\n'
 '<span style="font-size: 12px; font-weight: 600; color: var(--mute)">Names to leave out</span>\n'
 '<div style="display: flex; flex-wrap: wrap; align-items: center; gap: 8px">'
 + ''.join((X % 'Chip') + ' removable="true">%s</x-import>' % p for p in ("_wip*", "*.tmp", "node_modules", ".git"))
 + (X % 'Field') + ' placeholder="Add a name or pattern" style="flex: 1 1 200px"></x-import></div>\n'
 '<span style="color: var(--mute)">A star stands for any text. A name matches folders and files anywhere under a library folder.</span>\n'
 '</div>\n'
 '<span style="color: var(--mute)">A folder is also left out when it holds a file named <span style="%s">.ignore</span>. Removing that file includes the folder again.</span>\n' % MONO
 + '</div>\n\n'
 '<div id="refused" style="max-width: 820px; display: flex; flex-direction: column; gap: 10px">\n'
 '<span style="font-size: 12px; font-weight: 600; color: var(--mute)">When a folder cannot be added</span>\n'
 + (X % 'Banner') + ' tone="warn" title="This folder cannot be a library folder" style="display: block">\\\\nas\\art is on a network drive. Library folders must be on a drive inside this computer. You can still browse the folder.</x-import>\n'
 '</div>\n\n')
a = s.index('<div id="data"')
b = s.index('</div>\n</div>\n</div>\n</x-dc>')
new = s[:a] + excl + s[b:]
new = new.replace("<title>Settings</title>", "<title>Settings: folders</title>")
new = new.replace("Drive not connected", "Folder not found")
io.open(P + "UiSettingsFolders.dc.html", "w", encoding="utf-8", newline="\n").write(new)
print(new.count("<div"), new.count("</div>"), new.count("<x-import"), new.count("</x-import>"))
c = json.load(io.open(P + "canvas.json", encoding="utf-8"))
c["boards"]["UiSettingsFolders.dc.html"] = {"x": 1520, "y": 5100, "w": 1440, "h": 900, "title": "19 Settings: folders and exclusions", "expand": "fill", "page": "ui"}
c["order"].append("UiSettingsFolders.dc.html")
io.open(P + "canvas.json", "w", encoding="utf-8", newline="\n").write(json.dumps(c, indent=1))
