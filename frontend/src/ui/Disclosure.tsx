import type { ComponentChildren, JSX } from "preact";
import { cx } from "./cx";
import { useDrop, type DropProps } from "./drop";
import { useFold } from "./fold";
import { Heading } from "./Heading";

export interface DisclosureProps {
  /** The name of the section; the section is named by it. */
  title: string;
  /** The heading's level: 2 in a panel (default), 3 for a section of a sidebar, its rows indented under the heading's words. */
  level?: 2 | 3;
  /** Level 3 only: where the section stands. `sidebar` (default) indents its rows under the heading's words; `panel` keeps the body's gap and no indent, for a group inside a panel or a dialog. */
  look?: "sidebar" | "panel";
  /** As Heading: a few words beside the title. */
  meta?: string;
  /** As Heading: how many, beside the title, formatted. */
  count?: string;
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
  /** As Heading: one control at the right in place of action, such as a MenuButton. */
  end?: ComponentChildren;
  /** As Heading: the fold's tooltip, such as Hide pinned. */
  toggleLabel?: string;
  /** Makes the whole section a DropTarget (edge inside): the dashed outline while over; a folded section opens under the drag. The line where the drop goes between its rows is ap-drop-line. */
  drop?: DropProps;
  /** The body, drawn only while it is open. */
  children?: ComponentChildren;
}

/** A section that folds: a folding Heading and its body, drawn only while open; at level 3 a section of a sidebar; with drop, a drop target. */
export function Disclosure(props: DisclosureProps): JSX.Element {
  const { title, level = 2, look = "sidebar", open, defaultOpen = false, onToggle, drop, children, ...heading } = props;
  const fold = useFold(open, defaultOpen, onToggle);
  const target = useDrop<HTMLElement>(drop);
  const shown = fold.open || target.over;
  return (
    <section
      {...target.attributes}
      ref={target.ref}
      class={cx(
        "ap-disclosure",
        level === 3 && look === "sidebar" && "ap-disclosure--l3",
        shown && "is-open",
        target.classes,
      )}
      aria-label={title}
      {...target.handlers}
    >
      <Heading {...heading} title={title} level={level} open={shown} onToggle={fold.toggle}>
        {null}
      </Heading>
      {shown && children ? <div class="ap-disclosure__body">{children}</div> : null}
    </section>
  );
}
