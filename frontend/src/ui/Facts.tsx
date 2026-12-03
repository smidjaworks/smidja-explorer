import type { ComponentChildren, JSX } from "preact";
import { cx, has } from "./cx";

/** One fact: a label over its value, a note under it. */
export interface FactItem {
  readonly label: string;
  readonly value: ComponentChildren;
  /** A line under the value, in mute. */
  readonly note?: string;
  /** The value is a number, in count type. */
  readonly mono?: boolean;
  /** For a value that is a result in words. */
  readonly tone?: "ok" | "warn" | "danger";
}

export interface FactsProps {
  items: readonly FactItem[];
  /**
   * At most this many columns, such as the Queue's four: as many when they fit, fewer when a column would be
   * narrower than column-xs (160px). Default: as many as fit at column-xs each.
   */
  columns?: number;
}

/** The grid's tracks for at most `columns` columns, none narrower than column-xs. */
export const factTracks = (columns: number): string =>
  `repeat(auto-fit, minmax(max(var(--column-xs), calc((100% - ${columns - 1} * var(--space-2)) / ${columns})), 1fr))`;

/** Facts side by side, each in a raised box: a label over its value, a note under it. */
export function Facts({ items, columns }: FactsProps): JSX.Element {
  const style = columns ? { gridTemplateColumns: factTracks(columns) } : undefined;
  return (
    <dl class="ap-facts" style={style}>
      {items.map((item) => (
        <div key={item.label} class="ap-fact">
          <dt>{item.label}</dt>
          <dd class={cx(item.mono && "ap-mono", item.tone && `ap-fact__value--${item.tone}`) || undefined}>
            {item.value}
          </dd>
          {has(item.note) ? <dd class="ap-fact__note">{item.note}</dd> : null}
        </div>
      ))}
    </dl>
  );
}
