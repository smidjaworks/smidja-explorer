import type { JSX } from "preact";
import { cx, has } from "./cx";
import type { Point } from "./place";

export interface DragHintProps {
  /** What the drop there does, in a whole sentence with the count; over a place that will not take the drag, why. */
  what: string;
  /** A line under it in mute: the key that changes the drop, which are left out and why, or what to do. */
  how?: string;
  /** Where the pointer is, in the window's CSS pixels: the label follows it, 16px right of and below it. Leave out to draw it in place. */
  at?: Point;
}

/** How far right of and below the pointer the label sits, so the pointer never covers it. */
const OFFSET = 16;

/** The label by the pointer while something is dragged: what the drop there does, and the key that changes it or why some are left out. */
export function DragHint({ what, how, at }: DragHintProps): JSX.Element {
  const style = at ? { left: `${at.x + OFFSET}px`, top: `${at.y + OFFSET}px` } : undefined;
  return (
    <div class={cx("ap-draghint", at && "ap-draghint--at")} role="status" style={style}>
      <span class="ap-draghint__what">{what}</span>
      {has(how) ? <span class="ap-draghint__how">{how}</span> : null}
    </div>
  );
}
