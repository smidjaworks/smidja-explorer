// Search by colour (ADR 0057, board 78): the picker's 24 swatches, the
// recent colours kept in the settings, and the colours of the search line,
// which a press picks or unpicks at once as a picked tag does.

import { signal } from "@preact/signals";
import * as api from "./api";
import { type Point, under } from "./ui";
import * as terms from "./searchterms";
import * as problem from "./problem";
import * as boot from "./boot";
import * as filtering from "./filtering";

/** The picker's fixed swatches, eight to a row: vivid, dark, then light and the greys. */
export const PRESETS: readonly string[] = [
  "#c62828",
  "#e8711a",
  "#f2c230",
  "#5f9e3a",
  "#1f8f86",
  "#2f6fb5",
  "#6a4bb0",
  "#c2477f",
  "#7a1f1f",
  "#8a4b1f",
  "#8a7a2a",
  "#2f5a2a",
  "#1f4f4f",
  "#1f355f",
  "#3f2a5f",
  "#5f2a45",
  "#f4c7c3",
  "#f7e1b5",
  "#e9edc9",
  "#cfe3d4",
  "#c9dde8",
  "#ffffff",
  "#8c8c8c",
  "#151515",
];

/** How many swatches a row of the picker holds. */
export const PER_ROW = 8;

/** Where the picker is open, under its button; null while it is closed. */
export const popover = signal<Point | null>(null);

/** The picker's button, where the picker opens from; null while it is not drawn. */
let anchor: Element | null = null;

/** The button drawn, or gone. */
export function setAnchor(el: Element | null): void {
  anchor = el;
}

/** Opens the picker under its button; nothing while the button is not drawn. */
export function open(): void {
  if (!anchor) return;
  popover.value = under(anchor);
}

/** The colours searched by most lately, newest first, as the settings keep them. */
export const recent = (): readonly string[] => boot.info.value?.settings.recentColours ?? [];

/** The colours the search line searches by, not those it leaves out. */
export const picked = (): string[] => terms.coloursOf(filtering.filter.value.terms);

/** A colour is in the line, searched by or left out. */
export const any = (): boolean => filtering.filter.value.terms.some((t) => t.key === "color");

/** Keeps a colour among the recent ones; the list comes back from Go. */
export async function remember(hex: string): Promise<void> {
  let kept: string[] = [];
  if (!(await problem.attempt(async () => (kept = await api.saveRecentColour(hex))))) return;
  const now = boot.info.value;
  if (now) boot.info.value = { ...now, settings: { ...now.settings, recentColours: kept } };
}

/** Remembers the colours of chips just made. */
export function rememberAll(made: readonly terms.SearchTerm[]): void {
  for (const term of made) if (term.key === "color") void remember(term.value);
}

/** A press on a swatch: the colour is picked, searching by it with Best match, or taken out when it is in the line. */
export function toggle(hex: string): void {
  const f = filtering.filter.value;
  const there = f.terms.find((t) => t.key === "color" && t.value === hex);
  if (there) {
    filtering.changeFilter({ ...f, terms: terms.removeTerm(f.terms, there) });
    return;
  }
  add(hex);
}

/** Puts a colour in the search line, picking Best match; it is remembered among the recent ones. */
export function add(hex: string): void {
  const f = filtering.filter.value;
  filtering.changeFilter({ ...f, terms: terms.addTerm(f.terms, terms.colourTerm(hex)), bestMatch: true });
  void remember(hex);
}

/** The hex code typed in the picker, if it is one, put in the line; false when it is none. */
export function addTyped(text: string): boolean {
  const hex = terms.hexCode(text);
  if (hex === undefined) return false;
  add(hex);
  return true;
}

/** Takes every colour out of the line, the excluded ones too. */
export function clear(): void {
  const f = filtering.filter.value;
  filtering.changeFilter({ ...f, terms: f.terms.filter((t) => t.key !== "color") });
}

/** The swatch a key moves to in the grid of `count` swatches, `PER_ROW` to a row: arrows move and stop at the edges, Home and End go to the ends; undefined for any other key. */
export function moveIn(at: number, key: string, count: number): number | undefined {
  const step: Record<string, number> = { ArrowLeft: -1, ArrowRight: 1, ArrowUp: -PER_ROW, ArrowDown: PER_ROW };
  if (key === "Home") return 0;
  if (key === "End") return count - 1;
  const by = step[key];
  if (by === undefined) return undefined;
  const next = at + by;
  return next < 0 || next >= count ? at : next;
}
