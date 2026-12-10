import type { ComponentChildren, JSX } from "preact";
import { Button, type ActionState } from "./Button";
import { cx } from "./cx";
import { Icon, type IconName } from "./Icon";

export interface EmptyStateProps {
  /** What is the case. */
  title: string;
  /** What to do about it. */
  children?: ComponentChildren;
  /** Label of the one button. */
  action?: string;
  /** Optional icon above the title. */
  icon?: IconName;
  /** No fill, when it already sits on a panel. */
  plain?: boolean;
  onAction?: () => void;
  /** The button disabled (with its reason) or busy, as Button takes them. */
  actionState?: ActionState;
}

/** What a panel shows when it has nothing to list. */
export function EmptyState({
  title,
  children,
  action,
  icon,
  plain = false,
  onAction,
  actionState,
}: EmptyStateProps): JSX.Element {
  return (
    <div class={cx("ap-empty", plain && "ap-empty--plain")}>
      {icon ? <Icon name={icon} size={24} /> : null}
      <span class="ap-empty__title">{title}</span>
      {children ? <span class="ap-empty__body">{children}</span> : null}
      {action ? (
        <Button size="sm" {...actionState} onClick={() => onAction?.()}>
          {action}
        </Button>
      ) : null}
    </div>
  );
}
