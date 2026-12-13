// Whose suggestions are being made again (board 214, sections 2 and 6): a
// person whose Recognise by face was just turned on, or whose answers
// changed, waits for the classifier's next pass and then for the faces to
// be grouped again from its fit. Until both ran, the People page says
// Updating the suggestions… over its list, marks the person's Waiting, and
// Suggested says so under its heading, or "Matching {name}'s faces" while
// it has no face. The suggestions shown stay meanwhile. Go lists the
// persons (FacesService.Matching); the list is read with the People list,
// after an answer and Turn it on, when the faces are made again
// (faces.changed), and while any is matched and the tab is shown, every
// few seconds.

import { signal } from "@preact/signals";
import * as api from "./api";

/** The persons, by tag, whose faces are being matched. */
export const matching = signal<ReadonlySet<number>>(new Set());

/** How often the list is read again while a person is matched and the tab is shown. */
export const MATCHING_POLL_MS = 10_000;

let following = false;
let again: ReturnType<typeof setTimeout> | undefined;

/** Whether anyone's suggestions are being made again. */
export const updating = (): boolean => matching.value.size > 0;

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
