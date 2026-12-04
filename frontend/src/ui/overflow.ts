// What fits in a bar of buttons (the SelectionBar): the buttons keep their
// order and those that do not fit go into a More menu at the bar's end,
// the last button (Clear) always shown. Pure, apart from the reading of
// the boxes.

/** How many of the buttons, from the first, stay in the bar. */
export interface FitInput {
  /** The width of each button but the last, in order. */
  widths: readonly number[];
  /** The width of the last button, always shown. */
  pinned: number;
  /** The width of the More button. */
  more: number;
  /** The room the buttons have. */
  room: number;
  /** The gap between two buttons. */
  gap: number;
}

/** How many buttons stay: all when they fit beside the last one; else as many as fit with More beside them. */
export function fitCount({ widths, pinned, more, room, gap }: FitInput): number {
  const sum = (n: number): number => widths.slice(0, n).reduce((a, w) => a + w + gap, 0);
  if (sum(widths.length) + pinned <= room) return widths.length;
  let n = widths.length - 1;
  while (n > 0 && sum(n) + more + gap + pinned > room) n--;
  return n;
}

/** One button moved into the More menu, as the menu shows it. */
export interface Overflowed {
  label: string;
  disabled: boolean;
  /** Why it cannot act, its tooltip; "" for none. */
  title: string;
}

/** A button as its line in the More menu. */
export const asOverflowed = (el: HTMLElement): Overflowed => ({
  label: (el.getAttribute("aria-label") ?? el.textContent ?? "").trim(),
  disabled: el.matches(":disabled") || el.querySelector("button:disabled") !== null,
  title: el.getAttribute("title") ?? el.querySelector("[title]")?.getAttribute("title") ?? "",
});

/** The width of an element's box; 0 where nothing is laid out. */
export const widthOf = (el: Element | null): number => el?.getBoundingClientRect().width ?? 0;

/** The pixels of a length of the computed style; 0 when it reads as none. */
export const px = (value: string): number => Number.parseFloat(value) || 0;
