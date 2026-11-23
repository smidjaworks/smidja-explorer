import type { ComponentChildren, JSX } from "preact";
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
  /** Names the remove button. Pass it with onRemove. */
  removeLabel?: string;
  /** The tag name. */
  children?: ComponentChildren;
}

/** A tag, or a filter built from one. */
export function Chip({
  variant = "tag",
  confidence,
  count,
  muted = false,
  onRemove,
  removeLabel,
  children,
}: ChipProps): JSX.Element {
  return (
    <span class={cx("ap-chip", `ap-chip--${variant}`, muted && "is-muted")}>
      {children}
      {has(count) ? <span class="ap-chip__conf">{count}</span> : null}
      {has(confidence) ? <span class="ap-chip__conf">{confidence}%</span> : null}
      {onRemove ? (
        <button type="button" class="ap-chip__x" aria-label={removeLabel} onClick={onRemove}>
          <Icon name="close" size={10} />
        </button>
      ) : null}
    </span>
  );
}
