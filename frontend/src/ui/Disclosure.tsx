import type { ComponentChildren, JSX } from "preact";
import { cx } from "./cx";
import { Heading } from "./Heading";

export interface DisclosureProps {
  /** The name of the section. */
  title: string;
  /** The heading's level: 2 in a panel (default), 3 in a sidebar. */
  level?: 2 | 3;
  /** As Heading: a few words beside the title. */
  meta?: string;
  /** As Heading: how many, beside the title. */
  count?: string | number;
  /** Whether the body is shown. */
  open: boolean;
  /** Called with the new state when the heading is pressed. */
  onToggle: (open: boolean) => void;
  /** One line shown at the right while it is closed, such as kind, size and dimensions. */
  summary?: string;
  /** Label of one small button at the right, such as Copy all. */
  action?: string;
  onAction?: () => void;
  /** The body, drawn only while it is open. */
  children?: ComponentChildren;
}

/** A section that folds: a folding Heading and its body, drawn only while open. */
export function Disclosure(props: DisclosureProps): JSX.Element {
  const { open, children } = props;
  return (
    <section class={cx("ap-disclosure", open && "is-open")}>
      <Heading {...props}>{null}</Heading>
      {open && children ? <div class="ap-disclosure__body">{children}</div> : null}
    </section>
  );
}
