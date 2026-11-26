import type { ComponentChildren, JSX } from "preact";
import { has } from "./cx";

export interface HeadingProps {
  /** What the panel shows, in the title type: a group, a batch, a tag. */
  title: string;
  /** A few words beside the title, in mute, such as the kind and the place. */
  meta?: string;
  /** How many, beside the title in count type, such as 37 files. */
  count?: string;
  /** One or two lines under the title, in mute: what it is, or what to do. */
  children?: ComponentChildren;
}

/** The heading of what a panel shows: its title, a few words and a count beside it, a line under it. */
export function Heading({ title, meta, count, children }: HeadingProps): JSX.Element {
  return (
    <div class="ap-heading">
      <div class="ap-heading__line">
        <h2 class="ap-heading__title">{title}</h2>
        {has(meta) ? <span class="ap-heading__meta">{meta}</span> : null}
        {has(count) ? <span class="ap-heading__count">{count}</span> : null}
      </div>
      {children === undefined || children === null ? null : <p class="ap-heading__body">{children}</p>}
    </div>
  );
}
