import type { JSX } from "preact";
import { Badge } from "./Badge";
import { cx } from "./cx";

/** One hint: the keys, each a key Badge, and what they do. */
export interface KeyHint {
  /** The key names as the screen writes them (`Ctrl`, `Up`): one Badge each, for a chord or a choice of keys. */
  readonly keys: readonly string[];
  readonly text: string;
  /** In table, the keys are one chord pressed together, so no `or` stands between them. */
  readonly chord?: boolean;
}

export interface KeyHintsProps {
  items: readonly KeyHint[];
  /**
   * row (default): one wrapping line under a list or a review. column: one hint under another, at the foot of a panel.
   * table: one row per hint, what it does at the left, its keys at the right (the key help and Settings › Keyboard).
   */
  layout?: "row" | "column" | "table";
  /** In table, the word between two keys that each do it (`or`); a chord's keys stand side by side without it. */
  or?: string;
  /** Names the list, such as Keys. */
  "aria-label"?: string;
}

export interface KeyCapsProps {
  keys: readonly string[];
  /** The word between the keys, when each does it alone; undefined for a chord or a hint. */
  or: string | undefined;
}

/** A hint's keys, a key Badge each, with the word between them when each does it alone. */
function KeyCaps({ keys, or }: KeyCapsProps): JSX.Element {
  return (
    <span class="ap-keys__keys">
      {keys.map((key, i) => [
        or !== undefined && i > 0 ? (
          <span key={`or${i}`} class="ap-keys__or">
            {or}
          </span>
        ) : null,
        <Badge key={key} variant="key">
          {key}
        </Badge>,
      ])}
    </span>
  );
}

/** The keys a screen answers to: each hint its key Badges, then what it does in mute; in table, the words first. */
export function KeyHints({ items, layout = "row", or, "aria-label": ariaLabel }: KeyHintsProps): JSX.Element {
  const table = layout === "table";
  return (
    <ul
      class={cx("ap-keys", layout === "column" && "ap-keys--column", table && "ap-keys--table")}
      aria-label={ariaLabel}
    >
      {items.map((item) => {
        const caps = <KeyCaps keys={item.keys} or={table && item.chord !== true && or !== "" ? or : undefined} />;
        return (
          <li key={`${item.keys.join("+")}:${item.text}`} class="ap-keys__item">
            {table ? <span class="ap-keys__text">{item.text}</span> : caps}
            {table ? caps : <span>{item.text}</span>}
          </li>
        );
      })}
    </ul>
  );
}
