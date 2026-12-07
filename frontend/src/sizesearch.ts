// Search by a picture's size (board 114): the popover under its button and
// the size terms of the search line, which each of its controls writes at
// once, as the colour picker does (colours.ts).

import { signal } from "@preact/signals";
import { formatNumber, t } from "./i18n";
import * as terms from "./searchterms";
import * as sz from "./sizes";
import * as filtering from "./filtering";
import { type Point, under } from "./ui";

/** Where the popover is open, under its button; null while it is closed. */
export const popover = signal<Point | null>(null);

/** The button, where the popover opens from; null while it is not drawn. */
let anchor: Element | null = null;

/** The button drawn, or gone. */
export function setAnchor(el: Element | null): void {
  anchor = el;
}

/** Opens the popover under its button; nothing while the button is not drawn. */
export function open(): void {
  if (!anchor) return;
  popover.value = under(anchor);
}

/** The terms of the search line. */
const lineTerms = (): readonly terms.SearchTerm[] => filtering.filter.value.terms;

/** A size term is in the line, with or without a minus: the button is pressed. */
export const any = (): boolean => sz.anySize(lineTerms());

/** Writes one key's term into the line, or takes it out for undefined; the files follow at once. */
function write(key: sz.SizeKey, value: string | undefined): void {
  const f = filtering.filter.value;
  const made = (v: string): terms.SearchTerm => ({ key, value: v, negated: false });
  filtering.changeFilter({ ...f, terms: sz.withSize(f.terms, key, value, made) });
}

/** What the popover's fields show for a key of pixels. */
export const range = (key: sz.PixelKey): sz.PixelRange => sz.pixelRange(lineTerms(), key);

/** A field of pixels left or Enter: the key's term from both of its fields; an empty pair takes it out. Nothing when a field is not a number. */
export function setRange(key: sz.PixelKey, next: sz.PixelRange): void {
  const value = sz.pixelValue(next);
  const empty = next.min.trim() === "" && next.max.trim() === "";
  if (value === undefined && !empty) return;
  write(key, value);
}

/** The orientation the line asks for; undefined for any. */
export const orientation = (): sz.Orientation | undefined => sz.orientationOf(lineTerms());

/** An orientation picked in the popover, or Any. */
export const setOrientation = (o: sz.Orientation | undefined): void => write("orientation", o);

/** The ratio the line asks for, as typed; undefined for any. */
export const ratio = (): string | undefined => sz.ratioIn(lineTerms());

/** A ratio picked from the menu, or Any. */
export const setRatio = (r: string | undefined): void => write("ratio", r);

/** "Another ratio…": the popover closes and the field gets ratio: to type after. */
export function typeRatio(): void {
  popover.value = null;
  const text = filtering.filter.value.text.trimEnd();
  filtering.setFilterText(text === "" ? "ratio:" : `${text} ratio:`);
  filtering.focusFilter();
}

/** Takes every size term out of the line, the excluded ones too. */
export function clear(): void {
  const f = filtering.filter.value;
  filtering.changeFilter({ ...f, terms: f.terms.filter((x) => !sz.isSizeKey(x.key)) });
}

/** A number of pixels as typed, in the language's digits; a ratio as typed. */
const shown = (key: sz.SizeKey, text: string): string => (key === "ratio" ? text : formatNumber(Number(text)));

/** What a size chip says, in words: "Width at least 1,920", "Ratio 16:9", "Landscape"; the value as typed when it cannot be read. */
export function chipName(key: sz.SizeKey, value: string): string {
  const read = sz.readSize(key, value);
  if (!read) return value;
  if (key === "orientation") {
    const o = sz.ORIENTATIONS.find((x) => x === read.from);
    return o === undefined ? value : t(`size.orientation.${o}`);
  }
  const n = shown(key, read.form === "upTo" ? read.to : read.from);
  switch (read.form) {
    case "exact":
      return t(`size.chip.${key}.exact`, { n });
    case "atLeast":
    case "from":
      return t(`size.chip.${key}.atLeast`, { n });
    case "over":
      return t(`size.chip.${key}.over`, { n });
    case "atMost":
    case "upTo":
      return t(`size.chip.${key}.atMost`, { n });
    case "under":
      return t(`size.chip.${key}.under`, { n });
    case "between":
      return t(`size.chip.${key}.between`, { from: n, to: shown(key, read.to) });
  }
}
