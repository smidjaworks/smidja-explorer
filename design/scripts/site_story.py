"""Builds the page that compares the home page's story section with five other ways to lay it out (design/site-story).

The words, the pictures and the sections around it come from the site itself, so the page has no copy of its own:

    go run ./cmd/site -out bin/site
    python design/scripts/site_story.py bin/site bin/site-story

The second folder then holds what is published: index.html, the page's styles and scripts and the site's files it uses.
"""
import re
import shutil
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent.parent / "site-story"

# What each picture is about, for the places too small for the whole screen: x, y, width and height in the
# 1440 by 900 screenshot, and the Grid's own corner and scale.
CUTS = [
    {"cut": (372, 318, 600, 400), "grid": (368, 324, 0.8)},
    {"cut": (424, 266, 600, 400), "grid": (420, 262, 0.8)},
    {"cut": (760, 40, 600, 400), "grid": (640, 44, 0.64)},
    {"cut": (526, 160, 600, 400), "grid": (526, 196, 0.8)},
]
FILES = ["assets/mark.svg", "assets/site.css", "assets/site.js", "assets/ui"]


def band(page, inside):
    """The site-band that holds the marker, whole."""
    start = page.rindex('<div class="site-band', 0, page.rindex('<div class="site-band__inner">', 0, page.index(inside)))
    depth = 0
    for m in re.finditer(r"<(/?)div\b", page[start:]):
        depth += -1 if m.group(1) else 1
        if depth == 0:
            return page[start:page.index(">", start + m.start()) + 1]
    raise ValueError(inside)


def unlinked(html):
    """The site's other pages are not published here: their links keep their look and lead nowhere."""
    return re.sub(r'(<a\b[^>]*?) href="(?!img/)[^"]*"', r"\1", html)


def features(story):
    found = []
    for i, step in enumerate(re.findall(r'<li class="ap-story__step.*?</section></div></li>', story, re.S)):
        shot = re.search(r'<a class="ap-figure__frame site-shot" href="([^"]+)" data-caption="([^"]+)"', step)
        found.append({
            "kicker": re.search(r'kicker">(.*?)</span>', step).group(1),
            "title": re.search(r"<h2[^>]*>(.*?)</h2>", step).group(1),
            "text": re.search(r"<p>(.*?)</p>", step, re.S).group(1),
            "points": re.search(r'<ul class="ap-feature__points">.*?</ul>', step, re.S).group(0),
            "src": shot.group(1), "caption": shot.group(2), **CUTS[i],
        })
    return found


def icon(path):
    return ('<svg class="ap-icon" width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" '
            f'stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="{path}"/></svg>')


def figure(f, extra=""):
    x, y, w, h = f["cut"]
    gx, gy, gs = f["grid"]
    style = f"--x:{x};--y:{y};--w:{w};--h:{h};--gx:{gx};--gy:{gy};--gs:{gs}"
    return (f'<figure class="ap-figure opt-shot{extra}" style="{style}"><a class="ap-figure__frame site-shot" '
            f'href="{f["src"]}" data-caption="{f["caption"]}"><img src="{f["src"]}" alt="{f["caption"]}" '
            f'width="1440" height="900" loading="lazy"></a></figure>')


def words(f, head=True):
    top = f'<span class="ap-feature__kicker">{f["kicker"]}</span><h2 class="ap-feature__title">{f["title"]}</h2>' if head else ""
    return f'<div class="ap-feature__words">{top}<div class="ap-feature__text"><p>{f["text"]}</p></div>{f["points"]}</div>'


def rows(fs):
    return '<div class="opt-rows">' + "".join(f'<section class="opt-row">{words(f)}{figure(f)}</section>' for f in fs) + "</div>"


def choice(fs):
    items = "".join(
        f'<details name="feature"{" open" if i == 0 else ""}><summary><span class="opt-list__head">'
        f'<span class="ap-feature__kicker">{f["kicker"]}</span><h2 class="opt-list__title">{f["title"]}</h2></span>'
        f'{icon("M4 6l4 4 4-4")}</summary><div class="opt-list__body">{words(f, False)}{figure(f)}</div></details>'
        for i, f in enumerate(fs))
    stage = "".join(figure(f) for f in fs)
    return f'<div class="opt-list"><div class="opt-list__items">{items}</div><div class="opt-stage">{stage}</div></div>'


def sticky(fs):
    steps = "".join(f'<li class="opt-step{" is-current" if i == 0 else ""}">{words(f)}{figure(f)}</li>' for i, f in enumerate(fs))
    stage = "".join(figure(f, " is-current" if i == 0 else "") for i, f in enumerate(fs))
    return (f'<div class="opt-sticky" data-sticky><div class="opt-sticky__grid"><ol class="opt-steps">{steps}</ol>'
            f'<div class="opt-stage">{stage}</div></div></div>')


def grid(fs):
    return '<div class="opt-grid">' + "".join(
        f'<section class="opt-tile">{words(f)}{figure(f, " opt-shot--tile")}</section>' for f in fs) + "</div>"


# The Grid with movement: the same tiles, so without script and under reduced motion they are the Grid. The light at a
# tile's edge is a circle under the tile's ground.

EXPAND = f'<span class="mv-expand" aria-hidden="true">{icon("M9.5 3H13v3.5M13 3L9 7M6.5 13H3V9.5M3 13l4-4")}</span>'
LIGHT = '<span class="mv-light" aria-hidden="true"><i></i></span>'


def moving(fs, kind, over, light=True):
    tiles = "".join(
        f'<section class="opt-tile">{LIGHT if light else ""}{words(f)}'
        f'{figure(f, " opt-shot--tile").replace("</a>", over[i] + "</a>")}</section>' for i, f in enumerate(fs))
    return f'<div class="opt-grid mv-grid" data-{kind}>{tiles}</div>'


def thumbs(pictures):
    return "".join(f'<span class="mv-thumb"><img src="{p}" alt="" loading="lazy"></span>' for p in pictures)


def scenes(pictures):
    """What each tile plays, over its screenshot. Words the app has are the app's own; names, scores and sizes are made up."""
    def scene(name, body):
        return f'<span class="mv-scene mv-scene--{name}" data-scene="{name}" data-s="0" aria-hidden="true">{body}</span>'
    tick = f'<span class="mv-tick">{icon("M3.5 8.5l3 3 6-7")}</span>'
    browse = scene("browse", '<span class="mv-bar"><b>References</b><span class="mv-size">Size<span class="mv-slider"><i></i></span></span></span>'
                   f'<span class="mv-area">{thumbs(pictures)}</span>')
    asked = [(0, 96), (1, 94), (3, 88), (11, 61)]
    review = scene("review", '<span class="mv-bar"><span><b>armor</b><small>Suggested for 4 files, 61 % to 96 %.</small></span><span class="mv-answers">'
                   f'<span class="ap-btn ap-btn--sm ap-btn--primary mv-confirm">{icon("M3.5 8.5l3 3 6-7")}<span>Confirm <span class="mv-count"><i>4</i><i>3</i></span></span></span>'
                   '<span class="ap-btn ap-btn--sm mv-reject">Reject</span></span></span><span class="mv-files">'
                   + "".join(f'<span class="mv-file"><span class="mv-pic"><img src="{pictures[n]}" alt="" loading="lazy"><span class="mv-box">{tick}</span></span>'
                             f'<span class="mv-tag"><span class="ap-chip ap-chip--suggested">armor <span class="ap-chip__conf">{score} %</span></span>'
                             f'<span class="ap-chip">armor</span></span></span>' for n, score in asked) + "</span>")
    search = scene("search", f'<span class="ap-field__well ap-field__well--search mv-field">{icon("M7 12A5 5 0 107 2a5 5 0 000 10zM10.5 10.5L14 14")}'
                   f'<span class="mv-typed"></span><i class="mv-caret"></i><span class="mv-found">{len(pictures)} pictures</span></span>'
                   f'<span class="mv-area">{thumbs(pictures)}</span>')
    def copy(name, size, status):
        return (f'<span class="mv-copy"><span class="mv-pic"><img src="{pictures[14]}" alt="" loading="lazy"><span class="mv-box">{tick}</span></span>'
                f'<span class="mv-name">{name}</span><span class="mv-facts">{size}</span><span class="mv-status">{status}</span></span>')
    copies = scene("copies", '<span class="mv-bar"><b>2 copies of the same picture</b></span><span class="mv-pair">'
                   + copy("prater.png", "8.2 MB · 3400 × 2747", "The one kept · suggested: the largest file")
                   + copy("prater (1).jpg", "96 KB · 800 × 646", "Goes to the recycle bin") + "</span>")
    return [browse, review, search, copies]


def live(fs, pictures):
    button = ('<div class="mv-control"><button type="button" class="ap-btn ap-btn--plain mv-toggle">'
              f'{icon("M6 4v8M10 4v8")}{icon("M5 3.5v9l7-4.5z")}<span></span></button></div>')
    return moving(fs, "live", scenes(pictures)) + button


def cards(fs):
    def arrow(way, path, label):
        return f'<button type="button" class="ap-btn ap-btn--round" data-{way} aria-label="{label}">{icon(path)}</button>'
    items = "".join(f'<li class="opt-card">{words(f)}{figure(f)}</li>' for f in fs)
    return (f'<div class="opt-cards" data-cards><ol class="opt-cards__row" tabindex="0" aria-label="What it does, four cards side by side">'
            f'{items}</ol><div class="opt-cards__nav" hidden>{arrow("prev", "M10 4L6 8l4 4", "Previous")}'
            f'{arrow("next", "M6 4l4 4-4 4", "Next")}<span class="opt-cards__place" aria-live="polite"></span></div></div>')


def main(site, out):
    page = (site / "index.html").read_text(encoding="utf-8")
    now = band(page, "data-story")
    fs = features(now)
    demo = re.findall(r'<div class="ap-trydemo__cell".*?<img src="([^"]+)"', page, re.S)
    if len(fs) != len(CUTS):
        sys.exit(f"{len(fs)} features on the page, {len(CUTS)} cuts here")
    parts = {
        "before": unlinked(band(page, 'class="site-cards"')), "now": now, "rows": rows(fs),
        "list": choice(fs), "sticky": sticky(fs), "grid": grid(fs),
        "grid-live": live(fs, demo), "grid-open": moving(fs, "open", [EXPAND] * 4), "grid-settle": moving(fs, "settle", [""] * 4, False),
        "cards": cards(fs),
        "after": unlinked(band(page, "data-demo")),
        "lightbox": re.search(r'<dialog class="site-lightbox".*?</dialog>', page, re.S).group(0),
        "text": re.search(r'<script type="application/json" id="site-text">.*?</script>', page, re.S).group(0),
    }
    html = (HERE / "index.html").read_text(encoding="utf-8")
    for name, part in parts.items():
        html = html.replace("{{" + name + "}}", part)
    out.mkdir(parents=True, exist_ok=True)
    (out / "index.html").write_text(html, encoding="utf-8", newline="\n")
    for name in ("page.css", "page.js", "motion.css", "motion.js"):
        shutil.copyfile(HERE / name, out / name)
    for name in FILES + sorted(set(re.findall(r'"(img/[^"]+)"', html))):
        to = out / name
        to.parent.mkdir(parents=True, exist_ok=True)
        if (site / name).is_dir():
            shutil.copytree(site / name, to, dirs_exist_ok=True)
        else:
            shutil.copyfile(site / name, to)


if __name__ == "__main__":
    if len(sys.argv) != 3:
        sys.exit(__doc__)
    main(Path(sys.argv[1]), Path(sys.argv[2]))
