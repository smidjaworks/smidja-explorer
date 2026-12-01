import type { ComponentChildren, JSX } from "preact";
import { cx, has } from "./cx";

/** Confirmed by a person (filled) or only suggested by a model (dashed). */
export type MediumState = "confirmed" | "suggested";

export interface MediumBadgeProps {
  /** The medium's group in a word: Photo, Art, AI-generated, Screenshot. */
  children: ComponentChildren;
  /** Default confirmed. */
  state?: MediumState;
  /** 0 to 100, already formatted; shown on a suggested one. */
  confidence?: string;
  /** The state in words, for the tooltip: confirmed, suggested. */
  stateLabel?: string;
  /** Tooltip; default the medium and the state. */
  title?: string;
}

/** The default tooltip: the medium and its state, when both are words. */
function tooltipOf(children: ComponentChildren, stateLabel: string | undefined): string | undefined {
  if (!has(stateLabel) || (typeof children !== "string" && typeof children !== "number")) return undefined;
  return `${children}, ${stateLabel}`;
}

/** What a file is, in one word, on its tile or in its panel: filled when confirmed, dashed when suggested. */
export function MediumBadge({
  children,
  state = "confirmed",
  confidence,
  stateLabel,
  title,
}: MediumBadgeProps): JSX.Element {
  const suggested = state === "suggested";
  return (
    <span class={cx("ap-medium", suggested && "ap-medium--suggested")} title={title ?? tooltipOf(children, stateLabel)}>
      {children}
      {suggested && has(confidence) ? <span class="ap-medium__conf">{confidence}</span> : null}
    </span>
  );
}
