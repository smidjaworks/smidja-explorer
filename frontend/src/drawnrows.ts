// The rows of the files a grid draws, on a screen that holds its files as
// IDs: Review (review.ts) and the tag manager's files (tagfiles.ts). A row
// is read when its tile is drawn, the least recently drawn going once more
// than the screen's most are held, and read again when it changed. The
// browser's own list keeps its rows in rows.ts.

import { signal, type ReadonlySignal } from "@preact/signals";
import * as api from "./api";

/** The rows held of the files a grid draws. */
export interface DrawnRows {
  /** Goes up whenever rows arrive or go, so what draws them draws again. */
  readonly version: ReadonlySignal<number>;
  /** The row of a file, once read. Reading it subscribes to the rows' arrival. */
  row(id: number): api.FileRow | undefined;
  /** Every row held, the least recently drawn first. */
  all(): api.FileRow[];
  /** The rows of these files become the newest held. */
  touch(ids: readonly number[]): void;
  /** These files are about to be drawn: the rows not held yet are read. A failure leaves the tiles loading until they are drawn again. */
  need(ids: readonly number[]): Promise<void>;
  /** Reads the rows held of these files again, or every row held. */
  reread(ids?: readonly number[]): Promise<void>;
  /** The rows of other files go. */
  keepOnly(ids: readonly number[]): void;
  /** Every row goes, and an answer still on its way is not taken. */
  clear(): void;
}

/** No rows yet, and at most `max` of them held. */
export function drawnRows(max: number): DrawnRows {
  const version = signal(0);
  const held = new Map<number, api.FileRow>();
  let run = 0; // goes up as the rows are cleared: an answer asked for before is dropped

  const take = (got: readonly api.FileRow[]): void => {
    for (const r of got) held.set(r.id, r);
    for (const id of held.keys()) {
      if (held.size <= max) break;
      held.delete(id);
    }
    version.value++;
  };
  const fetch = async (ids: readonly number[]): Promise<void> => {
    if (ids.length === 0) return;
    const mine = run;
    try {
      const got = await api.rows([...ids]);
      if (mine === run) take(got);
    } catch {
      // read again when they are drawn again
    }
  };
  const touch = (ids: readonly number[]): void => {
    for (const id of ids) {
      const r = held.get(id);
      if (r === undefined) continue;
      held.delete(id);
      held.set(id, r);
    }
  };
  return {
    version,
    row(id) {
      void version.value;
      return held.get(id);
    },
    all() {
      void version.value;
      return [...held.values()];
    },
    touch,
    need(ids) {
      touch(ids);
      return fetch(ids.filter((id) => !held.has(id)));
    },
    reread: (ids = [...held.keys()]) => fetch(ids.filter((id) => held.has(id))),
    keepOnly(ids) {
      const kept = new Set(ids);
      const before = held.size;
      for (const id of [...held.keys()]) if (!kept.has(id)) held.delete(id);
      if (held.size !== before) version.value++;
    },
    clear() {
      run++;
      held.clear();
    },
  };
}
