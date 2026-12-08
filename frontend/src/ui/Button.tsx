import type { ComponentChildren, JSX } from "preact";
import { useId } from "preact/hooks";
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
  /** Why a disabled button cannot act, in words. With disabled: the button stays in the tab order (aria-disabled), a press does nothing, and the reason is its description and its tooltip. */
  reason?: string;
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

/** What a disabled button with a reason says: aria-disabled, the reason as its description and tooltip, no press. */
interface Disabling {
  disabled: boolean | undefined;
  "aria-disabled": true | undefined;
  "aria-describedby": string | undefined;
  why: string | null;
}

/** How a button is disabled: natively, or with a reason kept in the tab order. */
function disabling(disabled: boolean | undefined, reason: string | undefined, whyId: string): Disabling {
  const why = disabled === true && reason !== undefined && reason !== "" ? reason : null;
  if (why === null) return { disabled, "aria-disabled": undefined, "aria-describedby": undefined, why };
  return { disabled: undefined, "aria-disabled": true, "aria-describedby": whyId, why };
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
  reason,
  type = "button",
  "aria-label": ariaLabel,
  title,
  onClick,
  children,
}: ButtonProps): JSX.Element {
  const whyId = `${useId()}why`;
  const { why, ...off } = disabling(disabled, reason, whyId);
  return (
    <button
      type={type}
      class={buttonClass({ variant, size, ...(shape ? { shape } : {}), iconOnly, muted })}
      {...off}
      aria-label={ariaLabel}
      aria-pressed={pressed}
      aria-expanded={expanded}
      title={why ?? title}
      onClick={why === null ? onClick : undefined}
    >
      {icon ? <Icon name={icon} /> : null}
      {iconOnly ? null : children}
      {why === null ? null : (
        <span id={whyId} class="ap-btn__why" aria-hidden="true">
          {why}
        </span>
      )}
    </button>
  );
}
