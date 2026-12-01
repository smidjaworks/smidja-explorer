import type { ComponentChildren, JSX } from "preact";
import { useEffect } from "preact/hooks";
import { Button } from "./Button";
import { has } from "./cx";
import { Floating } from "./Floating";
import { useTakeFocus } from "./focus";
import type { Point } from "./place";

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
  /** Escape, a press outside, or the close button. */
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

/** Calls onClose on a press outside the element, while it is drawn in place (floating, the overlay does it). */
function usePressOutside(el: { current: HTMLElement | null }, on: boolean, onClose: () => void): void {
  useEffect(() => {
    if (!on) return;
    const away = (event: MouseEvent): void => {
      if (el.current && event.target instanceof Node && !el.current.contains(event.target)) onClose();
    };
    document.addEventListener("mousedown", away);
    return () => document.removeEventListener("mousedown", away);
  }, [on, onClose]);
}

/** What floats over the screen and is not a menu: a title and close button, what it holds, buttons at the bottom right. Keys pressed in it stay in it. */
export function Popover({
  title,
  children,
  footer,
  width,
  at,
  onClose,
  closeLabel,
  autoFocus = false,
  "aria-label": ariaLabel,
}: PopoverProps): JSX.Element {
  const box = useTakeFocus<HTMLDivElement>(autoFocus, (el) => el.querySelector<HTMLElement>(FOCUSABLE));
  usePressOutside(box, at === undefined, onClose);
  const onKeyDown = (event: KeyboardEvent): void => {
    event.stopPropagation();
    if (event.key !== "Escape") return;
    event.preventDefault();
    onClose();
  };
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
    <Floating at={at} onClose={onClose}>
      {panel}
    </Floating>
  );
}
