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

export function SegmentedControl<V extends string>(p: SegmentedControlProps<V>) {
  const options = p.options.map((o) => (typeof o === "string" ? { value: o, label: o } : o));
  const [own, setOwn] = useState<V | undefined>(p.defaultValue);
  const chosen = p.value ?? own ?? options[0]?.value;
  const choose = (value: V): void => {
    if (p.value === undefined) setOwn(value);
    p.onChange?.(value);
  };
  return (
    <div class={cx("ap-seg", p.fill && "ap-seg--fill")} role="group" aria-label={p["aria-label"]}>
      {options.map((o) => (
        <button key={o.value} type="button" aria-pressed={o.value === chosen} onClick={() => choose(o.value)}>
          {o.label}
        </button>
      ))}
    </div>
  );
}
