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
  /** The menu with the choices is open. */
  expanded?: boolean;
  /** Opens the menu with the choices. */
  onClick?: () => void;
}

/** A field that opens a list of choices. */
export function Picker({
  value,
  label,
  fill = false,
  size = "md",
  mono = false,
  expanded = false,
  onClick,
}: PickerProps): JSX.Element {
  const classes = cx("ap-picker", fill && "ap-picker--fill", size === "lg" && "ap-picker--lg");
  return (
    <button type="button" class={classes} aria-haspopup="menu" aria-expanded={expanded} onClick={onClick}>
      {label ? <span class="ap-picker__label">{label}</span> : null}
      <span class={cx("ap-picker__value", mono && "ap-mono")}>{value}</span>
      <Icon name="chevron-down" size={12} />
    </button>
  );
}
