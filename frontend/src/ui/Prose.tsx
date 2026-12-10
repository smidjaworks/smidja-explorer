import type { ComponentChildren, JSX } from "preact";
import { cx } from "./cx";

export interface ProseProps {
  /** Paragraphs and lists, drawn as elements. */
  children: ComponentChildren;
  /** body (13/20) by default; reading (15/24) for a long text in its own tab. */
  variant?: "body" | "reading";
  /** In mute, for a note under something else. */
  muted?: boolean;
  /** p for one plain paragraph, div for parsed paragraphs and lists. */
  as?: "p" | "div";
}

/** Running text written by someone else: paragraphs, lists, bold, italic, code and links. */
export function Prose({ children, variant = "body", muted = false, as = "div" }: ProseProps): JSX.Element {
  const cls = cx("ap-prose", variant === "reading" && "ap-prose--reading", muted && "ap-prose--muted");
  return as === "p" ? <p class={cls}>{children}</p> : <div class={cls}>{children}</div>;
}
