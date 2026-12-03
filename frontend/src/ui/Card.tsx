import type { ComponentChildren, JSX } from "preact";
import { cx } from "./cx";
import { Heading } from "./Heading";

export interface CardProps {
  /** At the top: what the card is about. A level 3 Heading, flush; a level 2 one on a card of level 2. */
  title?: string;
  /** 3 (default): one thing among others. 2: a part of a page (a purpose on Models), its title a level 2 Heading with its lead under it, space-4 padding. */
  level?: 2 | 3;
  /** Level 2: one or two lines under the title, in mute: what the part gives. */
  lead?: ComponentChildren;
  /** Short text at the right of the title, in mute. */
  note?: string;
  /** One control at the right of the title, such as a MenuButton or a Status. */
  end?: ComponentChildren;
  /** Buttons at the foot, space-2 apart: what can be done with this one thing. */
  actions?: ComponentChildren;
  /** Names the card when it has no title. */
  "aria-label"?: string;
  /** What the card holds: a picture and its facts, a few settings, a check's result. */
  children?: ComponentChildren;
}

/** A raised box inside a panel holding one thing: its title, what it holds, its actions; at level 2 a part of a page with its lead. */
export function Card({
  title,
  level = 3,
  lead,
  note,
  end,
  actions,
  "aria-label": ariaLabel,
  children,
}: CardProps): JSX.Element {
  const two = level === 2;
  return (
    <section class={cx("ap-card", two && "ap-card--l2")} aria-label={title === undefined ? ariaLabel : undefined}>
      {title !== undefined ? (
        <Heading
          level={two ? 2 : 3}
          flush={!two}
          title={title}
          {...(note !== undefined ? { note } : {})}
          {...(end !== undefined ? { end } : {})}
        >
          {two ? lead : undefined}
        </Heading>
      ) : null}
      {children}
      {actions !== undefined && actions !== null ? <div class="ap-card__actions">{actions}</div> : null}
    </section>
  );
}
