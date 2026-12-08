import type { ComponentChildren, JSX } from "preact";
import { cx } from "./cx";
import { Icon, type IconName } from "./Icon";

export interface ButtonProps {
  /** Default quiet. One primary button per view at most. */
  variant?: "primary" | "quiet" | "plain" | "danger";
  /** 32, 28 or 24px tall. Default md. */
  size?: "md" | "sm" | "xs";
  /** 44px round button, for previous and next in the viewer. */
  shape?: "round";
  /** Icon before the label. */
  icon?: IconName;
  /** Square button; give it an aria-label. */
  iconOnly?: boolean;
  /** Mute text, for an action that leads nowhere now but is not disabled. */
  muted?: boolean;
  /** Makes it a toggle that says aria-pressed: the chip fill and 600 weight while true. Leave out for a plain button. */
  pressed?: boolean;
  /** Shows and hides something, such as a licence's text: says aria-expanded. Leave out for a plain button. */
  expanded?: boolean;
  disabled?: boolean;
  /** Default button; submit inside a form. */
  type?: "button" | "submit";
  "aria-label"?: string;
  /** Tooltip. */
  title?: string;
  onClick?: () => void;
  /** The label: say what happens. */
  children?: ComponentChildren;
}

/** What a button's look is made of: what `buttonClass` reads. */
export type ButtonLook = Pick<ButtonProps, "variant" | "size" | "shape" | "iconOnly" | "muted">;

/** The classes of a Button's look; MenuButton's button without a value takes the same. */
export function buttonClass({
  variant = "quiet",
  size = "md",
  shape,
  iconOnly = false,
  muted = false,
}: ButtonLook): string {
  return cx(
    "ap-btn",
    `ap-btn--${variant}`,
    size === "sm" && "ap-btn--sm",
    size === "xs" && "ap-btn--xs",
    iconOnly && "ap-btn--icon",
    shape === "round" && "ap-btn--round",
    muted && "is-muted",
  );
}

/** Starts an action. With icon and iconOnly it is the icon button. */
export function Button({
  variant = "quiet",
  size = "md",
  shape,
  icon,
  iconOnly = false,
  muted = false,
  pressed,
  expanded,
  disabled,
  type = "button",
  "aria-label": ariaLabel,
  title,
  onClick,
  children,
}: ButtonProps): JSX.Element {
  return (
    <button
      type={type}
      class={buttonClass({ variant, size, ...(shape ? { shape } : {}), iconOnly, muted })}
      disabled={disabled}
      aria-label={ariaLabel}
      aria-pressed={pressed}
      aria-expanded={expanded}
      title={title}
      onClick={onClick}
    >
      {icon ? <Icon name={icon} /> : null}
      {iconOnly ? null : children}
    </button>
  );
}
