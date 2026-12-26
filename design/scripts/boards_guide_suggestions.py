# Board 264, the two diagrams of the guide's article How the app works out its suggestions, each in its section, in both
# languages and on a phone, with boardkit.py. The words are the article's own (docs/guide) and the diagrams the SVGs of
# guide-suggestions.py, so run that first:
#   python -X utf8 design/scripts/boards_guide_suggestions.py design/canvas/project
import json
import re
import sys

from boardkit import J, board, c, cap, col, hole, panel, questions, row

NAME = "how-suggestions-work"
OWNER = "2026-12-26, asked whether to write this article with both diagrams: yes please"


def article(lang):
    """An article's header and its body."""
    front, text = open(f"docs/guide/{lang}/{NAME}.md", encoding="utf-8").read().split("---\n", 2)[1:]
    return dict(re.findall(r"^(\w+): (.*)$", front, re.M)), text


def paragraph(t):
    """A paragraph, its words on screen strong."""
    parts = [f"R.createElement('strong', {{ key: {i} }}, {json.dumps(p, ensure_ascii=False)})" if i % 2 else json.dumps(p, ensure_ascii=False)
             for i, p in enumerate(t.split("**"))]
    return f"R.createElement('p', null, {', '.join(parts)})"


def section(lang, text, diagram):
    """The section a diagram is in, from its heading to the diagram."""
    before = text[:text.index(f"suggestions-{diagram}.png")]
    title, *paragraphs = [p for p in before[before.rindex("\n## ") + 4:].split("\n\n") if p]
    caption = paragraphs.pop()[2:].split("](")[0]
    svg = open(f"design/guide-diagrams/suggestions-{diagram}.{lang}.svg", encoding="utf-8").read()
    svg = svg.replace('width="680" height', 'style="display:block;width:100%;height:auto" data-height', 1)
    drawing = f"R.createElement('div', {{ dangerouslySetInnerHTML: {{ __html: {json.dumps(svg, ensure_ascii=False)} }} }})"
    return [f"R.createElement('h2', null, {json.dumps(title.strip(), ensure_ascii=False)})", *map(paragraph, paragraphs),
            f"el('Figure', {{ caption: {json.dumps(caption, ensure_ascii=False)}, alt: '' }}, {drawing})"]


def page(lang, meta, w, pad, width):
    front, text = article(lang)
    body = hole(J(f"R && R.createElement(R.Fragment, null, {', '.join(section(lang, text, 'tags') + section(lang, text, 'faces'))})"))
    inner = c("Article", body, st=f"display: block; width: {width}", kicker=front["chapter"], title=front["title"], lead=front["lead"], meta=meta)
    return (f'<div lang="{lang}" style="width: {w}px; box-sizing: border-box; padding: {pad}; border-radius: 10px; background: var(--panel); '
            f'box-shadow: 0 0 0 1px var(--line); display: flex; justify-content: center"><div style="width: {width}">{inner}</div></div>')


def body():
    en, cs = "For version 0.1.0 · 5 minutes", "Pro verzi 0.1.0 · 5 minut"
    decided = questions([
        ("The README's two diagrams, or new ones?", "new ones at the article's 680 px. The README's are 1,400 wide, so their words would be about 6 px here. These say the same, with the picture's description as a fifth source."),
        ("In what order do the sources stand?", "by how far the app trusts them, the most trusted at the top (ADR 0012), and the text says so."),
        ("The colour?", "ink for what happens, amber and dashed for what your answers teach, as in the README's."),
        ("Where in the guide?", "after Models and the GPU pack. Review and Recognising a person by face link to it."),
        ("On a phone?", "the picture shrinks with the column, as every picture in the guide does; the text under it says the same.")],
        title="Decisions, by recommendation", word="Decided:")
    return row(
        col(cap("1. The two sections with a diagram; the rest of the article is words") + page("en", en, 1000, "32px 40px 40px", "680px"), gap=6) +
        col(cap("2. The same in Czech") + page("cs", cs, 1000, "32px 40px 40px", "680px"), gap=6) +
        col(cap("3. A phone, 390") + page("en", en, 390, "24px 16px", "358px"), gap=6) +
        f'<div style="flex: 1 1 0; min-width: 0; padding-top: 26px">{decided}</div>', gap=8, st="align-items: flex-start; width: 100%")


if __name__ == "__main__":
    board(sys.argv[1], "UiGuideSuggestions", "The guide: how suggestions are worked out", 1480, OWNER,
          "2026-12-26, in the guide's article How the app works out its suggestions", body, tone="ok", state="Built")
