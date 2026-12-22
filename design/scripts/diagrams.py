"""Writes docs/diagrams/*.svg from design/diagram-page.html, the one source of
the diagrams: each <svg> of the page becomes a file named by its arrow marker
(arr-<name>), with the page's colours written out for light and dark.

  python -X utf8 design/scripts/diagrams.py           write the files
  python -X utf8 design/scripts/diagrams.py --check   say which differ; writes nothing

The check also says when a diagram has a file and is not on the page.
"""
import pathlib
import re
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]
PAGE = ROOT / "design" / "diagram-page.html"
OUT = ROOT / "docs" / "diagrams"


def tokens(css: str, start: str) -> dict:
    """The colour tokens of the first rule of the page that begins with start."""
    body = css[css.index(start) + len(start):]
    return dict(re.findall(r"--([a-z-]+):(#[0-9a-f]+)", body[:body.index("}")]))


def rules(c: dict, brand: bool) -> str:
    title = c["line"] if brand else c["fg"]
    return f""".bg{{fill:{c['bg']}}}
.node{{fill:{c['node']};stroke:{c['line']};stroke-width:1.3}}
.inner{{fill:{c['node']}}}
.ext{{fill:{c['bg']};stroke:{c['line']};stroke-width:1.3;stroke-dasharray:5 4}}
.store{{fill:{c['store']};stroke:{c['line']};stroke-width:1.3}}
.lip{{fill:none;stroke:{c['line']};stroke-width:1.3}}
.group{{fill:{c['group']};stroke:{c['group-line']};stroke-width:1}}
.edge{{fill:none;stroke:{c['line']};stroke-width:1.4}}
.dash{{stroke:{c['accent']};stroke-dasharray:6 4}}
.head{{fill:{c['line']}}}
text{{font-family:Geist,system-ui,"Segoe UI",sans-serif;fill:{c['fg']}}}
.t{{font-size:14px;font-weight:600}}
.g{{font-size:14px;font-weight:700;letter-spacing:.02em;fill:{title}}}
.s{{font-size:12px;fill:{c['muted']}}}
.strong{{fill:{c['fg']};font-weight:600}}
.l{{font-size:12px;fill:{c['link']}}}"""


def files() -> dict:
    page = PAGE.read_text(encoding="utf-8")
    light, dark = tokens(page, ":root{"), tokens(page, ':root[data-theme="dark"]{')
    brand, brand_dark = tokens(page, ".brand{"), tokens(page, ':root[data-theme="dark"] .brand{')
    out = {}
    for part in page.split("<h2>")[1:]:
        title = part[:part.index("</h2>")]
        svg = re.search(r"<svg.*?</svg>", part, re.S).group(0)
        name = re.search(r'id="arr-([a-z-]+)"', svg).group(1)
        w, h = re.search(r'viewBox="0 0 (\d+) (\d+)"', svg).groups()
        is_brand = 'class="brand"' in svg[:svg.index(">")]
        day = {**light, **(brand if is_brand else {})}
        night = {**dark, **(brand_dark if is_brand else {})}
        style = f"<title>smidja explorer: {title[0].lower() + title[1:]}</title>\n<style>\n{rules(day, is_brand)}\n@media (prefers-color-scheme:dark){{\n{rules(night, is_brand)}\n}}\n</style>"
        svg = svg.replace('<svg class="brand"', "<svg", 1)
        svg = svg.replace("<svg", '<svg xmlns="http://www.w3.org/2000/svg"', 1)
        svg = svg.replace(f'viewBox="0 0 {w} {h}"', f'viewBox="0 0 {w} {h}" width="{w}" height="{h}"', 1)
        end = svg.index(">") + 1
        out[name + ".svg"] = svg[:end] + "\n" + style + svg[end:] + "\n"
    return out


def main() -> int:
    want = files()
    if "--check" not in sys.argv:
        for name, text in want.items():
            (OUT / name).write_text(text, encoding="utf-8", newline="\n")
        print(f"{len(want)} diagrams written")
        return 0
    have = {p.name: p.read_text(encoding="utf-8") for p in OUT.glob("*.svg")}
    bad = sorted(n for n in want.keys() | have.keys() if want.get(n) != have.get(n))
    print("\n".join(bad) or f"{len(want)} diagrams match the page")
    return 1 if bad else 0


if __name__ == "__main__":
    sys.exit(main())
