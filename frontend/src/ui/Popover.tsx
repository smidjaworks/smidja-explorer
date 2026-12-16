import type { ComponentChildren, JSX } from "preact";
import { Button } from "./Button";
import { has } from "./cx";
import { Floating } from "./Floating";
import { useFocusKept, useTakeFocus } from "./focus";
import { keepKeys } from "./keys";
import type { Point } from "./place";
import { usePressOutside } from "./pressOutside";

export interface PopoverProps {
  /** A short heading at the top, with the close button. */
  title?: string;
  /** What it holds: a list to tick, a short form, a few facts. */
  children?: ComponentChildren;
  /** Buttons at the bottom right. */
  footer?: ComponentChildren;
  /** Width in px. Default: its content, at least 240. */
  width?: number;
  /** Where it floats: the pointer, or under the control that opened it. Without it, it is drawn in place. */
  at?: Point;
  /** With `at`: it opens above that point, as over a part of the status bar. */
  above?: boolean;
  /** Escape, a press or a right click outside, or the close button. */
  onClose: () => void;
  /** Names the close button; drawn beside the title only with this. */
  closeLabel?: string;
  /** Move keyboard focus into it when it appears, and back when it goes. */
  autoFocus?: boolean;
  /** Names it when it has no title. */
  "aria-label"?: string;
}

/** What can take the focus inside a popover. */
const FOCUSABLE = 'button:not(:disabled), input:not(:disabled), textarea:not(:disabled), [tabindex="0"]';

/** The first of them in it. */
const firstIn = (el: HTMLElement): HTMLElement | null => el.querySelector<HTMLElement>(FOCUSABLE);

/** What floats over the screen and is not a menu: a title and close button, what it holds, buttons at the bottom right. Keys pressed in it stay in it. */
export function Popover({
  title,
  children,
  footer,
  width,
  at,
  above = false,
  onClose,
  closeLabel,
  autoFocus = false,
  "aria-label": ariaLabel,
}: PopoverProps): JSX.Element {
  const box = useTakeFocus<HTMLDivElement>(autoFocus, firstIn);
  useFocusKept(box, firstIn);
  // Drawn in place it hears a press or a right click outside itself; floating, Floating does.
  usePressOutside(() => box.current, at === undefined, onClose);
  const onKeyDown = (event: KeyboardEvent): void => void keepKeys(event, onClose);
  const panel = (
    <div
      ref={box}
      class="ap-popover"
      role="dialog"
      aria-label={ariaLabel ?? title}
      style={has(width) ? { width: `${width}px` } : undefined}
      onKeyDown={onKeyDown}
    >
      {has(title) ? (
        <div class="ap-popover__head">
          <span class="ap-popover__title">{title}</span>
          {closeLabel ? (
            <Button size="xs" variant="plain" icon="close" iconOnly aria-label={closeLabel} onClick={onClose} />
          ) : null}
        </div>
      ) : null}
      <div class="ap-popover__body">{children}</div>
      {footer === undefined || footer === null ? null : <div class="ap-popover__foot">{footer}</div>}
    </div>
  );
  if (!at) return panel;
  return (
    <Floating at={at} above={above} onClose={onClose}>
      {panel}
    </Floating>
  );
}
