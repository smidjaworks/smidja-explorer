import type { ComponentChildren, JSX } from "preact";
import { Button } from "./Button";
import { cx, has } from "./cx";
import { Icon } from "./Icon";

export interface DisclosureProps {
  /** The name of the section, in the title type. */
  title: string;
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

export interface DisclosureEndProps {
  /** The summary, already dropped while the section is open. */
  summary: string | undefined;
  action: string | undefined;
  onAction: (() => void) | undefined;
}

/** The right of the heading: the summary of a closed section and the one button. */
function DisclosureEnd({ summary, action, onAction }: DisclosureEndProps): JSX.Element | null {
  if (!has(summary) && !action) return null;
  return (
    <span class="ap-disclosure__end">
      {has(summary) ? <span class="ap-disclosure__summary">{summary}</span> : null}
      {action ? (
        <Button size="sm" onClick={() => onAction?.()}>
          {action}
        </Button>
      ) : null}
    </span>
  );
}

/** A section of a panel that folds: a heading that opens and closes it, and its body. */
export function Disclosure({
  title,
  open,
  onToggle,
  summary,
  action,
  onAction,
  children,
}: DisclosureProps): JSX.Element {
  return (
    <section class={cx("ap-disclosure", open && "is-open")}>
      <div class="ap-disclosure__head">
        <button type="button" class="ap-disclosure__toggle" aria-expanded={open} onClick={() => onToggle(!open)}>
          <Icon name={open ? "chevron-down" : "chevron-right"} />
          <span class="ap-disclosure__title">{title}</span>
        </button>
        <DisclosureEnd summary={open ? undefined : summary} action={action} onAction={onAction} />
      </div>
      {open && children ? <div class="ap-disclosure__body">{children}</div> : null}
    </section>
  );
}
