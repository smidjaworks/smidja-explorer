// A popover that opens under the button it belongs to: the search's
// colours (colours.ts) and sizes (sizesearch.ts). The button says when it
// is drawn, so a command can open the popover without knowing the button.

import { signal, type Signal } from "@preact/signals";
import { type Point, under } from "./ui";

/** A popover under its button. */
export interface AnchoredPopover {
  /** Where it is open, under its button; null while it is closed. */
  readonly popover: Signal<Point | null>;
  /** The button drawn, or gone. */
  setAnchor: (el: Element | null) => void;
  /** Opens it under its button; nothing while the button is not drawn. */
  open: () => void;
}

/** A popover, closed, its button not drawn yet. */
export function anchoredPopover(): AnchoredPopover {
  const popover = signal<Point | null>(null);
  let anchor: Element | null = null;
  return {
    popover,
    setAnchor: (el) => {
      anchor = el;
    },
    open: () => {
      if (anchor) popover.value = under(anchor);
    },
  };
}
