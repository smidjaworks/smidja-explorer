import type { ComponentChildren } from "preact";

export interface SelectionBarProps {
  /** How many items are selected. */
  summary: string;
  /** Their total size, in mono type. */
  detail?: string;
  /** Names the toolbar. */
  "aria-label"?: string;
  /** Buttons for what can be done with the selection. */
  children?: ComponentChildren;
}

export function SelectionBar(p: SelectionBarProps) {
  return (
    <div class="ap-selbar" role="toolbar" aria-label={p["aria-label"]}>
      <span class="ap-selbar__summary">{p.summary}</span>
      {p.detail ? <span class="ap-mono">{p.detail}</span> : null}
      <span class="ap-selbar__actions">{p.children}</span>
    </div>
  );
}
