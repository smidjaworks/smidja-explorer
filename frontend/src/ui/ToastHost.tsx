import { toChildArray, type ComponentChildren, type JSX } from "preact";

/** How many toasts the host shows at once. */
export const TOASTS_SHOWN = 3;

export interface ToastHostProps {
  /** The Toasts, oldest first; the last three are shown. */
  children?: ComponentChildren;
}

/** The one place toasts appear: bottom centre of the window, newest at the bottom, at most three; a polite live region. */
export function ToastHost({ children }: ToastHostProps): JSX.Element {
  return (
    <div class="ap-toasts" aria-live="polite">
      {toChildArray(children).slice(-TOASTS_SHOWN)}
    </div>
  );
}
