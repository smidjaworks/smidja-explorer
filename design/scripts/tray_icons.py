"""Writes the tray icons of board 33 into design/icons/tray/ with a preview page.

The app icon (02-print-stack) drawn again on a 16 and a 32 px grid, so its
edges land on whole pixels, with a state badge at the bottom right: none when
idle, a dot while working, a pause sign while held or paused, an exclamation
mark when something failed. One set for a light taskbar (the ink plate) and one
for a dark taskbar (no plate: the paper print stands alone). The badge colours
are the design system's ok, warn and danger, Paper on light and Graphite on dark.

Run from the repository root: python design/scripts/tray_icons.py
"""

import os

OUT = os.path.join("design", "icons", "tray")
STATES = ["idle", "working", "paused", "failed"]
THEMES = {
    # plate, top bar, second bar, print, picture, badge colours, glyph colour on the badge
    "light": dict(plate="#151515", bar1="#a6a6a6", bar2="#c4c4c4", paper="#ffffff", pic="#8c7767",
                  working="#1f7a45", paused="#8a5a00", failed="#b3261e", glyph="#ffffff"),
    "dark": dict(plate=None, bar1="#a6a6a6", bar2="#c4c4c4", paper="#ffffff", pic="#8c7767",
                 working="#7fd6a0", paused="#f0b35a", failed="#ff8f85", glyph="#101010"),
}

# The artwork per grid: rectangles as (x, y, w, h, rx), the badge as (cx, cy, r, cut).
GRID = {
    16: dict(plate=(1, 1, 14, 14, 3), bar1=(5, 3, 6, 1, 0.5), bar2=(4, 5, 8, 1, 0.5),
             paper=(3, 7, 10, 6, 1), pic=(4, 8, 8, 4, 0.5), badge=(12, 12, 3.5, 4.5),
             pause=[(10, 10, 1, 4), (13, 10, 1, 4)], bang=[(11, 9, 2, 3), (11, 13, 2, 1.5)]),
    32: dict(plate=(2, 2, 28, 28, 6), bar1=(11, 6, 10, 2, 1), bar2=(8, 10, 16, 2, 1),
             paper=(6, 13, 20, 13, 2), pic=(8, 15, 16, 9, 1), badge=(24, 24, 6.5, 8.5),
             pause=[(21, 21, 2, 6), (25, 21, 2, 6)], bang=[(23, 19, 2, 6), (23, 27, 2, 2)]),
}


def rect(r, fill):
    x, y, w, h, rx = r
    return '<rect x="%g" y="%g" width="%g" height="%g" rx="%g" fill="%s"/>' % (x, y, w, h, rx, fill)


def glyphs(state, g, colour):
    if state == "paused":
        return "".join('<rect x="%g" y="%g" width="%g" height="%g" fill="%s"/>' % (x, y, w, h, colour) for x, y, w, h in g["pause"])
    if state == "failed":
        return "".join('<rect x="%g" y="%g" width="%g" height="%g" fill="%s"/>' % (x, y, w, h, colour) for x, y, w, h in g["bang"])
    return ""


def svg(size, theme, state, uid):
    g, t = GRID[size], THEMES[theme]
    art = []
    if t["plate"]:
        art.append(rect(g["plate"], t["plate"]))
    art += [rect(g["bar1"], t["bar1"]), rect(g["bar2"], t["bar2"]), rect(g["paper"], t["paper"]), rect(g["pic"], t["pic"])]
    body = "".join(art)
    if state == "idle":
        inner = body
    else:
        cx, cy, r, cut = g["badge"]
        mask = ('<mask id="%s"><rect width="%d" height="%d" fill="#fff"/><circle cx="%g" cy="%g" r="%g" fill="#000"/></mask>'
                % (uid, size, size, cx, cy, cut))
        inner = (mask + '<g mask="url(#%s)">%s</g>' % (uid, body)
                 + '<circle cx="%g" cy="%g" r="%g" fill="%s"/>' % (cx, cy, r, t[state])
                 + glyphs(state, g, t["glyph"]))
    return ('<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d">%s</svg>'
            % (size, size, size, size, inner))


LABEL = {"idle": "Idle", "working": "Working", "paused": "Paused or held", "failed": "Needs attention"}
TASKBAR = {"light": "#f3f3f3", "dark": "#202020"}


def preview(files):
    rows = []
    for theme in THEMES:
        cells = []
        for state in STATES:
            figs = []
            for px in (16, 20, 24, 32):
                size = 16 if px < 20 else 32
                s = svg(size, theme, state, "p-%s-%s-%d" % (theme, state, px)).replace(
                    'width="%d" height="%d"' % (size, size), 'width="%d" height="%d"' % (px, px), 1)
                figs.append('<figure>%s<figcaption>%d</figcaption></figure>' % (s, px))
            zoom = svg(16, theme, state, "z-%s-%s" % (theme, state)).replace('width="16" height="16"', 'width="128" height="128" style="image-rendering:pixelated"', 1)
            cells.append('<section style="background:%s"><h2>%s</h2><div class="row">%s</div><div class="zoom">%s</div></section>'
                         % (TASKBAR[theme], LABEL[state], "".join(figs), zoom))
        rows.append('<h2 class="theme">%s taskbar</h2><div class="grid %s">%s</div>' % (theme.capitalize(), theme, "".join(cells)))
    listing = "".join("<li><code>%s</code></li>" % f for f in files)
    return """<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Tray icons</title>
<style>
  body { margin: 0; padding: 24px; background: #e7e7e7; color: #151515; font: 13px/20px system-ui, "Segoe UI", sans-serif; }
  h1 { font-size: 20px; line-height: 28px; font-weight: 600; margin: 0 0 4px; }
  .lede { color: #5a5a5a; margin: 0 0 16px; max-width: 75ch; }
  h2.theme { font-size: 15px; margin: 16px 0 8px; }
  .grid { display: grid; gap: 8px; grid-template-columns: repeat(auto-fill, minmax(240px, 1fr)); }
  section { border-radius: 10px; padding: 12px; }
  .dark section h2, .dark figcaption { color: #a6a6a6; }
  section h2 { font-size: 13px; margin: 0 0 8px; font-weight: 600; }
  .row { display: flex; align-items: flex-end; gap: 16px; }
  figure { margin: 0; display: grid; justify-items: center; gap: 4px; }
  figcaption { font: 12px/16px ui-monospace, Consolas, monospace; color: #5a5a5a; }
  .zoom { margin-top: 12px; }
  svg { display: block; }
  ul { color: #5a5a5a; columns: 2; }
</style>
</head>
<body>
<h1>Tray icons</h1>
<p class="lede">The app icon (02, stack of prints) on the 16 and 32 px grids, with a badge for the state of the background work. Shown at the sizes Windows asks for at 100, 125, 150 and 200 percent (16, 20, 24, 32 px: 20 and 24 are the 32 px drawing scaled down), and the 16 px drawing enlarged eight times. Board 33 of the design canvas; ADR 0040.</p>
%s
<h2 class="theme">Files</h2>
<ul>%s</ul>
</body>
</html>
""" % ("".join(rows), listing)


def main():
    os.makedirs(OUT, exist_ok=True)
    files = []
    for theme in THEMES:
        for state in STATES:
            for size in GRID:
                name = "tray-%s-%s-%d.svg" % (state, theme, size)
                with open(os.path.join(OUT, name), "w", encoding="utf-8", newline="\n") as f:
                    f.write(svg(size, theme, state, "badge") + "\n")
                files.append(name)
    with open(os.path.join(OUT, "preview.html"), "w", encoding="utf-8", newline="\n") as f:
        f.write(preview(files))
    print(len(files), "icons and preview.html in", OUT)


if __name__ == "__main__":
    main()
