import type { ComponentChildren, JSX } from "preact";

export type Tone = "ok" | "warn" | "danger" | "idle";

export interface StatusProps {
  /** Colour of the dot. Default idle. */
  tone?: Tone;
  /** The word. Required: colour never stands alone. */
  children: ComponentChildren;
}

/** A coloured dot and a word. */
export function Status({ tone = "idle", children }: StatusProps): JSX.Element {
  return (
    <span class={`ap-status ap-status--${tone}`}>
      <i aria-hidden />
      {children}
    </span>
  );
}
