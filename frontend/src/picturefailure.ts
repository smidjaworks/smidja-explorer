// Why the viewer's full picture of an image failed (board 181, C6): asked
// of Go once per file when its picture fails, the file on disk first (gone,
// unreadable), then its thumbnail's failure (damaged), then its format,
// else unknown. Try again forgets the failure and its reason, so the
// picture is asked for again and, should it fail again, the reason too.

import { signal } from "@preact/signals";
import * as api from "./api";
import { forgetPicture } from "./picture";

const known = signal<ReadonlyMap<number, api.PictureFailure>>(new Map());
const asked = new Set<number>();

/** Why a file's full picture failed, once Go said; undefined until then. */
export const reasonOf = (id: number): api.PictureFailure | undefined => known.value.get(id);

/** Records a reason, drawn at once. */
function keep(id: number, why: api.PictureFailure): void {
  known.value = new Map(known.value).set(id, why);
}

/** Asks Go why a file's picture failed, once per failure; a refused call reads as unknown. */
export async function ask(id: number): Promise<void> {
  if (asked.has(id)) return;
  asked.add(id);
  try {
    keep(id, await api.pictureFailure(id));
  } catch {
    keep(id, "unknown");
  }
}

/** Try again: the failure and its reason are forgotten, so the picture is asked for again. */
export function tryAgain(id: number, url: string): void {
  asked.delete(id);
  const next = new Map(known.value);
  next.delete(id);
  known.value = next;
  forgetPicture(url);
}

/** Whether the one button is Try again: a file gone or unreadable may be back; else it is Open with the default program. */
export const retries = (why: api.PictureFailure | undefined): boolean => why === "gone" || why === "unreadable";
