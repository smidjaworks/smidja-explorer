import type { ComponentChildren, JSX } from "preact";
import { cx } from "./cx";
import { Icon } from "./Icon";

export interface CheckboxProps {
  /** Whether it is ticked; "mixed" when it stands for several items and only some are ticked. The parent keeps the state. */
  checked: boolean | "mixed";
  /** Sits to the right; part of the click target. */
  label?: string;
  /** In place of a label, such as an icon and a name; part of the click target too. */
  children?: ComponentChildren;
  /** Names the box when it has no label. */
  "aria-label"?: string;
  disabled?: boolean;
  /** The box sits on a picture (Review's tick on a tile): an unticked box gets the panel fill, so it shows on any picture. */
  onPicture?: boolean;
  /** Called with the state the click asks for: a mixed box asks for true. */
  onChange?: (checked: boolean) => void;
}

export interface BoxMarkProps {
  checked: boolean | "mixed";
}

/** The mark inside the box: a dash when mixed, a tick when checked, nothing when not. */
function BoxMark({ checked }: BoxMarkProps): JSX.Element | null {
  if (checked === "mixed") return <span class="ap-check__dash" />;
  return checked ? <Icon name="check" size={12} /> : null;
}

/** A native checkbox under the design system's box; the rules that join the two are in extra.css. */
export function Checkbox({
  checked,
  label,
  children,
  "aria-label": ariaLabel,
  disabled,
  onPicture = false,
  onChange,
}: CheckboxProps): JSX.Element {
  const mixed = checked === "mixed";
  // The input goes back to the prop at once, so it shows the new state only when the parent sets it.
  const change = (input: HTMLInputElement): void => {
    const asked = input.checked;
    input.checked = checked === true;
    input.indeterminate = mixed;
    onChange?.(asked);
  };
  return (
    <label class={cx("ap-check", onPicture && "ap-check--picture")}>
      <input
        type="checkbox"
        checked={checked === true}
        indeterminate={mixed}
        disabled={disabled}
        aria-label={ariaLabel}
        aria-checked={mixed ? "mixed" : undefined}
        onChange={(e) => change(e.currentTarget)}
      />
      <span class="ap-check__box" aria-hidden="true">
        <BoxMark checked={checked} />
      </span>
      {label || children ? <span>{label || children}</span> : null}
    </label>
  );
}
