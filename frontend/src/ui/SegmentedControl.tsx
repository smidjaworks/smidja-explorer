import type { JSX } from "preact";
import { useControlled } from "./controlled";
import { cx } from "./cx";

export interface SegmentOption<V extends string> {
  value: V;
  label: string;
  /** A choice that cannot be made now: greyed, not pressed. */
  disabled?: boolean;
  /** The choice's tooltip: its key where it has one (View: Grid (Ctrl 1), board 157), or why a disabled choice cannot be made. */
  title?: string;
}

export interface SegmentedControlProps<V extends string> {
  /** Two to four choices, each with its words. */
  options: readonly SegmentOption<V>[];
  /** Chosen value. Leave out to let it keep its own state, from the first option. */
  value?: V;
  /** Called on every click, also on the segment that is already chosen. */
  onChange?: (value: V) => void;
  /** Stretch to the width of the container, segments equal. */
  fill?: boolean;
  /** What is being chosen. */
  "aria-label"?: string;
}

/** A choice between two to four values. */
export function SegmentedControl<V extends string>({
  options,
  value,
  onChange,
  fill = false,
  "aria-label": ariaLabel,
}: SegmentedControlProps<V>): JSX.Element {
  const [own, choose] = useControlled<V | undefined>(value, undefined);
  const chosen = own ?? options[0]?.value;
  const press = (asked: V): void => {
    choose(asked);
    onChange?.(asked);
  };
  return (
    <div class={cx("ap-seg", fill && "ap-seg--fill")} role="group" aria-label={ariaLabel}>
      {options.map((o) => (
        <button
          key={o.value}
          type="button"
          aria-pressed={o.value === chosen}
          disabled={o.disabled}
          title={o.title}
          onClick={() => press(o.value)}
        >
          {o.label}
        </button>
      ))}
    </div>
  );
}
