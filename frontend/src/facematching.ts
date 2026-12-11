// Whose faces are being matched (board 214): a person whose Recognise by
// face was just turned on, or whose answers changed, waits for the
// classifier's next pass, and the People page's Suggested says "Matching
// {name}'s faces" until it ran. Go lists them (FacesService.Matching); the
// list is read with the People list, after Turn it on and when the faces
// are made again, and while any is matched and the tab is shown, every
// few seconds, so the line goes when the fit ran.

import { signal } from "@preact/signals";
import * as api from "./api";

/** The persons, by tag, whose faces are being matched. */
export const matching = signal<ReadonlySet<number>>(new Set());

/** How often the list is read again while a person is matched and the tab is shown. */
export const MATCHING_POLL_MS = 10_000;

let following = false;
let again: ReturnType<typeof setTimeout> | undefined;

/** Whether the person's faces are being matched. */
export const isMatching = (tag: number): boolean => matching.value.has(tag);

/** Reads the list now; while any is matched and the tab is shown, again in a few seconds. A failure leaves it as it was. */
export async function readMatching(): Promise<void> {
  clearTimeout(again);
  const tags = await api.facesMatching().catch(() => null);
  if (tags === null) return;
  matching.value = new Set(tags);
  if (following && tags.length > 0) again = setTimeout(() => void readMatching(), MATCHING_POLL_MS);
}

/** The People tab is shown or hidden: shown, the list is followed; hidden, it is no longer read. */
export function follow(on: boolean): void {
  following = on;
  if (!on) clearTimeout(again);
}
