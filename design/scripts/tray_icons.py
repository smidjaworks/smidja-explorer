"""Writes the tray icons of board 33 into design/icons/tray/ with a preview page.

The app's mark (07, the loupe over pixel tiles) on its 16 px grid, and twice
as large on the 32 px one, with a state badge in the top right corner where
the third tile of the top row stands: none when idle, a dot while working, a
pause sign while held or paused, an exclamation mark when something failed.
The badge takes that tile's place and a pixel of gap around it, so the loupe
stays whole. One set for a light taskbar (07-loupe-pixel.svg, whose paper
tiles carry a stone edge) and one for a dark taskbar (07-loupe-pixel-on-dark.svg,
the mark without the edge). The badge colours are the design system's ok,
warn and danger, Paper on light and Graphite on dark. Everything is whole
pixels: tray_ico.py draws the same rectangles.

Run from the repository root: python design/scripts/tray_icons.py
"""

import os
import xml.etree.ElementTree as ET

OUT = os.path.join("design", "icons", "tray")
ICONS = os.path.join("design", "icons")
GRID = 16  # the mark's grid; the 32 px icons are it drawn twice as large
STATES = ["idle", "working", "paused", "failed"]
THEMES = {
    # the mark's source, the badge colours, the glyph colour on the badge
    "light": dict(mark="07-loupe-pixel.svg",
                  working="#1f7a45", paused="#8a5a00", failed="#b3261e", glyph="#ffffff"),
    "dark": dict(mark="07-loupe-pixel-on-dark.svg",
                 working="#7fd6a0", paused="#f0b35a", failed="#ff8f85", glyph="#101010"),
}
# On the 16 px grid: the area the badge clears (x, y, w, h), the badge's centre and radius.
CLEAR = (9, 0, 7, 7)
BADGE = (13, 3, 3.3)
# The glyphs per size, as whole-pixel rectangles (x, y, w, h).
GLYPHS = {
    16: dict(paused=[(11, 1, 1, 4), (14, 1, 1, 4)], failed=[(12, 1, 2, 2), (12, 4, 2, 1)]),
    32: dict(paused=[(23, 3, 2, 6), (27, 3, 2, 6)], failed=[(25, 2, 2, 5), (25, 8, 2, 2)]),
}


def mark(theme):
    """The mark's rectangles (x, y, w, h, fill) on the 16 px grid."""
    root = ET.parse(os.path.join(ICONS, THEMES[theme]["mark"])).getroot()
    return [tuple(int(float(el.get(k))) for k in ("x", "y", "width", "height")) + (el.get("fill"),) for el in root]


def clipped(rects, k):
    """The rectangles scaled by k, with the badge's area cut out of each."""
    cx, cy, cw, ch = (v * k for v in CLEAR)
    out = []
    for x, y, w, h, fill in rects:
        x, y, w, h = x * k, y * k, w * k, h * k
        if x >= cx and y + h <= cy + ch:
            continue  # wholly inside the badge's area
        if x + w > cx and y < cy + ch:
            raise SystemExit("a part of the mark only partly under the badge: %r" % ((x, y, w, h),))
        out.append((x, y, w, h, fill))
    return out


def disc(size, fill):
    """The badge as rows of whole pixels: every pixel whose centre is inside the circle."""
    k = size // GRID
    bx, by, r = BADGE[0] * k, BADGE[1] * k, BADGE[2] * k
    rows = []
    for y in range(size):
        xs = [x for x in range(size) if (x + 0.5 - bx) ** 2 + (y + 0.5 - by) ** 2 < r * r]
        if xs:
            rows.append((xs[0], y, xs[-1] - xs[0] + 1, 1, fill))
    return rows


def art(size, theme, state):
    """Every rectangle of one icon, in drawing order, as (x, y, w, h, fill)."""
    k = size // GRID
    rects = mark(theme)
    if state == "idle":
        return [(x * k, y * k, w * k, h * k, f) for x, y, w, h, f in rects]
    t = THEMES[theme]
    glyphs = [g + (t["glyph"],) for g in GLYPHS[size].get(state, [])]
    return clipped(rects, k) + disc(size, t[state]) + glyphs


def svg(size, theme, state, px=None):
    px = px or size
    body = "".join('<rect x="%d" y="%d" width="%d" height="%d" fill="%s"/>' % r for r in art(size, theme, state))
    return ('<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d" shape-rendering="crispEdges">%s</svg>'
            % (size, size, px, px, body))


LABEL = {"idle": "Idle", "working": "Working", "paused": "Paused or held", "failed": "Needs attention"}
TASKBAR = {"light": "#f3f3f3", "dark": "#202020"}


def figure(theme, state, px):
    """One size as Windows gets it: 16 and 32 drawn on their grid, 20 and 24 the 16 px drawing with a margin."""
    size = 32 if px >= 32 else 16
    pad = (px - size) // 2
    inner = svg(size, theme, state)
    return ('<figure><div style="width:%dpx;height:%dpx;padding:%dpx;box-sizing:border-box">%s</div><figcaption>%d</figcaption></figure>'
            % (px, px, pad, inner, px))


def preview(files):
    rows = []
    for theme in THEMES:
        cells = []
        for state in STATES:
            figs = "".join(figure(theme, state, px) for px in (16, 20, 24, 32))
            zoom = svg(16, theme, state, 128)
            cells.append('<section style="background:%s"><h2>%s</h2><div class="row">%s</div><div class="zoom">%s</div></section>'
                         % (TASKBAR[theme], LABEL[state], figs, zoom))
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
<p class="lede">The app's mark (07, the loupe over pixel tiles) on the 16 and 32 px grids, with a badge for the state of the background work in place of the top row's third tile. Shown at the sizes Windows asks for at 100, 125, 150 and 200 percent (16, 20, 24, 32 px: 20 and 24 are the 16 px drawing with a margin, never scaled), and the 16 px drawing enlarged eight times. On a light taskbar the paper tiles carry a stone edge; on a dark one they stand alone. Board 33 of the design canvas; ADR 0040.</p>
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
            for size in (16, 32):
                name = "tray-%s-%s-%d.svg" % (state, theme, size)
                with open(os.path.join(OUT, name), "w", encoding="utf-8", newline="\n") as f:
                    f.write(svg(size, theme, state) + "\n")
                files.append(name)
    with open(os.path.join(OUT, "preview.html"), "w", encoding="utf-8", newline="\n") as f:
        f.write(preview(files))
    print(len(files), "icons and preview.html in", OUT)


if __name__ == "__main__":
    main()
