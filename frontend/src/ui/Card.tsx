import type { ComponentChildren, JSX } from "preact";
import { Heading } from "./Heading";

export interface CardProps {
  /** A level 3 Heading, flush, at the top: what the card is about. */
  title?: string;
  /** Short text at the right of the title, in mute. */
  note?: string;
  /** One control at the right of the title, such as a MenuButton. */
  end?: ComponentChildren;
  /** Buttons at the foot, space-2 apart: what can be done with this one thing. */
  actions?: ComponentChildren;
  /** Names the card when it has no title. */
  "aria-label"?: string;
  /** What the card holds: a picture and its facts, a few settings, a check's result. */
  children?: ComponentChildren;
}

/** A raised box inside a panel holding one thing: its title (a level 3 Heading, flush), what it holds, its actions. */
export function Card({ title, note, end, actions, "aria-label": ariaLabel, children }: CardProps): JSX.Element {
  return (
    <section class="ap-card" aria-label={title === undefined ? ariaLabel : undefined}>
      {title !== undefined ? (
        <Heading
          level={3}
          flush
          title={title}
          {...(note !== undefined ? { note } : {})}
          {...(end !== undefined ? { end } : {})}
        />
      ) : null}
      {children}
      {actions !== undefined && actions !== null ? <div class="ap-card__actions">{actions}</div> : null}
    </section>
  );
}
