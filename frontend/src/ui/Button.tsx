import type { ComponentChildren } from "preact";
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

function classes(p: ButtonProps): string {
  return cx(
    "ap-btn",
    `ap-btn--${p.variant ?? "quiet"}`,
    p.size === "sm" && "ap-btn--sm",
    p.size === "xs" && "ap-btn--xs",
    p.iconOnly && "ap-btn--icon",
    p.shape === "round" && "ap-btn--round",
    p.muted && "is-muted",
  );
}

export function Button(p: ButtonProps) {
  return (
    <button
      type={p.type ?? "button"}
      class={classes(p)}
      disabled={p.disabled}
      aria-label={p["aria-label"]}
      title={p.title}
      onClick={p.onClick}
    >
      {p.icon ? <Icon name={p.icon} /> : null}
      {p.iconOnly ? null : p.children}
    </button>
  );
}
