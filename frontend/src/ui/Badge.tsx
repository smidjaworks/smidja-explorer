import type { ComponentChildren, JSX } from "preact";
import { cx } from "./cx";

export interface BadgeProps {
  /** Plain count, a count needing attention, or a key hint. Default count. */
  variant?: "count" | "alert" | "key";
  /** The number or key name. */
  children?: ComponentChildren;
  /** A key a search found (the guide's search, board 141): a ring around the key, where a mark's fill would not read. */
  marked?: boolean;
}

/** A count, a count needing attention, or a key hint. */
export function Badge({ variant = "count", children, marked = false }: BadgeProps): JSX.Element {
  return <span class={cx("ap-badge", `ap-badge--${variant}`, marked && "is-marked")}>{children}</span>;
}
