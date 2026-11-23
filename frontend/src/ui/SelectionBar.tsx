import type { ComponentChildren, JSX } from "preact";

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

/** The bar shown while items are selected; its buttons are children. */
export function SelectionBar({ summary, detail, "aria-label": ariaLabel, children }: SelectionBarProps): JSX.Element {
  return (
    <div class="ap-selbar" role="toolbar" aria-label={ariaLabel}>
      <span class="ap-selbar__summary">{summary}</span>
      {detail ? <span class="ap-mono">{detail}</span> : null}
      <span class="ap-selbar__actions">{children}</span>
    </div>
  );
}
