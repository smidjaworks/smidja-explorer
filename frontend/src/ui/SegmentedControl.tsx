import type { JSX } from "preact";
import { cx } from "./cx";
import { useState } from "preact/hooks";

export interface SegmentOption<V extends string> {
  value: V;
  label: string;
}

export interface SegmentedControlProps<V extends string> {
  /** Two to four choices. A plain string is both value and label. */
  options: readonly (V | SegmentOption<V>)[];
  /** Chosen value. Leave out to let it keep its own state. */
  value?: V;
  /** First option if left out. */
  defaultValue?: V;
  /** Called on every click, also on the segment that is already chosen. */
  onChange?: (value: V) => void;
  /** Stretch to the width of the container, segments equal. */
  fill?: boolean;
  /** What is being chosen. */
  "aria-label"?: string;
}

const asOption = <V extends string>(o: V | SegmentOption<V>): SegmentOption<V> =>
  typeof o === "string" ? { value: o, label: o } : o;

/** A choice between two to four values. */
export function SegmentedControl<V extends string>({
  options,
  value,
  defaultValue,
  onChange,
  fill = false,
  "aria-label": ariaLabel,
}: SegmentedControlProps<V>): JSX.Element {
  const segments = options.map(asOption);
  const [own, setOwn] = useState<V | undefined>(defaultValue);
  const chosen = value ?? own ?? segments[0]?.value;
  const choose = (asked: V): void => {
    if (value === undefined) setOwn(asked);
    onChange?.(asked);
  };
  return (
    <div class={cx("ap-seg", fill && "ap-seg--fill")} role="group" aria-label={ariaLabel}>
      {segments.map((o) => (
        <button key={o.value} type="button" aria-pressed={o.value === chosen} onClick={() => choose(o.value)}>
          {o.label}
        </button>
      ))}
    </div>
  );
}
