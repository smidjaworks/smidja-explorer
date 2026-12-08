import type { ComponentChildren, JSX } from "preact";
import { useEffect, useState } from "preact/hooks";
import { useLatest } from "./latest";
import type { UiAction } from "./action";
import { cx } from "./cx";
import { Icon } from "./Icon";

export interface ToastProps {
  /** What just happened, in one line. */
  children?: ComponentChildren;
  /** At most two, the first two kept: Undo where the app can undo it, and one more such as Show the result. Drawn alike: neither variant nor icon is read; an action's keys follow its label, and its title is its tooltip. */
  actions?: readonly UiAction[];
  /** Something failed: a danger bar at the left, read out at once. The words say what failed. */
  tone?: "danger";
  /** Adds the close button, named by closeLabel. */
  onClose?: () => void;
  /** Called when it leaves by itself: after TOAST_MS, or TOAST_ACTION_MS with an action, counted again after the pointer leaves it. Never for a danger toast, which stays until closed. */
  onTimeout?: () => void;
  /** Names the close button; it is drawn only with this and onClose. */
  closeLabel?: string;
  /** Stays TOAST_LONG_MS: the undo of a step of many files, so it can be reached (board 172). */
  long?: boolean;
}

/** How long a toast stays without an action, and with one. */
export const TOAST_MS = 6000;
export const TOAST_ACTION_MS = 10000;
/** How long a toast with long stays. */
export const TOAST_LONG_MS = 30000;

/** The most actions a toast draws. */
const MOST_ACTIONS = 2;

/** Calls leave after ms unless held; a hold starts the count again. A new `leave` on a draw does not. */
function useLeave(leave: (() => void) | undefined, ms: number | undefined, held: boolean): void {
  const latest = useLatest(leave);
  const leaves = leave !== undefined;
  useEffect(() => {
    if (!leaves || ms === undefined || held) return undefined;
    const timer = setTimeout(() => latest.current?.(), ms);
    return () => clearTimeout(timer);
  }, [leaves, ms, held]);
}

/** What a toast hears to know it is held. */
interface HoldHandlers {
  onMouseEnter: () => void;
  onMouseLeave: () => void;
  onFocusIn: () => void;
  onFocusOut: (e: FocusEvent) => void;
}

/** A toast is held while the pointer is over it or the focus is in it, so an action is never taken away from under either. */
function useHeld(): [boolean, HoldHandlers] {
  const [pointer, setPointer] = useState<boolean>(false);
  const [focus, setFocus] = useState<boolean>(false);
  return [
    pointer || focus,
    {
      onMouseEnter: () => setPointer(true),
      onMouseLeave: () => setPointer(false),
      onFocusIn: () => setFocus(true),
      onFocusOut: (e: FocusEvent) => {
        if (!(
          e.relatedTarget instanceof Node &&
          e.currentTarget instanceof Node &&
          e.currentTarget.contains(e.relatedTarget)
        ))
          setFocus(false);
      },
    },
  ];
}

/** How long a toast stays: long, with an action, or without. */
function lastsFor(long: boolean, acts: boolean): number {
  if (long) return TOAST_LONG_MS;
  return acts ? TOAST_ACTION_MS : TOAST_MS;
}

/** What just happened, in one line, with at most two actions and a close button. */
export function Toast({
  children,
  actions = [],
  tone,
  onClose,
  onTimeout,
  closeLabel,
  long = false,
}: ToastProps): JSX.Element {
  const [held, holds] = useHeld();
  const buttons = actions.slice(0, MOST_ACTIONS);
  const lasts = tone === "danger" ? undefined : lastsFor(long, buttons.length > 0);
  useLeave(onTimeout, lasts, held);
  return (
    <div
      class={cx("ap-toast", tone === "danger" && "ap-toast--danger")}
      role={tone === "danger" ? "alert" : "status"}
      // The host is the live region that says it; a status of its own would say it twice.
      aria-live={tone === "danger" ? undefined : "off"}
      {...holds}
    >
      <span class="ap-toast__text">{children}</span>
      {buttons.map((a) => (
        <button key={a.label} type="button" class="ap-toast__action" title={a.title} onClick={a.onClick}>
          {a.label}
          {(a.keys ?? []).map((key) => (
            // The title says the keys; the faces keep the button's name its label.
            <span key={key} class="ap-toast__key" aria-hidden="true">
              {key}
            </span>
          ))}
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
