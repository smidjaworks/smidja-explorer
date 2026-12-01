import type { ComponentChildren, JSX } from "preact";
import { useEffect, useState } from "preact/hooks";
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
  /** One action, as before; actions wins. */
  action?: string;
  onAction?: () => void;
  /** Something failed: a danger bar at the left, read out at once. The words say what failed. */
  tone?: "danger";
  /** Adds the close button, named by closeLabel. */
  onClose?: () => void;
  /** Called when it leaves by itself: after TOAST_MS, or TOAST_ACTION_MS with an action, counted again after the pointer leaves it. Never for a danger toast, which stays until closed. */
  onTimeout?: () => void;
  /** Draws the close button without onClose, for a board. */
  closable?: boolean;
  /** Names the close button; it is drawn only with this, and onClose or closable. */
  closeLabel?: string;
}

/** How long a toast stays without an action, and with one. */
export const TOAST_MS = 6000;
export const TOAST_ACTION_MS = 10000;

/** Calls leave after ms unless held; a hold starts the count again. */
function useLeave(leave: (() => void) | undefined, ms: number | undefined, held: boolean): void {
  useEffect(() => {
    if (!leave || ms === undefined || held) return undefined;
    const timer = setTimeout(leave, ms);
    return () => clearTimeout(timer);
  }, [leave, ms, held]);
}

/** The buttons: actions, else the one action, at most two. */
function buttonsOf(
  actions: readonly ToastAction[] | undefined,
  action: string | undefined,
  onAction: (() => void) | undefined,
): readonly ToastAction[] {
  if (actions) return actions.slice(0, 2);
  return action ? [{ label: action, onClick: () => onAction?.() }] : [];
}

/** What just happened, in one line, with at most two actions and a close button. */
export function Toast({
  children,
  actions,
  action,
  onAction,
  tone,
  onClose,
  onTimeout,
  closable = false,
  closeLabel,
}: ToastProps): JSX.Element {
  const [held, setHeld] = useState<boolean>(false);
  const buttons = buttonsOf(actions, action, onAction);
  const lasts = tone === "danger" ? undefined : buttons.length > 0 ? TOAST_ACTION_MS : TOAST_MS;
  useLeave(onTimeout, lasts, held);
  return (
    <div
      class={cx("ap-toast", tone === "danger" && "ap-toast--danger")}
      role={tone === "danger" ? "alert" : "status"}
      onMouseEnter={() => setHeld(true)}
      onMouseLeave={() => setHeld(false)}
    >
      <span class="ap-toast__text">{children}</span>
      {buttons.map((a) => (
        <button key={a.label} type="button" class="ap-toast__action" onClick={a.onClick}>
          {a.label}
        </button>
      ))}
      {(onClose || closable) && closeLabel ? (
        <button type="button" class="ap-toast__close" aria-label={closeLabel} title={closeLabel} onClick={onClose}>
          <Icon name="close" size={12} />
        </button>
      ) : null}
    </div>
  );
}
