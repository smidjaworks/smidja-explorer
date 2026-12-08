"""Builds the app's icon files from the chosen SVG.

    python design/scripts/app_icon.py design/icons/07-loupe-pixel.svg

Writes build/appicon.png (1024 px), build/windows/icon.ico (16 to 256 px) and
the installer's welcome picture build/windows/nsis/welcome.bmp (the icon at
128 px on the ink gradient, 328 by 628; drawn from <name>-on-dark.svg beside
the SVG when there is one, since that ground is known to be dark). It draws
only <rect> elements, which is all the chosen icon is made of, so no SVG
renderer is needed. Run it from the repository root. Needs Pillow.

A pixel mark (a small viewBox such as 0 0 16 16 with shape-rendering
crispEdges) is drawn on its grid and scaled by whole multiples, never
smoothed: a size that is not a multiple of the grid gets the largest multiple
that fits, centred with a transparent margin (20 and 24 px hold the 16 px
drawing, 40 px the 32 px one). Any other SVG is drawn eight times larger and
scaled down.
"""
import os
import sys
import xml.etree.ElementTree as ET

from PIL import Image, ImageDraw

SIZES = [16, 20, 24, 32, 40, 48, 64, 128, 256]
OVERSAMPLE = 8  # a smooth icon is drawn this many times larger, then scaled down
WELCOME = (328, 628)  # the NSIS welcome and finish pages' picture
WELCOME_ICON = (28, 472, 128)  # where the icon sits on it, and its size
WELCOME_TOP, WELCOME_BOTTOM = 21, 58  # the grey of the gradient's first and last row


def parse(svg_path):
    root = ET.parse(svg_path).getroot()
    grid = float(root.get("viewBox", "0 0 256 256").split()[2])
    pixel = root.get("shape-rendering") == "crispEdges"
    shapes = []
    for el in root:
        if not el.tag.endswith("rect"):
            raise SystemExit("only <rect> is supported, found %s" % el.tag)
        shapes.append(tuple(float(el.get(k, 0)) for k in ("x", "y", "width", "height", "rx")) + (el.get("fill"),))
    return grid, pixel, shapes


def smooth(shapes, grid, size):
    big = size * OVERSAMPLE
    scale = big / grid
    img = Image.new("RGBA", (big, big), (0, 0, 0, 0))
    draw = ImageDraw.Draw(img)
    for x, y, w, h, rx, fill in shapes:
        box = [x * scale, y * scale, (x + w) * scale - 1, (y + h) * scale - 1]
        draw.rounded_rectangle(box, radius=rx * scale, fill=fill)
    return img.resize((size, size), Image.LANCZOS)


def crisp(shapes, grid, size):
    grid = int(grid)
    k = size // grid
    if k < 1:
        raise SystemExit("%d px is smaller than the %d px grid" % (size, grid))
    pad = (size - k * grid) // 2
    img = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    draw = ImageDraw.Draw(img)
    for x, y, w, h, _, fill in shapes:
        draw.rectangle([pad + int(x) * k, pad + int(y) * k, pad + int(x + w) * k - 1, pad + int(y + h) * k - 1], fill=fill)
    return img


def welcome(icon):
    width, height = WELCOME
    img = Image.new("RGB", WELCOME)
    draw = ImageDraw.Draw(img)
    for y in range(height):
        grey = round(WELCOME_TOP + (WELCOME_BOTTOM - WELCOME_TOP) * y / (height - 1))
        draw.line([(0, y), (width - 1, y)], fill=(grey, grey, grey))
    x, y, _ = WELCOME_ICON
    img.paste(icon, (x, y), icon)
    return img


def renderer(svg_path):
    grid, pixel, shapes = parse(svg_path)
    return lambda size: crisp(shapes, grid, size) if pixel else smooth(shapes, grid, size)


def main(svg_path):
    render = renderer(svg_path)
    on_dark = svg_path[: -len(".svg")] + "-on-dark.svg"
    render_dark = renderer(on_dark) if os.path.exists(on_dark) else render

    render(1024).save("build/appicon.png")
    images = [render(s) for s in SIZES]
    images[-1].save("build/windows/icon.ico", sizes=[(s, s) for s in SIZES], append_images=images[:-1])
    welcome(render_dark(WELCOME_ICON[2])).save("build/windows/nsis/welcome.bmp")
    print("wrote build/appicon.png, build/windows/icon.ico and build/windows/nsis/welcome.bmp from", svg_path)


if __name__ == "__main__":
    main(sys.argv[1])
