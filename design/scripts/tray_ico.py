"""Builds the tray's icon files from the artwork of tray_icons.py (board 33).

    python design/scripts/tray_ico.py

Writes build/tray/tray-<state>-<light|dark>.ico, each holding 16, 20, 24 and
32 px: 16 and 32 drawn on their grids, 20 and 24 the 16 px drawing centred
with a transparent margin, as the preview draws them. The mark is pixel art,
so nothing is scaled or smoothed. Windows picks the size of its small icons
from the file. The files are checked in, so a build needs no Python; run this
again after tray_icons.py changes. Run it from the repository root. Needs Pillow.
"""
import os
import sys

from PIL import Image, ImageDraw

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from tray_icons import STATES, THEMES, art  # noqa: E402

OUT = os.path.join("build", "tray")
SIZES = [16, 20, 24, 32]


def render(theme, state, px):
    size = 32 if px >= 32 else 16
    pad = (px - size) // 2
    img = Image.new("RGBA", (px, px), (0, 0, 0, 0))
    draw = ImageDraw.Draw(img)
    for x, y, w, h, fill in art(size, theme, state):
        draw.rectangle([pad + x, pad + y, pad + x + w - 1, pad + y + h - 1], fill=fill)
    return img


def main():
    os.makedirs(OUT, exist_ok=True)
    for name in THEMES:
        for state in STATES:
            images = [render(name, state, px) for px in SIZES]
            path = os.path.join(OUT, "tray-%s-%s.ico" % (state, name))
            images[-1].save(path, sizes=[(px, px) for px in SIZES], append_images=images[:-1])
            print("wrote", path)


if __name__ == "__main__":
    main()
