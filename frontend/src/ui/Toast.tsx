import type { ComponentChildren, JSX } from "preact";
import { cx } from "./cx";
import { Icon } from "./Icon";

/** One button of a toast: its words and what it does. */
export interface ToastAction {
  label: string;
  onClick: () => void;
}

export interface ToastProps {
  /** What just happened, in one line. */
  children?: ComponentChildren;
  /** At most two, the first two kept: Undo where the app can undo it, and one more such as Show the result. */
  actions?: readonly ToastAction[];
  /** Something failed: a danger bar at the left, read out at once. The words say what failed. */
  tone?: "danger";
  /** Adds the close button, named by closeLabel. */
  onClose?: () => void;
  /** Names the close button; it is drawn only with this and onClose. */
  closeLabel?: string;
}

/** What just happened, in one line, with at most two actions and a close button. */
export function Toast({ children, actions = [], tone, onClose, closeLabel }: ToastProps): JSX.Element {
  return (
    <div class={cx("ap-toast", tone === "danger" && "ap-toast--danger")} role={tone === "danger" ? "alert" : "status"}>
      <span class="ap-toast__text">{children}</span>
      {actions.slice(0, 2).map((a) => (
        <button key={a.label} type="button" class="ap-toast__action" onClick={a.onClick}>
          {a.label}
        </button>
      ))}
      {onClose && closeLabel ? (
        <button type="button" class="ap-toast__close" aria-label={closeLabel} title={closeLabel} onClick={onClose}>
          <Icon name="close" size={12} />
        </button>
      ) : null}
    </div>
  );
}
