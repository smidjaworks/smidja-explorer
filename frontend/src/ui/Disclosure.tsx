import type { ComponentChildren, JSX } from "preact";
import { cx } from "./cx";
import { useFold } from "./fold";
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
  /** Whether the body is shown. Leave out to let it keep its own state. */
  open?: boolean;
  /** Open at first, keeping its own state. Default closed. */
  defaultOpen?: boolean;
  /** Called with the new state when the heading is pressed. */
  onToggle?: (open: boolean) => void;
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
  const { open, defaultOpen = false, onToggle, children } = props;
  const fold = useFold(open, defaultOpen, onToggle);
  return (
    <section class={cx("ap-disclosure", fold.open && "is-open")}>
      <Heading {...props} open={fold.open} onToggle={fold.toggle}>
        {null}
      </Heading>
      {fold.open && children ? <div class="ap-disclosure__body">{children}</div> : null}
    </section>
  );
}
