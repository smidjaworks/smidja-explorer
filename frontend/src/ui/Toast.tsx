import type { ComponentChildren, JSX } from "preact";

export interface ToastProps {
  /** Label of the one button, such as the word for undo where the app can undo it. */
  action?: string;
  onAction?: () => void;
  /** What just happened, in one line. */
  children?: ComponentChildren;
}

/** What just happened, in one line, with at most one button. */
export function Toast({ action, onAction, children }: ToastProps): JSX.Element {
  return (
    <div class="ap-toast" role="status">
      <span>{children}</span>
      {action ? (
        <button type="button" class="ap-toast__action" onClick={onAction}>
          {action}
        </button>
      ) : null}
    </div>
  );
}
