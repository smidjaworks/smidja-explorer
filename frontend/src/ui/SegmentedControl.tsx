import type { JSX } from "preact";
import { useRef } from "preact/hooks";
import { useControlled } from "./controlled";
import { cx } from "./cx";
import { takeFocus } from "./focus";

export interface SegmentOption<V extends string> {
  value: V;
  label: string;
  /** A choice that cannot be made now: greyed, not chosen. */
  disabled?: boolean;
  /** The choice's tooltip: its key where it has one (View: Grid (Ctrl 1), board 157), or why a disabled choice cannot be made. */
  title?: string;
}

export interface SegmentedControlProps<V extends string> {
  /** Two to four choices, each with its words. */
  options: readonly SegmentOption<V>[];
  /** Chosen value. Leave out to let it keep its own state, from the first option. */
  value?: V;
  /** Called on every click, also on the segment that is already chosen, and on every move by the arrows. */
  onChange?: (value: V) => void;
  /** Stretch to the width of the container, segments equal. */
  fill?: boolean;
  /** What is being chosen. */
  "aria-label"?: string;
}

const STEPS: Readonly<Record<string, number>> = { ArrowLeft: -1, ArrowUp: -1, ArrowRight: 1, ArrowDown: 1 };

/** The index the arrows, Home or End lead to from `at`, past disabled choices; -1 for another key. */
export function segmentStep(key: string, at: number, enabled: readonly boolean[]): number {
  const n = enabled.length;
  if (key === "Home") return enabled.indexOf(true);
  if (key === "End") return enabled.lastIndexOf(true);
  const step = STEPS[key];
  if (step === undefined) return -1;
  for (let i = 1; i <= n; i++) {
    const next = (((at + step * i) % n) + n) % n;
    if (enabled[next] === true) return next;
  }
  return -1;
}

/** A choice between two to four values: a radio group, one Tab stop, the arrows move and choose. */
export function SegmentedControl<V extends string>({
  options,
  value,
  onChange,
  fill = false,
  "aria-label": ariaLabel,
}: SegmentedControlProps<V>): JSX.Element {
  const [own, choose] = useControlled<V | undefined>(value, undefined);
  const group = useRef<HTMLDivElement>(null);
  const chosen = own ?? options[0]?.value;
  const press = (asked: V): void => {
    choose(asked);
    onChange?.(asked);
  };
  const stop = options.some((o) => o.value === chosen && o.disabled !== true)
    ? chosen
    : options.find((o) => o.disabled !== true)?.value;
  const onKeyDown = (event: KeyboardEvent): void => {
    const at = options.findIndex((o) => o.value === stop);
    const next = segmentStep(
      event.key,
      at,
      options.map((o) => o.disabled !== true),
    );
    const option = options[next];
    if (next < 0 || option === undefined) return;
    event.preventDefault();
    press(option.value);
    takeFocus(group.current?.querySelectorAll<HTMLButtonElement>("button")[next]);
  };
  return (
    <div
      ref={group}
      class={cx("ap-seg", fill && "ap-seg--fill")}
      role="radiogroup"
      aria-label={ariaLabel}
      onKeyDown={onKeyDown}
    >
      {options.map((o) => (
        <button
          key={o.value}
          type="button"
          role="radio"
          aria-checked={o.value === chosen}
          tabIndex={o.value === stop ? 0 : -1}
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
