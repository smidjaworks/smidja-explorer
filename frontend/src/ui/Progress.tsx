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

export function Progress(p: ProgressProps) {
  const max = p.max !== undefined && p.max > 0 ? p.max : 100;
  const value = Math.max(0, Math.min(max, p.value));
  return (
    <div class={cx("ap-progress", p.tone === "warn" && "ap-progress--warn")}>
      <div
        class="ap-progress__track"
        role="progressbar"
        aria-valuenow={value}
        aria-valuemin={0}
        aria-valuemax={max}
        aria-label={p["aria-label"] ?? p.label}
      >
        <i style={{ width: `${(value / max) * 100}%` }} />
      </div>
      {p.label ? <span class="ap-progress__label">{p.label}</span> : null}
    </div>
  );
}
