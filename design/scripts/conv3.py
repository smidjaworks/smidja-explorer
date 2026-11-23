import io, re
X = '<x-import component-from-global-scope="AtelierPaper.%s"'
B, F, P = X % 'Button', X % 'Field', X % 'Picker'
def edit(n, fn):
    p = "design/project/" + n
    s = io.open(p, encoding="utf-8").read()
    s = fn(s)
    io.open(p, "w", encoding="utf-8", newline="\n").write(s)
    print(n, "raw:", len(re.findall(r"<button|<input|<svg", s)))
def line(s, start, new):
    i = s.index(start); j = s.index("\n", i)
    return s[:i] + new + s[j:]

def capture(s):
    s = line(s, '<label style="flex: 3 1 420px;', F + ' size="lg" rounded="true" aria-label="Web address" placeholder="Paste a web address" style="flex: 3 1 420px; min-width: 0"></x-import>')
    s = line(s, '<button style="flex: 1 1 200px;', P + ' size="lg" fill="true" mono="true" label="Save into" value="D:\\refs\\references" style="flex: 1 1 200px; min-width: 0"></x-import>')
    s = line(s, '<button style="height: 40px; padding: 0 20px;', '<div style="display: flex; align-items: center; height: 40px">' + B + ' variant="primary">Save</x-import></div>')
    return s
def clusters(s):
    s = line(s, '<label style="display: flex; align-items: center; gap: 8px; color: var(--mute)"><span>Group size</span>', (X % 'Slider') + ' label="Group size" value="60" aria-label="How alike images in a group must be"></x-import>')
    s = line(s, '<label style="flex: 1 1 160px;', F + ' aria-label="Tag for this group" placeholder="{{g.guess}}" style="flex: 1 1 160px; min-width: 0"></x-import>')
    return s
def models(s):
    s = line(s, '<label style="display: flex; flex-direction: column; gap: 4px"><span style="color: var(--mute)">Address</span>', F + ' ground="panel" label="Address" placeholder="http://localhost:[PORT]/v1" style="display: block"></x-import>')
    s = line(s, '<label style="display: flex; flex-direction: column; gap: 4px"><span style="color: var(--mute)">Model name</span>', F + ' ground="panel" label="Model name" placeholder="[YOUR QWEN MODEL]" style="display: block"></x-import>')
    return s
def settings(s):
    return re.sub(r'<button style="padding: 3px 8px; border: 1px dashed[^>]*>Add a program</button>', lambda m: B + ' size="xs" icon="plus">Add a program</x-import>', s)
def tags(s):
    i = s.index('<label style="flex: 1 1 240px; display: flex; align-items: center; gap: 8px; height: 34px;'); j = s.index('</label>', i) + 8
    s = s[:i] + F + ' search="true" aria-label="Find a tag" placeholder="Find a tag or an alias" style="flex: 1 1 240px; min-width: 0"></x-import>' + s[j:]
    s = line(s, '<button style="height: 32px; padding: 0 10px; border: 0; border-radius: 6px; background: var(--raised); color: var(--text)">Most used first', P + ' value="Most used first"></x-import>')
    s = re.sub(r'<button style="padding: 3px 8px; border: 1px dashed[^>]*>Add a name</button>', lambda m: B + ' size="xs" icon="plus">Add a name</x-import>', s)
    return s
edit("UiCapture.dc.html", capture); edit("UiClusters.dc.html", clusters); edit("UiModels.dc.html", models); edit("UiSettings.dc.html", settings); edit("UiTags.dc.html", tags)
for n in ["UiCapture", "UiClusters", "UiDuplicates", "UiModels", "UiQueue", "UiReview", "UiSettings", "UiTags"]:
    edit(n + ".dc.html", lambda s: s.replace("--on: #ffffff; --warn", "--on: #ffffff; --on-accent: #ffffff; --warn"))
