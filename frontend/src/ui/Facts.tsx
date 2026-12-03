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
  /** A fixed number of columns, such as the Queue's four. Default: as many as fit at column-xs (160px) each. */
  columns?: number;
}

/** Facts side by side, each in a raised box: a label over its value, a note under it. */
export function Facts({ items, columns }: FactsProps): JSX.Element {
  const style = columns ? { gridTemplateColumns: `repeat(${columns}, minmax(0, 1fr))` } : undefined;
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
