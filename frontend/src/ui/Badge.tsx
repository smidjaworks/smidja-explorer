import type { ComponentChildren } from "preact";

export interface BadgeProps {
  /** Plain count, a count needing attention, or a key hint. Default count. */
  variant?: "count" | "alert" | "key";
  /** The number or key name. */
  children?: ComponentChildren;
}

export function Badge({ variant = "count", children }: BadgeProps) {
  return <span class={`ap-badge ap-badge--${variant}`}>{children}</span>;
}
