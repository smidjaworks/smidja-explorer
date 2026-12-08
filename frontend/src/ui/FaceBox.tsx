import type { JSX } from "preact";
import { cx, has } from "./cx";

/**
 * Who a face is: `yours`, the owner said so (a full line and the name); `suggested`, a model's guess (a dashed line,
 * the name and its score); `none`, no one named (a thin line, no words); `unread`, too small or unclear to be read
 * (thin and dotted, never pressed).
 */
export type FaceLook = "yours" | "suggested" | "none" | "unread";

export interface FaceBoxProps {
  /** The box's left edge as a fraction of the picture's width, 0 to 1. */
  x: number;
  /** Its top edge as a fraction of the picture's height, 0 to 1. */
  y: number;
  /** Its width as a fraction of the picture's width. */
  width: number;
  /** Its height as a fraction of the picture's height. */
  height: number;
  /** Default `none`. */
  look?: FaceLook;
  /** The name, for a suggestion with its score, on a plate under the lower left corner. For `yours` and `suggested` only. */
  label?: string;
  /** The strong state: the face whose row is under the pointer or has the focus. */
  active?: boolean;
  /** Makes it a button: opens the face's menu. Not for `unread`. */
  onClick?: () => void;
  /** Names it. Default the label. */
  "aria-label"?: string;
}

/** A fraction of the picture as a percentage of its box. */
const part = (fraction: number): string => `${+(fraction * 100).toFixed(4)}%`;

/** A mark on a picture: a box round a face, placed by fractions of the picture, with the person's name when there is one. */
export function FaceBox({
  x,
  y,
  width,
  height,
  look = "none",
  label,
  active = false,
  onClick,
  "aria-label": ariaLabel,
}: FaceBoxProps): JSX.Element {
  const named = (look === "yours" || look === "suggested") && has(label);
  const plate = named ? <span class="ap-facebox__label">{label}</span> : null;
  const classes = cx("ap-facebox", `ap-facebox--${look}`, active && "is-active");
  const style = { left: part(x), top: part(y), width: part(width), height: part(height) };
  const name = has(ariaLabel) ? ariaLabel : named ? label : undefined;
  if (onClick && look !== "unread") {
    return (
      <button type="button" class={classes} style={style} aria-label={name} onClick={onClick}>
        {plate}
      </button>
    );
  }
  return (
    <div
      role={has(name) ? "img" : undefined}
      class={classes}
      style={style}
      aria-label={name}
      aria-hidden={has(name) ? undefined : true}
    >
      {plate}
    </div>
  );
}
