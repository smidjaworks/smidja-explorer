// The article in the Guide tab (boards 139 to 141): the design system's
// Article at the reading width, centred in its panel, PageNav at its foot;
// while a search found words in it, a raised strip over it, "3 of 9 matches
// in this article", with Previous and Next (F3, Shift+F3). The panel
// scrolls to the section asked for or the match in view, and says which
// section is in view as it is scrolled (On this page).

import type { JSX } from "preact";
import { useEffect, useRef } from "preact/hooks";
import type * as api from "../api";
import { titleWith } from "../commandtext";
import * as g from "../guide";
import { t } from "../i18n";
import { Article, Button, Marked, PageNav } from "../ui";
import { GuideBlocks, sectionId } from "./GuideBlocks";
import { scrollToSection } from "./GuideSide";

export interface GuideArticleProps {
  article: api.GuideArticle;
}

/** The article in its panel, scrolled where it is asked. */
export function GuideArticle({ article: a }: GuideArticleProps): JSX.Element {
  const panel = useRef<HTMLDivElement>(null);
  useScrollAsked(panel);
  return (
    <div class="panel guide__article" ref={panel} onScroll={() => (g.inView.value = sectionAt(panel.current))}>
      <div class="guide__reading">
        {g.query.value.trim() !== "" && a.matches > 0 ? <MatchStrip count={a.matches} /> : null}
        <Article
          kicker={a.chapter}
          title={<Marked text={a.title} marks={a.titleMarks ?? []} />}
          lead={<Marked text={a.lead} marks={a.leadMarks ?? []} />}
          meta={t("guide.meta", { version: a.version, minutes: t("guide.minutes", { count: a.minutes }) })}
          end={<Foot article={a} />}
        >
          <GuideBlocks blocks={a.blocks} />
        </Article>
      </div>
    </div>
  );
}

/** Brings into view what the tab asks: a section, the match in view, or the top. */
function useScrollAsked(panel: { current: HTMLDivElement | null }): void {
  const asked = g.scroll.value;
  useEffect(() => {
    const el = panel.current;
    if (!el) return;
    if (asked.to === "section" && g.at.value.section) scrollToSection(g.at.value.section);
    else if (asked.to === "match") el.querySelectorAll(".ap-mark")[g.match.value]?.scrollIntoView({ block: "center" });
    else el.scrollTop = 0;
    g.inView.value = sectionAt(el);
  }, [asked.n]);
}

/** The section whose heading was passed last as the panel scrolled; the first while none was. */
function sectionAt(el: HTMLDivElement | null): string {
  const heads = el
    ? [...el.querySelectorAll<HTMLElement>(".ap-article__body > h2[id], .ap-article__body > h3[id]")]
    : [];
  const top = (el?.getBoundingClientRect().top ?? 0) + (el?.clientHeight ?? 0) / 4;
  let at = heads[0]?.id ?? "";
  for (const h of heads) if (h.getBoundingClientRect().top <= top) at = h.id;
  return at.slice(sectionId("").length);
}

export interface MatchStripProps {
  count: number;
}

/** "3 of 9 matches in this article", with Previous and Next. */
function MatchStrip({ count }: MatchStripProps): JSX.Element {
  return (
    <div class="guide__matches">
      <span class="guide__matchesText">{t("guide.matchOf", { at: g.match.value + 1, count })}</span>
      <Button
        variant="plain"
        size="sm"
        icon="chevron-left"
        iconOnly
        aria-label={t("guide.keys.previousMatch")}
        title={titleWith(t("guide.keys.previousMatch"), "guide", "previousMatch")}
        onClick={() => g.stepMatch(-1)}
      />
      <Button
        variant="plain"
        size="sm"
        icon="chevron-right"
        iconOnly
        aria-label={t("guide.keys.nextMatch")}
        title={titleWith(t("guide.keys.nextMatch"), "guide", "nextMatch")}
        onClick={() => g.stepMatch(1)}
      />
    </div>
  );
}

/** PageNav: the article before and after, in the contents' order. */
function Foot({ article: a }: GuideArticleProps): JSX.Element {
  const side = (e: api.GuideEntry, label: string): { label: string; title: string } | undefined =>
    e.id ? { label, title: e.title } : undefined;
  const prev = side(a.prev, t("guide.prev"));
  const next = side(a.next, t("guide.next"));
  return (
    <PageNav
      aria-label={t("guide.otherArticles")}
      {...(prev ? { prev } : {})}
      {...(next ? { next } : {})}
      onPrev={() => g.go({ id: a.prev.id })}
      onNext={() => g.go({ id: a.next.id })}
    />
  );
}
