import type { ComponentChildren, JSX } from "preact";
import { has } from "./cx";

export interface ArticleProps {
  /** Where it sits: the guide's chapter. */
  kicker?: string;
  /** Its title, as an h1. */
  title: ComponentChildren;
  /** One or two sentences under the title. */
  lead?: ComponentChildren;
  /** A line of facts: the version it was written for, the minutes it takes. */
  meta?: string;
  /** The body: plain headings, paragraphs and lists, and Callout, Figure, KeyHints and Snippet between them. */
  children: ComponentChildren;
  /** Its foot: a PageNav. */
  end?: ComponentChildren;
  "aria-label"?: string;
}

/** A long text to read, the guide's article: its head, its body at the reading measure, and its foot. */
export function Article({
  kicker,
  title,
  lead,
  meta,
  children,
  end,
  "aria-label": ariaLabel,
}: ArticleProps): JSX.Element {
  return (
    <article class="ap-article" aria-label={ariaLabel}>
      <header class="ap-article__head">
        {has(kicker) ? <span class="ap-article__kicker">{kicker}</span> : null}
        <h1 class="ap-article__title">{title}</h1>
        {lead !== undefined ? <p class="ap-article__lead">{lead}</p> : null}
        {has(meta) ? <span class="ap-article__meta">{meta}</span> : null}
      </header>
      <div class="ap-article__body">{children}</div>
      {end !== undefined ? <footer class="ap-article__end">{end}</footer> : null}
    </article>
  );
}
