"""Builds the tray's icon files from the artwork of tray_icons.py (board 33).

    python design/scripts/tray_ico.py

Writes build/tray/tray-<state>-<light|dark>.ico, each holding 16, 20, 24 and
32 px: 16 from the 16 px grid, the others from the 32 px grid, as the
preview draws them. Windows picks the size of its small icons from the file.
The files are checked in, so a build needs no Python; run this again after
tray_icons.py changes. Run it from the repository root. Needs Pillow.
"""
import os
import sys

from PIL import Image, ImageDraw

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from tray_icons import GRID, STATES, THEMES  # noqa: E402

OUT = os.path.join("build", "tray")
SIZES = [16, 20, 24, 32]
OVERSAMPLE = 8  # each size is drawn this many times larger, then scaled down


def box(x, y, w, h, s):
    return [x * s, y * s, (x + w) * s - 1, (y + h) * s - 1]


def disc(cx, cy, r, s):
    return [(cx - r) * s, (cy - r) * s, (cx + r) * s, (cy + r) * s]


def body(grid, theme, s, big):
    img = Image.new("RGBA", (big, big), (0, 0, 0, 0))
    draw = ImageDraw.Draw(img)
    parts = ([("plate", "plate")] if theme["plate"] else []) + [("bar1", "bar1"), ("bar2", "bar2"), ("paper", "paper"), ("pic", "pic")]
    for part, colour in parts:
        x, y, w, h, rx = grid[part]
        draw.rounded_rectangle(box(x, y, w, h, s), radius=rx * s, fill=theme[colour])
    return img


def badge(img, grid, theme, state, s):
    cx, cy, r, cut = grid["badge"]
    hole = Image.new("L", img.size, 255)
    ImageDraw.Draw(hole).ellipse(disc(cx, cy, cut, s), fill=0)
    alpha = Image.composite(img.getchannel("A"), hole, hole)
    img.putalpha(alpha)
    draw = ImageDraw.Draw(img)
    draw.ellipse(disc(cx, cy, r, s), fill=theme[state])
    glyph = {"paused": grid["pause"], "failed": grid["bang"]}.get(state, [])
    for x, y, w, h in glyph:
        draw.rectangle(box(x, y, w, h, s), fill=theme["glyph"])


def render(theme, state, px):
    size = 16 if px < 20 else 32
    grid = GRID[size]
    big = size * OVERSAMPLE
    img = body(grid, theme, OVERSAMPLE, big)
    if state != "idle":
        badge(img, grid, theme, state, OVERSAMPLE)
    return img.resize((px, px), Image.LANCZOS)


def main():
    os.makedirs(OUT, exist_ok=True)
    for name, theme in THEMES.items():
        for state in STATES:
            images = [render(theme, state, px) for px in SIZES]
            path = os.path.join(OUT, "tray-%s-%s.ico" % (state, name))
            images[-1].save(path, sizes=[(px, px) for px in SIZES], append_images=images[:-1])
            print("wrote", path)


if __name__ == "__main__":
    main()
