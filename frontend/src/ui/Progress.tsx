import type { JSX } from "preact";
import { cx } from "./cx";

export interface ProgressProps {
  /** How far, from 0 to max; left out when the length is not known, and the bar moves. */
  value?: number;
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

/** How far a job is; with no value, a job going on whose length is not known. */
export function Progress({
  value,
  max = FULL,
  tone = "accent",
  label,
  "aria-label": ariaLabel = label,
}: ProgressProps): JSX.Element {
  const going = value === undefined;
  // A max of zero or less is not a scale: the default stands in for it.
  const top = max > 0 ? max : FULL;
  const done = Math.max(0, Math.min(top, value ?? 0));
  return (
    <div class={cx("ap-progress", tone === "warn" && "ap-progress--warn", going && "ap-progress--going")}>
      <div
        class="ap-progress__track"
        role="progressbar"
        aria-valuenow={going ? undefined : done}
        aria-valuemin={0}
        aria-valuemax={going ? undefined : top}
        aria-busy={going ? true : undefined}
        aria-label={ariaLabel}
      >
        <i style={going ? undefined : { width: `${(done / top) * 100}%` }} />
      </div>
      {label ? <span class="ap-progress__label">{label}</span> : null}
    </div>
  );
}
