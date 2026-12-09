// The shape of a file's thumbnail, for a face's cut-out where Go gave the
// face's box but not the picture's size (Review's Why, the pictures found
// by a face): the thumbnail is loaded once and its own size kept. A
// thumbnail is the picture after orientation, as the box is.

import { signal } from "@preact/signals";
import type { Size } from "./zoom";

/** How many sizes are kept before the oldest go. */
const KEPT = 500;

const sizes = signal<ReadonlyMap<string, Size>>(new Map());
const asked = new Set<string>();

/** A thumbnail's size is known: kept by its address. The oldest let go is measured again when next drawn. */
export function measured(src: string, size: Size): void {
  const next = new Map(sizes.value);
  if (next.size >= KEPT) {
    const oldest = next.keys().next().value;
    if (oldest !== undefined) {
      next.delete(oldest);
      asked.delete(oldest);
    }
  }
  next.set(src, size);
  sizes.value = next;
}

/** Loads a thumbnail to learn its size; once for an address. */
function ask(src: string): void {
  if (asked.has(src)) return;
  asked.add(src);
  const img = new Image();
  img.onload = (): void => measured(src, { width: img.naturalWidth, height: img.naturalHeight });
  img.onerror = (): void => void asked.delete(src);
  img.src = src;
}

/** The size of the thumbnail at an address; undefined until it has loaded, which this asks for. */
export function sizeOf(src: string): Size | undefined {
  const got = sizes.value.get(src);
  if (!got) ask(src);
  return got;
}

/** Forgets every size, for a test. */
export function reset(): void {
  asked.clear();
  sizes.value = new Map();
}
