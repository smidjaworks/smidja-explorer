import type { ComponentChildren, RefObject } from "preact";
import { useLayoutEffect, useRef } from "preact/hooks";
import { Button } from "./Button";

export interface DialogProps {
  /** The question. */
  title: string;
  /** One line on what is kept or lost. */
  children?: ComponentChildren;
  /** Label of the primary button, named after what it does. */
  confirm?: string;
  /** Label of the other button. Without one there is no such button. */
  cancel?: string;
  onConfirm?: () => void;
  /** The cancel button. */
  onCancel?: () => void;
  /** Called on Escape. The parent takes the dialog away. */
  onClose?: () => void;
}

/** Opens the element as a modal while it is on the page: the browser keeps focus inside and gives it back after. */
function useModal(): RefObject<HTMLDialogElement | null> {
  const dialog = useRef<HTMLDialogElement>(null);
  useLayoutEffect(() => {
    const el = dialog.current;
    if (el && !el.open) el.showModal();
  });
  useLayoutEffect(() => {
    const el = dialog.current;
    return () => el?.close();
  }, []);
  return dialog;
}

/** Shown for as long as it is rendered: the parent renders it to open it and stops to close it. */
export function Dialog(p: DialogProps) {
  const dialog = useModal();
  // The browser's cancel event is Escape. It must not close the dialog by itself.
  const escape = (event: Event): void => {
    event.preventDefault();
    p.onClose?.();
  };
  return (
    <dialog ref={dialog} class="ap-dialog" aria-label={p.title} onCancel={escape}>
      <span class="ap-dialog__title">{p.title}</span>
      {p.children ? <div class="ap-dialog__body">{p.children}</div> : null}
      <div class="ap-dialog__actions">
        {p.cancel ? <Button onClick={() => p.onCancel?.()}>{p.cancel}</Button> : null}
        {p.confirm ? (
          <Button variant="primary" onClick={() => p.onConfirm?.()}>
            {p.confirm}
          </Button>
        ) : null}
      </div>
    </dialog>
  );
}
