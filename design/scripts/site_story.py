"""Builds the page that compares the home page's story section with five other ways to lay it out (design/site-story).

The words, the pictures and the sections around it come from the site itself, so the page has no copy of its own:

    go run ./cmd/site -out bin/site
    python design/scripts/site_story.py bin/site bin/site-story

The second folder then holds what is published: index.html, page.css, page.js and the site's files it uses.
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
# The section's height in a window of 1440 by 900, in pixels, measured on the page.
HEIGHTS = {"now": 3440, "rows": 2136, "list": 486, "sticky": 1920, "grid": 1186, "cards": 533}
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


def lengths():
    return "\n".join(
        f'<li{" class=is-ours" if name == "rows" else ""} style="--n:{px / 900:.2f}"><span>{name.capitalize()}</span>'
        f"<i></i><b>{px / 900:.1f}</b></li>" for name, px in HEIGHTS.items())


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
    if len(fs) != len(CUTS):
        sys.exit(f"{len(fs)} features on the page, {len(CUTS)} cuts here")
    parts = {
        "lengths": lengths(), "before": unlinked(band(page, 'class="site-cards"')), "now": now, "rows": rows(fs),
        "list": choice(fs), "sticky": sticky(fs), "grid": grid(fs), "cards": cards(fs),
        "after": unlinked(band(page, "data-demo")),
        "lightbox": re.search(r'<dialog class="site-lightbox".*?</dialog>', page, re.S).group(0),
        "text": re.search(r'<script type="application/json" id="site-text">.*?</script>', page, re.S).group(0),
    }
    html = (HERE / "index.html").read_text(encoding="utf-8")
    for name, part in parts.items():
        html = html.replace("{{" + name + "}}", part)
    out.mkdir(parents=True, exist_ok=True)
    (out / "index.html").write_text(html, encoding="utf-8", newline="\n")
    for name in ("page.css", "page.js"):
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
