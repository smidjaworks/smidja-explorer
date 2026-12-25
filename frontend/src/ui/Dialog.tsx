import { type ReadonlySignal, signal } from "@preact/signals";
import type { ComponentChildren, JSX, RefObject } from "preact";
import { useId, useLayoutEffect, useRef } from "preact/hooks";
import { Button } from "./Button";
import { cx, has } from "./cx";
import { closeQuietly, giveBack, returnPoint, showModalQuietly } from "./focus";

export interface DialogProps {
  /** The question. */
  title: string;
  /** One line on what is kept or lost. */
  children?: ComponentChildren;
  /** Label of the primary button, named after what it does. */
  confirm?: string;
  /** Greys the primary button while what it does cannot be done yet, such as while a question waits for an answer. */
  confirmDisabled?: boolean;
  /** Why the primary button is greyed, in words: its tooltip and description (Button's reason). */
  confirmReason?: string;
  /** The primary button's press is under way (Button busy): an extension's dialog waiting for its reply (board 198). */
  confirmBusy?: boolean;
  /** Label of the other button. Without one there is no such button. */
  cancel?: string;
  onConfirm?: () => void;
  /** The cancel button. */
  onCancel?: () => void;
  /** Called on Escape. The parent takes the dialog away. Default: onCancel. */
  onClose?: () => void;
  /** A dialog an extension opened: "From <extension>" at the start of the foot, in mute. */
  from?: string;
  /** The way into the guide, Learn more: a plain button with the help icon at the start of the foot (board 138). */
  help?: string;
  onHelp?: () => void;
  /** A quiet button at the very start of the foot, before from and help, for a choice beside the question's own: Clear in the chooser of an optional field that holds a value (board 205). */
  secondary?: string;
  onSecondary?: () => void;
  /** Width in px, past 440px: for a dialog that holds a reference rather than a question, such as the keyboard help, its body in text; and for a form of several groups at FORM_WIDTH (board 116). Never past the window. */
  width?: number;
}

/** The width of a form dialog of several groups (the folder import, board 116): the `measure` token; its groups in two columns that stack under `narrow`. */
export const FORM_WIDTH = 820;

const modals = signal(0);

/** How many modals are on the page now: the keys of the screens under them wait while one is. */
export const openModals: ReadonlySignal<number> = modals;

/** Opens the element as a modal while it is on the page, counted in `openModals`: the browser keeps focus inside and gives it back after, to what had it as the modal opened or, from a menu's item, before the menu (not in a window out of sight: `showModalQuietly`). */
export function useModal(): RefObject<HTMLDialogElement | null> {
  const dialog = useRef<HTMLDialogElement>(null);
  useLayoutEffect(() => {
    const el = dialog.current;
    const back = returnPoint(); // read first: the browser moves the focus into a modal as it opens
    if (el && !el.open) showModalQuietly(el);
    modals.value += 1;
    return () => {
      modals.value -= 1;
      if (el) closeQuietly(el);
      giveBack(back, el);
    };
  }, []);
  useLayoutEffect(() => {
    const el = dialog.current;
    if (el && !el.open) showModalQuietly(el);
  });
  return dialog;
}

/** Shown for as long as it is rendered: the parent renders it to open it and stops to close it. */
export function Dialog({
  title,
  children,
  confirm,
  confirmDisabled = false,
  confirmReason,
  confirmBusy = false,
  cancel,
  onConfirm,
  onCancel,
  onClose = onCancel,
  from,
  help,
  onHelp,
  secondary,
  onSecondary,
  width,
}: DialogProps): JSX.Element {
  const dialog = useModal();
  // The browser's cancel event is Escape. It must not close the dialog by itself.
  const escape = (event: Event): void => {
    event.preventDefault();
    onClose?.();
  };
  const wide = has(width);
  const body = useId();
  // A question's lines are said with it; a wide dialog's body is a reference or a form, read as it is.
  const described = children && !wide ? body : undefined;
  return (
    <dialog
      ref={dialog}
      class={cx("ap-dialog", wide && "ap-dialog--wide")}
      style={wide ? { width: `${width}px` } : undefined}
      aria-label={title}
      aria-describedby={described}
      onCancel={escape}
    >
      <span class="ap-dialog__title">{title}</span>
      {children ? (
        <div class="ap-dialog__body" id={body}>
          {children}
        </div>
      ) : null}
      <div class="ap-dialog__actions">
        <FootStart from={from} help={help} onHelp={onHelp} secondary={secondary} onSecondary={onSecondary} />
        {cancel ? <Button onClick={() => onCancel?.()}>{cancel}</Button> : null}
        {confirm ? (
          <ConfirmButton disabled={confirmDisabled} reason={confirmReason} busy={confirmBusy} onConfirm={onConfirm}>
            {confirm}
          </ConfirmButton>
        ) : null}
      </div>
    </dialog>
  );
}

/** What the start of the dialog's foot takes. */
export interface FootStartProps {
  from: string | undefined;
  help: string | undefined;
  onHelp: (() => void) | undefined;
  secondary: string | undefined;
  onSecondary: (() => void) | undefined;
}

/** The start of the dialog's foot: the secondary button, From <extension> and Learn more, each when given; nothing when none is. */
function FootStart({ from, help, onHelp, secondary, onSecondary }: FootStartProps): JSX.Element | null {
  if (!has(secondary) && !has(from) && !has(help)) return null;
  return (
    <div class="ap-dialog__start">
      {has(secondary) ? <Button onClick={() => onSecondary?.()}>{secondary}</Button> : null}
      {has(from) ? <span class="ap-dialog__from">{from}</span> : null}
      {has(help) ? (
        <span class="ap-dialog__help">
          <Button variant="plain" size="xs" icon="help" onClick={() => onHelp?.()}>
            {help}
          </Button>
        </span>
      ) : null}
    </div>
  );
}

/** What the dialog's confirming button takes. */
export interface ConfirmButtonProps {
  disabled: boolean;
  reason: string | undefined;
  busy: boolean;
  onConfirm: (() => void) | undefined;
  children: string;
}

/** The dialog's confirming button: primary, with why it is off when it says so. */
function ConfirmButton({ disabled, reason, busy, onConfirm, children }: ConfirmButtonProps): JSX.Element {
  return (
    <Button
      variant="primary"
      disabled={disabled}
      {...(reason === undefined ? {} : { reason })}
      busy={busy}
      onClick={() => onConfirm?.()}
    >
      {children}
    </Button>
  );
}
