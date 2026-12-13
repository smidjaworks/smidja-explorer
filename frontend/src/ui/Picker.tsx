import type { JSX } from "preact";
import { cx } from "./cx";
import { Icon } from "./Icon";

export interface PickerProps {
  /** The current choice. */
  value: string;
  /** Shown before the value in mute, such as Sort. */
  label?: string;
  /** Stretch to the width of the container. */
  fill?: boolean;
  /** 32 or 40px tall. */
  size?: "md" | "lg";
  /** Set the value in mono type, for paths. */
  mono?: boolean;
  /** It opens a menu, and whether that is open: aria-haspopup menu and aria-expanded. Leave out for a chooser that opens a dialog (the app's or the system's), which carries neither. */
  expanded?: boolean;
  /** Tooltip. Default the value, so a value cut with an ellipsis can be read whole. */
  title?: string;
  /** Nothing to open now, such as a form's field the extension turned off or a chooser the place lacks: natively disabled, its value in mute. */
  disabled?: boolean;
  /** Said in mute while there is no value, never in mono: Choose a folder, an extension's folder or file field not yet filled (board 205). */
  placeholder?: string;
  /** Opens what it opens. */
  onClick?: () => void;
}

/** What a picker's look is made of: what `pickerClass` reads. */
export type PickerLook = Pick<PickerProps, "fill" | "size">;

/** The classes of a Picker's look; MenuButton's button with a value takes the same. */
export function pickerClass({ fill = false, size = "md" }: PickerLook): string {
  return cx("ap-picker", fill && "ap-picker--fill", size === "lg" && "ap-picker--lg");
}

/**
 * The look of a button that shows the current choice, for one that opens
 * something else, such as a folder dialog. It never grows past its container:
 * a long value is cut with an ellipsis and the tooltip gives it whole.
 */
export function Picker({
  value,
  label,
  fill = false,
  size = "md",
  mono = false,
  expanded,
  title,
  disabled = false,
  placeholder,
  onClick,
}: PickerProps): JSX.Element {
  const empty = value === "";
  return (
    <button
      type="button"
      class={pickerClass({ fill, size })}
      title={title ?? (empty ? undefined : value)}
      aria-haspopup={expanded === undefined ? undefined : "menu"}
      aria-expanded={expanded}
      disabled={disabled || undefined}
      onClick={onClick}
    >
      {label ? <span class="ap-picker__label">{label}</span> : null}
      <span class={cx("ap-picker__value", mono && !empty && "ap-mono", empty && "is-empty")}>
        {empty ? placeholder : value}
      </span>
      <Icon name="chevron-down" size={12} />
    </button>
  );
}
