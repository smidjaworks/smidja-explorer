import type { ComponentChildren, JSX } from "preact";
import { cx } from "./cx";
import { Icon, type IconName } from "./Icon";
import type { Tone } from "./Status";

export interface StatusPillProps {
  /** Colour of the dot. Default idle. */
  tone?: Tone;
  /** Replaces the dot, such as pause or lock. */
  icon?: IconName;
  /** Label of the one button inside the pill. */
  action?: string;
  /** Use on a panel surface. Default is a panel pill for the bg strip. */
  ground?: "raised";
  onAction?: () => void;
  /** What the background work is doing, in a few words. */
  children?: ComponentChildren;
}

/** What the background work is doing, with one button. */
export function StatusPill({ tone = "idle", icon, action, ground, onAction, children }: StatusPillProps): JSX.Element {
  return (
    <div class={cx("ap-pill", `ap-pill--${tone}`, ground === "raised" && "ap-pill--raised")} role="status">
      {icon ? <Icon name={icon} size={12} /> : null}
      <span>{children}</span>
      {action ? (
        <button type="button" class="ap-pill__action" onClick={onAction}>
          {action}
        </button>
      ) : null}
    </div>
  );
}
