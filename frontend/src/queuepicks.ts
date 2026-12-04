// The rows picked in the Queue's two lists of files (board 108): Could not
// be processed and Processed files. A click chooses a row alone; Ctrl and a
// click or Ctrl+Space picks one beside the others; Shift and a click or the
// keys, and Ctrl+A, pick a run as the Table hands it over; Escape picks
// none, the row chosen staying, wherever the focus is in the tab, and the
// next closes the tab (board 113, D7). Picking in one list unpicks the other. The
// picks are keys of rows in the order shown: sorting, another step's
// failures, the Work picker or Only what failed unpick them (`reset`), and
// a row that leaves its list leaves the picks (`pickedOf` reads them over
// the rows shown).

import { signal } from "@preact/signals";

/** The two lists that pick. */
export type PickList = "failed" | "done";

/** A row's key, as its Table row has it. */
export type RowKey = string | number;

/** The list in use, its row chosen and its rows picked beside it. */
export interface Picks {
  readonly list: PickList | null;
  readonly chosen: RowKey | null;
  readonly picked: ReadonlySet<RowKey>;
}

const nothing: Picks = { list: null, chosen: null, picked: new Set() };

export const picks = signal<Picks>(nothing);

/** The key chosen in a list; "" (no row) while the other list is in use, so its Table chooses none. */
export const chosenIn = (list: PickList): RowKey => (picks.value.list === list ? (picks.value.chosen ?? "") : "");

/** Whether a row of a list is picked. */
export const isPicked = (list: PickList, key: RowKey): boolean =>
  picks.value.list === list && picks.value.picked.has(key);

/** A click on a row, or Ctrl and a click with `extend`: the row alone, or picked beside the others (the row chosen first among them), or let go. */
export function choose(list: PickList, key: RowKey, extend: boolean): void {
  const p = picks.value;
  if (!extend || p.list !== list) {
    picks.value = { list, chosen: key, picked: extend ? new Set([key]) : new Set() };
    return;
  }
  const next = new Set(p.picked.size === 0 && p.chosen !== null ? [p.chosen] : p.picked);
  if (next.has(key)) next.delete(key);
  else next.add(key);
  picks.value = { list, chosen: p.chosen, picked: next };
}

/** Shift and a click or the keys, or Ctrl+A: these rows and no others; the row chosen stays. */
export function pickRun(list: PickList, keys: readonly RowKey[]): void {
  const chosen = picks.value.list === list ? picks.value.chosen : (keys[0] ?? null);
  picks.value = { list, chosen, picked: new Set(keys) };
}

/** Escape: nothing picked in the list, the row chosen staying; whether anything was. */
export function clear(list: PickList): boolean {
  const p = picks.value;
  if (p.list !== list || p.picked.size === 0) return false;
  picks.value = { ...p, picked: new Set() };
  return true;
}

/** Escape on the Queue's tab, wherever the focus is in it (board 113, D7): nothing picked in the list in use; whether anything was. */
export function clearAny(): boolean {
  const list = picks.value.list;
  return list !== null && clear(list);
}

/** A right click: on a row not picked, that row alone first; on a picked row the picks stay. */
export function forMenu(list: PickList, key: RowKey): void {
  if (!isPicked(list, key)) choose(list, key, false);
}

/** The rows picked in a list, in the order shown: those picked, else the one chosen, else none. Rows no longer shown are left out. */
export function pickedOf<T>(list: PickList, rows: readonly T[], keyOf: (row: T) => RowKey): T[] {
  const p = picks.value;
  if (p.list !== list) return [];
  if (p.picked.size > 0) return rows.filter((r) => p.picked.has(keyOf(r)));
  return rows.filter((r) => keyOf(r) === p.chosen);
}

/** The list was sorted or narrowed again: nothing chosen or picked in it. */
export function reset(list: PickList): void {
  if (picks.value.list === list) picks.value = nothing;
}

/** Nothing chosen or picked anywhere: for tests, and when the Queue closes. */
export function resetAll(): void {
  picks.value = nothing;
}
