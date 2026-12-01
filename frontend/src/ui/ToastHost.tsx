import { toChildArray, type ComponentChildren, type JSX } from "preact";
import { cx } from "./cx";

/** How many toasts the host shows at once. */
export const TOASTS_SHOWN = 3;

export interface ToastHostProps {
  /** The Toasts, oldest first; the last three are shown. */
  children?: ComponentChildren;
  /** Draw in place, for a board; in the app it sits at the bottom centre of the window. */
  inline?: boolean;
}

/** The one place toasts appear: bottom centre of the window, newest at the bottom, at most three; a polite live region. */
export function ToastHost({ children, inline = false }: ToastHostProps): JSX.Element {
  return (
    <div class={cx("ap-toasts", inline && "ap-toasts--inline")} aria-live="polite">
      {toChildArray(children).slice(-TOASTS_SHOWN)}
    </div>
  );
}
