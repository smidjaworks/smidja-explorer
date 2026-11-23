import type { ComponentChildren, JSX } from "preact";

export interface BadgeProps {
  /** Plain count, a count needing attention, or a key hint. Default count. */
  variant?: "count" | "alert" | "key";
  /** The number or key name. */
  children?: ComponentChildren;
}

/** A count, a count needing attention, or a key hint. */
export function Badge({ variant = "count", children }: BadgeProps): JSX.Element {
  return <span class={`ap-badge ap-badge--${variant}`}>{children}</span>;
}
