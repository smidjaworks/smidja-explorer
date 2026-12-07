// The order of a folder (ADR 0035): up to three keys, each with its own
// direction. Pure: an order in, the next order out. sorting.ts stores the
// folder's order and state.ts lists the folder again; the views draw it.

import type { ListBy, SearchState, SortBy, SortKey } from "./api";

/** Every key an order may use, in the order the panel lists them. */
export const keys: readonly SortKey[] = ["created", "modified", "name", "size", "kind", "ext", "pixels"];

/** The keys the toolbar shows one click away. */
export const quickKeys = ["created", "modified", "name", "size"] as const;
export type QuickKey = (typeof quickKeys)[number];

export const isQuick = (key: SortKey): key is QuickKey => quickKeys.some((q) => q === key);

/** How many keys an order may have. */
export const MAX_KEYS = 3;

/** The order of a folder that has none of its own and of a library without a default: added, newest first. */
export const fallback: readonly SortBy[] = [{ key: "created", ascending: false }];

/** The keys that are dates: a list sorted first by one of them is shown in date groups (board 30). */
export const isDate = (key: SortKey | undefined): boolean => key === "created" || key === "modified";

/** Names read A to Z; dates newest first and sizes largest first. */
export const natural = (key: SortKey): boolean => key === "name" || key === "kind" || key === "ext";

/** The one key of an order of one key; undefined for an order of several. */
export function single(order: readonly SortBy[]): SortBy | undefined {
  return order.length === 1 ? order[0] : undefined;
}

/** A quick key, or a key of the details view's header: that key alone; the key that is already alone turns round. */
export function only(order: readonly SortBy[], key: SortKey): SortBy[] {
  const alone = single(order);
  if (alone?.key === key) return [{ key, ascending: !alone.ascending }];
  return [{ key, ascending: natural(key) }];
}

/** Shift and a click on a column: the key goes after the others; one already there turns round. */
export function after(order: readonly SortBy[], key: SortKey): SortBy[] {
  if (order.some((by) => by.key === key)) {
    return order.map((by) => (by.key === key ? { key, ascending: !by.ascending } : by));
  }
  return order.length < MAX_KEYS ? [...order, { key, ascending: natural(key) }] : [...order];
}

/** Another key in one row of the panel, in its natural direction. A key used in another row swaps places with it. */
export function setKey(order: readonly SortBy[], row: number, key: SortKey): SortBy[] {
  const was = order[row];
  if (!was) return [...order];
  return order.map((by, i) => {
    if (i === row) return { key, ascending: natural(key) };
    return by.key === key ? { key: was.key, ascending: was.ascending } : by;
  });
}

/** The other direction in one row of the panel. */
export function setDirection(order: readonly SortBy[], row: number, ascending: boolean): SortBy[] {
  return order.map((by, i) => (i === row ? { ...by, ascending } : by));
}

/** A row of the panel taken out. The first row stays: an order has a key. */
export function remove(order: readonly SortBy[], row: number): SortBy[] {
  return row === 0 ? [...order] : order.filter((_, i) => i !== row);
}

/** "Add a key": the first key not used yet, in its natural direction. */
export function addKey(order: readonly SortBy[]): SortBy[] {
  const next = keys.find((key) => !order.some((by) => by.key === key));
  return next && order.length < MAX_KEYS ? [...order, { key: next, ascending: natural(next) }] : [...order];
}

/** "Back to one key": the first key alone. */
export function firstOnly(order: readonly SortBy[]): SortBy[] {
  return order.slice(0, 1);
}

/** Two orders are the same keys, the same way round. */
export function same(a: readonly SortBy[], b: readonly SortBy[]): boolean {
  return a.length === b.length && a.every((by, i) => by.key === b[i]?.key && by.ascending === b[i]?.ascending);
}

/** Where a key is in the order, from 1, and which way; undefined when it is not used. */
export function place(order: readonly SortBy[], key: SortKey): { at: number; ascending: boolean } | undefined {
  const i = order.findIndex((by) => by.key === key);
  const by = order[i];
  return by ? { at: i + 1, ascending: by.ascending } : undefined;
}

const isKey = (key: string): key is SortKey => keys.some((k) => k === key);

/** An order from the Go side, with what the UI does not know left out. */
export function valid(order: readonly { key: string; ascending: boolean }[] | null | undefined): SortBy[] {
  const out: SortBy[] = [];
  for (const { key, ascending } of order ?? []) {
    if (isKey(key) && !out.some((x) => x.key === key) && out.length < MAX_KEYS) out.push({ key, ascending });
  }
  return out;
}

// ---- "Best match" (ADR 0045, board 37) ----
// Offered while words are searched, only as the first key, before the
// folder's own keys, which break its ties; never stored as a folder's order.

/** The best match first, as Go ranks the words. */
export const BEST_MATCH: ListBy = { key: "match", ascending: false };

/** A collection's own order (ADR 0046 §2): the owner's, from the first file. */
export const YOUR_ORDER: ListBy = { key: "position", ascending: true };

/** The order a listing is sent in: the best match first while it is picked, else "Your order" while it is, then the folder's keys. */
export const listedOrder = (order: readonly SortBy[], bestMatch: boolean, yourOrder = false): ListBy[] => {
  if (bestMatch) return [BEST_MATCH, ...order];
  return yourOrder ? [YOUR_ORDER, ...order] : [...order];
};

/** Best match is offered: words are searched, a sentence orders the files, a colour, or a person found by face (boards 37, 73, 78, 159). */
export const ranked = (search: Pick<SearchState, "words" | "sentence" | "colours" | "people">): boolean =>
  search.words || search.sentence.asked || search.colours || search.people.some((p) => p.faces === "on");

/** The best match stays picked only while words, a sentence, a colour or a person found by face are searched; without them the folder's order is back. */
export const keepsBestMatch = (picked: boolean, words: boolean): boolean => picked && words;

/** The first key of the list as it is shown: undefined while the best match or "Your order" orders it. */
export const firstShownKey = (order: readonly SortBy[], bestMatch: boolean, yourOrder = false): SortKey | undefined =>
  bestMatch || yourOrder ? undefined : order[0]?.key;
