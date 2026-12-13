import type { JSX } from "preact";
import { Icon } from "./Icon";

/** One side of the foot: its word (Previous, Next) over the article's title. */
export interface PageNavSide {
  label: string;
  title: string;
}

export interface PageNavProps {
  /** The article before; none at the first. */
  prev?: PageNavSide;
  /** The article after; none at the last. */
  next?: PageNavSide;
  onPrev?: () => void;
  onNext?: () => void;
  "aria-label": string;
}

export interface PageNavLinkProps {
  side: PageNavSide | undefined;
  which: "prev" | "next";
  onClick: (() => void) | undefined;
}

/** One side's button, or an empty place that keeps the other at its end. */
function PageNavLink({ side, which, onClick }: PageNavLinkProps): JSX.Element {
  if (!side) return <span />;
  return (
    <button
      type="button"
      class={`ap-pagenav__link ap-pagenav__link--${which}`}
      title={side.title}
      onClick={() => onClick?.()}
    >
      <Icon name={which === "prev" ? "chevron-left" : "chevron-right"} />
      <span class="ap-pagenav__words">
        <span class="ap-pagenav__label">{side.label}</span>
        <span class="ap-pagenav__title">{side.title}</span>
      </span>
    </button>
  );
}

/** The foot of an article: the one before and the one after, each its word over its title, cut on one line, whole in its tooltip. */
export function PageNav({ prev, next, onPrev, onNext, "aria-label": ariaLabel }: PageNavProps): JSX.Element {
  return (
    <nav class="ap-pagenav" aria-label={ariaLabel}>
      <PageNavLink side={prev} which="prev" onClick={onPrev} />
      <PageNavLink side={next} which="next" onClick={onNext} />
    </nav>
  );
}
