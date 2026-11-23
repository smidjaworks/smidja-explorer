import type { ComponentChildren } from "preact";

export type Tone = "ok" | "warn" | "danger" | "idle";

export interface StatusProps {
  /** Colour of the dot. Default idle. */
  tone?: Tone;
  /** The word. Required: colour never stands alone. */
  children: ComponentChildren;
}

export function Status({ tone = "idle", children }: StatusProps) {
  return (
    <span class={`ap-status ap-status--${tone}`}>
      <i aria-hidden />
      {children}
    </span>
  );
}
