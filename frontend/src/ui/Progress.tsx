import type { JSX } from "preact";
import { cx } from "./cx";

export interface ProgressProps {
  /** How far, from 0 to max. */
  value: number;
  /** Default 100. */
  max?: number;
  /** warn for a paused job. */
  tone?: "accent" | "warn";
  /** What is being done, and how many of how many. Shown under the bar. */
  label?: string;
  /** Names the bar when it has no label. */
  "aria-label"?: string;
}

const FULL = 100;

/** How far a job is. */
export function Progress({
  value,
  max = FULL,
  tone = "accent",
  label,
  "aria-label": ariaLabel = label,
}: ProgressProps): JSX.Element {
  // A max of zero or less is not a scale: the default stands in for it.
  const top = max > 0 ? max : FULL;
  const done = Math.max(0, Math.min(top, value));
  return (
    <div class={cx("ap-progress", tone === "warn" && "ap-progress--warn")}>
      <div
        class="ap-progress__track"
        role="progressbar"
        aria-valuenow={done}
        aria-valuemin={0}
        aria-valuemax={top}
        aria-label={ariaLabel}
      >
        <i style={{ width: `${(done / top) * 100}%` }} />
      </div>
      {label ? <span class="ap-progress__label">{label}</span> : null}
    </div>
  );
}
