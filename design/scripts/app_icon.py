"""Builds the app's icon files from the chosen SVG candidate.

    python design/scripts/app_icon.py design/icons/02-print-stack.svg

Writes build/appicon.png (1024 px) and build/windows/icon.ico (16 to 256 px).
It draws only <rect> elements, which is all the chosen icon is made of, so no
SVG renderer is needed. Run it from the repository root. Needs Pillow.
"""
import sys
import xml.etree.ElementTree as ET

from PIL import Image, ImageDraw

SIZES = [16, 20, 24, 32, 40, 48, 64, 128, 256]
OVERSAMPLE = 8  # each size is drawn this many times larger, then scaled down


def rects(svg_path):
    root = ET.parse(svg_path).getroot()
    for el in root:
        if not el.tag.endswith("rect"):
            raise SystemExit("only <rect> is supported, found %s" % el.tag)
        yield tuple(float(el.get(k, 0)) for k in ("x", "y", "width", "height", "rx")) + (el.get("fill"),)


def render(shapes, size):
    big = size * OVERSAMPLE
    scale = big / 256
    img = Image.new("RGBA", (big, big), (0, 0, 0, 0))
    draw = ImageDraw.Draw(img)
    for x, y, w, h, rx, fill in shapes:
        box = [x * scale, y * scale, (x + w) * scale - 1, (y + h) * scale - 1]
        draw.rounded_rectangle(box, radius=rx * scale, fill=fill)
    return img.resize((size, size), Image.LANCZOS)


def main(svg_path):
    shapes = list(rects(svg_path))
    render(shapes, 1024).save("build/appicon.png")
    images = [render(shapes, s) for s in SIZES]
    images[-1].save("build/windows/icon.ico", sizes=[(s, s) for s in SIZES], append_images=images[:-1])
    print("wrote build/appicon.png and build/windows/icon.ico from", svg_path)


if __name__ == "__main__":
    main(sys.argv[1])
