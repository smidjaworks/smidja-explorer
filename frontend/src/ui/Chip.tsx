import type { ComponentChildren } from "preact";
import { cx, has } from "./cx";
import { Icon } from "./Icon";

export interface ChipProps {
  /** Default tag (confirmed by a person). */
  variant?: "tag" | "suggested" | "filter" | "excluded";
  /** 0 to 100; shown on a suggested tag. */
  confidence?: number;
  /** How many images carry the tag. */
  count?: string | number;
  /** For a suggestion below the review threshold. */
  muted?: boolean;
  /** Adds the remove button. */
  onRemove?: () => void;
  /** Names the remove button. Default "Remove tag". */
  removeLabel?: string;
  /** The tag name. */
  children?: ComponentChildren;
}

export function Chip({ variant = "tag", confidence, count, muted, onRemove, removeLabel, children }: ChipProps) {
  return (
    <span class={cx("ap-chip", `ap-chip--${variant}`, muted && "is-muted")}>
      {children}
      {has(count) ? <span class="ap-chip__conf">{count}</span> : null}
      {has(confidence) ? <span class="ap-chip__conf">{confidence}%</span> : null}
      {onRemove ? (
        <button type="button" class="ap-chip__x" aria-label={removeLabel ?? "Remove tag"} onClick={onRemove}>
          <Icon name="close" size={10} />
        </button>
      ) : null}
    </span>
  );
}
