import io, re, glob
def cap1(t):
    return t[:1].upper() + t[1:] if t[:1].islower() else t
def sentence(t):
    if t.isupper() or t.upper() == t:
        t = t.capitalize()
    return t.replace("This pc", "This PC").replace("Why these?", "Why these?")
n_all = 0
for f in sorted(glob.glob("design/project/Ui*.dc.html") + glob.glob("design/project/Atelier*.dc.html")):
    s = io.open(f, encoding="utf-8").read()
    o = s
    # 1. small section labels: sentence case, no capitals style
    def lab(m):
        return m.group(1) + sentence(m.group(3)) + m.group(4)
    s = re.sub(r'(<(?:span|div)[^>]*letter-spacing: \.06em[^>]*>(<span>|<a[^>]*>)?)([^<]+)(<)', lab, s)
    s = re.sub(r'(<a href="#why">)([^<]+)(<)', lambda m: m.group(1) + sentence(m.group(2)) + m.group(3), s)
    s = re.sub(r'(</span><span>)([A-Z ?]+)(</span></div>)', lambda m: m.group(1) + sentence(m.group(2)) + m.group(3), s)
    s = s.replace("font-size: 11px; font-weight: 600; letter-spacing: .06em;", "font-size: 12px; font-weight: 600;")
    s = s.replace("font-size: 11px; font-weight: 600; letter-spacing: .06em", "font-size: 12px; font-weight: 600")
    s = s.replace(".cap{font-size:11px;font-weight:600;letter-spacing:.06em;text-transform:uppercase;color:var(--mute)}", ".cap{font-size:12px;font-weight:600;color:var(--mute)}")
    s = s.replace(".cl{font-size:11px;font-weight:600;letter-spacing:.06em;text-transform:uppercase;color:var(--mute)}", ".cl{font-size:12px;font-weight:600;color:var(--mute)}")
    # 2. example folder names start with a capital, like the rest of the interface
    s = re.sub(r'(AtelierPaper\.SidebarRow"(?: icon="[a-z]+")? label=")([a-z])', lambda m: m.group(1) + m.group(2).upper(), s)
    s = re.sub(r'(AtelierPaper\.(?:Tabs|Breadcrumbs)" items=")([^"]+)', lambda m: m.group(1) + ",".join(cap1(x) for x in m.group(2).split(",")), s)
    s = re.sub(r'(default-value=")(references|environments)(")', lambda m: m.group(1) + cap1(m.group(2)) + m.group(3), s)
    s = re.sub(r'(AtelierPaper\.FolderTile" name=")([a-z])', lambda m: m.group(1) + m.group(2).upper(), s)
    s = s.replace('icon="chevron-left">references<', 'icon="chevron-left">References<')
    s = re.sub(r"\{ name: '(poses|lighting|unsorted)'", lambda m: "{ name: '" + cap1(m.group(1)) + "'", s)
    s = s.replace("\\refs\\references", "\\Refs\\References").replace("\\refs\\unsorted", "\\Refs\\Unsorted").replace("D:\\refs", "D:\\Refs").replace("D:\\\\refs", "D:\\\\Refs")
    s = re.sub(r"'(references|environments|lighting)(\\\\\\\\(aemeath|poses))?'", lambda m: "'" + cap1(m.group(1)) + ("\\\\\\\\" + cap1(m.group(3)) if m.group(3) else "") + "'", s) if "UiMissing" in f else s
    # 3. stray lower-case interface text
    s = s.replace('<span style="color: var(--ok)">installed</span>', '<span style="color: var(--ok)">Installed</span>').replace("fetches: <span", "fetches. <span").replace("Installed</span>.</span>", "Installed</span></span>")
    for a, b in [("tick or untick", "Tick or untick"), ("accept ticked", "Accept ticked"), ("reject all", "Reject all"), ("next group", "Next group")]:
        s = s.replace("</x-import> " + a + "<", "</x-import> " + b + "<")
    if s != o:
        io.open(f, "w", encoding="utf-8", newline="\n").write(s); n_all += 1
print("changed", n_all)
