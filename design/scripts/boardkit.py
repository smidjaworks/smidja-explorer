# The pieces the generated boards (230 to 263) are written from: x-imports with their props, a window's frame, notes, and the demo
# pictures (The Cleveland Museum of Art, Open Access, CC0) as canvas assets. Used by the boards_*.py scripts.
import html, json, os, re


class J(str):
    """A JavaScript expression, passed as it is."""


def js(v):
    if isinstance(v, J):
        return str(v)
    if isinstance(v, dict):
        return "{" + ", ".join(f"{json.dumps(k)}: {js(x)}" for k, x in v.items()) + "}"
    if isinstance(v, (list, tuple)):
        return "[" + ", ".join(js(x) for x in v) + "]"
    return json.dumps(v, ensure_ascii=False)


HOLES = []


def hole(v):
    HOLES.append(js(v))
    return "{{v%d}}" % len(HOLES)


def esc(s):
    return html.escape(str(s), quote=True)


def c(comp, children="", st="display: block", **props):
    """A component of the design system as an x-import. Words are attributes; everything else goes through a hole."""
    out = ""
    for k, v in props.items():
        k = k.rstrip("_").replace("_", "-")
        if v is True:
            out += f' {k}="{{{{yes}}}}"'
        elif v is None or v is False:
            continue
        elif isinstance(v, (J, dict, list, tuple, int, float)):
            out += f' {k}="{hole(v)}"'
        else:
            out += f' {k}="{esc(v)}"'
    if comp in ("GridTile", "FaceCutout") and re.search(r"(^|;)\s*(flex|width|max-width|margin)", st or ""):
        # The canvas ignores a layout style on a component, and a picture without one has no width: a box carries it.
        return f'<div style="{st}">{c(comp, children, **props).rstrip()}</div>\n'
    style = f' style="{st}"' if st else ""
    return f'<x-import component-from-global-scope="AtelierPaper.{comp}"{out}{style}>{children}</x-import>\n'


def camel(k):
    k = k.rstrip("_")
    if k.startswith("aria_"):
        return k.replace("_", "-")
    p = k.split("_")
    return p[0] + "".join(x.title() for x in p[1:])


def el(comp, *kids, **props):
    """A component as a React node inside another's props."""
    return J(f"el({json.dumps(comp)}, {js({camel(k): v for k, v in props.items()})}" + "".join(", " + js(k) for k in kids) + ")")


def div(inner, st=""):
    return f'<div style="{st}">{inner}</div>\n'


def col(inner, gap=8, st=""):
    return div(inner, f"display: flex; flex-direction: column; gap: {gap}px; min-width: 0; {st}")


def row(inner, gap=8, st=""):
    return div(inner, f"display: flex; align-items: center; gap: {gap}px; min-width: 0; {st}")


def grid(inner, cols, gap=8, st=""):
    cols = f"repeat({cols}, minmax(0, 1fr))" if isinstance(cols, int) else cols
    return div(inner, f"display: grid; grid-template-columns: {cols}; gap: {gap}px; align-items: start; {st}")


PANEL = "box-sizing: border-box; border-radius: 10px; background: var(--panel)"


def panel(inner, gap=10, st="", pad=12):
    return div(inner, f"{PANEL}; padding: {pad}px; display: flex; flex-direction: column; gap: {gap}px; min-width: 0; {st}")


def cap(t):
    return f'<span style="font-size: 12px; font-weight: 600; color: var(--mute)">{esc(t)}</span>\n'


def mute(t, st=""):
    return f'<span style="color: var(--mute); {st}">{t}</span>\n'


def small(t, st=""):
    return f'<span style="font-size: 12px; line-height: 18px; color: var(--mute); {st}">{t}</span>\n'


def text(t, st=""):
    return f'<span style="{st}">{t}</span>\n'


def head(title, lead="", **k):
    return c("Heading", esc(lead), level="2", title=title, **k)


def num(n):
    return f'<span style="font-family: \'Geist Mono\', monospace; font-size: 12px; color: var(--mute)">{n}</span>'


def numbered(title, items, dashed=False):
    b = "border: 1px dashed var(--line)" if dashed else ""
    return panel(cap(title) + "".join(text(f"{num(i + 1)} {t}") for i, t in enumerate(items)), gap=6, st=b)


def questions(items, title="Questions and what is recommended", word="Recommended:"):
    return panel(cap(title) + "".join(text(f'{num("Q%d" % (i + 1))} {q} <span style="font-weight: 600">{word}</span> {r}')
                                      for i, (q, r) in enumerate(items)), gap=6, st="border: 1px dashed var(--line)")


def table(cols, rows, label, widths=None, **k):
    cs = [{"key": f"c{i}", "label": x, **({"width": widths[i]} if widths else {})} for i, x in enumerate(cols)]
    rs = [{"key": f"r{i}", "cells": list(r)} for i, r in enumerate(rows)]
    return c("Table", st="display: flex", aria_label=label, columns=cs, rows=rs, wrap=True, **k)


CREDIT = "Pictures: The Cleveland Museum of Art, Open Access, CC0."

# name: (asset, width and height of the asset, file in the demo library, title, maker)
with open(os.path.join(os.path.dirname(os.path.abspath(__file__)), "board_pictures.json"), encoding="utf-8") as f:
    PICS = {k: (v["id"], v["w"], v["h"], v["file"], v["title"], v["creator"]) for k, v in json.load(f).items()}


def src(k):
    return "/_blob/" + PICS[k][0]


def fname(k):
    return PICS[k][3].split("/")[1]


def folder(k):
    return "C:\\Refs\\" + PICS[k][3].split("/")[0]


def ratio(k):
    return PICS[k][1] / PICS[k][2]


# The square cut of a picture: left, top and side in the asset's px.
SQUARE = {"dora": (440, 85, 130), "tieleman": (170, 20, 180), "lisa": (138, 62, 110), "caille": (245, 110, 200),
          "singing": (130, 90, 400), "arabian": (430, 170, 130), "degas": (320, 80, 210), "saddled": (0, 150, 210),
          "mound": (390, 170, 210), "helmet": (70, 80, 430), "glass": (90, 70, 420), "manhorse": (105, 205, 180),
          "kashmir": (200, 0, 394), "street": (80, 60, 400), "twilight": (140, 0, 450), "couple": (370, 30, 150),
          "cuirass": (150, 70, 230), "windmill": (460, 60, 180), "delacroix": (50, 50, 190), "vase": (30, 260, 420)}


def place(k, side, sq=None):
    x, y, s = sq or SQUARE[k]
    f = side / s
    return {"width": round(PICS[k][1] * f, 1), "height": round(PICS[k][2] * f, 1), "left": round(-x * f, 1), "top": round(-y * f, 1)}


def cut(k, side=72, shape="square", sq=None, **p):
    return c("FaceCutout", st="display: inline-flex; flex: none", src=src(k), place=place(k, side, sq), size=side, shape=shape, **p)


def cutel(k, side=16, shape="round", **p):
    return el("FaceCutout", src=src(k), place=place(k, side), size=side, shape=shape, **p)


def tile(k, st="", **p):
    p = {"ratio": "4 / 3", "src": src(k), "name": fname(k), "title": fname(k), **p}
    return c("GridTile", p.pop("inner", ""), st="display: block; min-width: 0; " + st, **p)


def btn(label, st="display: inline-flex; flex: none", **p):
    return c("Button", esc(label), st=st, **p)


def iconbtn(icon, label, **p):
    return c("Button", st="display: inline-flex; flex: none", variant=p.pop("variant", "plain"), icon=icon, icon_only=True, aria_label=label, title=label, **p)


def window(label, tabs, current, body, w=1440, h=900, start=None, extra="", items=None):
    """A window of the app at its true size: the title row with the tabs, the body, the status bar."""
    tabsnode = el("Tabs", fit="shrink", items=tabs, value=current, aria_label="Open tabs")
    bar = c("StatusBar", aria_label="Status bar", start=start, items=items or [{"key": "q", "tone": "ok", "label": "Up to date", "detail": "last at 10:42"}], end="0.1.0")
    title = c("TitleBar", c("MenuButton", st="display: flex", label="Tools", size="sm", items=["Review", "Queue"]), aria_label="Window", ground="light", brand="mark", tabs=tabsnode)
    inner = title + div(body, "flex: 1; min-height: 0; padding: 0 8px 8px; display: flex; flex-direction: column; gap: 8px") + bar + extra
    return col((cap(label) if label else "") + div(inner, f"position: relative; width: {w}px; height: {h}px; flex: none; box-sizing: border-box; overflow: hidden; border-radius: 8px; box-shadow: 0 0 0 1px var(--line); background: var(--bg); display: flex; flex-direction: column"), gap=6, st="flex: none")


def over(inner, st):
    """Something floating over a window."""
    return div(inner, "position: absolute; z-index: 5; " + st)


ROOT = ("--bg: #e7e7e7; --panel: #ffffff; --raised: #f2f2f2; --chip: #e6e6e6; --line: #c4c4c4; --text: #151515; --mute: #5a5a5a; "
        "--accent: #151515; --on: #ffffff; --on-accent: #ffffff; --warn: #8a5a00; --ok: #1f7a45; --danger: #b3261e; --mark: #d4d4d4; "
        "--thumb-cool: #6b7f93; --thumb-warm: #8c7767; width: 100%; min-height: {h}px; box-sizing: border-box; background: var(--bg); color: var(--text); "
        "font-family: Geist, system-ui, sans-serif; font-size: 13px; line-height: 20px; padding: 0 8px 8px; display: flex; flex-direction: column; gap: 8px")


def board(out, stem, title, h, words, status, body, w=2960, tone="warn", state="Proposed"):
    """Writes a board; body is called here, so its holes are numbered from 1."""
    HOLES.clear()
    inner = body()
    st = row(c("Status", esc(state), st="display: flex", tone=tone, detail=status), st="padding: 8px 4px 0")
    holes = "\n".join(f"v{i + 1}: {v}," for i, v in enumerate(HOLES))
    doc = f"""<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>{esc(title)}</title>
<script src="./support.js"></script>
<link rel="stylesheet" href="ds/atelier-paper/components/bundle.css">
<script src="ds/atelier-paper/components/bundle.js"></script>
</head>
<body>
<x-dc>
<helmet>
<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Geist:wght@400;500;600&amp;family=Geist+Mono:wght@400;500&amp;display=swap">
<style>
body{{margin:0}}
</style>
</helmet>
<div style="{ROOT.format(h=h)}">

<!-- The owner's words: {words} -->
{st}
{inner}
</div>
</x-dc>
<script type="text/x-dc" data-dc-script data-props='{{"$preview":{{"width":{w},"height":{h}}}}}'>
class Component extends DCLogic {{
renderVals() {{
const R = window.React;
const A = window.AtelierPaper;
const el = (name, props, ...kids) => (R && A && A[name] ? R.createElement(A[name], props, ...kids) : null);
const h = (tag, style, ...kids) => (R ? R.createElement(tag, {{ style }}, ...kids) : null);
return {{
yes: true,
{holes}
}};
}}
}}
</script>
</body>
</html>
"""
    with open(os.path.join(out, stem + ".dc.html"), "w", encoding="utf-8", newline="\n") as f:
        f.write(doc)
