import { type ReadonlySignal, signal } from "@preact/signals";
import type { ComponentChildren, JSX, RefObject } from "preact";
import { useLayoutEffect, useRef } from "preact/hooks";
import { Button } from "./Button";
import { cx, has } from "./cx";

export interface DialogProps {
  /** The question. */
  title: string;
  /** One line on what is kept or lost. */
  children?: ComponentChildren;
  /** Label of the primary button, named after what it does. */
  confirm?: string;
  /** Greys the primary button while what it does cannot be done yet, such as while a question waits for an answer. */
  confirmDisabled?: boolean;
  /** Label of the other button. Without one there is no such button. */
  cancel?: string;
  onConfirm?: () => void;
  /** The cancel button. */
  onCancel?: () => void;
  /** Called on Escape. The parent takes the dialog away. Default: onCancel. */
  onClose?: () => void;
  /** Width in px, for a dialog that holds a reference rather than a question, such as the keyboard help: it may pass 440px, never the window, and its body is in text. */
  width?: number;
}

const modals = signal(0);

/** How many modals are on the page now: the keys of the screens under them wait while one is. */
export const openModals: ReadonlySignal<number> = modals;

/** Opens the element as a modal while it is on the page, counted in `openModals`: the browser keeps focus inside and gives it back after. */
export function useModal(): RefObject<HTMLDialogElement | null> {
  const dialog = useRef<HTMLDialogElement>(null);
  useLayoutEffect(() => {
    const el = dialog.current;
    if (el && !el.open) el.showModal();
  });
  useLayoutEffect(() => {
    const el = dialog.current;
    modals.value += 1;
    return () => {
      modals.value -= 1;
      el?.close();
    };
  }, []);
  return dialog;
}

/** Shown for as long as it is rendered: the parent renders it to open it and stops to close it. */
export function Dialog({
  title,
  children,
  confirm,
  confirmDisabled = false,
  cancel,
  onConfirm,
  onCancel,
  onClose = onCancel,
  width,
}: DialogProps): JSX.Element {
  const dialog = useModal();
  // The browser's cancel event is Escape. It must not close the dialog by itself.
  const escape = (event: Event): void => {
    event.preventDefault();
    onClose?.();
  };
  const wide = has(width);
  return (
    <dialog
      ref={dialog}
      class={cx("ap-dialog", wide && "ap-dialog--wide")}
      style={wide ? { width: `${width}px` } : undefined}
      aria-label={title}
      onCancel={escape}
    >
      <span class="ap-dialog__title">{title}</span>
      {children ? <div class="ap-dialog__body">{children}</div> : null}
      <div class="ap-dialog__actions">
        {cancel ? <Button onClick={() => onCancel?.()}>{cancel}</Button> : null}
        {confirm ? (
          <Button variant="primary" disabled={confirmDisabled} onClick={() => onConfirm?.()}>
            {confirm}
          </Button>
        ) : null}
      </div>
    </dialog>
  );
}
