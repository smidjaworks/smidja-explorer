import type { CSSProperties, JSX } from "preact";
import { cx, has } from "./cx";

/**
 * Who a face is: `yours`, the owner said so (a full line and the name); `suggested`, a model's guess (a dashed line,
 * the name and its score); `none`, no one named (a thin line, no words); `unread`, too small or unclear to be read
 * (thin and dotted, never pressed).
 */
export type FaceLook = "yours" | "suggested" | "none" | "unread";

/** What makes a box one the owner places (board 231): its place in words, and what the pointer, the wheel and the keys do to it. */
export interface FaceBoxMove {
  /** How far along the picture it is, 0 to 100, for a screen reader's value. */
  value: number;
  /** Where it is and how large, in words: said again as it moves. */
  valueText: string;
  /** The id of the line that says how to move it. */
  describedBy?: string;
  onPointerDown: (event: PointerEvent) => void;
  onPointerMove: (event: PointerEvent) => void;
  onPointerUp: (event: PointerEvent) => void;
  onWheel: (event: WheelEvent) => void;
  onKeyDown: (event: KeyboardEvent) => void;
}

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
  /** Makes it a box the owner drags and sizes, a slider to a screen reader. In place of onClick; give it an aria-label. */
  move?: FaceBoxMove;
  /** Names it. Default the label. */
  "aria-label"?: string;
}

/** A fraction of the picture as a percentage of its box. */
const part = (fraction: number): string => `${+(fraction * 100).toFixed(4)}%`;

/** The box as something placed: focused, dragged, sized, its place read out as a slider's value. */
function movable(move: FaceBoxMove, classes: string, style: CSSProperties, name: string | undefined): JSX.Element {
  const { value, valueText, describedBy, ...handlers } = move;
  return (
    <div
      role="slider"
      tabIndex={0}
      class={classes}
      style={style}
      aria-label={name}
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={value}
      aria-valuetext={valueText}
      aria-describedby={describedBy}
      {...handlers}
      onPointerCancel={move.onPointerUp}
    />
  );
}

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
  move,
  "aria-label": ariaLabel,
}: FaceBoxProps): JSX.Element {
  const named = (look === "yours" || look === "suggested") && has(label);
  const plate = named ? <span class="ap-facebox__label">{label}</span> : null;
  const classes = cx("ap-facebox", `ap-facebox--${look}`, active && "is-active");
  const style = { left: part(x), top: part(y), width: part(width), height: part(height) };
  const name = has(ariaLabel) ? ariaLabel : named ? label : undefined;
  if (move) return movable(move, cx(classes, "ap-facebox--move"), style, name);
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
