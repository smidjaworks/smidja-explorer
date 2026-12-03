import type { JSX } from "preact";
import { Badge } from "./Badge";
import { cx } from "./cx";

/** One hint: the keys, each a key Badge, and what they do. */
export interface KeyHint {
  /** The key names as the screen writes them (`Ctrl`, `Up`): one Badge each, for a chord or a choice of keys. */
  readonly keys: readonly string[];
  readonly text: string;
}

export interface KeyHintsProps {
  items: readonly KeyHint[];
  /** row (default): one wrapping line under a list or a review. column: one hint under another, at the foot of a panel. */
  layout?: "row" | "column";
  /** Names the list, such as Keys. */
  "aria-label"?: string;
}

/** The keys a screen answers to: each hint its key Badges, then what it does in mute. */
export function KeyHints({ items, layout = "row", "aria-label": ariaLabel }: KeyHintsProps): JSX.Element {
  return (
    <ul class={cx("ap-keys", layout === "column" && "ap-keys--column")} aria-label={ariaLabel}>
      {items.map((item) => (
        <li key={`${item.keys.join("+")}:${item.text}`} class="ap-keys__item">
          <span class="ap-keys__keys">
            {item.keys.map((key) => (
              <Badge key={key} variant="key">
                {key}
              </Badge>
            ))}
          </span>
          <span>{item.text}</span>
        </li>
      ))}
    </ul>
  );
}
